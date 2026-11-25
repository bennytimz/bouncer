// Package gen generates exploit attempts from scanner findings.
//
// A generator turns one finding into a list of attempts. Each attempt is a
// single Gno file that the prover drops into a fresh copy of the target
// package and runs with gno test. Generators work only from the target's
// source and the finding; they never reuse hand-written corpus tests.
//
// Every attempt prints its evidence between marker lines (see Markers). The
// victim's Render output is printed before and after the attack.
package gen

import (
	"fmt"
	"go/ast"
	"strings"

	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/rules"
)

// Shape is how an attempt runs.
type Shape string

const (
	// Filetest: an attacker realm (// PKGPATH) in <pkg>/filetests/ that
	// imports the target. Used when the attack needs a separate realm.
	Filetest Shape = "filetest"
	// Test: a _test.gno inside the target package. Used when the attack
	// needs the testing helpers (SetRealm, SetOriginSend).
	Test Shape = "test"
)

// AttackerPkgPath is the realm path of generated attacker filetests.
const AttackerPkgPath = "gno.land/r/bouncer/attacker"

// Attempt is one generated exploit.
type Attempt struct {
	Shape Shape
	// FileName is relative to the target package dir, slash-separated.
	FileName string
	Source   string
	// Attack describes the attempt in one line, setup included.
	Attack string
	// Setup describes the honest-user setup that ran first, or "".
	Setup string
	// SentAmount is the coin amount the attempt claims to send (B05).
	SentAmount int64
	Denom      string
	// Extra are more files the attempt needs, relative to the workspace
	// root, such as B03's attacker /p/ package. They are part of the
	// exploit and are shown with its source.
	Extra []File
}

// File is one extra workspace file.
type File struct {
	Name   string // slash-separated, relative to the workspace root
	Source string
}

// ExploitSource is the attempt's full exploit as shown and saved: the
// extra files first, each under a "// File:" line, then the attempt file.
func (a Attempt) ExploitSource() string {
	if len(a.Extra) == 0 {
		return a.Source
	}
	var b strings.Builder
	for _, f := range a.Extra {
		if strings.HasSuffix(f.Name, ".gno") {
			b.WriteString("// File: " + f.Name + "\n" + f.Source + "\n")
		}
	}
	b.WriteString("// File: target/" + a.FileName + "\n" + a.Source)
	return b.String()
}

// Target is what a generator works on.
type Target struct {
	Pkg     *parse.Package
	Finding rules.Finding
	Markers Markers
}

// Generator builds attempts for one rule. An error means no attempt can
// be built; its message is the reason shown to the user.
type Generator interface {
	Rule() string
	Attempts(t Target) ([]Attempt, error)
}

// For returns the generator for a rule, or nil if there is none.
func For(rule string) Generator {
	switch rule {
	case "B01":
		return B01{}
	case "B03":
		return B03{}
	case "B05":
		return B05{}
	}
	return nil
}

// Markers delimit evidence in an attempt's output. The nonce comes from a
// hash of the target source and the attempt, so it is deterministic but
// the target cannot print matching lines from its own Render to forge or
// break the evidence.
type Markers struct{ Nonce string }

// Tag returns the marker line for tag.
func (m Markers) Tag(tag string) string { return "BOUNCER-" + m.Nonce + ":" + tag }

// Marker tags.
const (
	TagBeginBefore = "BEGIN-BEFORE"
	TagEndBefore   = "END-BEFORE"
	TagBeginAfter  = "BEGIN-AFTER"
	TagEndAfter    = "END-AFTER"
	TagCalled      = "CALLED"
	TagObs         = "OBS" // followed by " key value"
)

// renderSnapshot returns Gno statements printing render (an expression)
// between the given begin and end tags.
func (m Markers) renderSnapshot(indent, render, begin, end string) string {
	return fmt.Sprintf("%sprintln(%q)\n%sprintln(%s)\n%sprintln(%q)\n",
		indent, m.Tag(begin), indent, render, indent, m.Tag(end))
}

// hasRender reports whether pkg declares func Render(string) string.
func hasRender(pkg *parse.Package) bool {
	for _, f := range pkg.Files {
		for _, d := range f.AST.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Name.Name != "Render" {
				continue
			}
			p, r := fn.Type.Params.List, fn.Type.Results
			if len(p) == 1 && len(p[0].Names) <= 1 && isIdent(p[0].Type, "string") &&
				r != nil && len(r.List) == 1 && isIdent(r.List[0].Type, "string") {
				return true
			}
		}
	}
	return false
}

func isIdent(e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}

var errNoRender = fmt.Errorf("the package has no Render(path string) string, so there is no state to observe before and after")

// basicType returns the name of a builtin scalar type, or "".
func basicType(e ast.Expr) string {
	id, ok := e.(*ast.Ident)
	if !ok {
		return ""
	}
	switch id.Name {
	case "string", "address", "bool",
		"int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64":
		return id.Name
	}
	return ""
}

// funcDecl finds the top-level function name in pkg.
func funcDecl(pkg *parse.Package, name string) (*ast.FuncDecl, *parse.File) {
	for _, f := range pkg.Files {
		for _, d := range f.AST.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == name {
				return fn, f
			}
		}
	}
	return nil, nil
}

// params flattens a field list into one type per parameter.
func params(fl *ast.FieldList) []ast.Expr {
	var out []ast.Expr
	if fl == nil {
		return out
	}
	for _, f := range fl.List {
		n := len(f.Names)
		if n == 0 {
			n = 1
		}
		for i := 0; i < n; i++ {
			out = append(out, f.Type)
		}
	}
	return out
}

func joinLines(lines ...string) string { return strings.Join(lines, "\n") + "\n" }
