// Package rules holds Bouncer's static rules. Each rule lives in its own file
// (b01.go, b05.go, ...) with a doc comment giving the security guide section,
// the pattern it matches and its known limits.
//
// Rules are syntax-level: there is no type checker. When a rule can't be sure
// a pattern is exploitable it does not flag it. A missed warning hurts less
// than noise.
package rules

import (
	"go/ast"
	"go/token"
	"sort"
	"strings"

	"github.com/bennytimz/bouncer/internal/parse"
)

// Severity levels, as used in scoring.
const (
	Critical = "critical"
	High     = "high"
	Medium   = "medium"
)

// Finding is one rule match.
type Finding struct {
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	// Func is the enclosing function's name.
	Func    string `json:"func"`
	Message string `json:"message"`
	Fix     string `json:"fix"`
	// Guide is the section of the Gno security guide the rule enforces.
	Guide string `json:"guide"`
	// Suppressed is the author's reason from a //bouncer:ignore comment
	// on the finding's line or the line above. A suppressed finding is
	// still reported, proved, scored and shown: it records what the author
	// says, it does not resolve anything.
	Suppressed string `json:"suppressed,omitempty"`
}

// Rule checks one package.
type Rule interface {
	ID() string
	Check(pkg *parse.Package) []Finding
}

// All returns every rule, in ID order.
func All() []Rule {
	return []Rule{B01{}, B03{}, B04{}, B05{}, B08{}, B10{}, B11{}, B13{}, B14{}}
}

// Run applies rules to pkg and returns the findings sorted by file, line,
// column, then rule, so the same source always gives the same output.
func Run(pkg *parse.Package, rs []Rule) []Finding {
	out := []Finding{}
	for _, r := range rs {
		out = append(out, r.Check(pkg)...)
	}
	markSuppressed(pkg, out)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Column != b.Column {
			return a.Column < b.Column
		}
		return a.Rule < b.Rule
	})
	return out
}

// markSuppressed sets Suppressed on findings that an author comment
// "//bouncer:ignore <RULE> <reason>" covers: the comment sits on the
// finding's line or on the line above it, names the finding's rule, and
// gives a reason. A comment without a reason suppresses nothing.
func markSuppressed(pkg *parse.Package, fs []Finding) {
	type key struct {
		file string
		line int
		rule string
	}
	reasons := map[key]string{}
	for _, f := range pkg.Files {
		for _, cg := range f.AST.Comments {
			for _, c := range cg.List {
				rule, reason, ok := ParseIgnore(c.Text)
				if !ok {
					continue
				}
				line := pkg.Fset.Position(c.Pos()).Line
				reasons[key{f.Name, line, rule}] = reason
				if _, taken := reasons[key{f.Name, line + 1, rule}]; !taken {
					reasons[key{f.Name, line + 1, rule}] = reason
				}
			}
		}
	}
	for i := range fs {
		if r, ok := reasons[key{fs[i].File, fs[i].Line, fs[i].Rule}]; ok {
			fs[i].Suppressed = r
		}
	}
}

// ParseIgnore reads a "//bouncer:ignore B13 reason" comment (a space
// after // is allowed). It returns the rule ID and the reason, and false
// if the comment is not one or gives no reason.
func ParseIgnore(comment string) (rule, reason string, ok bool) {
	t := strings.TrimSpace(strings.TrimPrefix(comment, "//"))
	rest, found := strings.CutPrefix(t, "bouncer:ignore ")
	if !found {
		return "", "", false
	}
	rule, reason, _ = strings.Cut(strings.TrimSpace(rest), " ")
	reason = strings.TrimSpace(reason)
	if len(rule) != 3 || rule[0] != 'B' || reason == "" {
		return "", "", false
	}
	return rule, reason, true
}

func at(pkg *parse.Package, pos token.Pos) token.Position {
	return pkg.Fset.Position(pos)
}

// packageVars returns the names of package-level variables.
func packageVars(pkg *parse.Package) map[string]bool {
	vars := map[string]bool{}
	for _, f := range pkg.Files {
		for _, d := range f.AST.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				continue
			}
			for _, s := range gd.Specs {
				for _, n := range s.(*ast.ValueSpec).Names {
					if n.Name != "_" {
						vars[n.Name] = true
					}
				}
			}
		}
	}
	return vars
}

// localNames returns every name declared anywhere in fn: parameters,
// results, receivers, and :=, var and range declarations in the body,
// including inside closures. Rules treat any of these as shadowing a
// package variable for the whole function. That is coarser than Go's
// scoping, but it only ever suppresses findings, never invents them.
func localNames(fn *ast.FuncDecl) map[string]bool {
	names := map[string]bool{}
	addFields := func(fl *ast.FieldList) {
		if fl == nil {
			return
		}
		for _, f := range fl.List {
			for _, n := range f.Names {
				names[n.Name] = true
			}
		}
	}
	addFields(fn.Recv)
	addFields(fn.Type.Params)
	addFields(fn.Type.Results)
	if fn.Body == nil {
		return names
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if n.Tok == token.DEFINE {
				for _, l := range n.Lhs {
					if id, ok := l.(*ast.Ident); ok {
						names[id.Name] = true
					}
				}
			}
		case *ast.ValueSpec:
			for _, id := range n.Names {
				names[id.Name] = true
			}
		case *ast.RangeStmt:
			if n.Tok == token.DEFINE {
				for _, e := range []ast.Expr{n.Key, n.Value} {
					if id, ok := e.(*ast.Ident); ok {
						names[id.Name] = true
					}
				}
			}
		case *ast.FuncLit:
			addFields(n.Type.Params)
			addFields(n.Type.Results)
		}
		return true
	})
	return names
}

// rootIdent returns the identifier an expression is rooted at, looking
// through &, *, parentheses, field selection, indexing and slicing:
// &x.a[i].b is rooted at x. It returns nil for anything else, such as a
// call or a composite literal (fresh values).
func rootIdent(e ast.Expr) *ast.Ident {
	for {
		switch x := e.(type) {
		case *ast.Ident:
			return x
		case *ast.ParenExpr:
			e = x.X
		case *ast.UnaryExpr:
			if x.Op != token.AND {
				return nil
			}
			e = x.X
		case *ast.StarExpr:
			e = x.X
		case *ast.SelectorExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.SliceExpr:
			e = x.X
		default:
			return nil
		}
	}
}

// inspectNoClosures walks n but does not descend into function literals.
func inspectNoClosures(n ast.Node, f func(ast.Node) bool) {
	ast.Inspect(n, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		return f(n)
	})
}

func exprString(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.StarExpr:
		return "*" + exprString(x.X)
	case *ast.SelectorExpr:
		return exprString(x.X) + "." + x.Sel.Name
	case *ast.ArrayType:
		return "[]" + exprString(x.Elt)
	case *ast.MapType:
		return "map[" + exprString(x.Key) + "]" + exprString(x.Value)
	case *ast.ParenExpr:
		return "(" + exprString(x.X) + ")"
	}
	return "?"
}
