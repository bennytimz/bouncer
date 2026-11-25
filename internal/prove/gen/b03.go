package gen

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/printer"
	"go/token"
	"sort"
	"strings"

	"github.com/bennytimz/bouncer/internal/rules"
)

// B03 generates attacks on a realm that calls a caller-supplied function
// while holding its own authority (guide §3C, §5.3).
//
// The attack needs two packages, so each attempt brings an extra one: a
// /p/ package (HookPkgPath) with a top-level function Hook whose signature
// matches the callback exactly. A /p/ function does not borrow any realm
// when called (borrow rule #1 only applies to /r/ code, rule #3 only to
// closures), so inside the victim's call it runs as the victim. Hook
// writes directly into what the victim hands it: a new key in a map, the
// first element of a slice, a Set on an avl.Tree, or, for an any
// parameter, the same through a type switch over common shapes. Outside
// the victim's authority those writes hit readonly taint (corpus/b03).
//
// The attacker filetest then calls the victim function with Hook for the
// callback, cross(cur) for a leading realm parameter, and the package's
// own literals for basic parameters. Render() before and after is the
// evidence.
//
// Limits:
//   - Methods are not attacked yet (a receiver value would be needed).
//   - Other parameters must be basic types, or other callbacks (which get
//     a do-nothing /p/ function).
//   - A callback whose parameters give Hook nothing to write (only basic
//     values) has no attempt: it stays a warning.
type B03 struct{}

func (B03) Rule() string { return "B03" }

// HookPkgPath is the attacker /p/ package of B03 attempts.
const HookPkgPath = "gno.land/p/bouncer/hook"

func (B03) Attempts(tg Target) ([]Attempt, error) {
	if !hasRender(tg.Pkg) {
		return nil, errNoRender
	}
	site, err := findB03Site(tg)
	if err != nil {
		return nil, err
	}
	if site.Func.Recv != nil {
		return nil, fmt.Errorf("%s is a method; B03 attacks on methods are not generated yet", site.Finding(tg.Pkg).Func)
	}
	imports := site.File.Imports // local name -> path
	hook, writes, err := hookFunc("Hook", site.Type, imports, true)
	if err != nil {
		return nil, err
	}
	if len(writes) == 0 {
		return nil, fmt.Errorf("the callback %s only receives values Hook cannot write through", site.Param)
	}
	args, extraHooks, err := b03Args(tg, site, imports)
	if err != nil {
		return nil, err
	}
	hookSrc := hookPackage(hook, extraHooks, site.Type, imports)
	desc := fmt.Sprintf("hand %s a top-level function from a /p/ package as %s; inside the call it %s",
		site.Func.Name.Name, site.Param, strings.Join(writes, ", then "))
	n := 0
	return withSetups(setupCandidates(tg.Pkg), 1, func(_ int, su *Setup) Attempt {
		n++
		a := Attempt{
			Shape:    Filetest,
			FileName: fmt.Sprintf("filetests/bouncer_b03_%d_filetest.gno", n),
			Source:   b03Source(tg, site.Func.Name.Name, args, desc, su),
			Attack:   desc,
			Extra: []File{
				{Name: "hook/gnomod.toml", Source: "module = \"" + HookPkgPath + "\"\ngno = \"0.9\"\n"},
				{Name: "hook/hook.gno", Source: hookSrc},
			},
		}
		if su != nil {
			a.Setup = su.Desc()
			a.Attack = a.Setup + "; then " + a.Attack
		}
		return a
	}), nil
}

func findB03Site(tg Target) (rules.B03Site, error) {
	for _, s := range rules.B03Sites(tg.Pkg) {
		f := s.Finding(tg.Pkg)
		if f.File == tg.Finding.File && f.Line == tg.Finding.Line && f.Column == tg.Finding.Column {
			return s, nil
		}
	}
	return rules.B03Site{}, fmt.Errorf("no B03 call site at %s:%d", tg.Finding.File, tg.Finding.Line)
}

