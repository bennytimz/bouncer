package rules

import (
	"go/ast"

	"github.com/bennytimz/bouncer/internal/parse"
)

// B05 finds IsUser() used as the caller guard of a payment checked with
// OriginSend().
//
// Guide: §5.5 (IsUser() for payment guards), with the detail in
// effective-gno.md "Verifying inbound Coin payments".
//
// Why: IsUser() is true for a direct EOA call (maketx call) and also for a
// user-run ephemeral realm (maketx run, path <domain>/e/<addr>/run). In the
// run case the -send coins land at the run realm, which has the user's own
// address, yet OriginSend() still reports them to every realm in the call. A
// realm that credits OriginSend() after an IsUser() check credits a payment
// it never received. Verified in corpus/b05 (docs/verification.md). The fix
// is cur.Previous().IsUserCall().
//
// Pattern: in one function, a zero-argument .IsUser() call on a realm value,
// and a call to OriginSend() from chain/runtime/unsafe (or legacy std). A
// realm value is X.Previous(), unsafe.PreviousRealm(), unsafe.CurrentRealm(),
// or a local variable assigned from one of those in the same function.
//
// Known limits:
//   - The guard and the OriginSend() read must be in the same function
//     (closures inside it included). A guard in a helper is missed.
//   - IsUser() on a realm value that passed through a field, parameter or
//     another function is missed.
//   - IsUser() without OriginSend() is not flagged: it is not a payment guard.
//   - OriginSend() read only as len(unsafe.OriginSend()) or
//     unsafe.OriginSend().IsZero() is not a payment read: it refuses
//     attached coins, which a run script cannot turn into a credit.
//   - A BankerTypeOriginSend banker is not treated as a payment read: its
//     constructor already requires Previous().IsUserCall().
type B05 struct{}

func (B05) ID() string { return "B05" }

var originSendPkgs = map[string]bool{
	"chain/runtime/unsafe": true,
	"std":                  true, // pre-2026 stdlib layout
}

func (B05) Check(pkg *parse.Package) []Finding {
	var out []Finding
	for _, f := range pkg.Files {
		aliases := map[string]bool{}
		for name, path := range f.Imports {
			if originSendPkgs[path] {
				aliases[name] = true
			}
		}
		if len(aliases) == 0 {
			continue
		}
		pkgCall := func(e ast.Expr, names ...string) bool {
			call, ok := e.(*ast.CallExpr)
			if !ok || len(call.Args) != 0 {
				return false
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return false
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok || !aliases[id.Name] {
				return false
			}
			for _, n := range names {
				if sel.Sel.Name == n {
					return true
				}
			}
			return false
		}

		for _, d := range f.AST.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			// A payment read uses the coins. len(OriginSend()) and
			// OriginSend().IsZero() only check that none were sent (a
			// refusal), which a run script cannot turn into a credit.
			paysByOriginSend := false
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CallExpr:
					if id, ok := x.Fun.(*ast.Ident); ok && id.Name == "len" && len(x.Args) == 1 && pkgCall(x.Args[0], "OriginSend") {
						return false
					}
					if sel, ok := x.Fun.(*ast.SelectorExpr); ok && (sel.Sel.Name == "IsZero" || sel.Sel.Name == "IsEmpty") && pkgCall(sel.X, "OriginSend") {
						return false
					}
					if pkgCall(x, "OriginSend") {
						paysByOriginSend = true
					}
				}
				return !paysByOriginSend
			})
			if !paysByOriginSend {
				continue
			}

			realmVars := map[string]bool{}
			var isRealm func(e ast.Expr) bool
			isRealm = func(e ast.Expr) bool {
				switch x := e.(type) {
				case *ast.ParenExpr:
					return isRealm(x.X)
				case *ast.Ident:
					return realmVars[x.Name]
				case *ast.CallExpr:
					if sel, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Previous" && len(x.Args) == 0 {
						return true
					}
					return pkgCall(x, "PreviousRealm", "CurrentRealm")
				}
				return false
			}
			// Collect prev := cur.Previous() style variables first.
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.AssignStmt:
					if len(n.Lhs) == len(n.Rhs) {
						for i, l := range n.Lhs {
							if id, ok := l.(*ast.Ident); ok && isRealm(n.Rhs[i]) {
								realmVars[id.Name] = true
							}
						}
					}
				case *ast.ValueSpec:
					if len(n.Names) == len(n.Values) {
						for i, id := range n.Names {
							if isRealm(n.Values[i]) {
								realmVars[id.Name] = true
							}
						}
					}
				}
				return true
			})

			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) != 0 {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "IsUser" || !isRealm(sel.X) {
					return true
				}
				pos := at(pkg, sel.Sel.Pos())
				out = append(out, Finding{
					Rule:     "B05",
					Severity: Critical,
					File:     pos.Filename,
					Line:     pos.Line,
					Column:   pos.Column,
					Func:     fn.Name.Name,
					Message:  fn.Name.Name + " guards an OriginSend() payment with IsUser(). IsUser() also accepts a maketx-run realm, which keeps the sent coins while OriginSend() still reports them, so the payment is credited without reaching this realm.",
					Fix:      "Use cur.Previous().IsUserCall() as the guard, paired with the OriginSend() amount check.",
					Guide:    "§5.5",
				})
				return true
			})
		}
	}
	return out
}
