// Package bot is the scanner bot. It works in two stages so that untrusted
// code never runs next to the signing key:
//
//   - Prepare reads open scan requests from the registry, fetches each
//     package's source from the chain, scans and proves it, and writes a
//     plan (plus the full report) into a work directory. It needs no key.
//   - Submit reads the plans and sends the transactions: Attest and
//     AddDetail for a scanned package, CloseRequest for one that could not
//     be scanned. It runs no package code.
package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/bennytimz/bouncer/internal/chain"
	"github.com/bennytimz/bouncer/internal/deps"
	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/prove"
	"github.com/bennytimz/bouncer/internal/report"
	"github.com/bennytimz/bouncer/internal/rules"
)

// Limits that mirror the registry realm's.
const (
	maxFindings    = 64
	maxNoteLen     = 280
	maxSnippetLen  = 1500
	maxAttackLen   = 200
	maxExploitLen  = 6000
	maxEvidenceLen = 1500
	maxDetailBytes = 32000
)

// Plan is what Submit will do for one request.
type Plan struct {
	RequestID  string      `json:"request_id"`
	PkgPath    string      `json:"pkgpath"`
	Action     string      `json:"action"` // "attest", "close", "settle" or "resolve"
	Note       string      `json:"note,omitempty"`
	Attest     *AttestArgs `json:"attest,omitempty"`
	Details    []Detail    `json:"details,omitempty"`
	ReportFile string      `json:"report_file,omitempty"` // relative to the work dir
	// Dependency marks a package scanned for DepsOf, without a request
	// (RequestID "0"). Its only action is attest.
	Dependency bool `json:"dependency,omitempty"`
	// Dispute is the dispute this plan answers (RequestID "0"): "settle"
	// sends SettleDispute with RescanHash; "resolve" sends ResolveDispute
	// with Note; "attest" attests afresh, then resolves it.
	Dispute    string `json:"dispute,omitempty"`
	RescanHash string `json:"rescan_hash,omitempty"`
}

// label names the plan in logs.
func (p Plan) label() string {
	if p.Dispute != "" {
		return "dispute " + p.Dispute
	}
	if p.Dependency {
		return "dependency " + p.PkgPath
	}
	return "request " + p.RequestID
}

// AttestArgs are the arguments of the registry's Attest.
type AttestArgs struct {
	SourceHash     string `json:"source_hash"`
	ScannerVersion string `json:"scanner_version"`
	RulesetHash    string `json:"ruleset_hash"`
	Toolchain      string `json:"toolchain"`
	ReportHash     string `json:"report_hash"`
	ReportURI      string `json:"report_uri"`
	Findings       string `json:"findings"`
	// API is the registry's APIVersion: 2 takes Deps; 1 (bouncer/v1, no
	// APIVersion) takes the three counts, which the bot leaves at 0.
	API            int    `json:"api"`
	Deps           string `json:"deps,omitempty"`
	DirectAtRisk   int    `json:"direct_at_risk"`
	IndirectAtRisk int    `json:"indirect_at_risk"`
	Unverified     int    `json:"unverified"`
}

// Detail is one AddDetail call.
type Detail struct {
	Index   int    `json:"index"`
	Snippet string `json:"snippet"`
	Attack  string `json:"attack,omitempty"`
	Exploit string `json:"exploit,omitempty"`
	Before  string `json:"before,omitempty"`
	After   string `json:"after,omitempty"`
}

// Result records what Submit did, so a rerun skips finished plans.
type Result struct {
	AttestationID string   `json:"attestation_id,omitempty"`
	Closed        bool     `json:"closed,omitempty"`
	Settled       bool     `json:"settled,omitempty"`
	Errors        []string `json:"errors,omitempty"`
}

