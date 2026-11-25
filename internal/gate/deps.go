package gate

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/bennytimz/bouncer/internal/deps"
	"github.com/bennytimz/bouncer/internal/parse"
)

// Chain is what the dependency check reads from a node.
type Chain interface {
	FetchPackage(ctx context.Context, pkgpath, dir string) ([]string, error)
	EvalString(ctx context.Context, pkgpath, expr string) (string, error)
	EvalInt(ctx context.Context, pkgpath, expr string) (int, error)
}

// CheckDeps walks pkg's import tree on chain (the package itself is read
// from disk, its dependencies from the chain) and asks registry for each
// dependency's status. The registry must offer DepStatus (API 2).
func CheckDeps(ctx context.Context, c Chain, registry string, pkg *parse.Package, workDir string) ([]Dep, error) {
	api, err := c.EvalInt(ctx, registry, "APIVersion()")
	if err != nil || api < 2 {
		return nil, fmt.Errorf("registry %s has no DepStatus (needs registry API 2)", registry)
	}
	n := 0
	imports := func(ctx context.Context, p string) ([]string, error) {
		n++
		dir := filepath.Join(workDir, "deps", strconv.Itoa(n))
		defer os.RemoveAll(dir)
		if _, err := c.FetchPackage(ctx, p, dir); err != nil {
			return nil, err
		}
		dp, err := parse.LoadDir(dir)
		if err != nil {
			return nil, err
		}
		return deps.Imports(dp), nil
	}
	ds, _, err := deps.Walk(ctx, pkg.Path, deps.Imports(pkg), imports)
	if err != nil {
		return nil, err
	}
	out := make([]Dep, 0, len(ds))
	for _, d := range ds {
		st, err := c.EvalString(ctx, registry, "DepStatus("+strconv.Quote(d.Path)+")")
		if err != nil {
			return nil, fmt.Errorf("DepStatus(%s): %w", d.Path, err)
		}
		switch st {
		case DepVerified, DepAtRisk, DepUnverified:
		default:
			return nil, fmt.Errorf("DepStatus(%s): unexpected status %q", d.Path, st)
		}
		out = append(out, Dep{Path: d.Path, Direct: d.Direct, Status: st})
	}
	return out, nil
}
