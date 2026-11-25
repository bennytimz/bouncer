package rules

import (
	"go/ast"
	"go/token"

	"github.com/bennytimz/bouncer/internal/parse"
)

// B03 finds a realm function that calls a caller-supplied function while
// holding the realm's own authority.
//
// Guide: §3C (the victim does not invoke caller-supplied function values
// while holding its own authority) and §5.3 (accepting an attacker callback
// under your own authority).
//
// Why: every function declared in a realm runs with that realm's authority
// (borrow rule #1), crossing or not. A closure, or a function declared in
// another realm, borrows its own realm back when called (rules #1 and #3),
// so its writes into this realm hit readonly taint. A top-level function
// declared in a /p/ package does not: called from here, its body runs as
// this realm and can write any of this realm's data it can reach, such as
// a map or slice passed to it. Verified in corpus/b03: a /p/ function
// handed to Report writes the live scores map; the same write from a
// closure, or from the attacker realm directly, panics readonly.
//
// Pattern: in a realm package, an exported function or method calls one of
// its own parameters whose type is a func type, that func type names no
// type declared in this package, and at least one of its parameters is not
// a plain scalar (a map, slice, pointer, any, interface, realm, func or
// struct value: something the callback could write through or act with).
// A /p/ package cannot import a realm, so it cannot supply a function whose
// signature names one of the realm's types (the guide's defense in depth).
//
// Known limits:
//   - Only direct calls of the parameter (p(...), defer p(...)) in the
//     function's own body are seen. A callback copied into another
//     variable, stored first, or called from inside a function literal
//     (which runs later, perhaps behind checks in another package, as in an
//     upgrade registry that only accepts callers from its own path) is
//     missed.
//   - A method is flagged only if an outside caller can hold a receiver
//     carrying this realm's state: an exported package variable of its
//     type, or an exported function returning a value of its type rooted
//     at a package variable. Getters that return copies, read-only views or
//     fresh values do not count.
//   - Interface parameters are not flagged: whether a method call on them
//     runs under this realm depends on the implementing value's storage,
//     which a syntax-level rule cannot see.
//   - A callback whose only reference parameter is a realm is flagged only
//     when the call hands it this function's own crossing cur. Handing back
//     a realm value the caller passed in gives it nothing of this realm's.
//   - A callback that only receives scalars (or nothing), such as func() or
//     func(string) bool, is not flagged. It does run under this realm, but a
//     /p/ function holds no reference to the realm's data and no realm value
//     to build a banker with, so there is nothing for it to misuse that any
//     caller could not already do. The guide is stricter here; we prefer
//     precision.
type B03 struct{}

func (B03) ID() string { return "B03" }

// B03Site is one call of a caller-supplied function: Func calls its
// parameter Param (the ParamIndex-th, counting every name), of type Type.
type B03Site struct {
	File       *parse.File
	Func       *ast.FuncDecl
	Param      string
	ParamIndex int
	Type       *ast.FuncType
	Pos        token.Pos // the call
}

// Finding converts the site into a scanner finding.
func (s B03Site) Finding(pkg *parse.Package) Finding {
	pos := at(pkg, s.Pos)
	name := funcName(s.Func)
	return Finding{
		Rule:     "B03",
		Severity: Critical,
		File:     s.File.Name,
		Line:     pos.Line,
		Column:   pos.Column,
		Func:     name,
		Message: name + " calls the caller-supplied function " + s.Param + " while holding this realm's authority. " +
			"A top-level function from a /p/ package passed here runs as this realm, so it can write this realm's data it can reach (such as its arguments).",
		Fix: "Type the callback with a type declared in this realm (for example func(rows []Entry) string), so /p/ code cannot supply one, " +
			"and hand it copies; or do not call caller-supplied functions at all.",
		Guide: "§3C, §5.3",
	}
}

func (B03) Check(pkg *parse.Package) []Finding {
	var out []Finding
	for _, s := range B03Sites(pkg) {
		out = append(out, s.Finding(pkg))
	}
	return out
}

