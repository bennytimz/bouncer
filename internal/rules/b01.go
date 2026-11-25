package rules

import (
	"fmt"
	"go/ast"
	"go/token"
	"sort"
	"strings"

	"github.com/bennytimz/bouncer/internal/parse"
)

// B01 finds exported functions that return a pointer into package state
// whose type has an exported mutating method.
//
// Guide: §5.1 (exposing a pointer to mutable state) and §5.1a (/p/ type with
// unexported fields but exported mutation methods).
//
// Why mutators matter: readonly taint (§2.4) already stops a foreign realm
// from writing through the pointer directly (x.Field = v panics). The
// exploit is calling a method that writes its receiver: borrow rule #2 runs
// it under this realm's authority and the write commits. Verified in
// corpus/b01 (docs/verification.md).
//
// Pattern: an exported, top-level function whose result at position i has
// type *T, []*T or map[K]*T, where T has a mutator, and some return
// statement's i-th value is rooted at a package-level variable that the
// function does not shadow (balances, &vault, s.items[k], ...).
//
// T has a mutator when it is:
//   - a known /p/ type with mutators (knownMutators: avl.Tree, seqid.ID,
//     addrset.Set), or
//   - a type declared in this package with an exported pointer-receiver
//     method that assigns through the receiver, increments or decrements
//     it, deletes from it, or calls a known mutator method on a field of it.
//
// Known limits:
//   - A getter that authenticates its caller first (a realm parameter
//     checked with IsCurrent() and a panic unless its PkgPath() or
//     Address() matches) is not flagged: it hands the pointer to one
//     trusted realm on purpose (gov/dao's GetInstance for its loader).
//   - No type checker. An unknown /p/ type is not flagged even if it has
//     mutators. A local mutator detected only via another local method call
//     is missed.
//   - Methods are not checked as getters, only top-level functions.
//   - Struct values carrying exported /p/ pointer fields (§5.1b) are B02.
//   - Any local declaration of the same name anywhere in the function
//     suppresses the match (it may shadow the package variable).
//   - Fresh allocations (return &T{...}, avl.NewTree()) are not flagged:
//     they are not package state.
type B01 struct{}

func (B01) ID() string { return "B01" }

// knownMutators lists exported mutating methods of common /p/ types, keyed
// by import path without its version suffix. Verified in gnolang/gno
// examples at f0f9c70.
var knownMutators = map[string]map[string][]string{
	"gno.land/p/nt/avl":     {"Tree": {"Remove", "Set"}},
	"gno.land/p/demo/avl":   {"Tree": {"Remove", "Set"}},
	"gno.land/p/nt/seqid":   {"ID": {"Next", "TryNext"}},
	"gno.land/p/nt/addrset": {"Set": {"Add", "Remove"}},
}

// knownMutatorNames is every method name in knownMutators.
var knownMutatorNames = func() map[string]bool {
	m := map[string]bool{}
	for _, types := range knownMutators {
		for _, methods := range types {
			for _, n := range methods {
				m[n] = true
			}
		}
	}
	return m
}()

// unversioned strips a trailing /vN from an import path.
func unversioned(path string) string {
	i := strings.LastIndex(path, "/")
	if i >= 0 && parse.DefaultImportName(path) != path[i+1:] {
		return path[:i]
	}
	return path
}

// LeakShape is how a leaked pointer is returned.
type LeakShape string

const (
	ShapePointer LeakShape = "pointer" // *T
	ShapeSlice   LeakShape = "slice"   // []*T
	ShapeMap     LeakShape = "map"     // map[K]*T
)

// B01Leak is one B01 match, with the detail an exploit generator needs.
type B01Leak struct {
	File *parse.File
	// Func is the leaking getter.
	Func *ast.FuncDecl
	// Result is the index of the leaking result; NumResults is how many
	// results Func has.
	Result, NumResults int
	ResultType         ast.Expr
	Shape              LeakShape
	// Type is T's name: "Vault" for a local type, "avl.Tree" for an
	// imported one (using the file's local import name).
	Type string
	// ImportPath is T's package for an imported type ("" for local).
	ImportPath string
	// Mutators are T's exported mutating methods, sorted.
	Mutators []string
	// StateVar is the package variable the returned value is rooted at.
	StateVar string
	// Pos is the position of the leaking return value.
	Pos token.Pos
}

