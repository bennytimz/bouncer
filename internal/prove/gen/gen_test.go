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

// Every scanner finding in the corpus must yield attempts whose source is
// valid Gno syntax and carries the attempt's markers.
func TestCorpusAttemptsParse(t *testing.T) {
	dirs, _ := filepath.Glob("../../../corpus/*/*")
	n := 0
	for _, dir := range dirs {
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() || filepath.Base(dir) == "safe" {
			continue
		}
		pkg, err := parse.LoadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range rules.Run(pkg, rules.All()) {
			g := For(f.Rule)
			if g == nil {
				t.Fatalf("%s: no generator for %s", dir, f.Rule)
			}
			mk := Markers{Nonce: "abc123"}
			atts, err := g.Attempts(Target{Pkg: pkg, Finding: f, Markers: mk})
			if err != nil || len(atts) == 0 {
				t.Fatalf("%s %s:%d: %d attempts, err %v", f.Rule, f.File, f.Line, len(atts), err)
			}
			for _, a := range atts {
				n++
				if _, err := parser.ParseFile(token.NewFileSet(), a.FileName, a.Source, 0); err != nil {
					t.Errorf("%s: generated source does not parse: %v\n%s", a.FileName, err, a.Source)
				}
				for _, tag := range []string{TagBeginBefore, TagEndBefore, TagCalled, TagBeginAfter, TagEndAfter} {
					if !strings.Contains(a.Source, mk.Tag(tag)) {
						t.Errorf("%s: missing marker %s", a.FileName, tag)
					}
				}
				for _, x := range a.Extra {
					if strings.HasSuffix(x.Name, ".gno") {
						if _, err := parser.ParseFile(token.NewFileSet(), x.Name, x.Source, 0); err != nil {
							t.Errorf("%s: generated source does not parse: %v\n%s", x.Name, err, x.Source)
						}
					}
				}
				wantShape := map[string]Shape{"B01": Filetest, "B03": Filetest, "B05": Test}[f.Rule]
				if a.Shape != wantShape {
					t.Errorf("%s: shape %s, want %s", a.FileName, a.Shape, wantShape)
				}
			}
		}
	}
	if n == 0 {
		t.Fatal("no attempts generated from the corpus")
	}
}

// Every /p/ type the scanner treats as a mutator target needs an attack
// snippet and a probe, or its findings could never be proven.
func TestExternalMutationsCoverScanner(t *testing.T) {
	for _, path := range []string{"gno.land/p/nt/avl/v0", "gno.land/p/demo/avl", "gno.land/p/nt/seqid/v0", "gno.land/p/nt/addrset/v0"} {
		for _, typ := range []string{"Tree", "ID", "Set"} {
			if rules.KnownMutators(path, typ) == nil {
				continue
			}
			key := rules.UnversionedPath(path)
			if len(externalMutations[key][typ]) == 0 {
				t.Errorf("%s.%s: scanner knows its mutators but there is no attack snippet", key, typ)
			}
			if externalProbes[key][typ] == "" {
				t.Errorf("%s.%s: no probe", key, typ)
			}
		}
	}
}

func TestStringCandidates(t *testing.T) {
	dir := t.TempDir()
	src := `package x

import "strings"

const greeting = "hello world"

func init() {
	register("GNOT")
	register("GNOT")
	panic("must-not-appear")
}

func register(s string) { _ = strings.ToUpper(s) }
`
	if err := os.WriteFile(filepath.Join(dir, "x.gno"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	pkg, err := parse.LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(stringCandidates(pkg), ",")
	if got != "GNOT" {
		t.Errorf("got %q, want only GNOT (no import paths, spaces, duplicates or panic messages)", got)
	}
}
