package rules_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/rules"
)

// scanModule is scanSrc with a gnomod.toml naming module, for B03.
func scanModule(t *testing.T, module, src string) []string {
	return scanRule(t, module, src, rules.B03{})
}

// scanRule scans src as a one-file package named module with one rule.
func scanRule(t *testing.T, module, src string, r rules.Rule) []string {
	t.Helper()
	dir := t.TempDir()
	mod := "module = \"" + module + "\"\ngno = \"0.9\"\n"
	if err := os.WriteFile(filepath.Join(dir, "gnomod.toml"), []byte(mod), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "x.gno"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	pkg, err := parse.LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, f := range rules.Run(pkg, []rules.Rule{r}) {
		got = append(got, f.Rule+" "+f.Func)
	}
	return got
}

func TestB03(t *testing.T) {
	const realm = "gno.land/r/demo/x"
	cases := []struct {
		name, module, src string
		want              []string
	}{
		{"crossing func calls callback", realm, `package x
var m = map[string]int{}
func Report(cur realm, f func(map[string]int) string) string { return f(m) }`, []string{"B03 Report"}},
		{"non-crossing func too (borrow rule #1)", realm, `package x
func Each(f func([]string)) { f(nil) }`, []string{"B03 Each"}},
		{"deferred call, one finding per callback", realm, `package x
func Run(f func(any)) { defer f(nil); f(1) }`, []string{"B03 Run"}},
		{"method on a realm type held in an exported var", realm, `package x
type S struct{}
var Shared = &S{}
func (s *S) Visit(f func(*int)) { f(nil) }`, []string{"B03 S.Visit"}},
		{"method on a type a getter leaks from state", realm, `package x
type S struct{}
var s = &S{}
func Get() *S { return s }
func (s *S) Visit(f func(*int)) { f(nil) }`, []string{"B03 S.Visit"}},
		{"method on a type nobody outside can hold", realm, `package x
type S struct{}
func (s *S) Visit(f func(*int)) { f(nil) }`, nil},
		{"imported type in signature is still suppliable by /p/", realm, `package x
import "gno.land/p/nt/avl/v0"
var t = avl.NewTree()
func Walk(f func(*avl.Tree)) { f(t) }`, []string{"B03 Walk"}},
		{"local type in signature: /p/ cannot supply it", realm, `package x
type Entry struct{ K string }
func Report(cur realm, f func([]Entry) string) string { return f(nil) }`, nil},
		{"local type in result also counts", realm, `package x
type Out struct{}
func Make(f func() Out) { f() }`, nil},
		{"handing the realm itself", realm, `package x
func Hook(cur realm, f func(realm)) { f(cur) }`, []string{"B03 Hook"}},
		{"scalars only: nothing to misuse", realm, `package x
func Fmt(f func(string, int64) string) string { return f("a", 1) }`, nil},
		{"no parameters", realm, `package x
func Sep(f func() string) string { return f() }`, nil},
		{"unexported func", realm, `package x
func each(f func([]int)) { f(nil) }`, nil},
		{"callback passed on, not called", realm, `package x
func Keep(f func([]int)) { _ = f }`, nil},
		{"shadowed name", realm, `package x
func Run(f func([]int)) { f := func() {}; f() }`, nil},
		{"/p/ package has no authority", "gno.land/p/demo/x", `package x
func Each(f func([]string)) { f(nil) }`, nil},
		{"interface parameter is not flagged", realm, `package x
type Visitor interface{ Visit(string) }
func Each(v Visitor) { v.Visit("a") }`, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := scanModule(t, c.module, c.src)
			want := c.want
			if want == nil {
				want = []string{}
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}