// PrepareConfig configures Prepare.
type PrepareConfig struct {
	Client        *chain.Client
	Registry      string // registry realm path
	WorkDir       string
	ReportURLBase string // the report is published at <base>/<hash>.json
	Toolchain     string // gno version the exploits run on
	Limit         int    // requests per run
	// DepsOf lists root packages whose on-chain import trees are scanned
	// and attested like requests, so that the packages they depend on
	// (such as gno.land/p/nt/avl/v0) earn a status from a real scan. The
	// roots themselves are not attested; that stays a request.
	DepsOf []string
	Prove  prove.Options
	Log    io.Writer
}

// Request is an open scan request, or a dependency scanned without one
// (ID "0", Key naming its work directory).
type Request struct {
	ID      string
	PkgPath string
	Key     string
}

var (
	pkgPathRe  = regexp.MustCompile(`^gno\.land/[rp]/[a-z0-9_]+(/[a-z0-9_]+)+$`)
	idRe       = regexp.MustCompile(`^[0-9]{1,19}$`)
	depEntryRe = regexp.MustCompile(`^[di],gno\.land/[rp]/[a-z0-9_]+(/[a-z0-9_]+)+$`)
	uriRe      = regexp.MustCompile(`^(ipfs://|https://)[A-Za-z0-9./_~-]+$`)
	hex64Re    = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// ParseRequests decodes the registry's OpenRequestsText output.
func ParseRequests(s string) ([]Request, error) {
	var out []Request
	for _, line := range strings.Split(strings.TrimSpace(s), "\n") {
		if line == "" {
			continue
		}
		id, path, ok := strings.Cut(line, " ")
		if !ok || !idRe.MatchString(id) || !pkgPathRe.MatchString(path) {
			return nil, fmt.Errorf("bad request line %q", line)
		}
		out = append(out, Request{ID: id, PkgPath: path})
	}
	return out, nil
}

// Prepare writes a plan for each open request (up to Limit) and returns them.
func Prepare(ctx context.Context, cfg PrepareConfig) ([]Plan, error) {
	if !uriRe.MatchString(cfg.ReportURLBase + "/x.json") {
		return nil, fmt.Errorf("report URL base %q must be https:// or ipfs:// with plain path characters", cfg.ReportURLBase)
	}
	if cfg.Limit <= 0 {
		cfg.Limit = 5
	}
	text, err := cfg.Client.EvalString(ctx, cfg.Registry, "OpenRequestsText("+strconv.Itoa(cfg.Limit)+")")
	if err != nil {
		return nil, fmt.Errorf("reading open requests: %w", err)
	}
	reqs, err := ParseRequests(text)
	if err != nil {
		return nil, err
	}
	var plans []Plan
	attesting := map[string]bool{} // one Attest closes every request for its path
	for _, rq := range reqs {
		if attesting[rq.PkgPath] {
			logf(cfg.Log, "request %s: %s is already being attested in this run", rq.ID, rq.PkgPath)
			continue
		}
		logf(cfg.Log, "request %s: %s", rq.ID, rq.PkgPath)
		p := prepareOne(ctx, cfg, rq, false)
		if p.Action == "attest" {
			attesting[rq.PkgPath] = true
		}
		if err := writeJSON(filepath.Join(cfg.WorkDir, "plans", rq.ID+".json"), p); err != nil {
			return plans, err
		}
		logf(cfg.Log, "request %s: %s %s", rq.ID, p.Action, p.Note)
		plans = append(plans, p)
	}
	dplans, err := prepareDisputes(ctx, cfg, attesting)
	plans = append(plans, dplans...)
	if err != nil {
		return plans, err
	}
	if len(cfg.DepsOf) == 0 {
		return plans, nil
	}
	paths, err := dependencyList(ctx, cfg)
	if err != nil {
		return plans, err
	}
	for i, path := range paths {
		if attesting[path] {
			continue
		}
		logf(cfg.Log, "dependency %s", path)
		p := prepareOne(ctx, cfg, Request{ID: "0", PkgPath: path, Key: fmt.Sprintf("dep-%d", i+1)}, false)
		if p.Action != "attest" {
			logf(cfg.Log, "dependency %s: skipped: %s", path, p.Note)
			continue
		}
		attesting[path] = true
		p.Dependency = true
		if err := writeJSON(filepath.Join(cfg.WorkDir, "plans", fmt.Sprintf("dep-%d.json", i+1)), p); err != nil {
			return plans, err
		}
		logf(cfg.Log, "dependency %s: attest", path)
		plans = append(plans, p)
	}
	return plans, nil
}

// dependencyList returns every package in the import trees of cfg.DepsOf
// (not the roots), sorted and without duplicates.
func dependencyList(ctx context.Context, cfg PrepareConfig) ([]string, error) {
	roots := map[string]bool{}
	for _, r := range cfg.DepsOf {
		if !pkgPathRe.MatchString(r) {
			return nil, fmt.Errorf("bad root package path %q", r)
		}
		roots[r] = true
	}
	seen := map[string]bool{}
	for i, root := range cfg.DepsOf {
		dir := filepath.Join(cfg.WorkDir, "roots", strconv.Itoa(i+1))
		if _, err := cfg.Client.FetchPackage(ctx, root, dir); err != nil {
			logf(cfg.Log, "dependencies of %s: skipped, cannot fetch it: %v", root, err)
			continue
		}
		pkg, err := parse.LoadDir(dir)
		os.RemoveAll(dir)
		if err != nil {
			return nil, fmt.Errorf("parsing %s: %w", root, err)
		}
		ds, err := walkDeps(ctx, cfg, root, deps.Imports(pkg))
		if err != nil {
			return nil, err
		}
		for _, d := range ds {
			if !roots[d.Path] {
				seen[d.Path] = true
			}
		}
	}
	out := make([]string, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out, nil
}

// prepareDisputes re-scans the packages of open disputes (registry API 3).
// The bot settles a dispute only when it re-scans under the disputed
// attestation's exact conditions (source, rule set, scanner version,
// toolchain): then a different report hash really means the attestation
// does not reproduce. Under newer conditions it attests afresh (unless
// the latest attestation already uses them) and closes the dispute by
// hand, which refunds the deposit and marks nothing.
func prepareDisputes(ctx context.Context, cfg PrepareConfig, attesting map[string]bool) ([]Plan, error) {
	api, err := cfg.Client.EvalInt(ctx, cfg.Registry, "APIVersion()")
	if err != nil || api < 3 {
		return nil, nil
	}
	text, err := cfg.Client.EvalString(ctx, cfg.Registry, "OpenDisputesText("+strconv.Itoa(cfg.Limit)+")")
	if err != nil {
		return nil, fmt.Errorf("reading open disputes: %w", err)
	}
	var plans []Plan
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) != 6 || !idRe.MatchString(f[0]) || !pkgPathRe.MatchString(f[1]) {
			return plans, fmt.Errorf("bad open dispute line %q", line)
		}
		id, path := f[0], f[1]
		if attesting[path] {
			logf(cfg.Log, "dispute %s: %s is being attested in this run; next run", id, path)
			continue
		}
		key := "disp-" + id
		logf(cfg.Log, "dispute %s: re-scanning %s", id, path)
		p := prepareOne(ctx, cfg, Request{ID: "0", PkgPath: path, Key: key}, true)
		if p.Action != "attest" {
			logf(cfg.Log, "dispute %s: cannot re-scan (%s); left open for an admin", id, p.Note)
			continue
		}
		p.Dispute = id
		a := p.Attest
		switch {
		case a.SourceHash == f[2] && a.RulesetHash == f[3] && a.ScannerVersion == f[4] && a.Toolchain == f[5]:
			p = Plan{RequestID: "0", PkgPath: path, Dispute: id, Action: "settle", RescanHash: a.ReportHash, ReportFile: p.ReportFile}
		default:
			latest, err := cfg.Client.EvalString(ctx, cfg.Registry, "LatestHashes("+strconv.Quote(path)+")")
			if err == nil && Unchanged(latest, a.SourceHash, a.RulesetHash, a.ScannerVersion) {
				p = Plan{RequestID: "0", PkgPath: path, Dispute: id, Action: "resolve",
					Note: clipNote("The disputed attestation was made with an older scanner or toolchain; the latest attestation is a re-scan with scanner " + a.ScannerVersion + ".")}
			} else {
				attesting[path] = true
			}
		}
		if err := writeJSON(filepath.Join(cfg.WorkDir, "plans", key+".json"), p); err != nil {
			return plans, err
		}
		logf(cfg.Log, "dispute %s: %s", id, p.Action)
		plans = append(plans, p)
	}
	return plans, nil
}