// B03Sites returns the first call of each suppliable callback parameter of
// each exported function or method, in source order.
func B03Sites(pkg *parse.Package) []B03Site {
	if !pkg.IsRealm() {
		return nil
	}
	local := localTypes(pkg)
	exposed := exposedTypes(pkg)
	var out []B03Site
	for _, f := range pkg.Files {
		for _, d := range f.AST.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil || !fd.Name.IsExported() {
				continue
			}
			if fd.Recv != nil && !exposed[recvType(fd)] {
				continue // no outside caller can hold a receiver with this realm's state
			}
			callbacks := map[string]int{}
			types := map[string]*ast.FuncType{}
			idx := 0
			for _, field := range fd.Type.Params.List {
				ft, isFunc := field.Type.(*ast.FuncType)
				names := field.Names
				if len(names) == 0 {
					idx++
					continue
				}
				for _, n := range names {
					if isFunc && !namesLocalType(ft, local) && handsReference(ft) && n.Name != "_" {
						callbacks[n.Name] = idx
						types[n.Name] = ft
					}
					idx++
				}
			}
			if len(callbacks) == 0 {
				continue
			}
			seen := map[string]bool{}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if _, ok := n.(*ast.FuncLit); ok {
					return false // runs later, under checks this rule cannot see
				}
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				id, ok := call.Fun.(*ast.Ident)
				if !ok || seen[id.Name] || shadowed(fd.Body, id) {
					return true
				}
				i, ok := callbacks[id.Name]
				if !ok {
					return true
				}
				if realmOnly(types[id.Name]) && !passesOwnCur(fd, call) {
					// The callback's only reference is a realm, and the
					// realm handed over is not this function's own cur.
					return true
				}
				seen[id.Name] = true // one finding per callback
				out = append(out, B03Site{File: f, Func: fd, Param: id.Name, ParamIndex: i, Type: types[id.Name], Pos: call.Pos()})
				return true
			})
		}
	}
	return out
}

// localTypes returns the names of the types declared in pkg.
func localTypes(pkg *parse.Package) map[string]bool {
	out := map[string]bool{}
	for _, f := range pkg.Files {
		for _, d := range f.AST.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, s := range gd.Specs {
				if ts, ok := s.(*ast.TypeSpec); ok {
					out[ts.Name.Name] = true
				}
			}
		}
	}
	return out
}

// namesLocalType reports whether ft mentions a type declared in this
// package (an unqualified identifier from local).
func namesLocalType(ft *ast.FuncType, local map[string]bool) bool {
	found := false
	ast.Inspect(ft, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			return false // pkg.Type: another package's type
		case *ast.Ident:
			if local[x.Name] {
				found = true
			}
		}
		return !found
	})
	return found
}

// scalars are the parameter types that carry no reference.
var scalars = map[string]bool{
	"string": true, "address": true, "bool": true, "byte": true, "rune": true,
	"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
	"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true,
	"float32": true, "float64": true,
}

// handsReference reports whether some parameter of ft is not a plain
// scalar. An imported named type (pkg.T) may be a struct with pointers, so
// it counts; local types never reach here (namesLocalType).
func handsReference(ft *ast.FuncType) bool {
	for _, f := range ft.Params.List {
		id, ok := f.Type.(*ast.Ident)
		if !ok || !scalars[id.Name] {
			return true
		}
	}
	return false
}

