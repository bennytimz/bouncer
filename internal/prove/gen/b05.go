package gen

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	"github.com/bennytimz/bouncer/internal/parse"
)

// B05 generates MsgRun payment-bypass tests (guide §5.5).
//
// The attempt is a _test.gno inside a copy of the target. It makes the
// caller a user-run ephemeral realm (gno.land/e/<addr>/run, whose address
// is the attacker's own, as for 'gnokey maketx run'), sets OriginSend to a
// payment without crediting the target, and calls the guarded function.
// The attempt records the target's own coin balance before and after, so
// the prover can check that the payment never arrived.
//
// Amounts tried, in order: package constants with positive integer values
// that the function references, positive integer literals in the function,
// then 1000000. Other parameters take source-derived candidates. One
// attempt per combination, each first with an honest-user setup (see
// Setup) and then without; the prover caps the count.
//
// Limits:
//   - The guarded function must be top-level with first parameter
//     `cur realm`, and other parameters of basic types.
//   - The denom is the first string literal passed to AmountOf in the
//     function, else "ugnot".
//   - Evidence needs func Render(string) string.
type B05 struct{}

func (B05) Rule() string { return "B05" }

const maxAmounts = 3

func (B05) Attempts(tg Target) ([]Attempt, error) {
	if !hasRender(tg.Pkg) {
		return nil, errNoRender
	}
	fn, _ := funcDecl(tg.Pkg, tg.Finding.Func)
	if fn == nil {
		return nil, fmt.Errorf("%s is not a top-level function; only those are generated", tg.Finding.Func)
	}
	ps := params(fn.Type.Params)
	if len(ps) == 0 || !isIdent(ps[0], "realm") {
		return nil, fmt.Errorf("%s does not take cur realm first, so it cannot be called as a crossing function", fn.Name.Name)
	}
	var argLists [][]string
	for _, p := range ps[1:] {
		bt := basicType(p)
		if bt == "" {
			return nil, fmt.Errorf("%s takes a %s argument; only basic types are generated", fn.Name.Name, typeString(p))
		}
		if bt == "address" {
			argLists = append(argLists, []string{"attacker"})
			continue
		}
		argLists = append(argLists, lookupCandidates(tg.Pkg, bt))
	}
	denom := denomOf(fn)
	amounts := amountCandidates(tg.Pkg, fn)

	type base struct {
		args []string
		amt  int64
	}
	var bases []base
	for _, args := range product(argLists) {
		for _, amt := range amounts {
			bases = append(bases, base{args, amt})
		}
	}
	n := 0
	return withSetups(setupCandidates(tg.Pkg), len(bases), func(i int, su *Setup) Attempt {
		n++
		bs := bases[i]
		call := fn.Name.Name + "(" + strings.Join(append([]string{"cross(cur)"}, bs.args...), ", ") + ")"
		a := Attempt{
			Shape:      Test,
			FileName:   fmt.Sprintf("bouncer_b05_%d_test.gno", n),
			Source:     b05Source(tg, fn.Name.Name, bs.args, denom, bs.amt, su),
			Attack:     fmt.Sprintf("maketx-run caller claims %d%s via OriginSend, then calls %s", bs.amt, denom, call),
			SentAmount: bs.amt,
			Denom:      denom,
		}
		if su != nil {
			a.Setup = su.Desc()
			a.Attack = a.Setup + "; then a " + a.Attack
		}
		return a
	}), nil
}

func denomOf(fn *ast.FuncDecl) string {
	denom := ""
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || denom != "" || len(call.Args) != 1 {
			return denom == ""
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "AmountOf" {
			return true
		}
		if lit, ok := call.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
			if s, err := strconv.Unquote(lit.Value); err == nil {
				denom = s
			}
		}
		return true
	})
	if denom == "" {
		return "ugnot"
	}
	return denom
}

