package main

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/bennytimz/bouncer/internal/chain"
	"github.com/bennytimz/bouncer/internal/mcp"
	"github.com/bennytimz/bouncer/internal/prove"
)

// mcpCmd serves the Model Context Protocol on stdin/stdout. Register it
// with an agent, for example: claude mcp add bouncer -- bouncer mcp
func mcpCmd(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rpc := fs.String("rpc", defaultRPC, "node RPC address, for check")
	registry := fs.String("registry", defaultRegistry, "registry realm path, for check")
	gnoBin := fs.String("gno", "gno", "gno binary, for prove")
	site := fs.String("site", "https://bouncer-scan.vercel.app", "web app, for Passport links")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	s := &mcp.Server{Registry: *registry, Chain: chain.NewClient(*rpc), Gno: *gnoBin, Version: prove.ToolVersion(), Site: *site}
	if err := s.Serve(context.Background(), stdin, stdout); err != nil {
		fmt.Fprintf(stderr, "mcp: %v\n", err)
		return 1
	}
	return 0
}
