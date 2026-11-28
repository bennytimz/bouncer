package rules_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/bennytimz/bouncer/internal/rules"
)

type staticCase struct {
	name, src string
	want      []string
}

func runStatic(t *testing.T, r rules.Rule, cases []staticCase) {
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mod := "gno.land/r/demo/x"
			if strings.HasPrefix(c.name, "pure packages") {
				mod = "gno.land/p/demo/x"
			}
			got := scanRule(t, mod, c.src, r)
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

func TestB04(t *testing.T) {
	runStatic(t, rules.B04{}, []staticCase{
		{"PreviousRealm in a crossing function", `package x
import "chain/runtime/unsafe"
var owner address
func Set(cur realm) { owner = unsafe.PreviousRealm().Address() }`, []string{"B04 Set"}},
		{"inside a closure in a crossing function", `package x
import u "chain/runtime/unsafe"
func Set(cur realm) { f := func() address { return u.PreviousRealm().Address() }; _ = f() }`, []string{"B04 Set"}},
		{"legacy std", `package x
import "std"
func Set(cur realm) { _ = std.PreviousRealm() }`, []string{"B04 Set"}},
		{"non-crossing helper is fine", `package x
import "chain/runtime/unsafe"
func caller() address { return unsafe.PreviousRealm().Address() }`, nil},
		{"OriginSend from unsafe is fine", `package x
import "chain/runtime/unsafe"
func Pay(cur realm) { _ = unsafe.OriginSend() }`, nil},
		{"cur.Previous() is the fix", `package x
func Set(cur realm) { if !cur.IsCurrent() { panic("x") }; _ = cur.Previous().Address() }`, nil},
		{"another package's PreviousRealm", `package x
import "gno.land/p/demo/unsafe"
func Set(cur realm) { _ = unsafe.PreviousRealm() }`, nil},
	})
}

func TestB08(t *testing.T) {
	runStatic(t, rules.B08{}, []staticCase{
		{"package var", `package x
var last realm
func Touch(cur realm) { last = cur }`, []string{"B08 Touch"}},
		{"previous realm in a map", `package x
var seen = map[string]realm{}
func Touch(cur realm) { seen["a"] = cur.Previous() }`, []string{"B08 Touch"}},
		{"struct field via a local", `package x
type S struct{ r realm }
var s S
func Touch(cur realm) { p := cur.Previous(); s.r = p }`, []string{"B08 Touch"}},
		{"inside a composite literal appended", `package x
type E struct{ R realm }
var es []E
func Touch(cur realm) { es = append(es, E{R: cur}) }`, []string{"B08 Touch"}},
		{"avl Set", `package x
import "gno.land/p/nt/avl/v0"
var t = avl.NewTree()
func Touch(cur realm) { t.Set("k", cur) }`, []string{"B08 Touch"}},
		{"unsafe.CurrentRealm", `package x
import "chain/runtime/unsafe"
var r realm
func init() { r = unsafe.CurrentRealm() }`, []string{"B08 init"}},
		{"address is fine", `package x
var owner address
func Touch(cur realm) { owner = cur.Previous().Address() }`, nil},
		{"pkgpath in avl is fine", `package x
import "gno.land/p/nt/avl/v0"
var t = avl.NewTree()
func Touch(cur realm) { t.Set(cur.Previous().PkgPath(), true) }`, nil},
		{"local only is fine", `package x
func Touch(cur realm) { p := cur.Previous(); _ = p.Address() }`, nil},
		{"shadowed package var is a local", `package x
var last realm
func Touch(cur realm) { var last realm; last = cur; _ = last }`, nil},
		{"passing cur to a package var's method (teller) is fine", `package x
type T struct{}
func (T) Transfer(r realm, n int) {}
var teller T
func Send(cur realm) { teller.Transfer(cur, 1) }`, nil},
		{"realm passed to a function is not followed", `package x
var last address
func keep(r realm) address { return r.Address() }
func Touch(cur realm) { last = keep(cur) }`, nil},
	})
}

func TestB10(t *testing.T) {
	runStatic(t, rules.B10{}, []staticCase{
		{"test20 import", `package x
import "gno.land/r/tests/vm/test20"
func F() { _ = test20.Token }`, []string{"B10 "}},
		{"grc20 is fine", `package x
import "gno.land/p/nt/grc20/v0"
var _ = grc20.NewToken`, nil},
	})
}

// Regressions from scanning the gno repo's examples (docs/verification.md).
func TestExamplesFalseAlarms(t *testing.T) {
	t.Run("B01 caller-gated getter", func(t *testing.T) {
		runStatic(t, rules.B01{}, []staticCase{
			{"gov/dao GetInstance shape", `package x
import "gno.land/p/nt/avl/v0"
var t = avl.NewTree()
func Get(_ int, rlm realm) *avl.Tree {
	if !rlm.IsCurrent() { panic("stale") }
	if rlm.PkgPath() != "gno.land/r/demo/loader" { panic("not allowed") }
	return t
}`, nil},
			{"identity check without IsCurrent is still flagged", `package x
import "gno.land/p/nt/avl/v0"
var t = avl.NewTree()
func Get(_ int, rlm realm) *avl.Tree {
	if rlm.PkgPath() != "gno.land/r/demo/loader" { panic("not allowed") }
	return t
}`, []string{"B01 Get"}},
			{"IsCurrent alone is still flagged", `package x
import "gno.land/p/nt/avl/v0"
var t = avl.NewTree()
func Get(cur realm) *avl.Tree {
	if !cur.IsCurrent() { panic("stale") }
	return t
}`, []string{"B01 Get"}},
		})
	})
	t.Run("B03 realm-only callbacks", func(t *testing.T) {
		runStatic(t, rules.B03{}, []staticCase{
			{"hands back the caller's realm (tests ExecRlm)", `package x
func ExecRlm(_ int, rlm realm, fn func(_ int, rlm realm)) { fn(0, rlm) }`, nil},
			{"hands over its own cur (tests ExecSwitchRlm)", `package x
func ExecSwitchRlm(cur realm, fn func(_ int, rlm realm)) { fn(0, cur) }`, []string{"B03 ExecSwitchRlm"}},
		})
	})
	t.Run("B08 authentication argument", func(t *testing.T) {
		runStatic(t, rules.B08{}, []staticCase{
			{"loci Set(0, cur, b)", `package x
type S struct{}
func (S) Set(_ int, r realm, b []byte) {}
var store S
func Set(cur realm, b []byte) { store.Set(0, cur, b) }`, nil},
			{"value position is still flagged", `package x
import "gno.land/p/nt/avl/v0"
var t = avl.NewTree()
func Set(cur realm) { t.Set("k", cur.Previous()) }`, []string{"B08 Set"}},
		})
	})
}

// Regressions from checking the mainnet census findings by hand
// (docs/census.md). The shapes are reduced; no realm is named.
func TestCensusFalseAlarms(t *testing.T) {
	t.Run("B05 refusing attached coins", func(t *testing.T) {
		runStatic(t, rules.B05{}, []staticCase{
			{"len(OriginSend()) refusal", `package x
import "chain/runtime/unsafe"
func assertNoCoins(_ int, rlm realm) {
	if rlm.Previous().IsUser() && len(unsafe.OriginSend()) != 0 { panic("attached coins not allowed") }
}`, nil},
			{"IsZero refusal", `package x
import "chain/runtime/unsafe"
func Do(cur realm) {
	if cur.Previous().IsUser() && !unsafe.OriginSend().IsZero() { panic("no coins") }
}`, nil},
			{"a payment read next to a refusal is still flagged", `package x
import "chain/runtime/unsafe"
var credit int64
func Pay(cur realm) {
	if !cur.Previous().IsUser() || len(unsafe.OriginSend()) == 0 { panic("users pay") }
	credit += unsafe.OriginSend().AmountOf("ugnot")
}`, []string{"B05 Pay"}},
		})
	})
	t.Run("B03 internal tree wrapper", func(t *testing.T) {
		runStatic(t, rules.B03{}, []staticCase{
			{"getter returns a clone, trees stay inside", `package x
type Tree struct{ m map[string]any }
func NewTree() *Tree { return &Tree{m: map[string]any{}} }
func (t *Tree) Iterate(fn func(k string, v any) bool) { for k, v := range t.m { if fn(k, v) { return } } }
type Pool struct{ t *Tree }
func (p *Pool) Clone() *Pool { return &Pool{} }
var pools = map[string]*Pool{}
func GetPool(k string) *Pool { return pools[k].Clone() }`, nil},
		})
	})
	t.Run("B03 callback stored in a closure for an upgrade registry", func(t *testing.T) {
		runStatic(t, rules.B03{}, []staticCase{
			{"registered, called later behind the registry's own checks", `package x
type registry struct{}
func (registry) Register(_ int, rlm realm, fn func(_ int, rlm realm, s any) any) {}
var reg registry
func RegisterInitializer(cur realm, init func(_ int, rlm realm, s map[string]int) any) {
	wrapped := func(_ int, rlm realm, s any) any { return init(0, rlm, s.(map[string]int)) }
	reg.Register(0, cur, wrapped)
}`, nil},
		})
	})
}

func TestB11(t *testing.T) {
	runStatic(t, rules.B11{}, []staticCase{
		{"counter in Render", `package x
var views int
func Render(path string) string { views++; return "" }`, []string{"B11 Render"}},
		{"tree Set in Render", `package x
import "gno.land/p/nt/avl/v0"
var seen = avl.NewTree()
func Render(path string) string { seen.Set(path, true); return "" }`, []string{"B11 Render"}},
		{"field of a package var", `package x
type S struct{ n int }
var s S
func Render(path string) string { s.n = 1; return "" }`, []string{"B11 Render"}},
		{"delete in a closure", `package x
var m = map[string]int{}
func Render(path string) string { f := func() { delete(m, path) }; f(); return "" }`, []string{"B11 Render"}},
		{"one finding per Render", `package x
var a, b int
func Render(path string) string { a = 1; b = 2; return "" }`, []string{"B11 Render"}},
		{"locals are fine", `package x
var views int
func Render(path string) string { n := views; n++; var b []string; b = append(b, "x"); return b[0] }`, nil},
		{"shadowed package var", `package x
var views int
func Render(path string) string { views := 0; views++; return "" }`, nil},
		{"reading state is fine", `package x
import "gno.land/p/nt/avl/v0"
var seen = avl.NewTree()
func Render(path string) string { v, _ := seen.Get(path); _ = v; return "" }`, nil},
		{"a crossing function may write", `package x
var views int
func Visit(cur realm) { views++ }
func Render(path string) string { return "" }`, nil},
		{"pure packages are not realms", `package x
var views int
func Render(path string) string { views++; return "" }`, nil},
	})
}

func TestB13(t *testing.T) {
	runStatic(t, rules.B13{}, []staticCase{
		{"heading from the path", `package x
func Render(path string) string { return "# Hello, " + path }`, []string{"B13 Render"}},
		{"segment after split", `package x
import "strings"
func Render(path string) string { parts := strings.Split(path, "/"); name := parts[0]; return "not found: " + name }`, []string{"B13 Render"}},
		{"realmpath query value via Sprintf", `package x
import ("gno.land/p/nt/ufmt/v0"; "gno.land/p/nt/mux/v0/realmpath")
func Render(path string) string { req := realmpath.Parse(path); q := req.Query.Get("q"); return ufmt.Sprintf("results for %s", q) }`, []string{"B13 Render"}},
		{"builder", `package x
import "strings"
func Render(path string) string { var b strings.Builder; b.WriteString("## " + path); return b.String() }`, []string{"B13 Render"}},
		{"accumulated", `package x
func Render(path string) string { out := "# Page\n"; out += path; return out }`, []string{"B13 Render"}},
		{"sanitized", `package x
import "gno.land/p/nt/markdown/sanitize/v0"
func Render(path string) string { return "# Hello, " + sanitize.InlineText(path) }`, nil},
		{"lookup only", `package x
import "gno.land/p/nt/avl/v0"
var names = avl.NewTree()
func Render(path string) string { v, ok := names.Get(path); if !ok { return "not found" }; return v.(string) }`, nil},
		{"numeric verb", `package x
import ("gno.land/p/nt/ufmt/v0"; "strconv")
func Render(path string) string { n, err := strconv.Atoi(path); if err != nil { return "bad" }; return ufmt.Sprintf("page %d", n) }`, nil},
		{"switch on the path", `package x
func Render(path string) string { switch path { case "about": return "# " + path }; return "" }`, nil},
		{"if equal to a literal", `package x
func Render(path string) string { if path == "home" { return "# " + path }; return "" }`, nil},
		{"validated address", `package x
func Render(path string) string { if !address(path).IsValid() { return "bad" }; return "# " + path }`, nil},
		{"helper calls are not followed", `package x
func Render(path string) string { return renderUser(path) }
func renderUser(p string) string { return p }`, nil},
		{"path as a lookup key in a concat", `package x
import "gno.land/p/nt/avl/v0"
var t = avl.NewTree()
func Render(path string) string { v, _ := t.Get("user:" + path); return v.(string) }`, nil},
		{"pure packages are not realms", `package x
func Render(path string) string { return path }`, nil},
	})
}

func TestB14(t *testing.T) {
	join := `package x
import "gno.land/p/nt/avl/v0"
var members = avl.NewTree()
func Join(cur realm) { members.Set(cur.Previous().Address().String(), true) }
`
	runStatic(t, rules.B14{}, []staticCase{
		{"payout walks every member", join + `func Payout(cur realm) { members.Iterate("", "", func(k string, v any) bool { return false }) }`, []string{"B14 Payout"}},
		{"reverse", join + "func Reset(cur realm) { members.ReverseIterate(``, ``, func(k string, v any) bool { return false }) }", []string{"B14 Reset"}},
		{"early stop", join + `func Payout(cur realm) { n := 0; members.Iterate("", "", func(k string, v any) bool { n++; return n >= 10 }) }`, nil},
		{"sub-range", join + `func Payout(cur realm) { members.Iterate("a", "b", func(k string, v any) bool { return false }) }`, nil},
		{"by offset", join + `func Payout(cur realm) { members.IterateByOffset(0, 10, func(k string, v any) bool { return false }) }`, nil},
		{"queries are not transactions", join + `func Render(path string) string { members.Iterate("", "", func(k string, v any) bool { return false }); return "" }`, nil},
		{"growth gated by an admin check", `package x
import "gno.land/p/nt/avl/v0"
var members = avl.NewTree()
var admin address
func Add(cur realm, a address) { if !cur.IsCurrent() { panic("x") }; if cur.Previous().Address() != admin { panic("admin") }; members.Set(a.String(), true) }
func Payout(cur realm) { members.Iterate("", "", func(k string, v any) bool { return false }) }`, nil},
		{"no growth path", `package x
import "gno.land/p/nt/avl/v0"
var members = avl.NewTree()
func Payout(cur realm) { members.Iterate("", "", func(k string, v any) bool { return false }) }`, nil},
	})
}

// False alarms found by scanning the onyx examples with B11, B13 and B14
// (docs/verification.md), each reduced to its shape.
func TestExamplesFalseAlarmsRenderRules(t *testing.T) {
	runStatic(t, rules.B13{}, []staticCase{
		{"closure parameter named like a tainted segment (archive/keystore)", `package x
import ("strings"; "gno.land/p/nt/avl/v0"; "gno.land/p/nt/ufmt/v0")
var data = avl.NewTree()
func Render(p string) string {
	var response string
	args := strings.Split(p, ":")
	switch len(args) {
	case 1:
		data.Iterate("", "", func(key string, value any) bool { response += ufmt.Sprintf("- %s\n", key); return false })
	case 3:
		key := args[2]
		return get(key)
	}
	return response
}
func get(k string) string { return "" }`, nil},
		{"tainted name used only inside a sanitizer in the return (docs/registry)", `package x
import ("strings"; "gno.land/p/nt/markdown/sanitize/v0")
func Render(path string) string {
	parts := strings.SplitN(path, ":", 2)
	name := parts[1]
	return "No service named ` + "`" + `" + sanitize.InlineText(name) + "` + "`" + `"
}`, nil},
		{"value validated by a parser with an error check (demo/math_eval)", `package x
import "gno.land/p/nt/ufmt/v0"
func Render(p string) string {
	expr, err := parse(p)
	if err != nil { return err.Error() }
	return ufmt.Sprintf("%s = %d", p, eval(expr))
}
func parse(s string) (int, error) { return 0, nil }
func eval(int) int { return 0 }`, nil},
	})
	runStatic(t, rules.B14{}, []staticCase{
		{"growth authenticated by a helper (sys/validators)", `package x
import "gno.land/p/nt/avl/v0"
var cache = avl.NewTree()
func Notify(cur realm, op address) { assertCaller(0, cur); cache.Set(op.String(), true) }
func assertCaller(_ int, cur realm) {}
func Check(cur realm) { cache.Iterate("", "", func(k string, v any) bool { return false }) }`, nil},
	})
}