// prepareOne scans and proves rq's package. With force it does so even if
// the latest attestation has the same source, rules and prover.
func prepareOne(ctx context.Context, cfg PrepareConfig, rq Request, force bool) Plan {
	closeWith := func(note string) Plan {
		return Plan{RequestID: rq.ID, PkgPath: rq.PkgPath, Action: "close", Note: clipNote(note)}
	}
	key := rq.ID
	if rq.Key != "" {
		key = rq.Key
	}
	src := filepath.Join(cfg.WorkDir, "src", key)
	if err := os.RemoveAll(src); err != nil {
		return closeWith("internal error: " + err.Error())
	}
	if _, err := cfg.Client.FetchPackage(ctx, rq.PkgPath, src); err != nil {
		return closeWith("Could not fetch the package source from the chain: " + err.Error())
	}
	pkg, err := parse.LoadDir(src)
	if err != nil {
		return closeWith("Could not parse the package: " + err.Error())
	}
	findings := rules.Run(pkg, rules.All())
	sourceHash, rulesetHash := report.SourceHash(pkg), rules.RulesetHash()
	latest, err := cfg.Client.EvalString(ctx, cfg.Registry, "LatestHashes("+strconv.Quote(rq.PkgPath)+")")
	if err != nil {
		return closeWith("Could not read the latest attestation: " + err.Error())
	}
	toolVersion := prove.ToolVersion()
	if !force && Unchanged(latest, sourceHash, rulesetHash, toolVersion) {
		return closeWith("Unchanged since its latest attestation: same source, rules and prover.")
	}
	api := 1
	if v, err := cfg.Client.EvalInt(ctx, cfg.Registry, "APIVersion()"); err == nil {
		api = v
	}
	var depList []deps.Dep
	if api >= 2 {
		depList, err = walkDeps(ctx, cfg, rq.PkgPath, deps.Imports(pkg))
		if err != nil {
			return closeWith("Could not walk the import tree: " + err.Error())
		}
	}
	proved, err := prove.Prove(ctx, pkg, findings, cfg.Prove)
	if err != nil {
		return closeWith("The prover could not run: " + err.Error())
	}
	full := report.FullReport{
		Package:        rq.PkgPath,
		SourceHash:     sourceHash,
		ScannerVersion: toolVersion,
		RulesetHash:    rulesetHash,
		Toolchain:      cfg.Toolchain,
		Files:          pkg.FileNames(),
		Findings:       proved.Findings,
		Dependencies:   depList,
		Disclaimer:     report.Disclaimer,
	}
	if len(proved.Findings) > 0 {
		full.TestEnvironment = report.TestEnvNote
	}
	body, err := full.JSON()
	if err != nil {
		return closeWith("internal error: " + err.Error())
	}
	hash := report.Hash(body)
	reportFile := filepath.ToSlash(filepath.Join("reports", hash+".json"))
	if err := os.MkdirAll(filepath.Join(cfg.WorkDir, "reports"), 0o755); err != nil {
		return closeWith("internal error: " + err.Error())
	}
	if err := os.WriteFile(filepath.Join(cfg.WorkDir, reportFile), body, 0o644); err != nil {
		return closeWith("internal error: " + err.Error())
	}
	fs := proved.Findings
	if len(fs) > maxFindings {
		fs = fs[:maxFindings]
	}
	return Plan{
		RequestID: rq.ID,
		PkgPath:   rq.PkgPath,
		Action:    "attest",
		Attest: &AttestArgs{
			SourceHash:     sourceHash,
			ScannerVersion: toolVersion,
			RulesetHash:    rulesetHash,
			Toolchain:      cfg.Toolchain,
			ReportHash:     hash,
			ReportURI:      strings.TrimRight(cfg.ReportURLBase, "/") + "/" + hash + ".json",
			Findings:       FindingsArg(fs),
			API:            api,
			Deps:           deps.Arg(depList),
		},
		Details:    Details(fs),
		ReportFile: reportFile,
	}
}

