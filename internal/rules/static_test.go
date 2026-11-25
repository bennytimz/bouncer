package rules_test

import (
	"reflect"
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
			got := scanRule(t, "gno.land/r/demo/x", c.src, r)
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
