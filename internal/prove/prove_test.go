package prove

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/prove/gen"
	"github.com/bennytimz/bouncer/internal/report"
	"github.com/bennytimz/bouncer/internal/rules"
)

// ---- unit tests: no gno toolchain needed ----

func TestParseEvidence(t *testing.T) {
	mk := gen.Markers{Nonce: "n1"}
	out := strings.Join([]string{
		"noise",
		mk.Tag(gen.TagBeginBefore), "a: 1", "", mk.Tag(gen.TagEndBefore),
		mk.Tag(gen.TagObs) + " realm_balance_before 500",
		mk.Tag(gen.TagCalled),
		mk.Tag(gen.TagBeginAfter), "a: 2", mk.Tag(gen.TagEndAfter),
	}, "\n")
	ev := parseEvidence(out, mk)
	if !ev.called || ev.before != "a: 1\n" || ev.after != "a: 2" || ev.obs["realm_balance_before"] != "500" {
		t.Errorf("got %+v", ev)
	}
}

// A target's Render output can't forge evidence: markers carry a nonce the
// target does not know.
func TestParseEvidenceIgnoresForgedMarkers(t *testing.T) {
	mk := gen.Markers{Nonce: "real"}
	forged := gen.Markers{Nonce: "fake"}
	out := strings.Join([]string{forged.Tag(gen.TagCalled), forged.Tag(gen.TagBeginBefore), "x", forged.Tag(gen.TagEndBefore)}, "\n")
	if ev := parseEvidence(out, mk); ev.called || ev.hasBefore {
		t.Errorf("forged markers accepted: %+v", ev)
	}
}

func TestNonceDependsOnSource(t *testing.T) {
	f := rules.Finding{Rule: "B01", File: "a.gno", Line: 3}
	p1 := &parse.Package{Path: "gno.land/r/x", Files: []*parse.File{{Name: "a.gno", Src: []byte("package x\n")}}}
	p2 := &parse.Package{Path: "gno.land/r/x", Files: []*parse.File{{Name: "a.gno", Src: []byte("package x \n")}}}
	if nonce(p1, f) == nonce(p2, f) {
		t.Error("nonce ignores source")
	}
	if nonce(p1, f) != nonce(p1, f) {
		t.Error("nonce is not deterministic")
	}
}

func TestLabelWords(t *testing.T) {
	// CLAUDE.md §7: use these exact words everywhere.
	if report.Proven != "PROVEN" || report.NotReproduced != "NOT REPRODUCED" || report.StaticWarning != "STATIC WARNING" {
		t.Fatal("label words changed")
	}
}

// ---- integration tests: run generated exploits with gno ----

func requireGno(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("gno"); err != nil {
		if os.Getenv("BOUNCER_REQUIRE_GNO") != "" {
			t.Fatal("gno not on PATH but BOUNCER_REQUIRE_GNO is set")
		}
		t.Skip("gno not on PATH")
	}
}

func proveDir(t *testing.T, dir string) report.ProveReport {
	t.Helper()
	pkg, err := parse.LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	rep, err := Prove(context.Background(), pkg, rules.Run(pkg, rules.All()), Options{})
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

var updateReadme = flag.Bool("update-readme", false, "rewrite the corpus table in README.md")

// Every finding in every vulnerable corpus fixture, including the unseen
// ones written after the generators, must be PROVEN with evidence, and safe
// fixtures must have no findings. The results are the README's corpus
// table: README.md must match this run (-update-readme rewrites it).
func TestCorpusProven(t *testing.T) {
	requireGno(t)
	dirs, _ := filepath.Glob("../../corpus/*/*")
	var rows []string
	for _, dir := range dirs {
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			continue
		}
		name := filepath.ToSlash(strings.TrimPrefix(dir, "../../"))
		safe := filepath.Base(dir) == "safe"
		t.Run(name, func(t *testing.T) {
			rep := proveDir(t, dir)
			if safe {
				if len(rep.Findings) != 0 {
					t.Fatalf("safe fixture has %d findings", len(rep.Findings))
				}
				rows = append(rows, fmt.Sprintf("| `%s` | %s | — | no findings |", name, strings.ToUpper(filepath.Base(filepath.Dir(dir)))))
				return
			}
			if len(rep.Findings) == 0 {
				t.Fatal("no findings")
			}
			for _, f := range rep.Findings {
				p := f.Proof
				if gen.For(f.Rule) == nil {
					// No generator: the finding must stay a static warning.
					if p.Label != report.StaticWarning {
						t.Errorf("%s %s:%d: %s, want STATIC WARNING", f.Rule, f.File, f.Line, p.Label)
					}
					rows = append(rows, fmt.Sprintf("| `%s` | %s | `%s:%d` | STATIC WARNING (no generator) |", name, f.Rule, f.File, f.Line))
					continue
				}
				if p.Label != report.Proven {
					t.Errorf("%s %s:%d: %s (%s)", f.Rule, f.File, f.Line, p.Label, p.Reason)
					continue
				}
				if p.AttackerSource == "" || p.Before == "" || p.After == "" {
					t.Errorf("%s %s:%d: PROVEN without full evidence", f.Rule, f.File, f.Line)
				}
				how := "PROVEN"
				if p.Setup != "" {
					how += " (after an honest-user setup)"
				}
				rows = append(rows, fmt.Sprintf("| `%s` | %s | `%s:%d` | %s |", name, f.Rule, f.File, f.Line, how))
			}
		})
	}
	if t.Failed() {
		return
	}
	table := "| Fixture | Rule | Finding | Result |\n| --- | --- | --- | --- |\n" + strings.Join(rows, "\n") + "\n"
	checkReadmeTable(t, "corpus", table)
}

