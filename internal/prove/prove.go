// Package prove runs generated exploits against a target package and labels
// each finding PROVEN, NOT REPRODUCED or STATIC WARNING (CLAUDE.md §7).
//
// Every attempt runs in its own temporary workspace: a gnowork.toml, a copy
// of the target's production files and gnomod.toml, and the one generated
// file. Attempts never share state, so a failed attempt cannot affect
// another's evidence, and a compile error cannot fail other attempts.
//
// The only promise: every finding labelled PROVEN includes an exploit that
// reproduces the reported behaviour under the tested conditions. A finding
// that is not proven stays a warning. It is never described as safe.
package prove

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/prove/gen"
	"github.com/bennytimz/bouncer/internal/report"
	"github.com/bennytimz/bouncer/internal/rules"
)

// Options configure the prover.
type Options struct {
	// Gno is the gno binary (default "gno" on PATH).
	Gno string
	// MaxAttempts caps the attempts per finding (default 12).
	MaxAttempts int
	// Timeout bounds one attempt (default 5 minutes).
	Timeout time.Duration
	// Keep leaves the temporary workspaces on disk.
	Keep bool
	// Log receives one progress line per attempt (may be nil).
	Log io.Writer
	// Parallel is how many attempts of one finding run at once: 1 (the
	// default) runs them one after another; at most MaxParallel. Each gno
	// test process takes a lot of memory, so keep this low.
	Parallel int
}

// MaxParallel caps Options.Parallel.
const MaxParallel = 4

// infraRetries is how many times an attempt that hit an infrastructure
// error (the toolchain failing to load a package, not the exploit) is run
// again before the prover moves on.
const infraRetries = 1

// retryPause is the wait before an infrastructure retry. A variable so
// tests can shorten it.
var retryPause = 2 * time.Second

func (o *Options) defaults() {
	if o.Gno == "" {
		o.Gno = "gno"
	}
	if o.MaxAttempts <= 0 {
		o.MaxAttempts = 12
	}
	if o.Timeout <= 0 {
		o.Timeout = 5 * time.Minute
	}
	if o.Log == nil {
		o.Log = io.Discard
	}
	o.Parallel = min(max(o.Parallel, 1), MaxParallel)
}

// Prove runs the generators for findings against pkg.
func Prove(ctx context.Context, pkg *parse.Package, findings []rules.Finding, opts Options) (report.ProveReport, error) {
	opts.defaults()
	rep := report.ProveReport{Package: pkg.Path, Files: pkg.FileNames(), Findings: []report.ProvedFinding{}}
	if pkg.Path == "" {
		return rep, errors.New("the package has no gnomod.toml module path, so an exploit cannot import it")
	}
	gnoBin, err := exec.LookPath(opts.Gno)
	if err != nil {
		return rep, fmt.Errorf("gno toolchain not found (%v); install it per docs.gno.land", err)
	}
	opts.Gno = gnoBin
	for _, f := range findings {
		proof, err := proveOne(ctx, pkg, f, opts)
		if err != nil {
			return rep, err
		}
		rep.Findings = append(rep.Findings, report.ProvedFinding{Finding: f, Snippet: report.Snippet(pkg, f), Proof: proof})
	}
	return rep, nil
}