// b03Args builds the victim call's arguments. Other suppliable callbacks
// get do-nothing hooks, returned as extra function sources.
func b03Args(tg Target, site rules.B03Site, imports map[string]string) ([]string, []string, error) {
	var args, extra []string
	i := 0
	for fi, field := range site.Func.Type.Params.List {
		names := len(field.Names)
		if names == 0 {
			names = 1
		}
		for k := 0; k < names; k++ {
			switch t := field.Type.(type) {
			case *ast.Ident:
				if t.Name == "realm" && fi == 0 && k == 0 {
					args = append(args, "cross(cur)")
					break
				}
				bt := basicType(t)
				if bt == "" {
					return nil, nil, fmt.Errorf("%s takes a %s argument; only basic types and callbacks are generated", site.Func.Name.Name, t.Name)
				}
				cands := lookupCandidates(tg.Pkg, bt)
				args = append(args, cands[0])
			case *ast.FuncType:
				if i == site.ParamIndex {
					args = append(args, "hook.Hook")
					break
				}
				name := fmt.Sprintf("Noop%d", i)
				src, _, err := hookFunc(name, t, imports, false)
				if err != nil {
					return nil, nil, err
				}
				extra = append(extra, src)
				args = append(args, "hook."+name)
			default:
				return nil, nil, fmt.Errorf("%s takes a %s argument; only basic types and callbacks are generated", site.Func.Name.Name, exprString(field.Type))
			}
			i++
		}
	}
	return args, extra, nil
}

// hookFunc writes a top-level function with ft's signature. With write
// set, its body writes through every parameter it can; writes describes
// each one. Results are named and returned bare, so any result type works.
func hookFunc(name string, ft *ast.FuncType, imports map[string]string, write bool) (string, []string, error) {
	var ps, body, writes []string
	for i, t := range params(ft.Params) {
		p := fmt.Sprintf("p%d", i)
		ts := exprString(t)
		if el, ok := t.(*ast.Ellipsis); ok {
			ts = "..." + exprString(el.Elt)
			t = &ast.ArrayType{Elt: el.Elt}
		}
		ps = append(ps, p+" "+ts)
		if !write {
			continue
		}
		if code, desc := hookWrite(p, t, imports); code != "" {
			body = append(body, code)
			writes = append(writes, desc)
		}
	}
	var rs []string
	for i, t := range params(ft.Results) {
		rs = append(rs, fmt.Sprintf("r%d %s", i, exprString(t)))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "func %s(%s)", name, strings.Join(ps, ", "))
	if len(rs) > 0 {
		fmt.Fprintf(&b, " (%s)", strings.Join(rs, ", "))
	}
	b.WriteString(" {\n")
	for _, c := range body {
		b.WriteString(indent(c, "\t"))
	}
	b.WriteString("\treturn\n}\n")
	return b.String(), writes, nil
}

// hookWrite returns statements that write through parameter p of type t,
// and what they do, or "" if t gives nothing to write through.
func hookWrite(p string, t ast.Expr, imports map[string]string) (string, string) {
	switch x := t.(type) {
	case *ast.MapType:
		k, v := keyLit(basicType(x.Key)), valueLit(basicType(x.Value))
		if k == "" || v == "" {
			return "", ""
		}
		return fmt.Sprintf("%s[%s] = %s", p, k, v), fmt.Sprintf("adds the key %s to the %s it is handed", k, exprString(t))
	case *ast.ArrayType:
		v := valueLit(basicType(x.Elt))
		if x.Len != nil || v == "" {
			return "", ""
		}
		return fmt.Sprintf("if len(%s) > 0 {\n\t%s[0] = %s\n}", p, p, v), fmt.Sprintf("overwrites the first element of the %s it is handed", exprString(t))
	case *ast.StarExpr:
		sel, ok := x.X.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Tree" {
			return "", ""
		}
		pkg, ok := sel.X.(*ast.Ident)
		if !ok {
			return "", ""
		}
		switch rules.UnversionedPath(imports[pkg.Name]) {
		case "gno.land/p/nt/avl", "gno.land/p/demo/avl":
			return fmt.Sprintf("if %s != nil && %s.Size() > 0 {\n\t_, v := %s.GetByIndex(0)\n\t%s.Set(\"bouncer-b03\", v)\n}", p, p, p, p),
				"copies an entry of the avl.Tree it is handed under a new key"
		}
	case *ast.Ident:
		if x.Name == "any" {
			return anySwitch(p), "writes into the value it is handed as any (map or slice)"
		}
	case *ast.InterfaceType:
		if len(x.Methods.List) == 0 {
			return anySwitch(p), "writes into the value it is handed as interface{} (map or slice)"
		}
	}
	return "", ""
}

