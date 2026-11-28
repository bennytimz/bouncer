package rules

import (
	"go/ast"
	"go/token"

	"github.com/bennytimz/bouncer/internal/parse"
)

// B14 finds a transaction that walks a whole avl tree anyone can grow.
//
// Guide: the Gno contract review guide, §11 (attacker-influenced cost),
// applied to tree iteration; Effective Gno ("Prefer avl.Tree over map")
// for the paginated alternative.
//
// Why: every node visited costs gas. If any caller can add entries and a
// state-changing function visits all of them, the function's cost is set
// by whoever adds the most entries: past the gas limit it can never run
// again, and whatever it guards (a payout, a close, a reset) is stuck.
//
// Pattern: an exported crossing function (first parameter realm) calls
// Iterate("", "", cb) or ReverseIterate("", "", cb) on a package-level
// variable, where cb is a function literal whose every return is the
// literal false (it can never stop early), and another exported crossing
// function that does not authenticate its caller (see callerGated and
// passesRealm) calls
// Set on the same variable. One finding per iteration.
//
// Known limits:
//   - Iteration over a sub-range, by offset, or with any early stop is not
//     flagged, even when the bound is large.
//   - Growth in a function that passes its realm to a helper of its own
//     package is not counted: the helper may authenticate the caller.
//   - Trees reached through struct fields, slices or maps of trees are not
//     followed; nor is growth through helpers.
//   - Render and other queries are not flagged: they cost no transaction
//     gas, though they can still fail for very large trees.
type B14 struct{}

func (B14) ID() string { return "B14" }

func (B14) Check(pkg *parse.Package) []Finding {
	if !pkg.IsRealm() {
		return nil
	}
	vars := packageVars(pkg)

	// Trees an ungated exported crossing function grows.
	grown := map[string]string{} // var -> function that grows it
	for _, f := range pkg.Files {
		for _, d := range f.AST.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv != nil || fd.Body == nil || !fd.Name.IsExported() || !isCrossing(fd.Type) || callerGated(fd) || passesRealm(fd) {
				continue
			}
			locals := localNames(fd)
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				c, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := c.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Set" {
					return true
				}
				if id, ok := sel.X.(*ast.Ident); ok && vars[id.Name] && !locals[id.Name] {
					if _, seen := grown[id.Name]; !seen {
						grown[id.Name] = fd.Name.Name
					}
				}
				return true
			})
		}
	}
	if len(grown) == 0 {
		return nil
	}

	var out []Finding
	for _, f := range pkg.Files {
		for _, d := range f.AST.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv != nil || fd.Body == nil || !fd.Name.IsExported() || !isCrossing(fd.Type) {
				continue
			}
			locals := localNames(fd)
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				c, ok := n.(*ast.CallExpr)
				if !ok || len(c.Args) != 3 {
					return true
				}
				sel, ok := c.Fun.(*ast.SelectorExpr)
				if !ok || (sel.Sel.Name != "Iterate" && sel.Sel.Name != "ReverseIterate") {
					return true
				}
				id, ok := sel.X.(*ast.Ident)
				if !ok || locals[id.Name] || grown[id.Name] == "" {
					return true
				}
				if !emptyString(c.Args[0]) || !emptyString(c.Args[1]) {
					return true
				}
				cb, ok := c.Args[2].(*ast.FuncLit)
				if !ok || canStop(cb) {
					return true
				}
				pos := at(pkg, c.Pos())
				out = append(out, Finding{
					Rule:     "B14",
					Severity: Medium,
					File:     f.Name,
					Line:     pos.Line,
					Column:   pos.Column,
					Func:     funcName(fd),
					Message:  funcName(fd) + " walks every entry of " + id.Name + ", which any caller can grow through " + grown[id.Name] + ". Each entry costs gas, so enough entries make " + funcName(fd) + " fail for good.",
					Fix:      "Bound the work per call: iterate a page at a time (IterateByOffset with a fixed count, or a stored cursor), or keep a running total updated in " + grown[id.Name] + " instead of recomputing it.",
					Guide:    "review §11",
				})
				return true
			})
		}
	}
	return out
}

func emptyString(e ast.Expr) bool {
	lit, ok := e.(*ast.BasicLit)
	return ok && lit.Kind == token.STRING && (lit.Value == `""` || lit.Value == "``")
}

// passesRealm reports whether fn hands its realm parameter to a function
// of its own package (assertAdmin(cur), checkCaller(0, cur)): such a
// helper may authenticate the caller, so growth there is not counted.
func passesRealm(fn *ast.FuncDecl) bool {
	realms := realmParams(fn)
	found := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if id, ok := c.Fun.(*ast.Ident); !ok || id.Name == "cross" {
			return true // methods, other packages' functions, cross(cur)
		}
		for _, a := range c.Args {
			if id, ok := a.(*ast.Ident); ok && realms[id.Name] {
				found = true
			}
		}
		return !found
	})
	return found
}

// canStop reports whether the callback may return something other than
// the literal false (ignoring returns in nested function literals).
func canStop(cb *ast.FuncLit) bool {
	stop := false
	inspectNoClosures(cb.Body, func(n ast.Node) bool {
		r, ok := n.(*ast.ReturnStmt)
		if !ok {
			return true
		}
		if len(r.Results) != 1 {
			stop = true
			return false
		}
		if id, ok := r.Results[0].(*ast.Ident); !ok || id.Name != "false" {
			stop = true
		}
		return true
	})
	return stop
}
