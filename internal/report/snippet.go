package report

import (
	"go/ast"
	"strings"
	"unicode/utf8"

	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/rules"
)

// Snippet limits match the registry realm's (maxSnippetLen).
const (
	snippetMaxLines = 24
	snippetMaxBytes = 1500
	snippetContext  = 8 // lines either side of the finding when cut
)

// Snippet returns the vulnerable code for f: the whole enclosing function
// when it is short, otherwise the lines around the finding with "// ..."
// marking what was cut. It returns "" if the file is not in pkg.
func Snippet(pkg *parse.Package, f rules.Finding) string {
	var file *parse.File
	for _, pf := range pkg.Files {
		if pf.Name == f.File {
			file = pf
			break
		}
	}
	if file == nil {
		return ""
	}
	lines := strings.Split(strings.ReplaceAll(string(file.Src), "\r\n", "\n"), "\n")
	start, end := f.Line, f.Line // 1-based, inclusive
	for _, d := range file.AST.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		from, to := pkg.Fset.Position(fn.Pos()).Line, pkg.Fset.Position(fn.End()).Line
		if fn.Doc != nil {
			from = pkg.Fset.Position(fn.Doc.Pos()).Line
		}
		if from <= f.Line && f.Line <= to {
			start, end = from, to
			break
		}
	}
	if start == end { // not inside a function: a few lines of context
		start, end = f.Line-3, f.Line+3
	}
	start, end = max(start, 1), min(end, len(lines))
	if out := join(lines, start, end, false, false); end-start+1 <= snippetMaxLines && len(out) <= snippetMaxBytes {
		return out
	}
	from, to := max(start, f.Line-snippetContext), min(end, f.Line+snippetContext)
	out := join(lines, from, to, from > start, to < end)
	for len(out) > snippetMaxBytes && to-from > 2 { // very long lines
		from, to = from+1, to-1
		out = join(lines, from, to, true, true)
	}
	if len(out) > snippetMaxBytes {
		out = out[:snippetMaxBytes]
		for !utf8.ValidString(out) {
			out = out[:len(out)-1]
		}
	}
	return out
}

func join(lines []string, from, to int, cutBefore, cutAfter bool) string {
	var b strings.Builder
	if cutBefore {
		b.WriteString("// ...\n")
	}
	b.WriteString(strings.TrimRight(strings.Join(lines[from-1:to], "\n"), "\n"))
	if cutAfter {
		b.WriteString("\n// ...")
	}
	return b.String()
}
