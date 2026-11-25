package score

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// cases covers every deduction, the unverified cap and the floor.
func cases() []struct {
	fs []Finding
	d  Deps
} {
	sev := []string{Critical, High, "medium"}
	lab := []string{Proven, "NOT REPRODUCED", "STATIC WARNING"}
	var out []struct {
		fs []Finding
		d  Deps
	}
	add := func(fs []Finding, d Deps) {
		out = append(out, struct {
			fs []Finding
			d  Deps
		}{fs, d})
	}
	add(nil, Deps{})
	for _, s := range sev {
		for _, l := range lab {
			add([]Finding{{s, l}}, Deps{})
			add([]Finding{{s, l}, {High, "STATIC WARNING"}}, Deps{1, 1, 1})
		}
	}
	add(nil, Deps{0, 0, 7}) // cap at 10
	add([]Finding{{"medium", Proven}}, Deps{0, 0, 1})
	add([]Finding{{Critical, "STATIC WARNING"}, {High, "NOT REPRODUCED"}}, Deps{})            // 75, orange
	add([]Finding{{Critical, Proven}, {Critical, Proven}, {Critical, Proven}}, Deps{2, 0, 0}) // floor
	return out
}

func TestNoPolicyAcceptsRed(t *testing.T) {
	loosest := Custom(0).WithProvenMedium()
	for _, f := range []Finding{{High, Proven}, {Critical, Proven}} {
		if Allows(loosest, []Finding{f}, Deps{}) {
			t.Errorf("%v allowed", f)
		}
	}
	if !Allows(Standard(), []Finding{{"medium", Proven}}, Deps{}) {
		t.Error("Standard should allow a PROVEN medium finding")
	}
}

func TestKnownValues(t *testing.T) {
	fs := []Finding{{High, Proven}}
	if s := Score(fs, Deps{}); s != 75 || Grade(s) != "B" || Verdict(fs) != NotRecommended {
		t.Errorf("one PROVEN high: %d %s %s", s, Grade(s), Verdict(fs))
	}
	if s := Score(nil, Deps{0, 0, 3}); s != 94 || Grade(s) != "A" || Verdict(nil) != Clear {
		t.Errorf("three unverified: %d", s)
	}
}

// realmPolicies pairs each Go policy with the realm expression for it.
var realmPolicies = []struct {
	gno    string
	policy Policy
}{
	{"Strict()", Strict()},
	{"Standard()", Standard()},
	{"Custom(0)", Custom(0)},
	{"Custom(80)", Custom(80)},
	{"Custom(0).WithProvenMedium()", Custom(0).WithProvenMedium()},
	{"Custom(50).WithVerifiedDeps()", Custom(50).WithVerifiedDeps()},
}

// TestMatchesRealm runs the realm's own ScoreFor on every case, inside a
// copy of the realm package, and requires the same answers.
func TestMatchesRealm(t *testing.T) {
	if _, err := exec.LookPath("gno"); err != nil {
		if os.Getenv("BOUNCER_REQUIRE_GNO") != "" {
			t.Fatal("gno not on PATH but BOUNCER_REQUIRE_GNO is set")
		}
		t.Skip("gno not on PATH")
	}
	// A temporary workspace with the realm and the badge package it imports.
	ws := t.TempDir()
	if err := os.WriteFile(filepath.Join(ws, "gnowork.toml"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(ws, "v1")
	copyPkg(t, "../../realms/r/bouncer/v2", dir)
	copyPkg(t, "../../realms/p/bouncer/badge/v0", filepath.Join(ws, "badge"))
	var gnoT, want strings.Builder
	gnoT.WriteString("package bouncer\n\nimport \"testing\"\n\nfunc TestParity(t *testing.T) {\n")
	for _, c := range cases() {
		gnoT.WriteString("\t{\n\t\tfs := []Finding{")
		for _, f := range c.fs {
			fmt.Fprintf(&gnoT, "{Severity: %q, Label: %q}, ", f.Severity, f.Label)
		}
		fmt.Fprintf(&gnoT, "}\n\t\ts, g, v := ScoreFor(fs, Deps{DirectAtRisk: %d, IndirectAtRisk: %d, Unverified: %d})\n", c.d.DirectAtRisk, c.d.IndirectAtRisk, c.d.Unverified)
		gnoT.WriteString("\t\tprintln(\"PARITY\", s, g, v)\n")
		for _, p := range realmPolicies {
			fmt.Fprintf(&gnoT, "\t\tprintln(\"PARITY %s\", allows(%s, s, fs, Deps{DirectAtRisk: %d, IndirectAtRisk: %d, Unverified: %d}))\n",
				p.gno, p.gno, c.d.DirectAtRisk, c.d.IndirectAtRisk, c.d.Unverified)
		}
		gnoT.WriteString("\t}\n")
		s := Score(c.fs, c.d)
		fmt.Fprintf(&want, "PARITY %d %s %s\n", s, Grade(s), Verdict(c.fs))
		for _, p := range realmPolicies {
			fmt.Fprintf(&want, "PARITY %s %v\n", p.gno, Allows(p.policy, c.fs, c.d))
		}
	}
	gnoT.WriteString("}\n")
	if err := os.WriteFile(filepath.Join(dir, "parity_test.gno"), []byte(gnoT.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	// Another gno process (go test runs packages side by side) may hold the
	// module cache lock; that is the toolchain, not the formula: retry.
	var out []byte
	var err error
	for try := 0; try < 3; try++ {
		cmd := exec.Command("gno", "test", "-v", "-run", "TestParity", ".")
		cmd.Dir = dir
		out, err = cmd.CombinedOutput()
		if err == nil || !strings.Contains(string(out), "modcache already locked") {
			break
		}
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		t.Fatalf("gno test: %v\n%s", err, out)
	}
	var got strings.Builder
	for _, l := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(l, "PARITY ") {
			got.WriteString(l + "\n")
		}
	}
	if got.String() != want.String() {
		t.Errorf("realm and Go formulas differ\nrealm:\n%s\ngo:\n%s", got.String(), want.String())
	}
}

// copyPkg copies a package's production .gno files and gnomod.toml.
func copyPkg(t *testing.T, src, dst string) {
	t.Helper()
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || strings.HasSuffix(n, "_test.gno") || !(strings.HasSuffix(n, ".gno") || n == "gnomod.toml") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(src, n))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dst, n), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