// Unchanged reports whether the registry's LatestHashes reply ("<source
// hash> <rule-set hash> <scanner version>") matches this scan exactly. A
// reply without the scanner version (an older registry) cannot show the
// prover is the same, so it never counts as unchanged.
func Unchanged(latest, sourceHash, rulesetHash, toolVersion string) bool {
	f := strings.Fields(latest)
	return len(f) == 3 && f[0] == sourceHash && f[1] == rulesetHash && f[2] == toolVersion
}

// walkDeps reads the import tree from the chain. Dependencies are only
// parsed for their imports; their code never runs.
func walkDeps(ctx context.Context, cfg PrepareConfig, root string, direct []string) ([]deps.Dep, error) {
	n := 0
	imports := func(ctx context.Context, p string) ([]string, error) {
		n++
		dir := filepath.Join(cfg.WorkDir, "deps", strconv.Itoa(n))
		defer os.RemoveAll(dir)
		if _, err := cfg.Client.FetchPackage(ctx, p, dir); err != nil {
			return nil, err
		}
		pkg, err := parse.LoadDir(dir)
		if err != nil {
			return nil, err
		}
		return deps.Imports(pkg), nil
	}
	ds, skipped, err := deps.Walk(ctx, root, direct, imports)
	for _, s := range skipped {
		logf(cfg.Log, "dependency not read (listed, subtree skipped): %s", s)
	}
	return ds, err
}

