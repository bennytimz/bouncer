package gen

import (
	"fmt"
	"go/ast"
	"strings"

	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/rules"
)

// B01 generates attacker filetests for leaked pointers (guide §5.1, §5.1a).
//
// The attacker is a separate realm (AttackerPkgPath). It calls the leaking
// getter and then calls one exported mutator on the pointer it gets back.
// There is one attempt per mutator. Readonly taint blocks direct field
// writes, so the method call is the attack (borrow rule #2 runs it under
// the victim's authority).
//
// Limits:
//   - The getter may take at most one parameter, of a basic type. Its value
//     is tried from the package's own literals (lookupCandidates).
//   - Local mutators are attempted only when every parameter has a basic type.
//   - Evidence needs func Render(string) string.
type B01 struct{}

func (B01) Rule() string { return "B01" }

// externalMutations are attack snippets for known /p/ types, keyed by
// unversioned import path and type name. Each snippet runs with t bound to
// the leaked pointer and cur to the attacker realm. Keep the keys in step
// with the scanner's known mutators (TestExternalMutationsCoverScanner).
var externalMutations = map[string]map[string][]mutation{
	"gno.land/p/nt/avl":     {"Tree": avlMutations},
	"gno.land/p/demo/avl":   {"Tree": avlMutations},
	"gno.land/p/nt/seqid":   {"ID": {{desc: "advance the counter with Next", code: "t.Next()"}}},
	"gno.land/p/nt/addrset": {"Set": {{desc: "add the attacker with Add", code: "t.Add(cur.Address())"}}},
}

var avlMutations = []mutation{
	{
		desc: "insert a copy of an existing entry under a new key with Set",
		code: joinLines(
			`if t.Size() > 0 {`,
			`	_, v := t.GetByIndex(0)`,
			`	t.Set("bouncer-probe", v)`,
			`} else {`,
			`	t.Set("bouncer-probe", "bouncer")`,
			`}`),
		// After an honest-user setup: the theft itself.
		setupDesc: "copy the honest user's entry to the attacker's own address with Set",
		setupCode: joinLines(
			`v := t.Get(string(honest))`,
			`if v == nil && t.Size() > 0 {`,
			`	_, v = t.GetByIndex(0)`,
			`}`,
			`if v == nil {`,
			`	panic("bouncer: tree is empty, nothing to copy")`,
			`}`,
			`t.Set(string(cur.Address()), v)`),
	},
	{
		desc: "delete the first entry with Remove",
		code: joinLines(
			`if t.Size() == 0 {`,
			`	panic("bouncer: tree is empty, nothing to remove")`,
			`}`,
			`k, _ := t.GetByIndex(0)`,
			`t.Remove(k)`),
	},
}

type mutation struct {
	desc string
	code string // Gno statements; t is the leaked pointer
	// Optional variant used when an honest-user setup ran first; it may
	// use honest, the user's address.
	setupDesc string
	setupCode string
}

// forSetup returns the mutation to use given whether a setup ran.
func (m mutation) forSetup(setup bool) mutation {
	if setup && m.setupCode != "" {
		return mutation{desc: m.setupDesc, code: m.setupCode}
	}
	return m
}

// externalProbes read a known /p/ type's state without changing it, for
// evidence through the public getter when Render() does not show it.
var externalProbes = map[string]map[string]string{
	"gno.land/p/nt/avl":     {"Tree": "t.Size()"},
	"gno.land/p/demo/avl":   {"Tree": "t.Size()"},
	"gno.land/p/nt/seqid":   {"ID": "uint64(*t)"},
	"gno.land/p/nt/addrset": {"Set": "t.Size()"},
}

// Observation keys for getter evidence.
const (
	ObsGetterBefore = "getter_before"
	ObsGetterAfter  = "getter_after"
)

func probeFor(l rules.B01Leak) string {
	if l.ImportPath == "" {
		return ""
	}
	name := l.Type[strings.Index(l.Type, ".")+1:]
	return externalProbes[rules.UnversionedPath(l.ImportPath)][name]
}

