package bot

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/bennytimz/bouncer/internal/chain"
	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/prove"
	"github.com/bennytimz/bouncer/internal/report"
	"github.com/bennytimz/bouncer/internal/rules"
)

const registry = "gno.land/r/demo/bouncer/v0"

func TestParseRequests(t *testing.T) {
	got, err := ParseRequests("1 gno.land/r/demo/a\n12 gno.land/p/demo/b/v1\n")
	if err != nil || len(got) != 2 || got[1].ID != "12" || got[1].PkgPath != "gno.land/p/demo/b/v1" {
		t.Fatalf("%v %v", got, err)
	}
	if got, err := ParseRequests(""); err != nil || len(got) != 0 {
		t.Fatalf("empty: %v %v", got, err)
	}
	for _, bad := range []string{"x gno.land/r/demo/a", "1 gno.land/r/demo/a;rm", "1 gno.land/r/Demo/a", "1"} {
		if _, err := ParseRequests(bad); err == nil {
			t.Errorf("%q: want error", bad)
		}
	}
}

func proven(rule, sev, file string, line int, fn string) report.ProvedFinding {
	f := report.ProvedFinding{Finding: rules.Finding{Rule: rule, Severity: sev, File: file, Line: line, Func: fn}}
	f.Proof.Label = report.Proven
	return f
}

func TestFindingsArg(t *testing.T) {
	a := proven("B01", "high", "vault.gno", 69, "Ledger")
	b := proven("B05", "critical", "pay.gno", 3, "")
	b.Proof.Label = report.NotReproduced
	if got := FindingsArg([]report.ProvedFinding{a, b}); got != "B01,high,PROVEN,vault.gno,69,Ledger;B05,critical,NOT REPRODUCED,pay.gno,3" {
		t.Fatal(got)
	}
}

func TestDetailsLimits(t *testing.T) {
	var fs []report.ProvedFinding
	for i := 0; i < 8; i++ {
		f := proven("B01", "high", "v.gno", i+1, "F")
		f.Snippet = "func F() {}"
		f.Proof.Attack = "line one\nline two"
		f.Proof.AttackerSource = strings.Repeat("x", 5000) + "\nprintln(\"BOUNCER-abc:OBS a\", 1)"
		f.Proof.Before, f.Proof.After = "a", "b"
		fs = append(fs, f)
	}
	nr := proven("B05", "critical", "v.gno", 99, "")
	nr.Proof.Label = report.NotReproduced
	nr.Proof.AttackerSource = "should not be shown"
	fs = append(fs, nr)

	ds := Details(fs)
	total := 0
	withExploit := 0
	for _, d := range ds {
		total += len(d.Snippet) + len(d.Attack) + len(d.Exploit) + len(d.Before) + len(d.After)
		if d.Exploit != "" {
			withExploit++
			if strings.Contains(d.Exploit, "BOUNCER-") {
				t.Fatal("markers not removed")
			}
			if d.Attack != "line one line two" {
				t.Fatalf("attack %q", d.Attack)
			}
		}
	}
	if total > maxDetailBytes {
		t.Fatalf("total %d over %d", total, maxDetailBytes)
	}
	if withExploit != 6 { // 6 x ~5000 fit in 32000, the 7th does not
		t.Fatalf("%d findings kept their exploit", withExploit)
	}
	if ds[8].Exploit != "" || ds[8].Snippet != "" {
		t.Fatalf("not-reproduced finding got proof details: %+v", ds[8])
	}
}

// fakeDisputes is what fakeNode's OpenDisputesText returns (API 3).
var fakeDisputes string

