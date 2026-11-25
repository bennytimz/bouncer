package rules

import (
	"go/ast"
	"go/token"

	"github.com/bennytimz/bouncer/internal/parse"
)

// B08 finds a realm value stored in package state.
//
// Guide: §5.7 (stored realm-typed values).
//
// Why: realm values are ephemeral and tied to a call frame. Storing one in
// a package variable, a struct field or a map panics at attachment or at
// transaction finalize ("cannot persist realm value"), so the function
// that stores it can never succeed.
//
// Pattern: inside a function, a realm value is written into state rooted
// at a package-level variable:
//   - assigned to it, or to a field or element of it;
//   - appended to it, or put inside a composite literal that is;
//   - passed as the last argument (the stored value) to its Set, Put,
//     Append, Push, Insert or Store method (for example an avl.Tree). A
//     realm in another position is taken to be an authentication argument,
//     the usual Gno idiom (store.Set(0, cur, b)), and is not flagged.
//
// A realm value is a parameter of type realm, a local assigned from one,
// X.Previous() of a realm value, or unsafe.PreviousRealm() /
// unsafe.CurrentRealm(). A realm value used as a method receiver, such as
// cur.Previous().Address(), is not a stored value.
//
// Known limits:
//   - Realm values that pass through another function, a struct field or
//     a closure capture are not followed.
//   - Package variables declared with type realm but never assigned are
//     not flagged.
type B08 struct{}

func (B08) ID() string { return "B08" }

var storeMethods = map[string]bool{"Set": true, "Put": true, "Append": true, "Push": true, "Insert": true, "Store": true}

func (B08) Check(pkg *parse.Package) []Finding {
	vars := packageVars(pkg)
	var out []Finding
	for _, f := range pkg.Files {
		aliases := unsafeAliases(f)
		for _, d := range f.AST.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			realms := realmParams(fd)
			isRealm := func(e ast.Expr) bool { return isRealmValue(e, realms, aliases) }
			// stateRoot reports whether e is rooted at a package variable
			// that is not shadowed at e.
			stateRoot := func(e ast.Expr) bool {
				id := rootIdent(e)
				return id != nil && vars[id.Name] && !shadowed(fd.Body, id) && !realms[id.Name]
			}
			report := func(pos token.Pos, how string) {
				p := at(pkg, pos)
				out = append(out, Finding{
					Rule:     "B08",
					Severity: Medium,
					File:     f.Name,
					Line:     p.Line,
					Column:   p.Column,
					Func:     funcName(fd),
					Message:  funcName(fd) + " " + how + ". Realm values cannot be persisted: the transaction panics, so this function always fails.",
					Fix:      "Store the realm's Address() or PkgPath() instead.",
					Guide:    "§5.7",
				})
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.AssignStmt:
					for i, l := range x.Lhs {
						if i >= len(x.Rhs) {
							break
						}
						r := x.Rhs[i]
						if x.Tok == token.DEFINE {
							// A local holding a realm value is itself one.
							if id, ok := l.(*ast.Ident); ok && isRealm(r) {
								realms[id.Name] = true
							}
							continue
						}
						if stateRoot(l) && holdsRealm(r, isRealm) {
							report(x.Pos(), "stores a realm value in package state ("+exprString(l)+")")
						}
					}
				case *ast.CallExpr:
					sel, ok := x.Fun.(*ast.SelectorExpr)
					if !ok || !storeMethods[sel.Sel.Name] || !stateRoot(sel.X) {
						return true
					}
					// Only the last argument is the stored value (Set(key,
					// value), Append(value)); a realm elsewhere is an
					// authentication argument, as in loci's Set(0, cur, b).
					if n := len(x.Args); n > 0 && holdsRealm(x.Args[n-1], isRealm) {
						report(x.Pos(), "stores a realm value in package state ("+exprString(sel.X)+"."+sel.Sel.Name+")")
					}
				}
				return true
			})
		}
	}
	return out
}

// realmParams returns the names of parameters of type realm in fd and in
// the function literals inside it.
func realmParams(fd *ast.FuncDecl) map[string]bool {
	out := map[string]bool{}
	add := func(ft *ast.FuncType) {
		for _, p := range ft.Params.List {
			if id, ok := p.Type.(*ast.Ident); ok && id.Name == "realm" {
				for _, n := range p.Names {
					out[n.Name] = true
				}
			}
		}
	}
	add(fd.Type)
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if fl, ok := n.(*ast.FuncLit); ok {
			add(fl.Type)
		}
		return true
	})
	return out
}

// isRealmValue reports whether e evaluates to a realm value.
func isRealmValue(e ast.Expr, realms, aliases map[string]bool) bool {
	switch x := e.(type) {
	case *ast.ParenExpr:
		return isRealmValue(x.X, realms, aliases)
	case *ast.Ident:
		return realms[x.Name]
	case *ast.CallExpr:
		if len(x.Args) != 0 {
			return false
		}
		if pkgFunc(x.Fun, aliases, "PreviousRealm", "CurrentRealm") {
			return true
		}
		if sel, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Previous" {
			return isRealmValue(sel.X, realms, aliases)
		}
	}
	return false
}

// holdsRealm reports whether storing e stores a realm value: e is one, or
// a composite literal, append or address-of that directly contains one.
func holdsRealm(e ast.Expr, isRealm func(ast.Expr) bool) bool {
	if isRealm(e) {
		return true
	}
	switch x := e.(type) {
	case *ast.ParenExpr:
		return holdsRealm(x.X, isRealm)
	case *ast.UnaryExpr:
		return x.Op == token.AND && holdsRealm(x.X, isRealm)
	case *ast.CompositeLit:
		for _, el := range x.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				el = kv.Value
			}
			if holdsRealm(el, isRealm) {
				return true
			}
		}
	case *ast.CallExpr:
		if id, ok := x.Fun.(*ast.Ident); ok && id.Name == "append" {
			for _, a := range x.Args[1:] {
				if holdsRealm(a, isRealm) {
					return true
				}
			}
		}
	}
	return false
}
