package rules

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"

	"github.com/bennytimz/bouncer/internal/parse"
)

// B13 finds Render writing text from the URL path into its Markdown
// output without escaping it.
//
// Guide: the Gno contract review guide, §10 (unsanitized user input in
// Render), and its checklist line "Render sanitizes path segments, keys,
// and user-supplied values before writing to output".
//
// Why: Render's path is whatever follows the realm's path in a URL, so
// anyone can craft a link to the realm's own page that writes their own
// headings, links or images into it (a fake "send funds here" notice on a
// trusted realm), or breaks its tables.
//
// Pattern: in a realm package, the top-level func Render(path string). A
// value is tainted when it is the path parameter, or is computed from a
// tainted value only by indexing, slicing, field access, string(...),
// realmpath.Parse, a .Get(...) method call (req.Query.Get) or one of
// strings.TrimPrefix, TrimSuffix, TrimSpace, Trim, TrimLeft, TrimRight,
// Split, SplitN, Fields, ToLower, ToUpper, Title, Join, Cut; ranging over
// a tainted value taints the loop variables. A tainted value is flagged
// where it is written to the output directly: an operand of a + chain, or
// an argument of ufmt/fmt.Sprintf (except for a %d verb), that is
//   - returned, or
//   - passed to WriteString, Write, Fprintf or Fprint, or
//   - added (+=) to a variable that Render returns.
//
// Any other call around the value (sanitize.InlineText, strconv.Quote,
// strconv.Atoi, a lookup helper, ...) ends the taint: Bouncer cannot tell
// whether it escapes, so it does not flag. A write inside a switch case on
// the tainted value, or inside if v == "literal", is a known literal and
// is not flagged; nor is a value checked with .IsValid() anywhere in
// Render (an address). One finding per Render, at the first write.
//
// Known limits:
//   - Stored user input (names, notes) written by Render is not followed;
//     only the path is.
//   - Router handlers (mux) that receive the path in a request object are
//     not followed.
type B13 struct{}

func (B13) ID() string { return "B13" }

var taintFuncs = map[string]bool{"TrimPrefix": true, "TrimSuffix": true, "TrimSpace": true, "Trim": true, "TrimLeft": true, "TrimRight": true, "Split": true, "SplitN": true, "Fields": true, "ToLower": true, "ToUpper": true, "Title": true, "Join": true, "Cut": true}

func (B13) Check(pkg *parse.Package) []Finding {
	if !pkg.IsRealm() {
		return nil
	}
	var out []Finding
	for _, f := range pkg.Files {
		strs := map[string]bool{}
		fmts := map[string]bool{}
		rpaths := map[string]bool{}
		for name, path := range f.Imports {
			switch {
			case path == "strings":
				strs[name] = true
			case path == "fmt" || strings.HasSuffix(path, "/ufmt") || strings.Contains(path, "/ufmt/"):
				fmts[name] = true
			case strings.HasSuffix(path, "/realmpath") || strings.Contains(path, "/realmpath/"):
				rpaths[name] = true
			}
		}
		for _, d := range f.AST.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv != nil || fd.Name.Name != "Render" || fd.Body == nil {
				continue
			}
			ps := fd.Type.Params.List
			if len(ps) != 1 || len(ps[0].Names) != 1 || ps[0].Names[0].Name == "_" {
				continue
			}
			if f := b13Check(f, fd.Name.Pos(), strs, fmts, rpaths); f != nil {
				out = append(out, *f)
			}
		}
	}
	return out
}

