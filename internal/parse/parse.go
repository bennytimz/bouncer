// Package parse loads a Gno package from disk into a syntax-level model.
//
// Gno source is Go syntax, so it is parsed with go/parser. There is no type
// checker: rules work on the AST plus the facts collected here.
//
// Only the package's production files are loaded: *_test.gno, *_filetest.gno
// and subdirectories (such as filetests/) are skipped, because they are not
// deployed. A directory with no production .gno files is an error, never an
// empty result, so a bad path can't masquerade as a clean scan.
package parse

import (
	"bufio"
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// File is one parsed .gno file.
type File struct {
	// Name is the file name relative to the package directory, slash-separated.
	Name string
	// Src is the file's exact bytes.
	Src []byte
	AST *ast.File
	// Imports maps the local name of each import to its path.
	Imports map[string]string
}

// Package is a parsed Gno package.
type Package struct {
	// Path is the module path from gnomod.toml (empty if there is none).
	Path string
	// Name is the Go package name declared in the files.
	Name string
	Dir  string
	Fset *token.FileSet
	// Files is sorted by Name.
	Files []*File
}

// IsRealm reports whether the package path is a realm (/r/) path.
func (p *Package) IsRealm() bool {
	return strings.Contains(p.Path, "/r/")
}

// FileNames returns the names of the loaded files, in order.
func (p *Package) FileNames() []string {
	out := make([]string, len(p.Files))
	for i, f := range p.Files {
		out[i] = f.Name
	}
	return out
}

// LoadDir loads the Gno package in dir.
func LoadDir(dir string) (*Package, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".gno") ||
			strings.HasSuffix(n, "_test.gno") || strings.HasSuffix(n, "_filetest.gno") {
			continue
		}
		names = append(names, n)
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("no production .gno files in %s", filepath.ToSlash(dir))
	}
	sort.Strings(names)

	pkg := &Package{Dir: dir, Fset: token.NewFileSet()}
	for _, n := range names {
		src, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			return nil, err
		}
		// The position filename is the slash-separated relative name, so
		// reports are identical on Windows and Linux.
		name := filepath.ToSlash(n)
		f, err := parser.ParseFile(pkg.Fset, name, src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", name, err)
		}
		if pkg.Name == "" {
			pkg.Name = f.Name.Name
		} else if f.Name.Name != pkg.Name {
			return nil, fmt.Errorf("%s: package %s, want %s", name, f.Name.Name, pkg.Name)
		}
		pkg.Files = append(pkg.Files, &File{Name: name, Src: src, AST: f, Imports: importNames(f)})
	}

	mod, err := os.ReadFile(filepath.Join(dir, "gnomod.toml"))
	if err == nil {
		pkg.Path = modulePath(mod)
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return pkg, nil
}

var moduleRe = regexp.MustCompile(`^module\s*=\s*"([^"]+)"`)

// modulePath reads the top-level module key from gnomod.toml.
func modulePath(src []byte) string {
	sc := bufio.NewScanner(bytes.NewReader(src))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") {
			return "" // module must come before any table
		}
		if m := moduleRe.FindStringSubmatch(line); m != nil {
			return m[1]
		}
	}
	return ""
}

var versionElem = regexp.MustCompile(`^v[0-9]+$`)

// DefaultImportName guesses the package name of an import path without
// loading it: the last path element, or the one before it when the last is
// a version suffix (gno.land/p/nt/avl/v0 declares package avl).
func DefaultImportName(path string) string {
	elems := strings.Split(path, "/")
	last := elems[len(elems)-1]
	if versionElem.MatchString(last) && len(elems) > 1 {
		return elems[len(elems)-2]
	}
	return last
}

func importNames(f *ast.File) map[string]string {
	out := map[string]string{}
	for _, spec := range f.Imports {
		path := strings.Trim(spec.Path.Value, `"`)
		name := DefaultImportName(path)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		if name == "_" || name == "." {
			continue
		}
		out[name] = path
	}
	return out
}