func (B01) Attempts(tg Target) ([]Attempt, error) {
	if !hasRender(tg.Pkg) {
		return nil, errNoRender
	}
	leak, err := findLeak(tg)
	if err != nil {
		return nil, err
	}
	muts, err := mutationsFor(tg.Pkg, leak)
	if err != nil {
		return nil, err
	}
	getter, err := getterLoop(tg.Pkg, leak)
	if err != nil {
		return nil, err
	}
	n := 0
	return withSetups(setupCandidates(tg.Pkg), len(muts), func(i int, su *Setup) Attempt {
		n++
		m := muts[i].forSetup(su != nil)
		a := Attempt{
			Shape:    Filetest,
			FileName: fmt.Sprintf("filetests/bouncer_b01_%d_filetest.gno", n),
			Source:   b01Source(tg, leak, getter, m, su),
			Attack:   fmt.Sprintf("%s() leaks %s; %s", leak.Func.Name.Name, leak.Type, m.desc),
		}
		if su != nil {
			a.Setup = su.Desc()
			a.Attack = a.Setup + "; then " + a.Attack
		}
		return a
	}), nil
}

// findLeak matches the finding to the scanner's leak by position.
func findLeak(tg Target) (rules.B01Leak, error) {
	for _, l := range rules.B01Leaks(tg.Pkg) {
		f := l.Finding(tg.Pkg)
		if f.File == tg.Finding.File && f.Line == tg.Finding.Line && f.Column == tg.Finding.Column {
			return l, nil
		}
	}
	return rules.B01Leak{}, fmt.Errorf("no B01 leak at %s:%d", tg.Finding.File, tg.Finding.Line)
}

func mutationsFor(pkg *parse.Package, l rules.B01Leak) ([]mutation, error) {
	if l.ImportPath != "" {
		name := l.Type[strings.Index(l.Type, ".")+1:]
		muts := externalMutations[rules.UnversionedPath(l.ImportPath)][name]
		if len(muts) == 0 {
			return nil, fmt.Errorf("no attack snippet for %s", l.Type)
		}
		return muts, nil
	}
	var out []mutation
	var skipped []string
	for _, name := range l.Mutators {
		m := methodDecl(pkg, l.Type, name)
		if m == nil {
			continue
		}
		var args []string
		ok := true
		for _, p := range params(m.Type.Params) {
			if _, variadic := p.(*ast.Ellipsis); variadic {
				ok = false
				break
			}
			bt := basicType(p)
			if bt == "" {
				ok = false
				break
			}
			args = append(args, mutatorArg(bt, "cur.Address()"))
		}
		if !ok {
			skipped = append(skipped, name)
			continue
		}
		out = append(out, mutation{
			desc: fmt.Sprintf("call the exported mutator %s", name),
			code: fmt.Sprintf("t.%s(%s)\n", name, strings.Join(args, ", ")),
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("cannot build arguments for any mutator of %s (%s)", l.Type, strings.Join(skipped, ", "))
	}
	return out, nil
}

func methodDecl(pkg *parse.Package, typ, name string) *ast.FuncDecl {
	for _, f := range pkg.Files {
		for _, d := range f.AST.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Name.Name != name || len(fn.Recv.List) != 1 {
				continue
			}
			if star, ok := fn.Recv.List[0].Type.(*ast.StarExpr); ok && isIdent(star.X, typ) {
				return fn
			}
		}
	}
	return nil
}

// getter is how the attempt obtains the leaked value: a range over
// argument candidates and the call expression for one argument.
type getter struct {
	argType string   // element type of the candidate slice
	cands   []string // Gno literals
	usesArg bool
	lhs     []string // "_" except at the leaking result, which is "%s"
	call    string   // victim.F() or victim.F(arg)
}

// assign returns the statement binding the leaking result to name.
func (g getter) assign(name string) string {
	return fmt.Sprintf(strings.Join(g.lhs, ", "), name) + " := " + g.call
}

func getterLoop(pkg *parse.Package, l rules.B01Leak) (getter, error) {
	ps := params(l.Func.Type.Params)
	lhs := make([]string, l.NumResults)
	for i := range lhs {
		lhs[i] = "_"
	}
	lhs[l.Result] = "%s"
	fn := "victim." + l.Func.Name.Name
	switch len(ps) {
	case 0:
		return getter{argType: "int", cands: []string{"0"}, lhs: lhs, call: fn + "()"}, nil
	case 1:
		bt := basicType(ps[0])
		if bt == "" {
			return getter{}, fmt.Errorf("%s takes a %s argument; only basic types are generated", l.Func.Name.Name, typeString(ps[0]))
		}
		return getter{argType: bt, cands: lookupCandidates(pkg, bt), usesArg: true, lhs: lhs, call: fn + "(arg)"}, nil
	}
	return getter{}, fmt.Errorf("%s takes %d arguments; at most one is generated", l.Func.Name.Name, len(ps))
}

func typeString(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.StarExpr:
		return "*" + typeString(x.X)
	case *ast.SelectorExpr:
		return typeString(x.X) + "." + x.Sel.Name
	case *ast.ArrayType:
		return "[]" + typeString(x.Elt)
	}
	return "non-basic"
}