func amountCandidates(pkg *parse.Package, fn *ast.FuncDecl) []int64 {
	consts := intConsts(pkg)
	seen := map[int64]bool{}
	var out []int64
	add := func(v int64) {
		if v > 0 && !seen[v] && len(out) < maxAmounts {
			seen[v] = true
			out = append(out, v)
		}
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if v, ok := consts[id.Name]; ok {
				add(v)
			}
		}
		return true
	})
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		// Integer arguments of strconv calls are bases and bit sizes,
		// not amounts.
		if call, ok := n.(*ast.CallExpr); ok {
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && isIdent(sel.X, "strconv") {
				return false
			}
		}
		if e, ok := n.(ast.Expr); ok {
			if v, ok := intLit(e); ok {
				add(v)
			}
		}
		return true
	})
	add(1000000)
	return out
}

// product returns every combination of one element from each list.
func product(lists [][]string) [][]string {
	out := [][]string{{}}
	for _, l := range lists {
		var next [][]string
		for _, prefix := range out {
			for _, v := range l {
				next = append(next, append(append([]string{}, prefix...), v))
			}
		}
		out = next
	}
	return out
}

func b05Source(tg Target, fnName string, args []string, denom string, amount int64, su *Setup) string {
	mk := tg.Markers
	var b strings.Builder
	fmt.Fprintf(&b, "package %s\n\n", tg.Pkg.Name)
	fmt.Fprintf(&b, "// Generated by bouncer prove for %s at %s:%d.\n", tg.Finding.Rule, tg.Finding.File, tg.Finding.Line)
	b.WriteString("// Attack: a maketx-run caller (ephemeral /e/<addr>/run realm, which keeps\n")
	b.WriteString("// its own -send coins) claims a payment via OriginSend that never reaches\n")
	fmt.Fprintf(&b, "// this realm, then calls %s.\n\n", fnName)
	b.WriteString(joinLines(
		`import (`,
		`	bouncerchain "chain"`,
		`	bouncerbanker "chain/banker"`,
		`	bouncerruntime "chain/runtime"`,
		`	bouncertesting "testing"`,
		`)`))
	b.WriteString("\nfunc TestBouncerB05Exploit(cur realm, t *bouncertesting.T) {\n")
	fmt.Fprintf(&b, "\tself := bouncerchain.PackageAddress(%q)\n", tg.Pkg.Path)
	fmt.Fprintf(&b, "\tattacker := bouncerchain.PackageAddress(%q)\n", AttackerPkgPath)
	b.WriteString("\tbank := bouncerbanker.NewReadonlyBanker()\n")
	if su != nil {
		b.WriteString(su.code("\t", "", tg.Pkg.Path, ""))
	}
	b.WriteString(mk.renderSnapshot("\t", `Render("")`, TagBeginBefore, TagEndBefore))
	fmt.Fprintf(&b, "\tprintln(%q, bank.GetCoins(self).AmountOf(%q))\n", mk.Tag(TagObs)+" realm_balance_before", denom)
	b.WriteString("\tbouncertesting.SetRealm(bouncerruntime.NewRealm(attacker, \"gno.land/e/\"+attacker.String()+\"/run\"))\n")
	fmt.Fprintf(&b, "\tbouncertesting.SetOriginSend(bouncerchain.Coins{bouncerchain.NewCoin(%q, %d)})\n", denom, amount)
	fmt.Fprintf(&b, "\t%s(%s)\n", fnName, strings.Join(append([]string{"cross(cur)"}, args...), ", "))
	fmt.Fprintf(&b, "\tprintln(%q)\n", mk.Tag(TagCalled))
	b.WriteString(mk.renderSnapshot("\t", `Render("")`, TagBeginAfter, TagEndAfter))
	fmt.Fprintf(&b, "\tprintln(%q, bank.GetCoins(self).AmountOf(%q))\n", mk.Tag(TagObs)+" realm_balance_after", denom)
	b.WriteString("}\n")
	return b.String()
}