// fakeNode serves the registry reads and the demo vault's source.
// api, if given, is the registry's APIVersion (none: an API-1 registry).
func fakeNode(t *testing.T, pkgpath, dir, open, latest string, api ...int) *httptest.Server {
	files := map[string][]byte{}
	var names []string
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		b, _ := os.ReadFile(filepath.Join(dir, e.Name()))
		files[pkgpath+"/"+e.Name()] = b
		names = append(names, e.Name())
	}
	files[pkgpath] = []byte(strings.Join(names, "\n"))
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		data, _ := hex.DecodeString(strings.TrimPrefix(q.Get("data"), "0x"))
		var out []byte
		switch q.Get("path") {
		case `"vm/qeval"`:
			switch string(data) {
			case registry + ".OpenRequestsText(5)":
				out = []byte("(" + strconv.Quote(open) + " string)")
			case registry + ".LatestHashes(" + strconv.Quote(pkgpath) + ")":
				out = []byte("(" + strconv.Quote(latest) + " string)")
			case registry + ".OpenDisputesText(5)":
				if len(api) > 0 && api[0] >= 3 {
					out = []byte("(" + strconv.Quote(fakeDisputes) + " string)")
				}
			case registry + ".APIVersion()":
				if len(api) > 0 {
					out = []byte("(" + strconv.Itoa(api[0]) + " int)")
				}
			}
		case `"vm/qfile"`:
			out = files[string(data)]
		}
		if out == nil {
			fmt.Fprint(w, `{"result":{"response":{"ResponseBase":{"Error":{},"Data":null,"Log":"not found"}}}}`)
			return
		}
		fmt.Fprintf(w, `{"result":{"response":{"ResponseBase":{"Error":null,"Data":%q,"Log":""}}}}`, base64.StdEncoding.EncodeToString(out))
	}))
}

// fakeGnokey writes a gnokey stand-in that logs each call's function and
// arguments and answers like a successful transaction.
func fakeGnokey(t *testing.T) (bin, logFile string) {
	dir := t.TempDir()
	logFile = filepath.Join(dir, "calls.log")
	bin = filepath.Join(dir, "gnokey")
	script := "#!/bin/sh\nread pw\n[ \"$pw\" = secret ] || { echo 'bad password'; exit 1; }\n" +
		"fn=''; for a in \"$@\"; do [ \"$prev\" = -func ] && fn=$a; prev=$a; done\n" +
		"echo \"$fn\" >> " + logFile + "\necho \"$*\" >> " + logFile + ".args\necho '(7 uint64)'\necho ''\necho 'OK!'\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, logFile
}

func requireGno(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("gno"); err != nil {
		if os.Getenv("BOUNCER_REQUIRE_GNO") != "" {
			t.Fatal("gno not on PATH but BOUNCER_REQUIRE_GNO is set")
		}
		t.Skip("gno not on PATH")
	}
}