// Finding converts the leak into a scanner finding.
func (l B01Leak) Finding(pkg *parse.Package) Finding {
	pos := at(pkg, l.Pos)
	name := l.Func.Name.Name
	return Finding{
		Rule:     "B01",
		Severity: High,
		File:     pos.Filename,
		Line:     pos.Line,
		Column:   pos.Column,
		Func:     name,
		Message: fmt.Sprintf(
			"%s returns %s pointing into package state %q. %s has exported mutators (%s): any realm can call them on the returned pointer and the write commits under this realm's authority.",
			name, exprString(l.ResultType), l.StateVar, l.Type, strings.Join(l.Mutators, ", ")),
		Fix:   "Return a copy or plain values (for example a []Entry of values, or a single field), never a pointer into package state. Keep mutating methods unexported and reach them only through crossing functions that check the caller.",
		Guide: "§5.1, §5.1a",
	}
}

func (B01) Check(pkg *parse.Package) []Finding {
	var out []Finding
	for _, l := range B01Leaks(pkg) {
		out = append(out, l.Finding(pkg))
	}
	return out
}

// B01Leaks returns every B01 match in pkg, in source order.
func B01Leaks(pkg *parse.Package) []B01Leak {
	state := packageVars(pkg)
	local := localMutators(pkg)
	var out []B01Leak
	for _, f := range pkg.Files {
		for _, d := range f.AST.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil || !fn.Name.IsExported() || fn.Type.Results == nil {
				continue
			}
			if callerGated(fn) {
				continue // hands the pointer only to an authenticated caller
			}
			var results []ast.Expr
			for _, r := range fn.Type.Results.List {
				n := len(r.Names)
				if n == 0 {
					n = 1
				}
				for k := 0; k < n; k++ {
					results = append(results, r.Type)
				}
			}
			targets := map[int]B01Leak{}
			for i, rt := range results {
				if l, ok := mutableTarget(rt, f, local); ok {
					l.File, l.Func, l.Result, l.NumResults, l.ResultType = f, fn, i, len(results), rt
					targets[i] = l
				}
			}
			if len(targets) == 0 {
				continue
			}
			shadow := localNames(fn)
			reported := map[int]bool{}
			inspectNoClosures(fn.Body, func(n ast.Node) bool {
				ret, ok := n.(*ast.ReturnStmt)
				if !ok || len(ret.Results) != len(results) {
					return true
				}
				for i, e := range ret.Results {
					l, ok := targets[i]
					if !ok || reported[i] {
						continue
					}
					id := rootIdent(e)
					if id == nil || !state[id.Name] || shadow[id.Name] {
						continue
					}
					reported[i] = true
					l.StateVar, l.Pos = id.Name, e.Pos()
					out = append(out, l)
				}
				return true
			})
		}
	}
	return out
}

// mutableTarget reports whether a result type is *T, []*T or map[K]*T for
// a T with mutators. The returned leak has Shape, Type, ImportPath and
// Mutators set.
func mutableTarget(t ast.Expr, f *parse.File, local map[string][]string) (B01Leak, bool) {
	switch x := t.(type) {
	case *ast.ParenExpr:
		return mutableTarget(x.X, f, local)
	case *ast.ArrayType:
		// Slices and arrays alike: copying an array of pointers still
		// copies the pointers.
		l, ok := pointerTarget(x.Elt, f, local)
		l.Shape = ShapeSlice
		return l, ok
	case *ast.MapType:
		l, ok := pointerTarget(x.Value, f, local)
		l.Shape = ShapeMap
		return l, ok
	}
	l, ok := pointerTarget(t, f, local)
	l.Shape = ShapePointer
	return l, ok
}

func pointerTarget(t ast.Expr, f *parse.File, local map[string][]string) (B01Leak, bool) {
	star, ok := t.(*ast.StarExpr)
	if !ok {
		return B01Leak{}, false
	}
	switch el := star.X.(type) {
	case *ast.Ident:
		if m := local[el.Name]; m != nil {
			return B01Leak{Type: el.Name, Mutators: m}, true
		}
	case *ast.SelectorExpr:
		pkgID, ok := el.X.(*ast.Ident)
		if !ok {
			return B01Leak{}, false
		}
		path, ok := f.Imports[pkgID.Name]
		if !ok {
			return B01Leak{}, false
		}
		if m := knownMutators[unversioned(path)][el.Sel.Name]; m != nil {
			return B01Leak{Type: pkgID.Name + "." + el.Sel.Name, ImportPath: path, Mutators: m}, true
		}
	}
	return B01Leak{}, false
}

// KnownMutators returns the mutator methods of an imported type, or nil.
func KnownMutators(importPath, typeName string) []string {
	return knownMutators[unversioned(importPath)][typeName]
}

