package rules

import (
	"go/ast"
	"go/token"

	"github.com/bennytimz/bouncer/internal/parse"
)

// B11 finds a realm's Render function writing package state.
//
// Guide: not a numbered section; Render is the realm's read path
// (gnoweb and vm/qrender call it as a query). The review guide's checklist
// treats Render as output only.
//
// Why: a query's writes are thrown away, so state a page view "updates"
// never changes and the page shows numbers that are not true. Worse,
// Render is an ordinary exported function: any realm can call it inside
// its own transaction, and then the write is saved, with no authority
// check at all (verified in corpus/b11/vulnerable/filetests: three calls
// from another realm leave the victim's counter at 3).
//
// Pattern: in a realm package, the top-level func Render, closures inside
// it included, does one of these to state rooted at a package variable
// that no local name shadows:
//   - assigns to it (=, +=, ...), or to a field or element of it;
//   - increments or decrements it;
//   - calls delete() on it;
//   - calls a mutating method on it: Set, Remove, Delete, Append, Push,
//     Insert, Put or Store (avl.Tree.Set, for example).
//
// One finding per Render, at the first write.
//
// Known limits:
//   - Writes made by helpers that Render calls are not followed.
//   - Package variables reached through a local pointer copy are not
//     followed.
type B11 struct{}

func (B11) ID() string { return "B11" }

var renderMutators = map[string]bool{"Set": true, "Remove": true, "Delete": true, "Append": true, "Push": true, "Insert": true, "Put": true, "Store": true}

func (B11) Check(pkg *parse.Package) []Finding {
	if !pkg.IsRealm() {
		return nil
	}
	vars := packageVars(pkg)
	var out []Finding
	for _, f := range pkg.Files {
		for _, d := range f.AST.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv != nil || fd.Name.Name != "Render" || fd.Body == nil {
				continue
			}
			locals := localNames(fd)
			isState := func(e ast.Expr) bool {
				id := rootIdent(e)
				return id != nil && vars[id.Name] && !locals[id.Name]
			}
			var first ast.Node
			what := ""
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if first != nil {
					return false
				}
				switch n := n.(type) {
				case *ast.AssignStmt:
					if n.Tok == token.DEFINE {
						return true
					}
					for _, l := range n.Lhs {
						if isState(l) {
							first, what = n, "assigns to "+rootIdent(l).Name
							return false
						}
					}
				case *ast.IncDecStmt:
					if isState(n.X) {
						first, what = n, "changes "+rootIdent(n.X).Name
						return false
					}
				case *ast.CallExpr:
					if id, ok := n.Fun.(*ast.Ident); ok && id.Name == "delete" && len(n.Args) == 2 && isState(n.Args[0]) {
						first, what = n, "deletes from "+rootIdent(n.Args[0]).Name
						return false
					}
					if sel, ok := n.Fun.(*ast.SelectorExpr); ok && renderMutators[sel.Sel.Name] && isState(sel.X) {
						first, what = n, "calls "+exprString(sel.X)+"."+sel.Sel.Name
						return false
					}
				}
				return true
			})
			if first == nil {
				continue
			}
			pos := at(pkg, first.Pos())
			out = append(out, Finding{
				Rule:     "B11",
				Severity: Medium,
				File:     f.Name,
				Line:     pos.Line,
				Column:   pos.Column,
				Func:     "Render",
				Message:  "Render " + what + ". Page views run Render as a query, which throws the write away, while any realm can call Render inside a transaction and have the write saved with no authority check.",
				Fix:      "Keep Render read-only. Move the write into a crossing function (func F(cur realm, ...)) that checks cur.IsCurrent().",
				Guide:    "Render is a read",
			})
		}
	}
	return out
}
