package gen

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestHookFunc(t *testing.T) {
	imports := map[string]string{"avl": "gno.land/p/nt/avl/v0"}
	cases := []struct {
		sig    string
		writes int
		want   string // a line the body must contain
	}{
		{"func(m map[string]int64) string", 1, `p0["bouncer-b03"] = 1000000`},
		{"func(m map[address]bool)", 1, `p0[address("bouncer-b03")] = true`},
		{"func(xs []string, n int) (int, error)", 1, `p0[0] = "bouncer"`},
		{"func(t *avl.Tree)", 1, `p0.Set("bouncer-b03", v)`},
		{"func(v any)", 1, `case map[string]int64:`},
		{"func(xs ...int64)", 1, `p0[0] = 1000000`},
		{"func(n int, s string)", 0, ""},
		{"func(m map[string]*avl.Tree)", 0, ""}, // no value literal for the element
	}
	for _, c := range cases {
		e, err := parser.ParseExpr(c.sig)
		if err != nil {
			t.Fatal(err)
		}
		src, writes, err := hookFunc("Hook", e.(*ast.FuncType), imports, true)
		if err != nil {
			t.Fatal(err)
		}
		if len(writes) != c.writes || (c.want != "" && !strings.Contains(src, c.want)) {
			t.Errorf("%s: %d writes, source:\n%s", c.sig, len(writes), src)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), "", "package hook\n\n"+src, 0); err != nil {
			t.Errorf("%s: does not parse: %v\n%s", c.sig, err, src)
		}
	}
}