// b13Check re-parses f with object resolution, so that taint follows
// declarations rather than names (a closure parameter named like a
// tainted variable is a different variable).
func b13Check(f *parse.File, _ token.Pos, strs, fmts, rpaths map[string]bool) *Finding {
	fset := token.NewFileSet()
	af, err := parser.ParseFile(fset, f.Name, f.Src, 0)
	if err != nil {
		return nil
	}
	var fd *ast.FuncDecl
	for _, d := range af.Decls {
		if x, ok := d.(*ast.FuncDecl); ok && x.Recv == nil && x.Name.Name == "Render" && x.Body != nil {
			fd = x
		}
	}
	if fd == nil {
		return nil
	}
	pid := fd.Type.Params.List[0].Names[0]
	if pid.Obj == nil {
		return nil
	}
	tainted := map[*ast.Object]bool{pid.Obj: true}
	obj := func(e ast.Expr) *ast.Object {
		if id, ok := e.(*ast.Ident); ok {
			return id.Obj
		}
		return nil
	}

	// isTainted reports whether e is computed from a tainted name only by
	// the taint-preserving steps in the doc comment.
	var isTainted func(e ast.Expr) bool
	isTainted = func(e ast.Expr) bool {
		switch x := e.(type) {
		case *ast.Ident:
			return x.Obj != nil && tainted[x.Obj]
		case *ast.ParenExpr:
			return isTainted(x.X)
		case *ast.IndexExpr:
			return isTainted(x.X)
		case *ast.SliceExpr:
			return isTainted(x.X)
		case *ast.SelectorExpr:
			return isTainted(x.X)
		case *ast.BinaryExpr:
			return x.Op == token.ADD && (isTainted(x.X) || isTainted(x.Y))
		case *ast.CallExpr:
			if id, ok := x.Fun.(*ast.Ident); ok && id.Name == "string" && len(x.Args) == 1 {
				return isTainted(x.Args[0])
			}
			sel, ok := x.Fun.(*ast.SelectorExpr)
			if !ok {
				return false
			}
			if pk, ok := sel.X.(*ast.Ident); ok && (strs[pk.Name] && taintFuncs[sel.Sel.Name] || rpaths[pk.Name] && sel.Sel.Name == "Parse") {
				for _, a := range x.Args {
					if isTainted(a) {
						return true
					}
				}
				return false
			}
			return sel.Sel.Name == "Get" && isTainted(sel.X)
		}
		return false
	}

	// Propagate taint through assignments and ranges until nothing changes.
	for changed := true; changed; {
		changed = false
		mark := func(e ast.Expr) {
			if o := obj(e); o != nil && !tainted[o] {
				tainted[o] = true
				changed = true
			}
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				if len(n.Rhs) == 1 && len(n.Lhs) > 1 { // a, b := f(x) / strings.Cut
					if isTainted(n.Rhs[0]) {
						for _, l := range n.Lhs {
							mark(l)
						}
					}
					return true
				}
				for i, r := range n.Rhs {
					if i < len(n.Lhs) && isTainted(r) {
						mark(n.Lhs[i])
					}
				}
			case *ast.ValueSpec:
				for i, v := range n.Values {
					if i < len(n.Names) && isTainted(v) {
						mark(n.Names[i])
					}
				}
			case *ast.RangeStmt:
				if isTainted(n.X) {
					if n.Key != nil {
						mark(n.Key)
					}
					if n.Value != nil {
						mark(n.Value)
					}
				}
			}
			return true
		})
	}

	// Values checked with .IsValid() (addresses) are safe everywhere.
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if sel, ok := c.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "IsValid" {
				x := sel.X
				if conv, ok := x.(*ast.CallExpr); ok && len(conv.Args) == 1 {
					x = conv.Args[0]
				}
				if id := rootIdent(x); id != nil && id.Obj != nil {
					delete(tainted, id.Obj)
				}
			}
		}
		return true
	})

	// A value passed to a call whose error Render checks (n, err :=
	// strconv.Atoi(v); if err != nil ...) was validated by that parser.
	checksErr := false
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if be, ok := n.(*ast.BinaryExpr); ok && be.Op == token.NEQ {
			if id, ok := be.X.(*ast.Ident); ok && id.Name == "err" {
				checksErr = true
			}
		}
		return true
	})
	if checksErr {
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			as, ok := n.(*ast.AssignStmt)
			if !ok || len(as.Lhs) < 2 || len(as.Rhs) != 1 {
				return true
			}
			if id, ok := as.Lhs[len(as.Lhs)-1].(*ast.Ident); !ok || id.Name != "err" {
				return true
			}
			if c, ok := as.Rhs[0].(*ast.CallExpr); ok {
				for _, a := range c.Args {
					if o := obj(a); o != nil {
						delete(tainted, o)
					}
				}
			}
			return true
		})
	}

	// Variables Render returns: an identifier returned directly or in a +
	// chain, or b for b.String().
	outVars := map[*ast.Object]bool{}
	var collect func(e ast.Expr)
	collect = func(e ast.Expr) {
		switch x := e.(type) {
		case *ast.Ident:
			if x.Obj != nil {
				outVars[x.Obj] = true
			}
		case *ast.ParenExpr:
			collect(x.X)
		case *ast.BinaryExpr:
			if x.Op == token.ADD {
				collect(x.X)
				collect(x.Y)
			}
		case *ast.CallExpr:
			if sel, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "String" && len(x.Args) == 0 {
				collect(sel.X)
			}
		}
	}
	inspectNoClosures(fd.Body, func(n ast.Node) bool {
		if r, ok := n.(*ast.ReturnStmt); ok {
			for _, e := range r.Results {
				collect(e)
			}
		}
		return true
	})

	// direct returns the first tainted value written straight into e: e
	// itself, a + operand, or a Sprintf argument (not under %d).
	var direct func(e ast.Expr) ast.Expr
	direct = func(e ast.Expr) ast.Expr {
		switch x := e.(type) {
		case *ast.ParenExpr:
			return direct(x.X)
		case *ast.BinaryExpr:
			if x.Op != token.ADD {
				return nil
			}
			if d := direct(x.X); d != nil {
				return d
			}
			return direct(x.Y)
		case *ast.CallExpr:
			sel, ok := x.Fun.(*ast.SelectorExpr)
			if !ok {
				break
			}
			pk, ok := sel.X.(*ast.Ident)
			if !ok || !fmts[pk.Name] || (sel.Sel.Name != "Sprintf" && sel.Sel.Name != "Sprint" && sel.Sel.Name != "Sprintln") {
				break
			}
			args := x.Args
			var verbs []byte
			if sel.Sel.Name == "Sprintf" && len(args) > 0 {
				verbs = formatVerbs(args[0])
				args = args[1:]
			}
			for i, a := range args {
				if i < len(verbs) && verbs[i] == 'd' {
					continue
				}
				if d := direct(a); d != nil {
					return d
				}
			}
			return nil
		}
		if isTainted(e) {
			if _, ok := e.(*ast.CallExpr); ok {
				return nil // realmpath.Parse(path) itself is not text
			}
			return e
		}
		return nil
	}

	var hit ast.Expr
	var walk func(n ast.Node, literal map[*ast.Object]bool)
	check := func(e ast.Expr, literal map[*ast.Object]bool) {
		if hit != nil {
			return
		}
		if d := direct(e); d != nil {
			if id := rootIdent(d); id != nil && id.Obj != nil && literal[id.Obj] {
				return
			}
			hit = d
		}
	}
	walk = func(n ast.Node, literal map[*ast.Object]bool) {
		ast.Inspect(n, func(n ast.Node) bool {
			if hit != nil {
				return false
			}
			switch n := n.(type) {
			case *ast.SwitchStmt:
				if n.Init != nil {
					walk(n.Init, literal)
				}
				id, ok := n.Tag.(*ast.Ident)
				if !ok || id.Obj == nil || !tainted[id.Obj] {
					return true
				}
				inner := copyWith(literal, id.Obj)
				for _, c := range n.Body.List {
					cc := c.(*ast.CaseClause)
					lit := inner
					if cc.List == nil { // default: not a literal
						lit = literal
					}
					for _, s := range cc.Body {
						walk(s, lit)
					}
				}
				return false
			case *ast.IfStmt:
				if be, ok := n.Cond.(*ast.BinaryExpr); ok && be.Op == token.EQL {
					id, ok1 := be.X.(*ast.Ident)
					_, ok2 := be.Y.(*ast.BasicLit)
					if ok1 && ok2 && id.Obj != nil && tainted[id.Obj] {
						if n.Init != nil {
							walk(n.Init, literal)
						}
						walk(n.Body, copyWith(literal, id.Obj))
						if n.Else != nil {
							walk(n.Else, literal)
						}
						return false
					}
				}
			case *ast.ReturnStmt:
				for _, e := range n.Results {
					check(e, literal)
				}
			case *ast.AssignStmt:
				for i, l := range n.Lhs {
					id, ok := l.(*ast.Ident)
					if !ok || id.Obj == nil || !outVars[id.Obj] || i >= len(n.Rhs) {
						continue
					}
					if n.Tok == token.ADD_ASSIGN { // s += x; plain s = x is followed by taint
						check(n.Rhs[i], literal)
					}
				}
			case *ast.CallExpr:
				if sel, ok := n.Fun.(*ast.SelectorExpr); ok {
					switch sel.Sel.Name {
					case "WriteString", "Write":
						for _, a := range n.Args {
							check(a, literal)
						}
					case "Fprintf", "Fprint", "Fprintln":
						if pk, ok := sel.X.(*ast.Ident); ok && fmts[pk.Name] && len(n.Args) > 1 {
							rest := n.Args[1:]
							var verbs []byte
							if sel.Sel.Name == "Fprintf" {
								verbs = formatVerbs(rest[0])
								rest = rest[1:]
							}
							for i, a := range rest {
								if i < len(verbs) && verbs[i] == 'd' {
									continue
								}
								check(a, literal)
							}
						}
					}
				}
			}
			return true
		})
	}
	walk(fd.Body, map[*ast.Object]bool{})
	if hit == nil {
		return nil
	}
	pos := fset.Position(hit.Pos())
	text := string(f.Src[pos.Offset:fset.Position(hit.End()).Offset])
	return &Finding{
		Rule:     "B13",
		Severity: Medium,
		File:     f.Name,
		Line:     pos.Line,
		Column:   pos.Column,
		Func:     "Render",
		Message:  "Render writes " + text + ", text from the URL path, into its Markdown unescaped: anyone can craft a link to this realm's page that adds their own headings, links or images to it.",
		Fix:      "Escape it with sanitize.InlineText (gno.land/p/nt/markdown/sanitize/v0), or write only values Render looked up itself.",
		Guide:    "review §10",
	}
}

func copyWith(m map[*ast.Object]bool, k *ast.Object) map[*ast.Object]bool {
	out := map[*ast.Object]bool{k: true}
	for x := range m {
		out[x] = true
	}
	return out
}

// formatVerbs returns the verb letters of a literal format string, one
// per argument it consumes ("%%" consumes none). It returns nil for a
// format that is not a string literal.
func formatVerbs(e ast.Expr) []byte {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return nil
	}
	s, err := strconv.Unquote(lit.Value)
	if err != nil {
		return nil
	}
	var out []byte
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			continue
		}
		i++
		for i < len(s) && strings.IndexByte("+-# 0123456789.", s[i]) >= 0 {
			i++
		}
		if i < len(s) && s[i] != '%' {
			out = append(out, s[i])
		}
	}
	return out
}