// anySwitch writes through common map and slice shapes behind an any.
func anySwitch(p string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "switch v := %s.(type) {\n", p)
	keys := []string{"string", "address"}
	vals := []string{"int64", "int", "uint64", "string", "bool"}
	for _, k := range keys {
		for _, v := range vals {
			fmt.Fprintf(&b, "case map[%s]%s:\n\tv[%s] = %s\n", k, v, keyLit(k), valueLit(v))
		}
	}
	for _, v := range vals {
		fmt.Fprintf(&b, "case []%s:\n\tif len(v) > 0 {\n\t\tv[0] = %s\n\t}\n", v, valueLit(v))
	}
	b.WriteString("}")
	return b.String()
}

func keyLit(t string) string {
	switch t {
	case "string":
		return `"bouncer-b03"`
	case "address":
		return `address("bouncer-b03")`
	case "bool":
		return "true"
	case "":
		return ""
	}
	return "424242" // integer kinds
}

func valueLit(t string) string {
	switch t {
	case "string":
		return `"bouncer"`
	case "address":
		return `address("bouncer-b03")`
	case "bool":
		return "true"
	case "":
		return ""
	}
	return "1000000" // integer kinds
}

// hookPackage is the attacker /p/ package source.
func hookPackage(hook string, extra []string, ft *ast.FuncType, imports map[string]string) string {
	used := map[string]bool{}
	ast.Inspect(ft, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok {
				used[id.Name] = true
			}
			return false
		}
		return true
	})
	var b strings.Builder
	b.WriteString("// Package hook is generated by bouncer prove for B03: top-level /p/\n")
	b.WriteString("// functions, which run with the authority of whichever realm calls them.\n")
	b.WriteString("package hook\n\n")
	var names []string
	for n := range used {
		if imports[n] != "" {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintf(&b, "import %s %q\n", n, imports[n])
	}
	if len(names) > 0 {
		b.WriteString("\n")
	}
	b.WriteString(hook)
	for _, e := range extra {
		b.WriteString("\n" + e)
	}
	return b.String()
}

func b03Source(tg Target, fn string, args []string, desc string, su *Setup) string {
	mk := tg.Markers
	var b strings.Builder
	fmt.Fprintf(&b, "// PKGPATH: %s\npackage attacker\n\n", AttackerPkgPath)
	fmt.Fprintf(&b, "// Generated by bouncer prove for %s at %s:%d.\n", tg.Finding.Rule, tg.Finding.File, tg.Finding.Line)
	if su != nil {
		fmt.Fprintf(&b, "// Setup: %s.\n", su.Desc())
	}
	fmt.Fprintf(&b, "// Attack: %s.\n\nimport (\n", desc)
	if su != nil {
		b.WriteString("\tbouncerchain \"chain\"\n\tbouncertesting \"testing\"\n\n")
	}
	fmt.Fprintf(&b, "\thook %q\n\tvictim %q\n)\n\n", HookPkgPath, tg.Pkg.Path)
	b.WriteString("func main(cur realm) {\n")
	if su != nil {
		b.WriteString(su.code("\t", "victim.", tg.Pkg.Path, fmt.Sprintf("bouncertesting.NewCodeRealm(%q)", AttackerPkgPath)))
	}
	b.WriteString(mk.renderSnapshot("\t", `victim.Render("")`, TagBeginBefore, TagEndBefore))
	fmt.Fprintf(&b, "\tvictim.%s(%s)\n", fn, strings.Join(args, ", "))
	fmt.Fprintf(&b, "\tprintln(%q)\n", mk.Tag(TagCalled))
	b.WriteString(mk.renderSnapshot("\t", `victim.Render("")`, TagBeginAfter, TagEndAfter))
	b.WriteString("}\n")
	return b.String()
}

func exprString(e ast.Expr) string {
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, token.NewFileSet(), e); err != nil {
		return "?"
	}
	return buf.String()
}