func proveOne(ctx context.Context, pkg *parse.Package, f rules.Finding, opts Options) (report.Proof, error) {
	g := gen.For(f.Rule)
	if g == nil {
		return report.Proof{Label: report.StaticWarning, Reason: "no exploit generator for " + f.Rule + " yet"}, nil
	}
	tg := gen.Target{Pkg: pkg, Finding: f, Markers: gen.Markers{Nonce: nonce(pkg, f)}}
	attempts, err := g.Attempts(tg)
	if err != nil {
		return report.Proof{Label: report.NotReproduced, Reason: "no exploit could be generated: " + err.Error()}, nil
	}
	if len(attempts) > opts.MaxAttempts {
		attempts = attempts[:opts.MaxAttempts]
	}
	var last report.Proof
	var retries []string
	for start := 0; start < len(attempts); start += opts.Parallel {
		batch := attempts[start:min(start+opts.Parallel, len(attempts))]
		results := make([]attemptResult, len(batch))
		var wg sync.WaitGroup
		for j, a := range batch {
			wg.Add(1)
			go func() {
				defer wg.Done()
				results[j] = runWithRetry(ctx, pkg, a, tg.Markers, opts)
			}()
		}
		wg.Wait()
		// Results are read in attempt order, so the outcome is the same
		// whatever Parallel is.
		for j, r := range results {
			i := start + j
			if r.err != nil {
				return report.Proof{}, r.err
			}
			retries = append(retries, r.retries...)
			p := r.proof
			p.Attempts = i + 1
			fmt.Fprintf(opts.Log, "%s %s:%d attempt %d/%d: %s", f.Rule, f.File, f.Line, i+1, len(attempts), p.Label)
			if p.Reason != "" {
				fmt.Fprintf(opts.Log, " (%s)", p.Reason)
			}
			fmt.Fprintln(opts.Log)
			p.InfraRetries = retries
			if p.Label == report.Proven {
				return p, nil
			}
			last = p
		}
	}
	return last, nil
}

type attemptResult struct {
	proof   report.Proof
	retries []string // one line per infrastructure retry
	err     error
}

// runWithRetry runs an attempt, and runs it again (up to infraRetries
// times) when the toolchain, not the exploit, failed. An attempt that
// still hits an infrastructure error is NOT REPRODUCED, and its reason
// says so.
func runWithRetry(ctx context.Context, pkg *parse.Package, a gen.Attempt, mk gen.Markers, opts Options) attemptResult {
	var r attemptResult
	for try := 0; ; try++ {
		p, infra, err := runAttempt(ctx, pkg, a, mk, opts)
		if err != nil || infra == "" {
			r.proof, r.err = p, err
			return r
		}
		r.retries = append(r.retries, a.FileName+": "+infra)
		fmt.Fprintf(opts.Log, "%s: infrastructure error (%s)", a.FileName, infra)
		if try >= infraRetries {
			fmt.Fprintln(opts.Log, "; giving up on this attempt")
			p.Reason = "infrastructure error, not the exploit: " + infra
			r.proof = p
			return r
		}
		fmt.Fprintln(opts.Log, "; retrying")
		// Give another gno process time to release the module cache.
		select {
		case <-ctx.Done():
		case <-time.After(retryPause):
		}
	}
}

// nonce derives the evidence-marker nonce from the target source and the
// finding: deterministic, but not something the target can print ahead of
// time without knowing its own hash.
func nonce(pkg *parse.Package, f rules.Finding) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00", pkg.Path)
	for _, file := range pkg.Files {
		fmt.Fprintf(h, "%s\x00%d\x00", file.Name, len(file.Src))
		h.Write(file.Src)
	}
	fmt.Fprintf(h, "%s\x00%s\x00%d\x00%d", f.Rule, f.File, f.Line, f.Column)
	return hex.EncodeToString(h.Sum(nil))[:12]
}