// exposedTypes returns the local type names an outside caller can obtain a
// value of that carries this realm's state: the type of an exported package
// variable, or the result type of an exported function that returns
// something rooted at a package variable.
func exposedTypes(pkg *parse.Package) map[string]bool {
	vars := packageVars(pkg)
	out := map[string]bool{}
	name := func(e ast.Expr) string {
		for {
			switch x := e.(type) {
			case *ast.StarExpr:
				e = x.X
			case *ast.ArrayType:
				e = x.Elt
			case *ast.MapType:
				e = x.Value
			case *ast.Ident:
				return x.Name
			default:
				return ""
			}
		}
	}
	for _, f := range pkg.Files {
		for _, d := range f.AST.Decls {
			switch x := d.(type) {
			case *ast.GenDecl:
				if x.Tok != token.VAR {
					continue
				}
				for _, s := range x.Specs {
					vs := s.(*ast.ValueSpec)
					for i, n := range vs.Names {
						if !n.IsExported() {
							continue
						}
						if vs.Type != nil {
							out[name(vs.Type)] = true
						} else if i < len(vs.Values) {
							v := vs.Values[i]
							if u, ok := v.(*ast.UnaryExpr); ok && u.Op == token.AND {
								v = u.X
							}
							if cl, ok := v.(*ast.CompositeLit); ok {
								out[name(cl.Type)] = true
							}
						}
					}
				}
			case *ast.FuncDecl:
				if x.Recv != nil || !x.Name.IsExported() || x.Body == nil || x.Type.Results == nil {
					continue
				}
				rooted := false
				inspectNoClosures(x.Body, func(n ast.Node) bool {
					if r, ok := n.(*ast.ReturnStmt); ok {
						for _, e := range r.Results {
							if id := rootIdent(e); id != nil && vars[id.Name] {
								rooted = true
							}
						}
					}
					return true
				})
				if rooted {
					for _, r := range x.Type.Results.List {
						out[name(r.Type)] = true
					}
				}
			}
		}
	}
	return out
}

// recvType is the name of fd's receiver type (T for T or *T).
func recvType(fd *ast.FuncDecl) string {
	t := fd.Recv.List[0].Type
	if s, ok := t.(*ast.StarExpr); ok {
		t = s.X
	}
	if g, ok := t.(*ast.IndexExpr); ok {
		t = g.X
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// realmOnly reports whether every non-scalar parameter of ft is a realm.
func realmOnly(ft *ast.FuncType) bool {
	for _, f := range ft.Params.List {
		id, ok := f.Type.(*ast.Ident)
		if !ok || (!scalars[id.Name] && id.Name != "realm") {
			return false
		}
	}
	return true
}

// passesOwnCur reports whether call passes fd's own crossing cur (its
// first parameter, of type realm) as an argument: this realm's authority.
func passesOwnCur(fd *ast.FuncDecl, call *ast.CallExpr) bool {
	if !isCrossing(fd.Type) || len(fd.Type.Params.List[0].Names) == 0 {
		return false
	}
	cur := fd.Type.Params.List[0].Names[0].Name
	for _, a := range call.Args {
		if id, ok := a.(*ast.Ident); ok && id.Name == cur {
			return true
		}
	}
	return false
}

// shadowed reports whether id's name is redeclared inside body before id
// (a := or var of the same name), so the call is not the parameter.
func shadowed(body *ast.BlockStmt, id *ast.Ident) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if found || n == nil || n.Pos() >= id.Pos() {
			return false
		}
		switch x := n.(type) {
		case *ast.AssignStmt:
			if x.Tok.String() == ":=" {
				for _, l := range x.Lhs {
					if li, ok := l.(*ast.Ident); ok && li.Name == id.Name {
						found = true
					}
				}
			}
		case *ast.ValueSpec:
			for _, n := range x.Names {
				if n.Name == id.Name {
					found = true
				}
			}
		case *ast.FuncLit:
			for _, fl := range x.Type.Params.List {
				for _, n := range fl.Names {
					if n.Name == id.Name {
						found = true
					}
				}
			}
		}
		return true
	})
	return found
}

// funcName is "F" for a function and "T.F" for a method on T or *T.
func funcName(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) != 1 {
		return fd.Name.Name
	}
	t := fd.Recv.List[0].Type
	if s, ok := t.(*ast.StarExpr); ok {
		t = s.X
	}
	if g, ok := t.(*ast.IndexExpr); ok {
		t = g.X
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name + "." + fd.Name.Name
	}
	return fd.Name.Name
}
