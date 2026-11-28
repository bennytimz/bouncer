package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/bennytimz/bouncer/internal/chain"
	"github.com/bennytimz/bouncer/internal/gate"
	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/prove"
	"github.com/bennytimz/bouncer/internal/report"
	"github.com/bennytimz/bouncer/internal/rules"
	"github.com/bennytimz/bouncer/internal/sarif"
)

const gateUsage = `usage: bouncer gate [flags] <dir>...

Scans and proves each package, scores it with the registry's formula and
checks it against a policy, as the registry's Check() would. Exits 0 if
every package passes, 1 if any fails, 2 on errors.
`

// defaultCustomMin is custom's minimum score when -min-score is not given.
const defaultCustomMin = 75

func gateCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, gateUsage); fs.PrintDefaults() }
	policyName := fs.String("policy", "standard", "standard (score >= 75, no PROVEN Critical or High), strict (score >= 90, no PROVEN findings, verified dependencies) or custom (no PROVEN findings, score >= -min-score)")
	minScore := fs.Int("min-score", -1, "minimum score (default: the policy's own; 75 for custom)")
	doProve := fs.Bool("prove", true, "run generated exploits (needs gno); without it every finding is a STATIC WARNING")
	gnoBin := fs.String("gno", "gno", "gno binary")
	parallel := fs.Int("parallel", 1, "attempts of one finding run at once (1-4)")
	checkDeps := fs.Bool("deps", false, "check dependency trust against the registry (needs registry API 2)")
	rpc := fs.String("rpc", defaultRPC, "node RPC address, for -deps")
	registry := fs.String("registry", defaultRegistry, "registry realm path, for -deps")
	format := fs.String("format", "text", "stdout format: text, json or markdown")
	jsonOut := fs.String("json", "", "also write the JSON results to this file")
	sarifOut := fs.String("sarif", "", "also write the findings as SARIF 2.1.0 to this file (for GitHub code scanning)")
	summary := fs.String("summary", "", "also append the Markdown summary to this file (such as $GITHUB_STEP_SUMMARY)")
	quiet := fs.Bool("q", false, "no prover progress on stderr")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() == 0 {
		fs.Usage()
		return 2
	}
	p, err := gate.PolicyByName(*policyName, defaultCustomMin)
	if err != nil {
		fmt.Fprintf(stderr, "gate: %v\n", err)
		return 2
	}
	if *minScore >= 0 {
		p.MinScore = *minScore
	}
	if p.Name == "custom" {
		p.Name = fmt.Sprintf("custom(%d)", p.MinScore)
	}
	if *parallel < 1 || *parallel > prove.MaxParallel {
		fmt.Fprintf(stderr, "gate: -parallel must be 1 to %d\n", prove.MaxParallel)
		return 2
	}
	switch *format {
	case "text", "json", "markdown":
	default:
		fmt.Fprintf(stderr, "gate: unknown format %q\n", *format)
		return 2
	}
	ctx := context.Background()
	var results []gate.Result
	var entries []sarif.Entry
	for _, dir := range fs.Args() {
		pkg, err := parse.LoadDir(dir)
		if err != nil {
			fmt.Fprintf(stderr, "gate: %v\n", err)
			return 2
		}
		findings := rules.Run(pkg, rules.All())
		var proved []report.ProvedFinding
		if *doProve {
			opts := prove.Options{Gno: *gnoBin, Parallel: *parallel}
			if !*quiet {
				opts.Log = stderr
			}
			rep, err := prove.Prove(ctx, pkg, findings, opts)
			if err != nil {
				fmt.Fprintf(stderr, "gate: %s: %v\n", dir, err)
				return 2
			}
			proved = rep.Findings
		} else {
			for _, f := range findings {
				proved = append(proved, report.ProvedFinding{Finding: f, Snippet: report.Snippet(pkg, f),
					Proof: report.Proof{Label: report.StaticWarning, Reason: "the prover did not run (gate -prove=false)"}})
			}
		}
		var ds []gate.Dep
		depsOK := false
		if *checkDeps {
			work, err := os.MkdirTemp("", "bouncer-gate-")
			if err != nil {
				fmt.Fprintf(stderr, "gate: %v\n", err)
				return 2
			}
			ds, err = gate.CheckDeps(ctx, chain.NewClient(*rpc), *registry, pkg, work)
			os.RemoveAll(work)
			if err != nil {
				fmt.Fprintf(stderr, "gate: %s: dependencies not checked: %v\n", dir, err)
			} else {
				depsOK = true
			}
		}
		results = append(results, gate.Evaluate(pkg.Path, proved, *doProve, ds, depsOK, p))
		for _, f := range proved {
			e := sarif.Entry{Dir: relDir(dir), Finding: f.Finding, Label: f.Proof.Label}
			if f.Proof.Label == report.Proven {
				e.Attack = f.Proof.Attack
			}
			entries = append(entries, e)
		}
	}
	if *sarifOut != "" {
		b, err := sarif.Build(entries, prove.ToolVersion())
		if err == nil {
			err = os.WriteFile(*sarifOut, b, 0o644)
		}
		if err != nil {
			fmt.Fprintf(stderr, "gate: %v\n", err)
			return 2
		}
	}
	md := gate.Markdown(results)
	switch *format {
	case "text":
		for _, r := range results {
			fmt.Fprint(stdout, r.Text())
		}
	case "json":
		b, _ := json.MarshalIndent(results, "", "  ")
		stdout.Write(append(b, '\n'))
	case "markdown":
		fmt.Fprint(stdout, md)
	}
	if *jsonOut != "" {
		b, _ := json.MarshalIndent(results, "", "  ")
		if err := os.WriteFile(*jsonOut, append(b, '\n'), 0o644); err != nil {
			fmt.Fprintf(stderr, "gate: %v\n", err)
			return 2
		}
	}
	if *summary != "" {
		f, err := os.OpenFile(*summary, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err == nil {
			_, err = f.WriteString(md)
			f.Close()
		}
		if err != nil {
			fmt.Fprintf(stderr, "gate: summary: %v\n", err)
			return 2
		}
	}
	for _, r := range results {
		if !r.Pass {
			return 1
		}
	}
	return 0
}
