package rules_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/rules"
)

// scanSrc writes src as a one-file package and returns "RULE Func" for
// each finding.
func scanSrc(t *testing.T, src string) []string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "x.gno"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	pkg, err := parse.LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, f := range rules.Run(pkg, rules.All()) {
		got = append(got, f.Rule+" "+f.Func)
	}
	return got
}

type ruleCase struct {
	name string
	src  string
	want []string
}

func runCases(t *testing.T, cases []ruleCase) {
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := scanSrc(t, c.src)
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

const vaultType = `
type Vault struct{ owner address }
func (v *Vault) SetOwner(a address) { v.owner = a }
`

func TestB01(t *testing.T) {
	runCases(t, []ruleCase{
		{"address of state var", `package x
` + vaultType + `
var vault Vault
func Get() *Vault { return &vault }`, []string{"B01 Get"}},

		{"slice of pointers", `package x
` + vaultType + `
var vaults []*Vault
func All() []*Vault { return vaults }`, []string{"B01 All"}},

		{"map of pointers", `package x
` + vaultType + `
var vaults = map[string]*Vault{}
func All() map[string]*Vault { return vaults }`, []string{"B01 All"}},

		{"field of state struct, aliased avl import", `package x
import tree "gno.land/p/nt/avl/v0"
type store struct{ t *tree.Tree }
var s = store{t: tree.NewTree()}
func T() *tree.Tree { return s.t }`, []string{"B01 T"}},

		{"second result", `package x
import "gno.land/p/nt/avl/v0"
var t = avl.NewTree()
func T() (int, *avl.Tree) { return 1, t }`, []string{"B01 T"}},

		{"local mutator via field Set", `package x
import "gno.land/p/nt/avl/v0"
type Reg struct{ items *avl.Tree }
func (r *Reg) Add(k string) { r.items.Set(k, true) }
var reg = &Reg{items: avl.NewTree()}
func Registry() *Reg { return reg }`, []string{"B01 Registry"}},

		{"seqid counter", `package x
import "gno.land/p/nt/seqid/v0"
var ids seqid.ID
func IDs() *seqid.ID { return &ids }`, []string{"B01 IDs"}},

		{"fresh tree is not state", `package x
import "gno.land/p/nt/avl/v0"
func New() *avl.Tree { return avl.NewTree() }`, nil},

		{"fresh struct is not state", `package x
` + vaultType + `
func New() *Vault { return &Vault{} }`, nil},

		{"shadowed name", `package x
import "gno.land/p/nt/avl/v0"
var balances = avl.NewTree()
func Copy() *avl.Tree {
	balances := avl.NewTree()
	return balances
}`, nil},

		{"pointer to type without mutators", `package x
type Info struct{ Name string }
var info = &Info{}
func Get() *Info { return info }`, nil},

		{"value receiver does not mutate state", `package x
type Info struct{ Name string }
func (i Info) Rename(n string) { i.Name = n }
var info = &Info{}
func Get() *Info { return info }`, nil},

		{"unexported getter", `package x
` + vaultType + `
var vault = &Vault{}
func get() *Vault { return vault }`, nil},

		{"rotree is read-only", `package x
import "gno.land/p/nt/avl/rotree/v0"
var ro *rotree.ReadOnlyTree
func RO() *rotree.Tree { return ro }`, nil},

		{"unknown p type is not flagged", `package x
import "gno.land/p/someone/lib/v0"
var l = lib.New()
func L() *lib.Thing { return l }`, nil},

		{"return inside closure is ignored", `package x
` + vaultType + `
var vault = &Vault{}
func F() *Vault {
	g := func() *Vault { return vault }
	_ = g
	return nil
}`, nil},
	})
}

func TestB05(t *testing.T) {
	runCases(t, []ruleCase{
		{"cur.Previous().IsUser with OriginSend", `package x
import "chain/runtime/unsafe"
func Buy(cur realm) {
	if !cur.Previous().IsUser() { panic("no") }
	_ = unsafe.OriginSend()
}`, []string{"B05 Buy"}},

		{"via local variable", `package x
import "chain/runtime/unsafe"
func Buy(cur realm) {
	prev := cur.Previous()
	if !prev.IsUser() { panic("no") }
	_ = unsafe.OriginSend().AmountOf("ugnot")
}`, []string{"B05 Buy"}},

		{"aliased unsafe and PreviousRealm", `package x
import u "chain/runtime/unsafe"
func Buy() {
	if !u.PreviousRealm().IsUser() { panic("no") }
	_ = u.OriginSend()
}`, []string{"B05 Buy"}},

		{"IsUserCall is correct", `package x
import "chain/runtime/unsafe"
func Buy(cur realm) {
	if !cur.Previous().IsUserCall() { panic("no") }
	_ = unsafe.OriginSend()
}`, nil},

		{"IsUser without payment", `package x
func Hello(cur realm) {
	if !cur.Previous().IsUser() { panic("no") }
}`, nil},

		{"payment read in another function", `package x
import "chain/runtime/unsafe"
func Guard(cur realm) {
	if !cur.Previous().IsUser() { panic("no") }
}
func Pay() { _ = unsafe.OriginSend() }`, nil},

		{"IsUser on a non-realm value", `package x
import "chain/runtime/unsafe"
type Acct struct{}
func (Acct) IsUser() bool { return true }
func Buy(a Acct) {
	if !a.IsUser() { panic("no") }
	_ = unsafe.OriginSend()
}`, nil},

		{"OriginSend from an unrelated package", `package x
import "gno.land/p/someone/unsafe"
func Buy(cur realm) {
	if !cur.Previous().IsUser() { panic("no") }
	_ = unsafe.OriginSend()
}`, nil},
	})
}

func TestFindingsSorted(t *testing.T) {
	got := scanSrc(t, `package x
import (
	"chain/runtime/unsafe"
	"gno.land/p/nt/avl/v0"
)
var tree = avl.NewTree()
func Z() *avl.Tree { return tree }
func A(cur realm) {
	if !cur.Previous().IsUser() { panic("no") }
	_ = unsafe.OriginSend()
}`)
	want := []string{"B01 Z", "B05 A"} // by line, not by name or rule
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSuppression(t *testing.T) {
	src := `package x
var views int
func Render(path string) string {
	//bouncer:ignore B11 counts views only when another realm embeds this page, on purpose
	views++
	return "# Hello, " + path // bouncer:ignore B13 the page shows the visitor's own text back to them
}
`
	got := scanAll(t, src)
	want := []string{
		"B11 suppressed: counts views only when another realm embeds this page, on purpose",
		"B13 suppressed: the page shows the visitor's own text back to them",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}

	for _, c := range []string{
		"//bouncer:ignore B11",            // no reason
		"//bouncer:ignore B13 wrong rule", // another rule
		"//bouncer:ignoreB11 x",           // malformed
	} {
		src := "package x\nvar views int\nfunc Render(path string) string {\n\t" + c + "\n\tviews++\n\treturn \"\"\n}\n"
		if got := scanAll(t, src); !reflect.DeepEqual(got, []string{"B11 open"}) {
			t.Errorf("%q: got %q, want the finding unsuppressed", c, got)
		}
	}
	// A comment two lines above covers nothing.
	src = "package x\nvar views int\nfunc Render(path string) string {\n\t//bouncer:ignore B11 reason\n\n\tviews++\n\treturn \"\"\n}\n"
	if got := scanAll(t, src); !reflect.DeepEqual(got, []string{"B11 open"}) {
		t.Errorf("distant comment: got %q", got)
	}
}

func scanAll(t *testing.T, src string) []string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gnomod.toml"), []byte("module = \"gno.land/r/demo/x\"\ngno = \"0.9\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "x.gno"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	pkg, err := parse.LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, f := range rules.Run(pkg, rules.All()) {
		if f.Suppressed != "" {
			out = append(out, f.Rule+" suppressed: "+f.Suppressed)
		} else {
			out = append(out, f.Rule+" open")
		}
	}
	return out
}

func TestInfosCoverAll(t *testing.T) {
	all := rules.All()
	if len(all) != len(rules.Infos) {
		t.Fatalf("%d rules, %d infos", len(all), len(rules.Infos))
	}
	for i, r := range all {
		if rules.Infos[i].ID != r.ID() {
			t.Errorf("info %d is %s, rule is %s", i, rules.Infos[i].ID, r.ID())
		}
	}
}