// runAttempt runs one attempt in a fresh workspace and labels it. infra is
// set when the toolchain failed rather than the exploit (see infraFailure);
// the attempt should then be run again. The returned error is for local
// failures (disk, timeouts); anything the exploit does is in the proof.
func runAttempt(ctx context.Context, pkg *parse.Package, a gen.Attempt, mk gen.Markers, opts Options) (proof report.Proof, infra string, err error) {
	proof = report.Proof{
		Label:          report.NotReproduced,
		Attack:         a.Attack,
		Setup:          a.Setup,
		Shape:          string(a.Shape),
		AttackerFile:   a.FileName,
		AttackerSource: a.ExploitSource(),
	}
	ws, err := os.MkdirTemp("", "bouncer-prove-")
	if err != nil {
		return proof, "", err
	}
	if !opts.Keep {
		defer os.RemoveAll(ws)
	} else {
		fmt.Fprintf(opts.Log, "workspace kept: %s\n", ws)
	}
	if err := writeWorkspace(ws, pkg, a); err != nil {
		return proof, "", err
	}

	args := []string{"test", "-v"}
	if a.Shape == gen.Filetest {
		// Record the outcome in the file instead of failing on output.
		args = append(args, "--update-golden-tests")
	}
	args = append(args, "./target")
	cctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()
	cmd := exec.CommandContext(cctx, opts.Gno, args...)
	cmd.Dir = ws
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	runErr := cmd.Run()
	if cctx.Err() != nil {
		return proof, "", fmt.Errorf("attempt %s timed out after %s", a.FileName, opts.Timeout)
	}
	output := strings.ReplaceAll(out.String(), ws+string(os.PathSeparator), "")
	if why := infraFailure(output); why != "" {
		proof.Reason = "infrastructure error, not the exploit: " + why
		return proof, why, nil
	}

	ev := parseEvidence(output, mk)
	proof.Before, proof.After, proof.Observations = ev.before, ev.after, ev.obs
	if !ev.called {
		proof.Reason = failureReason(output, runErr, filepath.Join(ws, "target", filepath.FromSlash(a.FileName)))
		return proof, "", nil
	}
	if runErr != nil {
		proof.Reason = "the attack ran but the test failed afterwards: " + excerpt(output)
		return proof, "", nil
	}
	if !ev.hasBefore || !ev.hasAfter {
		proof.Reason = "the attack ran but the Render() evidence is incomplete"
		return proof, "", nil
	}
	gb, okb := ev.obs[gen.ObsGetterBefore]
	ga, oka := ev.obs[gen.ObsGetterAfter]
	getterChanged := okb && oka && gb != ga
	if ev.before == ev.after && !getterChanged {
		proof.Reason = "the attack ran but neither Render() nor the getter's view of the leaked object changed"
		return proof, "", nil
	}
	if a.Shape == gen.Test && a.SentAmount > 0 {
		before, err1 := strconv.ParseInt(ev.obs["realm_balance_before"], 10, 64)
		after, err2 := strconv.ParseInt(ev.obs["realm_balance_after"], 10, 64)
		if err1 != nil || err2 != nil {
			proof.Reason = "the attack ran but the realm's coin balance was not recorded"
			return proof, "", nil
		}
		if after-before >= a.SentAmount {
			proof.Reason = fmt.Sprintf("the realm received the %d%s payment, so there was no bypass", a.SentAmount, a.Denom)
			return proof, "", nil
		}
		proof.Observations["claimed_payment"] = fmt.Sprintf("%d%s", a.SentAmount, a.Denom)
	}
	proof.Label = report.Proven
	return proof, "", nil
}

func writeWorkspace(ws string, pkg *parse.Package, a gen.Attempt) error {
	target := filepath.Join(ws, "target")
	if err := os.MkdirAll(filepath.Join(target, "filetests"), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(ws, "gnowork.toml"), nil, 0o644); err != nil {
		return err
	}
	mod, err := os.ReadFile(filepath.Join(pkg.Dir, "gnomod.toml"))
	if err != nil {
		return err
	}
	files := map[string][]byte{"gnomod.toml": mod, a.FileName: []byte(a.Source)}
	for _, f := range pkg.Files {
		files[f.Name] = f.Src
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(target, filepath.FromSlash(name)), body, 0o644); err != nil {
			return err
		}
	}
	for _, f := range a.Extra {
		name := filepath.FromSlash(f.Name)
		if !filepath.IsLocal(name) || strings.HasPrefix(filepath.ToSlash(name), "target/") {
			return fmt.Errorf("extra file %q is outside the workspace or inside the target", f.Name)
		}
		p := filepath.Join(ws, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, []byte(f.Source), 0o644); err != nil {
			return err
		}
	}
	return nil
}

type evidence struct {
	before, after       string
	hasBefore, hasAfter bool
	called              bool
	obs                 map[string]string
}

