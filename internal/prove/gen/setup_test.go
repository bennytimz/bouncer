package gen

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/rules"
)

func loadGno(t *testing.T, src string) *parse.Package {
	t.Helper()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "gnomod.toml"), []byte("module = \"gno.land/r/demo/s\"\ngno = \"0.9\"\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "s.gno"), []byte(src), 0o644)
	pkg, err := parse.LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	return pkg
}

const setupSrc = `package s

import (
	"chain/runtime/unsafe"
	"strconv"
)

const fee = 2_500_000

// Not crossing: never a setup.
func Helper(x int) {}

func unexported(cur realm) {}

// Crossing, two params.
func Rename(cur realm, who address, name string) {}

// Crossing, one non-basic param: skipped.
func Batch(cur realm, xs []int) {}

// Crossing, payable, declared last: still first.
func Join(cur realm) {
	if unsafe.OriginSend().AmountOf("ugnot") != fee {
		panic("pay the fee")
	}
	println(strconv.FormatInt(fee, 10))
}

// Crossing, one int param.
func Bump(cur realm, n int64) {
	println(strconv.Itoa(16))
}
`

func TestSetupCandidatesByStructure(t *testing.T) {
	got := setupCandidates(loadGno(t, setupSrc))
	if len(got) != maxSetups {
		t.Fatalf("%d setups: %+v", len(got), got)
	}
	if got[0].Func != "Join" || got[0].Amount != 2_500_000 || got[0].Denom != "ugnot" {
		t.Fatalf("first %+v", got[0])
	}
	// Bump (1 param) before Rename (2 params); strconv's 16 is not an amount.
	if got[1].Func != "Bump" || strings.Join(got[1].Args, ",") != "int64(1000000)" {
		t.Fatalf("second %+v", got[1])
	}
	if d := got[0].Desc(); d != "an honest user called Join(), paying 2500000ugnot" {
		t.Fatal(d)
	}
}

func TestSetupCodeAndFallbackOrder(t *testing.T) {
	s := Setup{Func: "Rename", Args: []string{honestVar, `"x"`}}
	code := s.code("\t", "victim.", "gno.land/r/demo/s", `bouncertesting.NewCodeRealm("gno.land/r/bouncer/attacker")`)
	for _, want := range []string{
		"// Setup: an honest user called Rename(user, \"x\").",
		"honest := bouncerchain.PackageAddress(\"gno.land/r/bouncer/honest_user\")",
		"bouncertesting.SetRealm(bouncertesting.NewUserRealm(honest))",
		"victim.Rename(cross(cur), honest, \"x\")",
		"bouncertesting.SetRealm(bouncertesting.NewCodeRealm(\"gno.land/r/bouncer/attacker\"))",
	} {
		if !strings.Contains(code, want) {
			t.Errorf("missing %q in\n%s", want, code)
		}
	}
	if strings.Contains(code, "SetOriginSend") || strings.Contains(code, "IssueCoins") {
		t.Error("a non-payable setup sends coins")
	}

	var order []string
	withSetups([]Setup{{Func: "A"}, {Func: "B"}}, 2, func(i int, su *Setup) Attempt {
		name := "none"
		if su != nil {
			name = su.Func
		}
		order = append(order, name+string(rune('0'+i)))
		return Attempt{}
	})
	if strings.Join(order, " ") != "A0 B0 none0 A1 B1 none1" {
		t.Fatal(order)
	}
}

// Every corpus attempt with a setup is still valid Gno and seeds before the
// "before" snapshot.
func TestCorpusSetupBeforeSnapshot(t *testing.T) {
	dirs, _ := filepath.Glob("../../../corpus/*/*")
	seen := 0
	for _, dir := range dirs {
		if filepath.Base(dir) == "safe" {
			continue
		}
		pkg, err := parse.LoadDir(dir)
		if err != nil {
			continue
		}
		for _, f := range rules.Run(pkg, rules.All()) {
			mk := Markers{Nonce: "n0"}
			g := For(f.Rule)
			if g == nil {
				continue // static-only rule
			}
			atts, _ := g.Attempts(Target{Pkg: pkg, Finding: f, Markers: mk})
			for _, a := range atts {
				if a.Setup == "" {
					continue
				}
				seen++
				if _, err := parser.ParseFile(token.NewFileSet(), a.FileName, a.Source, 0); err != nil {
					t.Fatalf("%s: %v", a.FileName, err)
				}
				setupAt := strings.Index(a.Source, "\t// Setup: ")
				beforeAt := strings.Index(a.Source, mk.Tag(TagBeginBefore))
				if setupAt < 0 || beforeAt < setupAt {
					t.Fatalf("%s: setup does not precede the before snapshot", a.FileName)
				}
				if !strings.HasPrefix(a.Attack, a.Setup+"; then ") {
					t.Fatalf("attack %q does not record setup %q", a.Attack, a.Setup)
				}
			}
		}
	}
	if seen == 0 {
		t.Fatal("no corpus attempt has a setup")
	}
}
