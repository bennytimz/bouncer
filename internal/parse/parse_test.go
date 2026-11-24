package parse

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadDirSkipsTestsAndSubdirs(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "gnomod.toml", "module = \"gno.land/r/demo/x\"\ngno = \"0.9\"\n\n[addpkg]\n  creator = \"g1\"\n")
	write(t, dir, "b.gno", "package x\n")
	write(t, dir, "a.gno", "package x\n")
	write(t, dir, "a_test.gno", "package x\n")
	write(t, dir, "z_filetest.gno", "package main\n")
	write(t, dir, "filetests/attack_filetest.gno", "package attacker\n")

	pkg, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Path != "gno.land/r/demo/x" || pkg.Name != "x" || !pkg.IsRealm() {
		t.Errorf("got path %q name %q", pkg.Path, pkg.Name)
	}
	if got, want := pkg.FileNames(), []string{"a.gno", "b.gno"}; !reflect.DeepEqual(got, want) {
		t.Errorf("files %q, want %q", got, want)
	}
}

// A scan must never report "clean" because it found nothing to read.
func TestLoadDirRefusesEmpty(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "only_test.gno", "package x\n")
	if _, err := LoadDir(dir); err == nil || !strings.Contains(err.Error(), "no production .gno files") {
		t.Fatalf("err = %v", err)
	}
	if _, err := LoadDir(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("missing dir: want error")
	}
}

func TestLoadDirErrors(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a.gno", "package x\n")
	write(t, dir, "b.gno", "package y\n")
	if _, err := LoadDir(dir); err == nil {
		t.Fatal("mixed package names: want error")
	}
	dir = t.TempDir()
	write(t, dir, "a.gno", "package x\nfunc {\n")
	if _, err := LoadDir(dir); err == nil {
		t.Fatal("syntax error: want error")
	}
}

func TestDefaultImportName(t *testing.T) {
	for path, want := range map[string]string{
		"gno.land/p/nt/avl/v0":        "avl",
		"gno.land/p/nt/avl/rotree/v0": "rotree",
		"gno.land/p/demo/avl":         "avl",
		"chain/runtime/unsafe":        "unsafe",
		"strings":                     "strings",
	} {
		if got := DefaultImportName(path); got != want {
			t.Errorf("%s: got %q, want %q", path, got, want)
		}
	}
}