// UnversionedPath strips a trailing /vN from an import path.
func UnversionedPath(path string) string { return unversioned(path) }

// localMutators maps each type declared in pkg to its exported
// pointer-receiver methods that write the receiver.
func localMutators(pkg *parse.Package) map[string][]string {
	out := map[string][]string{}
	for _, f := range pkg.Files {
		for _, d := range f.AST.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Body == nil || !fn.Name.IsExported() || len(fn.Recv.List) != 1 {
				continue
			}
			field := fn.Recv.List[0]
			star, ok := field.Type.(*ast.StarExpr)
			if !ok || len(field.Names) != 1 {
				continue
			}
			typ, ok := star.X.(*ast.Ident)
			if !ok {
				continue // generic receivers are not handled
			}
			if writesReceiver(fn.Body, field.Names[0].Name) {
				out[typ.Name] = append(out[typ.Name], fn.Name.Name)
			}
		}
	}
	for _, m := range out {
		sort.Strings(m)
	}
	return out
}

// writesReceiver reports whether body writes through the receiver recv.
func writesReceiver(body *ast.BlockStmt, recv string) bool {
	if recv == "_" {
		return false
	}
	rooted := func(e ast.Expr) bool {
		id := rootIdent(e)
		return id != nil && id.Name == recv
	}
	found := false
	inspectNoClosures(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if n.Tok != token.DEFINE {
				for _, l := range n.Lhs {
					if rooted(l) {
						found = true
					}
				}
			}
		case *ast.IncDecStmt:
			if rooted(n.X) {
				found = true
			}
		case *ast.CallExpr:
			switch fun := n.Fun.(type) {
			case *ast.Ident:
				if fun.Name == "delete" && len(n.Args) > 0 && rooted(n.Args[0]) {
					found = true
				}
			case *ast.SelectorExpr:
				if knownMutatorNames[fun.Sel.Name] && rooted(fun.X) {
					if _, isIdent := fun.X.(*ast.Ident); !isIdent {
						found = true // recv.field.Set(...), not recv.Set(...)
					}
				}
			}
		}
		return !found
	})
	return found
}

// callerGated reports whether fn authenticates its caller before anything
// else can happen: it has a realm parameter r, checks r.IsCurrent(), and
// panics unless r's (or r.Previous()'s) PkgPath() or Address() equals
// something, as gov/dao's GetInstance does for its loader realm. Such a
// getter hands its pointer to one trusted caller on purpose.
func callerGated(fn *ast.FuncDecl) bool {
	realms := map[string]bool{}
	for _, p := range fn.Type.Params.List {
		if id, ok := p.Type.(*ast.Ident); ok && id.Name == "realm" {
			for _, n := range p.Names {
				realms[n.Name] = true
			}
		}
	}
	if len(realms) == 0 {
		return false
	}
	// isIdentity matches r.PkgPath(), r.Address(), r.Previous().PkgPath()
	// and r.Previous().Address() for a realm parameter r.
	isIdentity := func(e ast.Expr) bool {
		call, ok := e.(*ast.CallExpr)
		if !ok || len(call.Args) != 0 {
			return false
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || (sel.Sel.Name != "PkgPath" && sel.Sel.Name != "Address") {
			return false
		}
		x := sel.X
		if prev, ok := x.(*ast.CallExpr); ok && len(prev.Args) == 0 {
			if ps, ok := prev.Fun.(*ast.SelectorExpr); ok && ps.Sel.Name == "Previous" {
				x = ps.X
			}
		}
		id, ok := x.(*ast.Ident)
		return ok && realms[id.Name]
	}
	panics := func(b *ast.BlockStmt) bool {
		found := false
		ast.Inspect(b, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok {
				if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "panic" {
					found = true
				}
			}
			return !found
		})
		return found
	}
	current, identity := false, false
	for _, st := range fn.Body.List {
		ifs, ok := st.(*ast.IfStmt)
		if !ok || !panics(ifs.Body) {
			continue
		}
		ast.Inspect(ifs.Cond, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				if sel, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "IsCurrent" {
					if id, ok := sel.X.(*ast.Ident); ok && realms[id.Name] {
						current = true
					}
				}
			case *ast.BinaryExpr:
				if (x.Op == token.NEQ || x.Op == token.EQL) && (isIdentity(x.X) || isIdentity(x.Y)) {
					identity = true
				}
			}
			return true
		})
	}
	return current && identity
}
