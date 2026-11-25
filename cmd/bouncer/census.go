package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bennytimz/bouncer/internal/census"
	"github.com/bennytimz/bouncer/internal/chain"
	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/prove"
	"github.com/bennytimz/bouncer/internal/report"
	"github.com/bennytimz/bouncer/internal/rules"
)

// censusCmd ranks realms by activity, scans (and proves) the top ones, and
// writes aggregate numbers. Realm names go only to the -private file.
func censusCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "args" {
		return censusArgs(args[1:], stdout, stderr)
	}
	fs := flag.NewFlagSet("census", flag.ContinueOnError)
	fs.SetOutput(stderr)
	indexer := fs.String("indexer", "https://indexer.gno.land/graphql/query", "tx-indexer GraphQL endpoint")
	rpc := fs.String("rpc", "https://rpc.gno.land:443", "RPC to fetch package source from")
	network := fs.String("network", "gnoland-1", "network name, for the report")
	days := fs.Int("days", 30, "activity window in days, ending at the latest block")
	top := fs.Int("top", 100, "number of most active realms to scan")
	doProve := fs.Bool("prove", true, "run the prover on findings")
	gno := fs.String("gno", "gno", "gno binary for the prover")
	work := fs.String("work", "", "work directory (default: a temporary one)")
	out := fs.String("out", "", "write the aggregate summary JSON here")
	md := fs.String("markdown", "", "write the aggregate summary as Markdown here")
	private := fs.String("private", "", "write per-realm results (names realms: never commit or publish) here")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 || *top <= 0 || *days <= 0 {
		fmt.Fprint(stderr, "usage: bouncer census [-days 30] [-top 100] [-out summary.json] [-markdown census.md] [-private results.json]\n")
		return 2
	}
	ctx := context.Background()
	ix := census.Indexer{URL: *indexer}
	logf := func(format string, a ...any) { fmt.Fprintf(stderr, "census: "+format+"\n", a...) }

	to, err := ix.LatestHeight(ctx)
	if err != nil {
		logf("%v", err)
		return 1
	}
	// Estimate the block time from the last 50,000 blocks, then step back.
	tTo, err := ix.BlockTime(ctx, to)
	if err != nil {
		logf("%v", err)
		return 1
	}
	const probe = 50000
	tProbe, err := ix.BlockTime(ctx, to-probe)
	if err != nil {
		logf("%v", err)
		return 1
	}
	perBlock := tTo.Sub(tProbe) / probe
	from := to - int64(time.Duration(*days)*24*time.Hour/perBlock)
	if from < 0 {
		from = 0
	}
	tFrom, err := ix.BlockTime(ctx, max(from, 1))
	if err != nil {
		logf("%v", err)
		return 1
	}
	w := census.Window{Network: *network, FromHeight: from, ToHeight: to, From: tFrom, To: tTo}
	logf("counting activity in blocks %d to %d (%s to %s)", from+1, to, tFrom.UTC().Format(time.DateOnly), tTo.UTC().Format(time.DateOnly))
	acts, err := ix.Activity(ctx, from, to)
	if err != nil {
		logf("%v", err)
		return 1
	}
	ranked := acts
	if len(ranked) > *top {
		ranked = ranked[:*top]
	}
	logf("%d realms active; scanning the top %d", len(acts), len(ranked))

	dir := *work
	if dir == "" {
		if dir, err = os.MkdirTemp("", "bouncer-census-"); err != nil {
			logf("%v", err)
			return 1
		}
		defer os.RemoveAll(dir)
	}
	client := chain.NewClient(*rpc)
	popts := prove.Options{Gno: *gno}
	var results []census.Result
	for i, a := range ranked {
		r := census.Result{Activity: a, Findings: []report.ProvedFinding{}}
		src := filepath.Join(dir, fmt.Sprintf("%03d", i+1))
		os.RemoveAll(src)
		if _, err := client.FetchPackage(ctx, a.Path, src); err != nil {
			r.Error = "fetch: " + err.Error()
		} else if pkg, err := parse.LoadDir(src); err != nil {
			r.Error = "parse: " + err.Error()
		} else {
			r.Scanned = true
			r.Files = len(pkg.FileNames())
			fs := rules.Run(pkg, rules.All())
			if len(fs) > 0 && *doProve {
				rep, err := prove.Prove(ctx, pkg, fs, popts)
				if err != nil {
					r.Error = "prove: " + err.Error()
				}
				r.Findings = rep.Findings
			}
			if len(r.Findings) == 0 {
				for _, f := range fs {
					r.Findings = append(r.Findings, report.ProvedFinding{Finding: f, Proof: report.Proof{Label: report.StaticWarning}})
				}
			}
		}
		r.Rate()
		// Progress names no realm: terminal output gets pasted around.
		status := "unavailable"
		if r.Scanned {
			status = fmt.Sprintf("%d findings", len(r.Findings))
		}
		logf("[%d/%d] %s", i+1, len(ranked), status)
		results = append(results, r)
	}

	s := census.Summarize(w, len(acts), results)
	s.ScannerVersion = prove.ToolVersion()
	if *out != "" {
		b, _ := json.MarshalIndent(s, "", "  ")
		if err := os.WriteFile(*out, append(b, '\n'), 0o644); err != nil {
			logf("%v", err)
			return 1
		}
	}
	if *md != "" {
		if err := os.WriteFile(*md, []byte(s.Markdown()), 0o644); err != nil {
			logf("%v", err)
			return 1
		}
	}
	if *private != "" {
		b, _ := json.MarshalIndent(results, "", "  ")
		if err := os.WriteFile(*private, append(b, '\n'), 0o600); err != nil {
			logf("%v", err)
			return 1
		}
		logf("per-realm results in %s: private, never commit or publish", *private)
	}
	fmt.Fprint(stdout, strings.TrimLeft(s.Markdown(), "\n"))
	return 0
}

// censusArgs prints the registry's PublishCensus arguments for a summary
// written by -out, one per line, for scripts/publish-census.sh.
func censusArgs(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprint(stderr, "usage: bouncer census args <summary.json>\n")
		return 2
	}
	b, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "bouncer: %v\n", err)
		return 1
	}
	var s census.Summary
	if err := json.Unmarshal(b, &s); err != nil {
		fmt.Fprintf(stderr, "bouncer: %s: %v\n", args[0], err)
		return 1
	}
	for _, a := range s.PublishArgs() {
		fmt.Fprintln(stdout, a)
	}
	return 0
}