func b01Source(tg Target, l rules.B01Leak, g getter, m mutation, su *Setup) string {
	mk := tg.Markers
	var b strings.Builder
	fmt.Fprintf(&b, "// PKGPATH: %s\npackage attacker\n\n", AttackerPkgPath)
	fmt.Fprintf(&b, "// Generated by bouncer prove for %s at %s:%d.\n", tg.Finding.Rule, tg.Finding.File, tg.Finding.Line)
	if su != nil {
		fmt.Fprintf(&b, "// Setup: %s.\n", su.Desc())
	}
	fmt.Fprintf(&b, "// Attack: %s() returns %s; %s.\n", l.Func.Name.Name, l.Type, m.desc)
	if su != nil {
		fmt.Fprintf(&b, "\nimport (\n\tbouncerchain \"chain\"\n\tbouncertesting \"testing\"\n\n\tvictim %q\n)\n\n", tg.Pkg.Path)
	} else {
		fmt.Fprintf(&b, "\nimport victim %q\n\n", tg.Pkg.Path)
	}
	b.WriteString("func main(cur realm) {\n")
	if su != nil {
		// The honest user acts first; then the attacker realm takes over.
		b.WriteString(su.code("\t", "victim.", tg.Pkg.Path, fmt.Sprintf("bouncertesting.NewCodeRealm(%q)", AttackerPkgPath)))
	}
	b.WriteString(mk.renderSnapshot("\t", `victim.Render("")`, TagBeginBefore, TagEndBefore))
	b.WriteString("\tdone := false\n")
	fmt.Fprintf(&b, "\tfor _, arg := range []%s{%s} {\n", g.argType, strings.Join(g.cands, ", "))
	if !g.usesArg {
		b.WriteString("\t\t_ = arg\n")
	}
	fmt.Fprintf(&b, "\t\t%s\n", g.assign("leaked"))
	probe := probeFor(l)
	obs := func(prefix, key string) string {
		return fmt.Sprintf("%sprintln(%q, %s)\n", prefix, mk.Tag(TagObs)+" "+key, probe)
	}
	// attack writes the statements run on the non-nil pointer t. With a
	// probe, the after-reading goes through a fresh getter call (again),
	// re-selecting the same element by refetch.
	attack := func(prefix, refetch string) string {
		var a strings.Builder
		if probe != "" {
			a.WriteString(obs(prefix, ObsGetterBefore))
		}
		a.WriteString(indent(m.code, prefix))
		a.WriteString(prefix + "done = true\n")
		if probe != "" {
			a.WriteString(prefix + g.assign("again") + "\n")
			a.WriteString(prefix + "t = " + refetch + "\n")
			a.WriteString(obs(prefix, ObsGetterAfter))
		}
		return a.String()
	}
	switch l.Shape {
	case rules.ShapePointer:
		b.WriteString("\t\tif leaked != nil {\n\t\t\tt := leaked\n")
		b.WriteString(attack("\t\t\t", "again"))
		b.WriteString("\t\t}\n")
	default: // slice or map of pointers; idx is the index or key
		idx := "_"
		if probe != "" {
			idx = "idx"
		}
		fmt.Fprintf(&b, "\t\tfor %s, t := range leaked {\n\t\t\tif t != nil {\n", idx)
		b.WriteString(attack("\t\t\t\t", "again[idx]"))
		b.WriteString("\t\t\t\tbreak\n\t\t\t}\n\t\t}\n")
	}
	b.WriteString("\t\tif done {\n\t\t\tbreak\n\t\t}\n\t}\n")
	fmt.Fprintf(&b, "\tif !done {\n\t\tpanic(\"bouncer: %s returned no non-nil pointer for any candidate argument\")\n\t}\n", l.Func.Name.Name)
	fmt.Fprintf(&b, "\tprintln(%q)\n", mk.Tag(TagCalled))
	b.WriteString(mk.renderSnapshot("\t", `victim.Render("")`, TagBeginAfter, TagEndAfter))
	b.WriteString("}\n")
	return b.String()
}

func indent(code, prefix string) string {
	lines := strings.Split(strings.TrimRight(code, "\n"), "\n")
	for i, l := range lines {
		lines[i] = prefix + l
	}
	return strings.Join(lines, "\n") + "\n"
}
