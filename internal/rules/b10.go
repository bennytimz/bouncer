package rules

import (
	"strconv"

	"github.com/bennytimz/bouncer/internal/parse"
)

// B10 finds an import of gno.land/r/tests/vm/test20.
//
// Guide: §4 (the encapsulation pattern; "never import
// gno.land/r/tests/vm/test20") and the §8 checklist.
//
// Why: test20 is a test token whose PrivateLedger is exported on purpose,
// so anyone can mint, burn or move its balances. Anything that relies on
// it can be emptied.
//
// Pattern: the exact import path, in any production file. One finding per
// importing file.
//
// Known limits: none known; a copy of test20 under another path is not
// recognised.
type B10 struct{}

func (B10) ID() string { return "B10" }

const test20Path = "gno.land/r/tests/vm/test20"

func (B10) Check(pkg *parse.Package) []Finding {
	var out []Finding
	for _, f := range pkg.Files {
		for _, imp := range f.AST.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil || path != test20Path {
				continue
			}
			pos := at(pkg, imp.Pos())
			out = append(out, Finding{
				Rule:     "B10",
				Severity: Critical,
				File:     f.Name,
				Line:     pos.Line,
				Column:   pos.Column,
				Message:  "This file imports " + test20Path + ", a test token whose ledger is deliberately exported: anyone can mint, burn or move its balances.",
				Fix:      "Use a real GRC20 token, or create your own with gno.land/p/nt/grc20 and keep its *PrivateLedger in a lowercase variable.",
				Guide:    "§4",
			})
		}
	}
	return out
}
