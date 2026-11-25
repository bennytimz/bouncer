package gate

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/report"
	"github.com/bennytimz/bouncer/internal/rules"
	"github.com/bennytimz/bouncer/internal/score"
)

func finding(rule, sev, label string) report.ProvedFinding {
	return report.ProvedFinding{
		Finding: rules.Finding{Rule: rule, Severity: sev, File: "v.gno", Line: 7, Func: "F", Fix: "do x | y"},
		Proof:   report.Proof{Label: label, Attack: "a <b>", Before: "x\n1", After: "x\n2"},
	}
}

func TestEvaluatePolicies(t *testing.T) {
	provenHigh := []report.ProvedFinding{finding("B01", "high", report.Proven)}
	warnCrit := []report.ProvedFinding{finding("B03", "critical", report.NotReproduced)}
	provenCrit := []report.ProvedFinding{finding("B05", "critical", report.Proven)}
	verified := []Dep{{Path: "gno.land/p/nt/avl/v0", Direct: true, Status: DepVerified}}
	atRisk := []Dep{{Path: "gno.land/r/x/y", Direct: true, Status: DepAtRisk}}
	provenMed := []report.ProvedFinding{finding("B99", "medium", report.Proven)}
	strict, standard, custom := score.Strict(), score.Standard(), score.Custom(75)
	cases := []struct {
		name   string
		fs     []report.ProvedFinding
		deps   []Dep
		depsOK bool
		p      Policy
		score  int
		pass   bool
	}{
		{"clean, standard", nil, nil, false, standard, 100, true},
		{"proven high fails standard (red)", provenHigh, nil, false, standard, 75, false},
		{"proven high fails the loosest custom", provenHigh, nil, false, score.Custom(0).WithProvenMedium(), 75, false},
		{"proven critical fails standard", provenCrit, nil, false, standard, 60, false},
		{"proven medium passes standard", provenMed, nil, false, standard, 95, true},
		{"proven medium fails custom", provenMed, nil, false, custom, 95, false},
		{"critical warning: 85 passes standard", warnCrit, nil, false, standard, 85, true},
		{"critical warning fails strict on score", warnCrit, verified, true, strict, 85, false},
		{"strict needs deps checked", nil, nil, false, strict, 100, false},
		{"strict with verified deps", nil, verified, true, strict, 100, true},
		{"direct at-risk dep costs 10 and fails strict", nil, atRisk, true, strict, 90, false},
		{"at-risk dep passes standard", nil, atRisk, true, standard, 90, true},
	}
	for _, c := range cases {
		r := Evaluate("gno.land/r/x/v", c.fs, true, c.deps, c.depsOK, c.p)
		if r.Score != c.score || r.Pass != c.pass {
			t.Errorf("%s: score %d pass %v, want %d %v (reasons %q)", c.name, r.Score, r.Pass, c.score, c.pass, r.Reasons)
		}
		if r.Pass != (len(r.Reasons) == 0) {
			t.Errorf("%s: pass %v with reasons %q", c.name, r.Pass, r.Reasons)
		}
	}
}

func TestMarkdownEscapes(t *testing.T) {
	r := Evaluate("gno.land/r/x/v", []report.ProvedFinding{finding("B01", "high", report.Proven)}, true, nil, false, score.Standard())
	md := Markdown([]Result{r})
	for _, want := range []string{"❌ fail", `do x \| y`, "a &lt;b&gt;", "PROVEN", "not a guarantee of safety"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown lacks %q:\n%s", want, md)
		}
	}
}

// fakeChain serves packages from a map of path -> source.
type fakeChain struct {
	api    int
	pkgs   map[string]string
	status map[string]string
}

func (f fakeChain) EvalInt(_ context.Context, _, expr string) (int, error) {
	if f.api == 0 {
		return 0, fmt.Errorf("no such function")
	}
	return f.api, nil
}

func (f fakeChain) EvalString(_ context.Context, _, expr string) (string, error) {
	p := strings.TrimSuffix(strings.TrimPrefix(expr, `DepStatus("`), `")`)
	if s, ok := f.status[p]; ok {
		return s, nil
	}
	return DepUnverified, nil
}

func (f fakeChain) FetchPackage(_ context.Context, p, dir string) ([]string, error) {
	src, ok := f.pkgs[p]
	if !ok {
		return nil, fmt.Errorf("not found")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	mod := "module = \"" + p + "\"\ngno = \"0.9\"\n"
	if err := os.WriteFile(filepath.Join(dir, "gnomod.toml"), []byte(mod), 0o644); err != nil {
		return nil, err
	}
	return []string{"a.gno"}, os.WriteFile(filepath.Join(dir, "a.gno"), []byte(src), 0o644)
}

func TestCheckDeps(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "gnomod.toml"), []byte("module = \"gno.land/r/x/app\"\ngno = \"0.9\"\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "app.gno"), []byte("package app\n\nimport \"gno.land/r/x/lib\"\n\nfunc F() int { return lib.N() }\n"), 0o644)
	pkg, err := parse.LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	c := fakeChain{
		api: 2,
		pkgs: map[string]string{
			"gno.land/r/x/lib":     "package lib\n\nimport \"gno.land/p/nt/avl/v0\"\n\nvar t = avl.NewTree()\n\nfunc N() int { return t.Size() }\n",
			"gno.land/p/nt/avl/v0": "package avl\n",
		},
		status: map[string]string{"gno.land/r/x/lib": DepAtRisk, "gno.land/p/nt/avl/v0": DepVerified},
	}
	got, err := CheckDeps(context.Background(), c, "gno.land/r/reg", pkg, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	want := []Dep{{"gno.land/r/x/lib", true, DepAtRisk}, {"gno.land/p/nt/avl/v0", false, DepVerified}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if r := Evaluate(pkg.Path, nil, true, got, true, score.Strict()); r.Pass || r.Score != 90 {
		t.Errorf("strict: %+v", r)
	}
	c.api = 1
	if _, err := CheckDeps(context.Background(), c, "gno.land/r/reg", pkg, t.TempDir()); err == nil || !strings.Contains(err.Error(), "API 2") {
		t.Errorf("API 1 registry: err %v", err)
	}
	c.api, c.status = 2, map[string]string{"gno.land/r/x/lib": "fine"}
	if _, err := CheckDeps(context.Background(), c, "gno.land/r/reg", pkg, t.TempDir()); err == nil {
		t.Error("unexpected status accepted")
	}
}
