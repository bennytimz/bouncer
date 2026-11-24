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

func (B01) Check(pkg *parse.Package) []Finding {
	state := packageVars(pkg)
	local := localMutators(pkg)
	var out []Finding
	for _, f := range pkg.Files {
		for _, d := range f.AST.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil || !fn.Name.IsExported() || fn.Type.Results == nil {
				continue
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
			type leak struct {
				typ      string
				mutators []string
			}
			leaks := map[int]leak{}
			for i, rt := range results {
				if typ, muts := mutableTarget(rt, f, local); muts != nil {
					leaks[i] = leak{typ, muts}
				}
			}
			if len(leaks) == 0 {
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
					lk, ok := leaks[i]
					if !ok || reported[i] {
						continue
					}
					id := rootIdent(e)
					if id == nil || !state[id.Name] || shadow[id.Name] {
						continue
					}
					reported[i] = true
					pos := at(pkg, e.Pos())
					out = append(out, Finding{
						Rule:     "B01",
						Severity: High,
						File:     pos.Filename,
						Line:     pos.Line,
						Column:   pos.Column,
						Func:     fn.Name.Name,
						Message: fmt.Sprintf(
							"%s returns %s pointing into package state %q. %s has exported mutators (%s): any realm can call them on the returned pointer and the write commits under this realm's authority.",
							fn.Name.Name, exprString(results[i]), id.Name, strings.TrimLeft(lk.typ, "*"), strings.Join(lk.mutators, ", ")),
						Fix:   "Return a copy or plain values (for example a []Entry of values, or a single field), never a pointer into package state. Keep mutating methods unexported and reach them only through crossing functions that check the caller.",
						Guide: "§5.1, §5.1a",
					})
				}
				return true
			})
		}
	}
	return out
}

// mutableTarget reports whether a result type is *T, []*T or map[K]*T for
// a T with mutators, returning T's name and its mutator methods.
func mutableTarget(t ast.Expr, f *parse.File, local map[string][]string) (string, []string) {
	switch x := t.(type) {
	case *ast.ParenExpr:
		return mutableTarget(x.X, f, local)
	case *ast.ArrayType:
		return mutableTarget(x.Elt, f, local)
	case *ast.MapType:
		return mutableTarget(x.Value, f, local)
	case *ast.StarExpr:
		switch el := x.X.(type) {
		case *ast.Ident:
			if m := local[el.Name]; m != nil {
				return el.Name, m
			}
		case *ast.SelectorExpr:
			pkgID, ok := el.X.(*ast.Ident)
			if !ok {
				return "", nil
			}
			path, ok := f.Imports[pkgID.Name]
			if !ok {
				return "", nil
			}
			if m := knownMutators[unversioned(path)][el.Sel.Name]; m != nil {
				return pkgID.Name + "." + el.Sel.Name, m
			}
		}
	}
	return "", nil
}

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
