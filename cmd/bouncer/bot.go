package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/bennytimz/bouncer/internal/bot"
	"github.com/bennytimz/bouncer/internal/chain"
	"github.com/bennytimz/bouncer/internal/prove"
)

const (
	defaultRPC      = "https://rpc.onyx.testnets.gno.land:443"
	defaultChainID  = "onyx-1"
	defaultRegistry = "gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3"
	passwordEnv     = "BOUNCER_KEY_PASSWORD"
)

const botUsage = `usage: bouncer bot <stage> [flags]

stages:
  prepare   read open scan requests, fetch, scan and prove; write plans (no key needed)
  submit    send the plans' transactions with gnokey (key password in $` + passwordEnv + `)
  once      prepare, then submit

Run "bouncer bot <stage> -h" for flags.
`

func botCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, botUsage)
		return 2
	}
	stage, args := args[0], args[1:]
	fs := flag.NewFlagSet("bot "+stage, flag.ContinueOnError)
	fs.SetOutput(stderr)
	rpc := fs.String("rpc", defaultRPC, "node RPC address")
	registry := fs.String("registry", defaultRegistry, "registry realm path")
	work := fs.String("work", "bot-work", "work directory for sources, plans, reports and results")
	var prep bot.PrepareConfig
	var sign chain.Signer
	if stage == "prepare" || stage == "once" {
		fs.StringVar(&prep.ReportURLBase, "report-url-base", "", "base URL the reports are published at (<base>/<hash>.json); required")
		fs.StringVar(&prep.Toolchain, "toolchain", "", "gno toolchain version recorded in attestations; required")
		fs.IntVar(&prep.Limit, "limit", 5, "requests per run")
		fs.Func("deps-of", "also scan and attest the on-chain import tree of these packages (comma-separated; the packages themselves are not attested)", func(v string) error {
			for _, p := range strings.Split(v, ",") {
				if p = strings.TrimSpace(p); p != "" {
					prep.DepsOf = append(prep.DepsOf, p)
				}
			}
			return nil
		})
		fs.StringVar(&prep.Prove.Gno, "gno", "gno", "gno binary")
		fs.DurationVar(&prep.Prove.Timeout, "attempt-timeout", 3*time.Minute, "time limit per exploit attempt")
	}
	if stage == "submit" || stage == "once" {
		fs.StringVar(&sign.ChainID, "chain-id", defaultChainID, "chain ID")
		fs.StringVar(&sign.Key, "key", "bouncer", "gnokey key name or address")
		fs.StringVar(&sign.Home, "home", "", "gnokey home (default: gnokey's)")
		fs.StringVar(&sign.Gnokey, "gnokey", "gnokey", "gnokey binary")
		fs.StringVar(&sign.GasFee, "gas-fee", "1000000ugnot", "gas fee per transaction")
		fs.StringVar(&sign.GasWanted, "gas-wanted", "100000000", "gas wanted per transaction")
	}
	switch stage {
	case "prepare", "submit", "once":
	case "-h", "-help", "--help", "help":
		fmt.Fprint(stdout, botUsage)
		return 0
	default:
		fmt.Fprintf(stderr, "bouncer bot: unknown stage %q\n\n%s", stage, botUsage)
		return 2
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	ctx := context.Background()
	if stage == "prepare" || stage == "once" {
		if prep.ReportURLBase == "" || prep.Toolchain == "" {
			fmt.Fprintln(stderr, "bouncer bot: -report-url-base and -toolchain are required")
			return 2
		}
		prep.Client = chain.NewClient(*rpc)
		prep.Registry = *registry
		prep.WorkDir = *work
		prep.Log = stderr
		prep.Prove.Log = stderr
		prep.Prove = withDefaults(prep.Prove)
		plans, err := bot.Prepare(ctx, prep)
		if err != nil {
			fmt.Fprintf(stderr, "bouncer bot: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "%d plan(s) in %s\n", len(plans), *work)
	}
	if stage == "submit" || stage == "once" {
		pw, ok := os.LookupEnv(passwordEnv)
		if !ok {
			fmt.Fprintf(stderr, "bouncer bot: set %s to the key's password\n", passwordEnv)
			return 2
		}
		sign.Password = pw
		sign.Remote = *rpc
		if err := bot.Submit(ctx, bot.SubmitConfig{Signer: sign, Registry: *registry, WorkDir: *work, Log: stderr}); err != nil {
			fmt.Fprintf(stderr, "bouncer bot: %v\n", err)
			return 1
		}
	}
	return 0
}

func withDefaults(o prove.Options) prove.Options {
	if o.Gno == "" {
		o.Gno = "gno"
	}
	return o
}
