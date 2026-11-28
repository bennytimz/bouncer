// Command bouncer scans Gno packages for security issues, proves what it
// finds, and runs the scanner bot.
//
//	bouncer scan [-format json|text|sarif] <dir>
//	bouncer gate [-policy strict|standard|custom] <dir>...
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/prove"
	"github.com/bennytimz/bouncer/internal/report"
	"github.com/bennytimz/bouncer/internal/rules"
	"github.com/bennytimz/bouncer/internal/sarif"
)

const usage = `usage: bouncer <command> [flags]

commands:
  scan [-format json|text|sarif] <dir>
                                   scan the Gno package in dir
  prove [flags] <dir>              scan, then run generated exploits for each finding
  gate [flags] <dir>...            pass or fail packages against a policy (for CI)
  bot <prepare|submit|once>        the scanner bot: serve open scan requests
  census [flags]                   scan the most active realms; aggregate numbers only
  mcp [flags]                      MCP server on stdio (tools: scan, prove, check, rules)
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "scan":
		return scan(args[1:], stdout, stderr)
	case "prove":
		return proveCmd(args[1:], stdout, stderr)
	case "gate":
		return gateCmd(args[1:], stdout, stderr)
	case "bot":
		return botCmd(args[1:], stdout, stderr)
	case "census":
		return censusCmd(args[1:], stdout, stderr)
	case "mcp":
		return mcpCmd(args[1:], os.Stdin, stdout, stderr)
	case "-h", "-help", "--help", "help":
		fmt.Fprint(stdout, usage)
		return 0
	}
	fmt.Fprintf(stderr, "bouncer: unknown command %q\n\n%s", args[0], usage)
	return 2
}

func scan(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "json", "output format: json, text or sarif (SARIF 2.1.0, for GitHub code scanning)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	pkg, err := parse.LoadDir(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "bouncer: %v\n", err)
		return 1
	}
	rep := report.Scan(pkg, rules.All())
	switch *format {
	case "json":
		b, err := rep.JSON()
		if err != nil {
			fmt.Fprintf(stderr, "bouncer: %v\n", err)
			return 1
		}
		stdout.Write(b)
	case "text":
		fmt.Fprintf(stdout, "%s (%d files)\n", rep.Package, len(rep.Files))
		if len(rep.Findings) == 0 {
			fmt.Fprintln(stdout, "no findings")
		}
		for _, f := range rep.Findings {
			fmt.Fprintf(stdout, "%s:%d:%d: %s [%s] %s\n  fix: %s\n", f.File, f.Line, f.Column, f.Rule, f.Severity, f.Message, f.Fix)
			if f.Suppressed != "" {
				fmt.Fprintf(stdout, "  suppressed by author: %s (still scored)\n", f.Suppressed)
			}
		}
	case "sarif":
		var es []sarif.Entry
		for _, f := range rep.Findings {
			es = append(es, sarif.Entry{Dir: relDir(fs.Arg(0)), Finding: f})
		}
		b, err := sarif.Build(es, rules.ScannerVersion)
		if err != nil {
			fmt.Fprintf(stderr, "bouncer: %v\n", err)
			return 1
		}
		stdout.Write(b)
	default:
		fmt.Fprintf(stderr, "bouncer: unknown format %q\n", *format)
		return 2
	}
	return 0
}

// relDir returns dir as a slash path relative to the working directory
// (the repository root in CI), for SARIF locations.
func relDir(dir string) string {
	if abs, err := filepath.Abs(dir); err == nil {
		if wd, err := os.Getwd(); err == nil {
			if rel, err := filepath.Rel(wd, abs); err == nil && !strings.HasPrefix(rel, "..") {
				dir = rel
			}
		}
	}
	dir = filepath.ToSlash(filepath.Clean(dir))
	if dir == "." {
		return ""
	}
	return dir
}

func proveCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("prove", flag.ContinueOnError)
	fs.SetOutput(stderr)
	gnoBin := fs.String("gno", "gno", "gno binary")
	maxAttempts := fs.Int("max-attempts", 12, "maximum exploit attempts per finding")
	parallel := fs.Int("parallel", 1, "attempts of one finding run at once (1-4; each gno test process uses a lot of memory)")
	keep := fs.Bool("keep", false, "keep temporary workspaces")
	quiet := fs.Bool("q", false, "no progress output on stderr")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	pkg, err := parse.LoadDir(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "bouncer: %v\n", err)
		return 1
	}
	if *parallel < 1 || *parallel > prove.MaxParallel {
		fmt.Fprintf(os.Stderr, "prove: -parallel must be 1 to %d\n", prove.MaxParallel)
		os.Exit(2)
	}
	opts := prove.Options{Gno: *gnoBin, MaxAttempts: *maxAttempts, Keep: *keep, Parallel: *parallel}
	if !*quiet {
		opts.Log = stderr
	}
	rep, err := prove.Prove(context.Background(), pkg, rules.Run(pkg, rules.All()), opts)
	if err != nil {
		fmt.Fprintf(stderr, "bouncer: %v\n", err)
		return 1
	}
	b, err := rep.JSON()
	if err != nil {
		fmt.Fprintf(stderr, "bouncer: %v\n", err)
		return 1
	}
	stdout.Write(b)
	return 0
}
