package report

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/rules"
)

func loadSrc(t *testing.T, src string) *parse.Package {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gnomod.toml"), []byte("module = \"gno.land/r/demo/s\"\ngno = \"0.9\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "s.gno"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	pkg, err := parse.LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	return pkg
}

func TestSnippetWholeFunction(t *testing.T) {
	src := "package s\n\nvar x = 1\n\n// Get leaks.\nfunc Get() *int {\n\treturn &x\n}\n\nfunc Other() {}\n"
	got := Snippet(loadSrc(t, src), rules.Finding{File: "s.gno", Line: 7})
	want := "// Get leaks.\nfunc Get() *int {\n\treturn &x\n}"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSnippetLongFunctionIsCut(t *testing.T) {
	var b strings.Builder
	b.WriteString("package s\n\nfunc Long() int {\n") // func on line 3
	for i := 0; i < 40; i++ {
		b.WriteString("\tprintln(1)\n") // lines 4..43
	}
	b.WriteString("\treturn 0\n}\n")
	got := Snippet(loadSrc(t, b.String()), rules.Finding{File: "s.gno", Line: 20})
	lines := strings.Split(got, "\n")
	if lines[0] != "// ..." || lines[len(lines)-1] != "// ..." {
		t.Fatalf("cut not marked:\n%s", got)
	}
	if len(lines) != 2*snippetContext+1+2 {
		t.Fatalf("got %d lines, want %d:\n%s", len(lines), 2*snippetContext+3, got)
	}
}

func TestSnippetByteCap(t *testing.T) {
	long := strings.Repeat("é", 400) // 800 bytes a line
	src := "package s\n\nfunc F() {\n\t_ = \"" + long + "\"\n\t_ = \"" + long + "\"\n\t_ = \"" + long + "\"\n}\n"
	got := Snippet(loadSrc(t, src), rules.Finding{File: "s.gno", Line: 5})
	if len(got) > snippetMaxBytes || !utf8.ValidString(got) {
		t.Fatalf("len %d, valid %v", len(got), utf8.ValidString(got))
	}
}

func TestSnippetUnknownFile(t *testing.T) {
	if got := Snippet(loadSrc(t, "package s\n"), rules.Finding{File: "nope.gno", Line: 1}); got != "" {
		t.Fatalf("got %q", got)
	}
}
