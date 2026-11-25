package rules

import (
	"go/ast"

	"github.com/bennytimz/bouncer/internal/parse"
)

// B04 finds unsafe.PreviousRealm() called inside a crossing function.
//
// Guide: §5.8 (unsafe.PreviousRealm() alongside a cur realm parameter).
//
// Why: a crossing function receives cur, a capability for exactly this
// frame. cur.Previous() under a cur.IsCurrent() guard is the verified
// caller; unsafe.PreviousRealm() skips that frame check.
//
// Pattern: a call to PreviousRealm() from chain/runtime/unsafe (or the
// pre-2026 std) inside a function whose first parameter has type realm,
// closures inside it included. One finding per call.
//
// Known limits:
//   - A call in a helper the crossing function calls is not flagged: the
//     helper may be meant for non-crossing callers.
//   - The guide calls any unsafe import in a realm with crossing functions
//     a red flag; Bouncer does not flag the import itself, because
//     unsafe.OriginSend() (payments) lives in the same package.
type B04 struct{}

func (B04) ID() string { return "B04" }

func (B04) Check(pkg *parse.Package) []Finding {
	var out []Finding
	for _, f := range pkg.Files {
		aliases := unsafeAliases(f)
		if len(aliases) == 0 {
			continue
		}
		for _, d := range f.AST.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil || !isCrossing(fd.Type) {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) != 0 || !pkgFunc(call.Fun, aliases, "PreviousRealm") {
					return true
				}
				pos := at(pkg, call.Pos())
				out = append(out, Finding{
					Rule:     "B04",
					Severity: Medium,
					File:     f.Name,
					Line:     pos.Line,
					Column:   pos.Column,
					Func:     funcName(fd),
					Message:  funcName(fd) + " is a crossing function but reads its caller from unsafe.PreviousRealm(), which skips the frame check that cur.IsCurrent() gives cur.Previous().",
					Fix:      "Check cur.IsCurrent(), then take the caller from cur.Previous().",
					Guide:    "§5.8",
				})
				return true
			})
		}
	}
	return out
}

// unsafeAliases returns the file's local names for chain/runtime/unsafe
// and the legacy std package.
func unsafeAliases(f *parse.File) map[string]bool {
	out := map[string]bool{}
	for name, path := range f.Imports {
		if path == "chain/runtime/unsafe" || path == "std" {
			out[name] = true
		}
	}
	return out
}

// isCrossing reports whether ft's first parameter has type realm.
func isCrossing(ft *ast.FuncType) bool {
	ps := ft.Params.List
	if len(ps) == 0 {
		return false
	}
	id, ok := ps[0].Type.(*ast.Ident)
	return ok && id.Name == "realm"
}

// pkgFunc reports whether e is pkg.name for one of the package aliases.
func pkgFunc(e ast.Expr, aliases map[string]bool, names ...string) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	x, ok := sel.X.(*ast.Ident)
	if !ok || !aliases[x.Name] {
		return false
	}
	for _, n := range names {
		if sel.Sel.Name == n {
			return true
		}
	}
	return false
}
