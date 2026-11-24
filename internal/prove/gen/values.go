package gen

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	"github.com/bennytimz/bouncer/internal/parse"
)

// Argument candidates come from the target's own source: a getter keyed by
// symbol usually has its keys seeded somewhere in the package as literals.

const maxStringCandidates = 8

// stringCandidates returns the package's string literals that look like
// keys: no whitespace, 1 to 64 bytes, not an import path, not a panic
// message. They are in source order (files sorted), without duplicates.
func stringCandidates(pkg *parse.Package) []string {
	seen := map[string]bool{}
	var out []string
	for _, f := range pkg.Files {
		skip := map[*ast.BasicLit]bool{}
		for _, imp := range f.AST.Imports {
			skip[imp.Path] = true
		}
		ast.Inspect(f.AST, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && isIdent(call.Fun, "panic") {
				ast.Inspect(call, func(n ast.Node) bool {
					if lit, ok := n.(*ast.BasicLit); ok {
						skip[lit] = true
					}
					return true
				})
			}
			return true
		})
		ast.Inspect(f.AST, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING || skip[lit] {
				return true
			}
			s, err := strconv.Unquote(lit.Value)
			if err != nil || s == "" || len(s) > 64 || strings.ContainsAny(s, " \t\n\r") || seen[s] {
				return true
			}
			seen[s] = true
			out = append(out, s)
			return true
		})
	}
	if len(out) > maxStringCandidates {
		out = out[:maxStringCandidates]
	}
	return out
}

// lookupCandidates returns Gno literals to try for a getter parameter of
// the given basic type.
func lookupCandidates(pkg *parse.Package, typ string) []string {
	switch typ {
	case "string", "address":
		var out []string
		for _, s := range stringCandidates(pkg) {
			out = append(out, strconv.Quote(s))
		}
		return append(out, `""`)
	case "bool":
		return []string{"true", "false"}
	}
	return []string{"0", "1", "2"} // integer types
}

// mutatorArg returns a Gno expression for a mutator argument of a basic
// type, chosen to make a visible change. attacker is an expression of
// type address.
func mutatorArg(typ, attacker string) string {
	switch typ {
	case "string":
		return `"bouncer"`
	case "address":
		return attacker
	case "bool":
		return "true"
	case "int8", "uint8":
		return "100"
	case "int16", "uint16":
		return "10000"
	}
	return "1000000"
}

// intConsts maps package-level constants and variables initialised with a
// positive integer literal to their value.
func intConsts(pkg *parse.Package) map[string]int64 {
	out := map[string]int64{}
	for _, f := range pkg.Files {
		for _, d := range f.AST.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || (gd.Tok != token.CONST && gd.Tok != token.VAR) {
				continue
			}
			for _, s := range gd.Specs {
				vs := s.(*ast.ValueSpec)
				for i, n := range vs.Names {
					if i < len(vs.Values) {
						if v, ok := intLit(vs.Values[i]); ok && v > 0 {
							out[n.Name] = v
						}
					}
				}
			}
		}
	}
	return out
}

// intLit evaluates an integer literal, possibly inside a conversion such as
// int64(5_000_000).
func intLit(e ast.Expr) (int64, bool) {
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind != token.INT {
			return 0, false
		}
		v, err := strconv.ParseInt(x.Value, 0, 64)
		return v, err == nil
	case *ast.ParenExpr:
		return intLit(x.X)
	case *ast.CallExpr:
		if len(x.Args) == 1 && basicType(x.Fun) != "" {
			return intLit(x.Args[0])
		}
	}
	return 0, false
}