// FindingsArg encodes findings as Attest's "RULE,severity,LABEL,file,line,func" list.
func FindingsArg(fs []report.ProvedFinding) string {
	parts := make([]string, 0, len(fs))
	for _, f := range fs {
		e := f.Rule + "," + f.Severity + "," + f.Proof.Label + "," + f.File + "," + strconv.Itoa(f.Line)
		if f.Func != "" {
			e += "," + f.Func
		}
		parts = append(parts, e)
	}
	return strings.Join(parts, ";")
}

// Details builds the AddDetail calls for fs within the realm's limits.
// Snippets come first; exploits and evidence are added in finding order
// while they fit, and the full report always has everything.
func Details(fs []report.ProvedFinding) []Detail {
	out := make([]Detail, len(fs))
	total := 0
	for i, f := range fs {
		out[i] = Detail{Index: i, Snippet: clipText(f.Snippet, maxSnippetLen)}
		total += len(out[i].Snippet)
	}
	for i, f := range fs {
		if f.Proof.Label != report.Proven {
			continue
		}
		d := &out[i]
		d.Attack = clipText(strings.Join(strings.Fields(f.Proof.Attack), " "), maxAttackLen)
		d.Exploit = report.DisplayExploit(f.Proof.AttackerSource)
		if len(d.Exploit) > maxExploitLen {
			d.Exploit = clipText(d.Exploit, maxExploitLen-60) + "\n// ... cut here; the full source is in the report"
		}
		// The Passport shows only what changed; the report keeps the full output.
		db, da := report.EvidenceDiff(f.Proof.Before, f.Proof.After)
		d.Before, d.After = report.FitEvidence(db, da, maxEvidenceLen)
		size := len(d.Attack) + len(d.Exploit) + len(d.Before) + len(d.After)
		if total+size > maxDetailBytes {
			d.Attack, d.Exploit, d.Before, d.After = "", "", "", ""
			continue
		}
		total += size
	}
	return out
}