func parseEvidence(output string, mk gen.Markers) evidence {
	ev := evidence{obs: map[string]string{}}
	lines := strings.Split(output, "\n")
	section := func(begin, end string) (string, bool) {
		b, e := mk.Tag(begin), mk.Tag(end)
		for i, l := range lines {
			if l != b {
				continue
			}
			for j := i + 1; j < len(lines); j++ {
				if lines[j] == e {
					return strings.Join(lines[i+1:j], "\n"), true
				}
			}
			return "", false
		}
		return "", false
	}
	ev.before, ev.hasBefore = section(gen.TagBeginBefore, gen.TagEndBefore)
	ev.after, ev.hasAfter = section(gen.TagBeginAfter, gen.TagEndAfter)
	obsPrefix := mk.Tag(gen.TagObs) + " "
	for _, l := range lines {
		if l == mk.Tag(gen.TagCalled) {
			ev.called = true
		}
		if rest, ok := strings.CutPrefix(l, obsPrefix); ok {
			if k, v, ok := strings.Cut(rest, " "); ok {
				ev.obs[k] = v
			}
		}
	}
	return ev
}

var buildErrors = regexp.MustCompile(`(\d+) build errors`)

// toolchainFail matches gno test's summary line for a package it could not
// load or whose test machinery panicked.
var toolchainFail = regexp.MustCompile(`(?m)^FAIL\s+(\S+)\s+\[(setup failed|test system panic)\]`)

// infraFailure returns why a run failed for reasons outside the exploit:
// the test machinery panicked, or a package other than the target (a
// dependency from the shared module cache) failed to load. Only seen under
// heavy load so far. A target that fails to load is the exploit's problem
// (it did not compile), so it is not infrastructure.
func infraFailure(output string) string {
	locked := strings.Contains(output, "modcache already locked")
	for _, m := range toolchainFail.FindAllStringSubmatch(output, -1) {
		if m[2] == "test system panic" || m[1] != "./target" {
			pkg := filepath.ToSlash(m[1])
			if _, mod, ok := strings.Cut(pkg, "/pkg/mod/"); ok {
				pkg = mod // a cached dependency; the local directory is not reported
			}
			msg := "gno test could not load " + pkg + " [" + m[2] + "]"
			if locked {
				msg += ": another gno process held the module cache lock"
			}
			return msg
		}
	}
	return ""
}

// failureReason explains why an attempt never reached its attack call.
func failureReason(output string, runErr error, attemptFile string) string {
	if m := buildErrors.FindStringSubmatch(output); (m != nil && m[1] != "0") || strings.Contains(output, "code=gnoTypeCheckError") {
		msg := firstMatching(output, "code=gno", "error")
		if file, _, ok := strings.Cut(msg, ":"); ok && strings.HasPrefix(file, "target/") &&
			path.Base(file) != filepath.Base(attemptFile) && strings.HasSuffix(file, ".gno") {
			// The error is in the target's own code, not in the exploit.
			return "the target package did not compile: " + msg
		}
		return "the generated exploit did not compile: " + msg
	}
	// Filetests run in update mode record a panic as an // Error: directive.
	if src, err := os.ReadFile(attemptFile); err == nil {
		if msg := directive(string(src), "Error"); msg != "" {
			return "the exploit aborted: " + msg
		}
	}
	if msg := firstMatching(output, "panic: "); msg != "" {
		return "the exploit aborted: " + strings.TrimPrefix(strings.TrimSpace(msg), "panic: ")
	}
	if runErr != nil {
		return "the exploit did not run: " + firstMatching(output, "FAIL", "error")
	}
	return "the exploit never reached its attack call"
}

// directive returns the content of a // Name: block at the end of a filetest.
func directive(src, name string) string {
	lines := strings.Split(src, "\n")
	for i, l := range lines {
		if l != "// "+name+":" {
			continue
		}
		var out []string
		for _, c := range lines[i+1:] {
			if !strings.HasPrefix(c, "//") {
				break
			}
			out = append(out, strings.TrimPrefix(strings.TrimPrefix(c, "//"), " "))
		}
		return strings.TrimSpace(strings.Join(out, "\n"))
	}
	return ""
}

func firstMatching(output string, subs ...string) string {
	for _, sub := range subs {
		for _, l := range strings.Split(output, "\n") {
			if strings.Contains(l, sub) && !strings.Contains(l, "elapsed:") {
				return strings.TrimSpace(l)
			}
		}
	}
	return ""
}

func excerpt(output string) string {
	if msg := firstMatching(output, "panic: ", "FAIL"); msg != "" {
		return msg
	}
	return "see the gno test output"
}
