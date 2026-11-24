package gen

import (
	"fmt"
	"go/ast"
	"sort"
	"strings"

	"github.com/bennytimz/bouncer/internal/parse"
)

// Setup seeds the target with state before an attack, the way an honest
// user would: one call to one of the target's own exported crossing
// functions, made from a user realm. If the function reads OriginSend, the
// user really pays: the coins are sent and issued to the target's address,
// so the target's balance matches its books.
//
// Setup runs before the "before" snapshot, so the evidence of an attack is
// only what the attack changed. The setup is recorded in the attempt's
// description and source.
//
// Candidates are chosen by structure, not by name: exported top-level
// functions whose first parameter is `cur realm` and whose other parameters
// are basic types. Payable ones (reading OriginSend) come first, then fewer
// parameters, then source order. A setup call that panics (the honest user
// was not allowed, say) aborts that attempt; every attack also has a
// no-setup attempt, so setup can only add proofs, never lose one.
type Setup struct {
	Func   string
	Args   []string // Gno expressions after cross(cur); honestVar names the user's address
	Amount int64    // coins the user sends; 0 for none
	Denom  string
}

const (
	// honestUserPath derives the honest user's address. It is only a key:
	// the address is a plain user realm in the test.
	honestUserPath = "gno.land/r/bouncer/honest_user"
	honestVar      = "honest"
	maxSetups      = 2
)

// Desc describes the setup for the evidence.
func (s Setup) Desc() string {
	call := s.Func + "(" + strings.Join(s.Args, ", ") + ")"
	call = strings.ReplaceAll(call, honestVar, "user")
	if s.Amount > 0 {
		return fmt.Sprintf("an honest user called %s, paying %d%s", call, s.Amount, s.Denom)
	}
	return "an honest user called " + call
}

// setupCandidates returns up to maxSetups setups for pkg.
func setupCandidates(pkg *parse.Package) []Setup {
	type cand struct {
		s       Setup
		payable bool
		nparams int
		order   int
	}
	var cs []cand
	order := 0
	for _, f := range pkg.Files {
		for _, d := range f.AST.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !fn.Name.IsExported() || fn.Body == nil {
				continue
			}
			order++
			ps := params(fn.Type.Params)
			if len(ps) == 0 || !isIdent(ps[0], "realm") {
				continue
			}
			args, ok := setupArgs(pkg, fn, ps[1:])
			if !ok {
				continue
			}
			s := Setup{Func: fn.Name.Name, Args: args}
			payable := readsOriginSend(fn)
			if payable {
				s.Amount = amountCandidates(pkg, fn)[0]
				s.Denom = denomOf(fn)
			}
			cs = append(cs, cand{s, payable, len(ps) - 1, order})
		}
	}
	sort.SliceStable(cs, func(i, j int) bool {
		if cs[i].payable != cs[j].payable {
			return cs[i].payable
		}
		if cs[i].nparams != cs[j].nparams {
			return cs[i].nparams < cs[j].nparams
		}
		return cs[i].order < cs[j].order
	})
	var out []Setup
	for _, c := range cs {
		if len(out) == maxSetups {
			break
		}
		out = append(out, c.s)
	}
	return out
}

// setupArgs picks one argument per parameter: the honest user's address
// for addresses, the function's own amount candidate for integers, and the
// package's first key-like literal for strings.
func setupArgs(pkg *parse.Package, fn *ast.FuncDecl, ps []ast.Expr) ([]string, bool) {
	var args []string
	for _, p := range ps {
		switch bt := basicType(p); bt {
		case "":
			return nil, false
		case "address":
			args = append(args, honestVar)
		case "string":
			args = append(args, lookupCandidates(pkg, "string")[0])
		case "bool":
			args = append(args, "true")
		default:
			args = append(args, fmt.Sprintf("%s(%d)", bt, amountCandidates(pkg, fn)[0]))
		}
	}
	return args, true
}

func readsOriginSend(fn *ast.FuncDecl) bool {
	found := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "OriginSend" {
				found = true
			}
		}
		return !found
	})
	return found
}

// code returns the Gno statements for the setup. victim prefixes the
// target's functions ("victim." in a filetest, "" inside the package);
// restore, if not empty, is an expression for the realm to switch back to.
// The chain and testing packages are imported as bouncerchain and
// bouncertesting.
func (s Setup) code(ind, victim, victimPath, restore string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s// Setup: %s.\n", ind, s.Desc())
	fmt.Fprintf(&b, "%s%s := bouncerchain.PackageAddress(%q)\n", ind, honestVar, honestUserPath)
	if s.Amount > 0 {
		coins := fmt.Sprintf("bouncerchain.Coins{bouncerchain.NewCoin(%q, %d)}", s.Denom, s.Amount)
		fmt.Fprintf(&b, "%sbouncertesting.IssueCoins(bouncerchain.PackageAddress(%q), %s)\n", ind, victimPath, coins)
		fmt.Fprintf(&b, "%sbouncertesting.SetOriginSend(%s)\n", ind, coins)
	}
	fmt.Fprintf(&b, "%sbouncertesting.SetRealm(bouncertesting.NewUserRealm(%s))\n", ind, honestVar)
	fmt.Fprintf(&b, "%s%s%s(%s)\n", ind, victim, s.Func, strings.Join(append([]string{"cross(cur)"}, s.Args...), ", "))
	if s.Amount > 0 {
		fmt.Fprintf(&b, "%sbouncertesting.SetOriginSend(bouncerchain.Coins{})\n", ind)
	}
	if restore != "" {
		fmt.Fprintf(&b, "%sbouncertesting.SetRealm(%s)\n", ind, restore)
	}
	return b.String()
}

// withSetups expands base attempts: for each, first a version per setup
// candidate, then the base itself without setup.
func withSetups(setups []Setup, n int, build func(i int, s *Setup) Attempt) []Attempt {
	var out []Attempt
	for i := 0; i < n; i++ {
		for k := range setups {
			out = append(out, build(i, &setups[k]))
		}
		out = append(out, build(i, nil))
	}
	return out
}