// SubmitConfig configures Submit.
type SubmitConfig struct {
	Signer   chain.Signer
	Registry string
	WorkDir  string
	Log      io.Writer
}

// Submit sends the transactions for every plan in the work dir that has no
// result yet, oldest request first.
func Submit(ctx context.Context, cfg SubmitConfig) error {
	files, err := filepath.Glob(filepath.Join(cfg.WorkDir, "plans", "*.json"))
	if err != nil {
		return err
	}
	sort.SliceStable(files, func(i, j int) bool { return planOrder(files[i]) < planOrder(files[j]) })
	var failed []string
	for _, file := range files {
		resultFile := filepath.Join(cfg.WorkDir, "results", filepath.Base(file))
		if _, err := os.Stat(resultFile); err == nil {
			continue
		}
		var p Plan
		if err := readJSON(file, &p); err != nil {
			return err
		}
		if err := validatePlan(p); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		res := submitOne(ctx, cfg, p)
		if err := writeJSON(resultFile, res); err != nil {
			return err
		}
		if len(res.Errors) > 0 {
			failed = append(failed, p.label())
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("requests with errors: %s (see %s/results)", strings.Join(failed, ", "), cfg.WorkDir)
	}
	return nil
}

func submitOne(ctx context.Context, cfg SubmitConfig, p Plan) Result {
	var res Result
	switch p.Action {
	case "settle":
		if _, err := cfg.Signer.Call(ctx, cfg.Registry, "SettleDispute", p.Dispute, p.RescanHash); err != nil {
			res.Errors = append(res.Errors, err.Error())
			logf(cfg.Log, "%s: settle failed: %v", p.label(), err)
			return res
		}
		res.Settled = true
		logf(cfg.Log, "%s: settled with re-scan report %s", p.label(), p.RescanHash)
		return res
	case "resolve":
		return resolveDispute(ctx, cfg, p, p.Note, res)
	}
	if p.Action == "close" {
		if _, err := cfg.Signer.Call(ctx, cfg.Registry, "CloseRequest", p.RequestID, p.Note); err != nil {
			res.Errors = append(res.Errors, err.Error())
			logf(cfg.Log, "%s: close failed: %v", p.label(), err)
			return res
		}
		res.Closed = true
		logf(cfg.Log, "%s: closed: %s", p.label(), p.Note)
		return res
	}
	a := p.Attest
	args := []string{p.PkgPath, a.SourceHash, a.ScannerVersion, a.RulesetHash, a.Toolchain, a.ReportHash, a.ReportURI, a.Findings}
	if a.API >= 2 {
		args = append(args, a.Deps)
	} else {
		args = append(args, strconv.Itoa(a.DirectAtRisk), strconv.Itoa(a.IndirectAtRisk), strconv.Itoa(a.Unverified))
	}
	out, err := cfg.Signer.Call(ctx, cfg.Registry, "Attest", args...)
	if err != nil {
		res.Errors = append(res.Errors, err.Error())
		logf(cfg.Log, "%s: attest failed: %v", p.label(), err)
		return res
	}
	id, err := chain.Uint64Result(out)
	if err != nil {
		res.Errors = append(res.Errors, "attested, but "+err.Error())
		return res
	}
	res.AttestationID = id
	logf(cfg.Log, "%s: attested %s as attestation %s", p.label(), p.PkgPath, id)
	for _, d := range p.Details {
		if d.Snippet == "" && d.Exploit == "" && d.Before == "" && d.After == "" && d.Attack == "" {
			continue
		}
		_, err := cfg.Signer.Call(ctx, cfg.Registry, "AddDetail", p.PkgPath, id, strconv.Itoa(d.Index),
			d.Snippet, d.Attack, d.Exploit, d.Before, d.After)
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("detail %d: %v", d.Index, err))
			logf(cfg.Log, "%s: detail %d failed: %v", p.label(), d.Index, err)
		}
	}
	if p.Dispute != "" {
		return resolveDispute(ctx, cfg, p, "Re-scanned with scanner "+a.ScannerVersion+": see attestation "+id+".", res)
	}
	return res
}