// checkReadmeTable requires the README section between
// <!-- name:start --> and <!-- name:end --> to be body, or rewrites it.
func checkReadmeTable(t *testing.T, name, body string) {
	t.Helper()
	const readme = "../../README.md"
	b, err := os.ReadFile(readme)
	if err != nil {
		t.Fatal(err)
	}
	start, end := "<!-- "+name+":start -->\n", "<!-- "+name+":end -->"
	i, j := bytes.Index(b, []byte(start)), bytes.Index(b, []byte(end))
	if i < 0 || j < i {
		t.Fatalf("README.md has no %s section", name)
	}
	got := string(b[i+len(start) : j])
	if got == body {
		return
	}
	if *updateReadme {
		out := string(b[:i+len(start)]) + body + string(b[j:])
		if err := os.WriteFile(readme, []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Errorf("README.md %s table is stale; run go test ./internal/prove -run TestCorpusProven -update-readme\nwant:\n%s", name, body)
}

func TestProveDeterministic(t *testing.T) {
	requireGno(t)
	a, _ := proveDir(t, "../../corpus/b05/vulnerable").JSON()
	b, _ := proveDir(t, "../../corpus/b05/vulnerable").JSON()
	if !bytes.Equal(a, b) {
		t.Errorf("two runs differ:\n%s\n---\n%s", a, b)
	}
}

func writePkg(t *testing.T, path, src string) string {
	t.Helper()
	dir := t.TempDir()
	mod := "module = \"" + path + "\"\ngno = \"0.9\"\n"
	if err := os.WriteFile(filepath.Join(dir, "gnomod.toml"), []byte(mod), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "x.gno"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func onlyProof(t *testing.T, rep report.ProveReport) report.Proof {
	t.Helper()
	if len(rep.Findings) != 1 {
		t.Fatalf("got %d findings, want 1", len(rep.Findings))
	}
	return rep.Findings[0].Proof
}

func TestNotReproduced(t *testing.T) {
	requireGno(t)
	cases := []struct {
		name, src, reason string
	}{
		{"mutator always aborts", `package probe

type Vault struct{ owner address }

func (v *Vault) SetOwner(a address) {
	panic("frozen")
	v.owner = a
}

var vault = &Vault{}

func GetVault() *Vault { return vault }

func Render(_ string) string { return string(vault.owner) }
`, "the exploit aborted: frozen"},

		{"attack lands but nothing observable changes", `package probe

type Vault struct {
	owner address
	note  string
}

func (v *Vault) SetNote(n string) { v.note = n }

var vault = &Vault{}

func GetVault() *Vault { return vault }

func Render(_ string) string { return "owner: " + string(vault.owner) }
`, "the attack ran but neither Render() nor the getter's view of the leaked object changed"},

		{"payment checked against the realm's real balance", `package probe

import (
	"chain/banker"
	"chain/runtime/unsafe"
)

var paid int64

func Pay(cur realm) {
	if !cur.Previous().IsUser() {
		panic("users only")
	}
	amt := unsafe.OriginSend().AmountOf("ugnot")
	if banker.NewReadonlyBanker().GetCoins(cur.Address()).AmountOf("ugnot") < amt {
		panic("payment not received")
	}
	paid += amt
}

func Render(_ string) string { return "paid" }
`, "the exploit aborted: payment not received"},

		{"target does not compile", `package probe

import "gno.land/p/nt/avl/v0"

var t = avl.NewTree()

func Tree() *avl.Tree { return t }

func Render(_ string) string { return undefinedName }
`, "did not compile"},

		{"no Render to observe", `package probe

import "gno.land/p/nt/avl/v0"

var t = avl.NewTree()

func Tree() *avl.Tree { return t }
`, "no exploit could be generated: the package has no Render"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := onlyProof(t, proveDir(t, writePkg(t, "gno.land/r/bouncer/probe", c.src)))
			t.Logf("%s: %s", p.Label, p.Reason)
			if p.Label != report.NotReproduced || !strings.Contains(p.Reason, c.reason) {
				t.Errorf("got %s (%s), want NOT REPRODUCED containing %q", p.Label, p.Reason, c.reason)
			}
		})
	}
}

func TestStaticWarningWithoutGenerator(t *testing.T) {
	requireGno(t)
	pkg, err := parse.LoadDir("../../corpus/b01/safe")
	if err != nil {
		t.Fatal(err)
	}
	f := rules.Finding{Rule: "B99", File: "vault.gno", Line: 1}
	rep, err := Prove(context.Background(), pkg, []rules.Finding{f}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if p := onlyProof(t, rep); p.Label != report.StaticWarning || p.Attempts != 0 {
		t.Errorf("got %+v", p)
	}
}

func TestToolVersionIsARegistryToken(t *testing.T) {
	v := ToolVersion()
	if !regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+\+prove\.[0-9a-f]{10}$`).MatchString(v) || len(v) > 64 {
		t.Fatalf("ToolVersion %q is not a registry version token", v)
	}
	if Fingerprint() != Fingerprint() {
		t.Fatal("fingerprint not deterministic")
	}
}

func TestInfraFailure(t *testing.T) {
	cases := map[string]string{
		"FAIL    ./../../home/u/.config/gno/pkg/mod/gno.land/p/nt/avl/v0 \t[setup failed]\n": "gno test could not load gno.land/p/nt/avl/v0 [setup failed]",
		"FAIL    ./target \t[test system panic]\n":                                           "gno test could not load ./target [test system panic]",
		"FAIL    ./target \t[setup failed]\n":                                                "", // the exploit did not compile
		"--- FAIL: TestX\nFAIL    ./target \t1.2s\n":                                         "",
		"ok      ./target \t1.2s\n":                                                          "",
		"/x/pkg/mod/gno.land/p/nt/seqid/v0: modcache already locked\nFAIL    ./../x/pkg/mod/gno.land/p/nt/seqid/v0 \t[setup failed]\n": "gno test could not load gno.land/p/nt/seqid/v0 [setup failed]: another gno process held the module cache lock",
	}
	for out, want := range cases {
		if got := infraFailure(out); got != want {
			t.Errorf("infraFailure(%q) = %q, want %q", out, got, want)
		}
	}
}

// A parallel run labels findings exactly as a sequential one.
func TestParallelMatchesSequential(t *testing.T) {
	if _, err := exec.LookPath("gno"); err != nil {
		t.Skip("gno not installed")
	}
	pkg, err := parse.LoadDir("../../demo/vault/v1")
	if err != nil {
		t.Fatal(err)
	}
	fs := rules.Run(pkg, rules.All())
	seq, err := Prove(context.Background(), pkg, fs, Options{})
	if err != nil {
		t.Fatal(err)
	}
	par, err := Prove(context.Background(), pkg, fs, Options{Parallel: 3})
	if err != nil {
		t.Fatal(err)
	}
	for i := range seq.Findings {
		s, p := seq.Findings[i].Proof, par.Findings[i].Proof
		if s.Label != p.Label || s.Attempts != p.Attempts || s.Before != p.Before || s.After != p.After {
			t.Fatalf("finding %d: sequential %s/%d, parallel %s/%d", i, s.Label, s.Attempts, p.Label, p.Attempts)
		}
	}
}

// An attempt that hits a toolchain load failure is run again, and the
// retry is recorded; it is not labelled NOT REPRODUCED.
func TestInfraErrorIsRetried(t *testing.T) {
	defer func(d time.Duration) { retryPause = d }(retryPause)
	retryPause = 0
	realGno, err := exec.LookPath("gno")
	if err != nil {
		t.Skip("gno not installed")
	}
	dir := t.TempDir()
	fake := filepath.Join(dir, "gno")
	script := "#!/bin/sh\nif [ ! -e " + dir + "/failed ]; then touch " + dir + "/failed\n" +
		"echo 'FAIL    ./../../x/.config/gno/pkg/mod/gno.land/p/nt/avl/v0 \t[setup failed]'; exit 1; fi\n" +
		"exec " + realGno + " \"$@\"\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	pkg, err := parse.LoadDir("../../demo/vault/v1")
	if err != nil {
		t.Fatal(err)
	}
	rep, err := Prove(context.Background(), pkg, rules.Run(pkg, rules.All()), Options{Gno: fake, MaxAttempts: 1})
	if err != nil {
		t.Fatal(err)
	}
	p := rep.Findings[0].Proof
	if p.Label != report.Proven || len(p.InfraRetries) != 1 ||
		!strings.HasSuffix(p.InfraRetries[0], ": gno test could not load gno.land/p/nt/avl/v0 [setup failed]") {
		t.Fatalf("label %s, retries %q", p.Label, p.InfraRetries)
	}
}

func TestFailureReasonNamesWhoDidNotCompile(t *testing.T) {
	attempt := filepath.Join("ws", "target", "filetests", "z_bouncer_b01_1_filetest.gno")
	target := "target/b05.gno:68:45: built-in max requires go1.21 or later (code=gnoTypeCheckError)\nFAIL: 1 build errors\n"
	if got := failureReason(target, nil, attempt); !strings.HasPrefix(got, "the target package did not compile: target/b05.gno:68:45") {
		t.Fatalf("target error: %q", got)
	}
	exploit := "target/filetests/z_bouncer_b01_1_filetest.gno:9:2: undefined: x (code=gnoTypeCheckError)\n"
	if got := failureReason(exploit, nil, attempt); !strings.HasPrefix(got, "the generated exploit did not compile:") {
		t.Fatalf("exploit error: %q", got)
	}
}