func TestPrepareAndSubmitDemoVault(t *testing.T) {
	requireGno(t)
	pkgpath := "gno.land/r/demo/vault/v1"
	srv := fakeNode(t, pkgpath, "../../demo/vault/v1", "3 "+pkgpath+"\n4 "+pkgpath+"\n", "")
	defer srv.Close()
	work := t.TempDir()
	ctx := context.Background()
	plans, err := Prepare(ctx, PrepareConfig{
		Client:        chain.NewClient(srv.URL),
		Registry:      registry,
		WorkDir:       work,
		ReportURLBase: "https://example.org/reports",
		Toolchain:     "v1.8.0-rc.1",
		Limit:         5,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 1 { // request 4 is closed by request 3's Attest
		t.Fatalf("%d plans", len(plans))
	}
	p := plans[0]
	if p.Action != "attest" || p.Attest.Findings != "B01,high,PROVEN,vault.gno,69,Ledger" {
		t.Fatalf("plan %+v", p)
	}
	body, err := os.ReadFile(filepath.Join(work, p.ReportFile))
	if err != nil {
		t.Fatal(err)
	}
	if report.Hash(body) != p.Attest.ReportHash || p.Attest.ReportURI != "https://example.org/reports/"+p.Attest.ReportHash+".json" {
		t.Fatal("report hash or URI does not match the report file")
	}
	d := p.Details[0]
	// The honest user's deposit is seeded first and recorded; the attacker
	// realm (gno.land/r/bouncer/attacker) then credits itself the same amount.
	const attackerRow = "| g1ptmm7ga9ktv2d0evw6qu20ysp8daw7nd5wvxgl | 1000000 |"
	if !strings.Contains(d.Snippet, "func Ledger() *avl.Tree") || !strings.Contains(d.Exploit, "victim.Ledger()") ||
		!strings.HasPrefix(d.Attack, "an honest user called Deposit(), paying 1000000ugnot; then ") ||
		d.Before != "...\n| Depositor | Balance (ugnot) |\n| --- | --- |\n...\n"+report.Absent ||
		!strings.HasSuffix(d.After, "\n...\n"+attackerRow) || strings.Contains(d.Before+d.After, "|  | 0 |") {
		t.Fatalf("detail %+v", d)
	}
	// The report keeps the raw output (empty deployer row included) and says why.
	if !strings.Contains(string(body), `"test_environment": "`+report.TestEnvNote) ||
		!strings.Contains(string(body), `Holds 1000000 ugnot.`) || !strings.Contains(string(body), `|  | 0 |`) {
		t.Fatal("full report lost the raw evidence or the test-environment note")
	}

	bin, calls := fakeGnokey(t)
	signer := chain.Signer{Gnokey: bin, Key: "bot", Password: "secret", ChainID: "dev", Remote: "x", GasFee: "1ugnot", GasWanted: "1"}
	if err := Submit(ctx, SubmitConfig{Signer: signer, Registry: registry, WorkDir: work}); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(calls)
	if string(got) != "Attest\nAddDetail\n" {
		t.Fatalf("calls %q", got)
	}
	// A second Submit finds the result and sends nothing.
	if err := Submit(ctx, SubmitConfig{Signer: signer, Registry: registry, WorkDir: work}); err != nil {
		t.Fatal(err)
	}
	if again, _ := os.ReadFile(calls); string(again) != string(got) {
		t.Fatalf("resubmitted: %q", again)
	}
}

func TestPrepareUnchangedAndMissing(t *testing.T) {
	pkgpath := "gno.land/r/demo/vault/v2"
	// Hash the source the same way Prepare will.
	srv0 := fakeNode(t, pkgpath, "../../demo/vault/v2", "", "")
	dir := t.TempDir()
	if _, err := chain.NewClient(srv0.URL).FetchPackage(context.Background(), pkgpath, dir); err != nil {
		t.Fatal(err)
	}
	srv0.Close()
	pkg := mustLoad(t, dir)
	latest := report.SourceHash(pkg) + " " + rules.RulesetHash() + " " + prove.ToolVersion()

	srv := fakeNode(t, pkgpath, "../../demo/vault/v2", "5 "+pkgpath+"\n6 gno.land/r/demo/missing\n", latest)
	defer srv.Close()
	work := t.TempDir()
	plans, err := Prepare(context.Background(), PrepareConfig{
		Client: chain.NewClient(srv.URL), Registry: registry, WorkDir: work,
		ReportURLBase: "https://example.org/r", Toolchain: "t", Limit: 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 2 || plans[0].Action != "close" || !strings.Contains(plans[0].Note, "Unchanged") {
		t.Fatalf("%+v", plans)
	}
	if plans[1].Action != "close" || !strings.Contains(plans[1].Note, "Could not fetch") || len(plans[1].Note) > maxNoteLen {
		t.Fatalf("%+v", plans[1])
	}

	bin, calls := fakeGnokey(t)
	signer := chain.Signer{Gnokey: bin, Key: "bot", Password: "secret", ChainID: "dev", Remote: "x", GasFee: "1ugnot", GasWanted: "1"}
	if err := Submit(context.Background(), SubmitConfig{Signer: signer, Registry: registry, WorkDir: work}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(calls); string(got) != "CloseRequest\nCloseRequest\n" {
		t.Fatalf("calls %q", got)
	}
}

func TestSubmitRejectsTamperedPlan(t *testing.T) {
	work := t.TempDir()
	p := Plan{RequestID: "1", PkgPath: "gno.land/r/demo/a", Action: "attest", Attest: &AttestArgs{ReportURI: "javascript:alert(1)"}}
	if err := writeJSON(filepath.Join(work, "plans", "1.json"), p); err != nil {
		t.Fatal(err)
	}
	bin, _ := fakeGnokey(t)
	err := Submit(context.Background(), SubmitConfig{Signer: chain.Signer{Gnokey: bin, Password: "secret"}, Registry: registry, WorkDir: work})
	if err == nil || !strings.Contains(err.Error(), "bad attest arguments") {
		t.Fatalf("err %v", err)
	}
}

func mustLoad(t *testing.T, dir string) *parse.Package {
	t.Helper()
	pkg, err := parse.LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	return pkg
}

func TestUnchangedNeedsEveryField(t *testing.T) {
	src, rs, tv := "aa", "bb", "0.1.0+prove.0123456789"
	cases := []struct {
		latest string
		want   bool
	}{
		{"aa bb 0.1.0+prove.0123456789", true},
		{"", false},
		{"aa bb", false}, // an older registry: the prover cannot be confirmed
		{"aa bb 0.1.0", false},
		{"aa bb 0.1.0+prove.9999999999", false},
		{"aa cc 0.1.0+prove.0123456789", false},
		{"zz bb 0.1.0+prove.0123456789", false},
		{"aa bb 0.1.0+prove.0123456789 extra", false},
	}
	for _, c := range cases {
		if got := Unchanged(c.latest, src, rs, tv); got != c.want {
			t.Errorf("Unchanged(%q) = %v, want %v", c.latest, got, c.want)
		}
	}
}

func TestPrepareAndSubmitWithDependencies(t *testing.T) {
	pkgpath := "gno.land/r/demo/vault/v2"
	srv := fakeNode(t, pkgpath, "../../demo/vault/v2", "9 "+pkgpath+"\n", "", 2)
	defer srv.Close()
	work := t.TempDir()
	plans, err := Prepare(context.Background(), PrepareConfig{
		Client: chain.NewClient(srv.URL), Registry: registry, WorkDir: work,
		ReportURLBase: "https://example.org/r", Toolchain: "t", Limit: 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	// avl is not served by the fake node: it is still listed as a direct
	// dependency, and its own imports are skipped.
	if len(plans) != 1 || plans[0].Action != "attest" || plans[0].Attest.API != 2 || plans[0].Attest.Deps != "d,gno.land/p/nt/avl/v0" {
		t.Fatalf("%+v", plans[0].Attest)
	}
	body, _ := os.ReadFile(filepath.Join(work, plans[0].ReportFile))
	if !strings.Contains(string(body), `"path": "gno.land/p/nt/avl/v0"`) {
		t.Fatal("report lacks the dependency list")
	}
	bin, calls := fakeGnokey(t)
	signer := chain.Signer{Gnokey: bin, Key: "bot", Password: "secret", ChainID: "dev", Remote: "x", GasFee: "1ugnot", GasWanted: "1"}
	if err := Submit(context.Background(), SubmitConfig{Signer: signer, Registry: registry, WorkDir: work}); err != nil {
		t.Fatal(err)
	}
	args, _ := os.ReadFile(calls + ".args")
	if !strings.Contains(string(args), "-func Attest") || !strings.Contains(string(args), "-args d,gno.land/p/nt/avl/v0 ") ||
		strings.Contains(string(args), "-args 0 -args 0 -args 0") {
		t.Fatalf("attest args %s", args)
	}
}

func TestValidatePlanDeps(t *testing.T) {
	ok := Plan{RequestID: "1", PkgPath: "gno.land/r/demo/a", Action: "attest",
		Attest: &AttestArgs{API: 2, ReportURI: "https://example.org/r/x.json", Deps: "d,gno.land/p/nt/avl/v0;i,gno.land/p/nt/ufmt/v0"}}
	if err := validatePlan(ok); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"x,gno.land/p/a/b", "d,gno.land/p/a/b;", "d,../../etc", "d,gno.land/p/a/b -broadcast"} {
		bad := ok
		a := *ok.Attest
		a.Deps = d
		bad.Attest = &a
		if validatePlan(bad) == nil {
			t.Errorf("accepted deps %q", d)
		}
	}
}

// multiNode is a fake node serving several packages (pkgpath -> dir), with
// per-package LatestHashes replies, no open requests and registry API 2.
func multiNode(t *testing.T, pkgs map[string]string, latest map[string]string) *httptest.Server {
	files := map[string][]byte{}
	for pkgpath, dir := range pkgs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".gno") {
				continue
			}
			b, _ := os.ReadFile(filepath.Join(dir, e.Name()))
			files[pkgpath+"/"+e.Name()] = b
			names = append(names, e.Name())
		}
		files[pkgpath] = []byte(strings.Join(names, "\n"))
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		data, _ := hex.DecodeString(strings.TrimPrefix(q.Get("data"), "0x"))
		var out []byte
		switch q.Get("path") {
		case `"vm/qeval"`:
			expr := strings.TrimPrefix(string(data), registry+".")
			switch {
			case expr == "OpenRequestsText(5)":
				out = []byte(`("" string)`)
			case expr == "APIVersion()":
				out = []byte("(2 int)")
			case strings.HasPrefix(expr, "LatestHashes("):
				p, _ := strconv.Unquote(strings.TrimSuffix(strings.TrimPrefix(expr, "LatestHashes("), ")"))
				out = []byte("(" + strconv.Quote(latest[p]) + " string)")
			}
		case `"vm/qfile"`:
			out = files[string(data)]
		}
		if out == nil {
			fmt.Fprint(w, `{"result":{"response":{"ResponseBase":{"Error":{},"Data":null,"Log":"not found"}}}}`)
			return
		}
		fmt.Fprintf(w, `{"result":{"response":{"ResponseBase":{"Error":null,"Data":%q,"Log":""}}}}`, base64.StdEncoding.EncodeToString(out))
	}))
}

func TestDepsOfAttestsDependencies(t *testing.T) {
	// A stand-in avl that imports ufmt (not on the fake chain) and seqid,
	// whose latest attestation matches this scan exactly.
	avl, seqid := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(avl, "tree.gno"), []byte("package avl\n\nimport (\n\t\"gno.land/p/nt/seqid/v0\"\n\t\"gno.land/p/nt/ufmt/v0\"\n)\n\nfunc S() string { return ufmt.Sprintf(\"%d\", seqid.ID(1)) }\n"), 0o644)
	os.WriteFile(filepath.Join(seqid, "seqid.gno"), []byte("package seqid\n\ntype ID uint64\n"), 0o644)
	// The hash the bot will compute for seqid: its files plus the
	// gnomod.toml FetchPackage writes.
	sd := t.TempDir()
	os.WriteFile(filepath.Join(sd, "gnomod.toml"), []byte("module = \"gno.land/p/nt/seqid/v0\"\ngno = \"0.9\"\n"), 0o644)
	os.WriteFile(filepath.Join(sd, "seqid.gno"), []byte("package seqid\n\ntype ID uint64\n"), 0o644)
	sp, err := parse.LoadDir(sd)
	if err != nil {
		t.Fatal(err)
	}
	root := "gno.land/r/demo/vault/v2"
	srv := multiNode(t, map[string]string{
		root:                     "../../demo/vault/v2",
		"gno.land/p/nt/avl/v0":   avl,
		"gno.land/p/nt/seqid/v0": seqid,
	}, map[string]string{
		"gno.land/p/nt/seqid/v0": report.SourceHash(sp) + " " + rules.RulesetHash() + " " + prove.ToolVersion(),
	})
	defer srv.Close()
	work := t.TempDir()
	var log strings.Builder
	plans, err := Prepare(context.Background(), PrepareConfig{
		Client: chain.NewClient(srv.URL), Registry: registry, WorkDir: work,
		ReportURLBase: "https://example.org/r", Toolchain: "t", Limit: 5,
		DepsOf: []string{root}, Log: &log,
	})
	if err != nil {
		t.Fatal(err)
	}
	// avl is attested; seqid is unchanged and ufmt cannot be fetched, so
	// both are skipped; the root is never attested from DepsOf.
	if len(plans) != 1 || plans[0].PkgPath != "gno.land/p/nt/avl/v0" || !plans[0].Dependency || plans[0].RequestID != "0" {
		t.Fatalf("plans %+v\nlog:\n%s", plans, log.String())
	}
	if got := plans[0].Attest.Deps; got != "d,gno.land/p/nt/seqid/v0;d,gno.land/p/nt/ufmt/v0" {
		t.Errorf("avl deps %q", got)
	}
	for _, want := range []string{"dependency gno.land/p/nt/seqid/v0: skipped: Unchanged", "dependency gno.land/p/nt/ufmt/v0: skipped: Could not fetch"} {
		if !strings.Contains(log.String(), want) {
			t.Errorf("log lacks %q:\n%s", want, log.String())
		}
	}
	bin, calls := fakeGnokey(t)
	signer := chain.Signer{Gnokey: bin, Key: "bot", Password: "secret", ChainID: "dev", Remote: "x", GasFee: "1ugnot", GasWanted: "1"}
	if err := Submit(context.Background(), SubmitConfig{Signer: signer, Registry: registry, WorkDir: work}); err != nil {
		t.Fatal(err)
	}
	fns, _ := os.ReadFile(calls)
	if strings.TrimSpace(string(fns)) != "Attest" {
		t.Errorf("calls %q, want only Attest", fns)
	}
	args, _ := os.ReadFile(calls + ".args")
	if !strings.Contains(string(args), "-func Attest ") || !strings.Contains(string(args), "-insecure-password-stdin -args gno.land/p/nt/avl/v0 ") {
		t.Errorf("attest args %s", args)
	}
}