func resolveDispute(ctx context.Context, cfg SubmitConfig, p Plan, note string, res Result) Result {
	if _, err := cfg.Signer.Call(ctx, cfg.Registry, "ResolveDispute", p.Dispute, clipNote(note)); err != nil {
		res.Errors = append(res.Errors, "resolve: "+err.Error())
		logf(cfg.Log, "%s: resolve failed: %v", p.label(), err)
		return res
	}
	res.Settled = true
	logf(cfg.Log, "%s: closed by hand: %s", p.label(), note)
	return res
}

// validatePlan re-checks a plan read from disk before it is signed.
func validatePlan(p Plan) error {
	if !idRe.MatchString(p.RequestID) || !pkgPathRe.MatchString(p.PkgPath) {
		return errors.New("bad request id or package path")
	}
	if p.Dependency && (p.RequestID != "0" || p.Action != "attest") {
		return errors.New("a dependency plan can only attest")
	}
	if p.Dispute != "" && (!idRe.MatchString(p.Dispute) || p.RequestID != "0" || p.Dependency) {
		return errors.New("bad dispute plan")
	}
	if (p.Action == "settle" || p.Action == "resolve") && p.Dispute == "" {
		return errors.New("settle and resolve need a dispute")
	}
	switch p.Action {
	case "settle":
		if !hex64Re.MatchString(p.RescanHash) {
			return errors.New("bad re-scan hash")
		}
	case "resolve":
		if p.Note == "" || len(p.Note) > maxNoteLen {
			return errors.New("bad note")
		}
	case "close":
		if len(p.Note) > maxNoteLen {
			return errors.New("note too long")
		}
	case "attest":
		if p.Attest == nil || !uriRe.MatchString(p.Attest.ReportURI) || p.Attest.API < 1 || p.Attest.API > 3 {
			return errors.New("bad attest arguments")
		}
		if p.Attest.Deps != "" {
			for _, e := range strings.Split(p.Attest.Deps, ";") {
				if !depEntryRe.MatchString(e) {
					return fmt.Errorf("bad dependency entry %q", e)
				}
			}
		}
	default:
		return fmt.Errorf("unknown action %q", p.Action)
	}
	return nil
}

// planOrder runs requests in ID order, then dependencies (dep-N.json).
func planOrder(file string) int {
	name := strings.TrimSuffix(filepath.Base(file), ".json")
	if d, ok := strings.CutPrefix(name, "disp-"); ok {
		n, _ := strconv.Atoi(d)
		return 1<<39 + n
	}
	if d, ok := strings.CutPrefix(name, "dep-"); ok {
		n, _ := strconv.Atoi(d)
		return 1<<40 + n
	}
	n, _ := strconv.Atoi(name)
	return n
}

func clipNote(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	return clipText(s, maxNoteLen)
}

// clipText cuts s to at most n bytes on a rune boundary.
func clipText(s string, n int) string {
	if len(s) <= n {
		return s
	}
	s = s[:n]
	for !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}

func writeJSON(file string, v any) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(file, append(b, '\n'), 0o644)
}

func readJSON(file string, v any) error {
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func logf(w io.Writer, format string, args ...any) {
	if w != nil {
		fmt.Fprintf(w, "bot: "+format+"\n", args...)
	}
}
