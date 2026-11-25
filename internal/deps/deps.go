// Package deps walks a package's on-chain import tree for dependency trust
// (CLAUDE.md §4). Imports on Gno are fixed once deployed, so the tree of a
// package never changes; only its dependencies' trust does, and the
// registry realm works that out itself from the list sent here.
//
// Only gno.land packages count: standard library imports ("chain",
// "strings") are part of the toolchain, not dependencies.
package deps

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/bennytimz/bouncer/internal/parse"
)

// MaxDeps mirrors the registry realm's limit.
const MaxDeps = 200

// Dep is one dependency.
type Dep struct {
	Path   string `json:"path"`
	Direct bool   `json:"direct"`
}

// ImportsFunc returns the gno.land imports of a package's production files.
type ImportsFunc func(ctx context.Context, pkgpath string) ([]string, error)

// Imports returns pkg's gno.land imports, sorted and without duplicates.
func Imports(pkg *parse.Package) []string {
	seen := map[string]bool{}
	var out []string
	for _, f := range pkg.Files {
		for _, p := range f.Imports {
			if IsGnoLand(p) && !seen[p] && p != pkg.Path {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	sort.Strings(out)
	return out
}

// IsGnoLand reports whether path is an on-chain package, not a stdlib.
func IsGnoLand(path string) bool { return strings.HasPrefix(path, "gno.land/") }

// Walk returns root's dependencies: its direct imports, then everything
// they import (indirect), breadth first. A dependency that cannot be read
// is still listed, and the walk goes on without its subtree; its error is
// returned in skipped. The result is sorted: direct first, then by path.
func Walk(ctx context.Context, root string, direct []string, imports ImportsFunc) (out []Dep, skipped []string, err error) {
	seen := map[string]bool{root: true}
	queue := []string{}
	add := func(p string, isDirect bool) error {
		if seen[p] {
			return nil
		}
		if len(out) >= MaxDeps {
			return fmt.Errorf("more than %d dependencies", MaxDeps)
		}
		seen[p] = true
		out = append(out, Dep{Path: p, Direct: isDirect})
		queue = append(queue, p)
		return nil
	}
	for _, p := range direct {
		if err := add(p, true); err != nil {
			return nil, nil, err
		}
	}
	for len(queue) > 0 {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		p := queue[0]
		queue = queue[1:]
		sub, ierr := imports(ctx, p)
		if ierr != nil {
			skipped = append(skipped, p+": "+ierr.Error())
			continue
		}
		for _, s := range sub {
			if err := add(s, false); err != nil {
				return nil, nil, err
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Direct != out[j].Direct {
			return out[i].Direct
		}
		return out[i].Path < out[j].Path
	})
	return out, skipped, nil
}

// Arg encodes deps as the registry's Attest argument: ";"-separated
// "d,<path>" or "i,<path>".
func Arg(ds []Dep) string {
	parts := make([]string, len(ds))
	for i, d := range ds {
		k := "i"
		if d.Direct {
			k = "d"
		}
		parts[i] = k + "," + d.Path
	}
	return strings.Join(parts, ";")
}