func TestPlanOrderAndDependencyPlans(t *testing.T) {
	files := []string{"p/dep-2.json", "p/10.json", "p/dep-1.json", "p/9.json"}
	sort.SliceStable(files, func(i, j int) bool { return planOrder(files[i]) < planOrder(files[j]) })
	if strings.Join(files, " ") != "p/9.json p/10.json p/dep-1.json p/dep-2.json" {
		t.Errorf("order %v", files)
	}
	bad := Plan{RequestID: "0", PkgPath: "gno.land/p/nt/avl/v0", Action: "close", Dependency: true}
	if validatePlan(bad) == nil {
		t.Error("a dependency plan that closes a request was accepted")
	}
}

func TestPrepareAndSubmitDisputes(t *testing.T) {
	pkgpath := "gno.land/r/demo/vault/v2"
	srv0 := fakeNode(t, pkgpath, "../../demo/vault/v2", "", "")
	dir := t.TempDir()
	if _, err := chain.NewClient(srv0.URL).FetchPackage(context.Background(), pkgpath, dir); err != nil {
		t.Fatal(err)
	}
	srv0.Close()
	src, rs, ver := report.SourceHash(mustLoad(t, dir)), rules.RulesetHash(), prove.ToolVersion()
	current := src + " " + rs + " " + ver
	t.Cleanup(func() { fakeDisputes = "" })

	// 7: disputed attestation made under today's exact conditions: settle.
	// 8: made with an older scanner, and the latest already re-scanned: close by hand.
	fakeDisputes = "7 " + pkgpath + " " + src + " " + rs + " " + ver + " t\n" +
		"8 " + pkgpath + " " + src + " " + rs + " 0.0.1 t\n"
	srv := fakeNode(t, pkgpath, "../../demo/vault/v2", "", current, 3)
	work := t.TempDir()
	cfg := PrepareConfig{Client: chain.NewClient(srv.URL), Registry: registry, WorkDir: work, ReportURLBase: "https://example.org/r", Toolchain: "t", Limit: 5}
	plans, err := Prepare(context.Background(), cfg)
	srv.Close()
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 2 || plans[0].Action != "settle" || plans[0].Dispute != "7" || plans[1].Action != "resolve" || plans[1].Dispute != "8" {
		t.Fatalf("%+v", plans)
	}
	body, err := os.ReadFile(filepath.Join(work, plans[0].ReportFile))
	if err != nil || report.Hash(body) != plans[0].RescanHash {
		t.Fatalf("settle hash must be the re-scan report's hash: %v", err)
	}
	bin, calls := fakeGnokey(t)
	signer := chain.Signer{Gnokey: bin, Key: "bot", Password: "secret", ChainID: "dev", Remote: "x", GasFee: "1ugnot", GasWanted: "1"}
	if err := Submit(context.Background(), SubmitConfig{Signer: signer, Registry: registry, WorkDir: work}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(calls); string(got) != "SettleDispute\nResolveDispute\n" {
		t.Fatalf("calls %q", got)
	}

	// 9: older conditions and no newer attestation: attest afresh, then close.
	fakeDisputes = "9 " + pkgpath + " " + src + " " + rs + " 0.0.1 t\n"
	srv = fakeNode(t, pkgpath, "../../demo/vault/v2", "", "", 3)
	defer srv.Close()
	cfg.Client, cfg.WorkDir = chain.NewClient(srv.URL), t.TempDir()
	plans, err = Prepare(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 1 || plans[0].Action != "attest" || plans[0].Dispute != "9" {
		t.Fatalf("%+v", plans)
	}
	bin, calls = fakeGnokey(t)
	signer.Gnokey = bin
	if err := Submit(context.Background(), SubmitConfig{Signer: signer, Registry: registry, WorkDir: cfg.WorkDir}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(calls); string(got) != "Attest\nResolveDispute\n" {
		t.Fatalf("calls %q", got)
	}
	args, _ := os.ReadFile(calls + ".args")
	if !strings.Contains(string(args), "see attestation 7") {
		t.Errorf("the close note names the new attestation: %s", args)
	}
}

func TestValidatePlanDisputes(t *testing.T) {
	ok := Plan{RequestID: "0", PkgPath: "gno.land/r/demo/x", Dispute: "3", Action: "settle", RescanHash: strings.Repeat("a", 64)}
	if err := validatePlan(ok); err != nil {
		t.Fatal(err)
	}
	bad := []Plan{
		{RequestID: "0", PkgPath: "gno.land/r/demo/x", Dispute: "3", Action: "settle", RescanHash: "zz"},
		{RequestID: "0", PkgPath: "gno.land/r/demo/x", Action: "settle", RescanHash: strings.Repeat("a", 64)},
		{RequestID: "5", PkgPath: "gno.land/r/demo/x", Dispute: "3", Action: "resolve", Note: "x"},
		{RequestID: "0", PkgPath: "gno.land/r/demo/x", Dispute: "3 ", Action: "resolve", Note: "x"},
		{RequestID: "0", PkgPath: "gno.land/r/demo/x", Dispute: "3", Action: "resolve"},
	}
	for _, p := range bad {
		if validatePlan(p) == nil {
			t.Errorf("accepted %+v", p)
		}
	}
}
