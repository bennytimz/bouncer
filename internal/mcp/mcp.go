// Package mcp is Bouncer's Model Context Protocol server: newline-delimited
// JSON-RPC 2.0 over stdio, so a coding agent can scan, prove and check Gno
// packages while it writes them. Tools:
//
//   - scan:  run the rules on a local package directory
//   - prove: scan, then run generated exploits for each finding (needs gno)
//   - check: ask the live registry whether a deployed package passes a policy
//   - rules: list the rules, with severity, guide section and generator
//
// Only tools are offered (no resources or prompts). Requests are answered
// one at a time, in order.
package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/prove"
	"github.com/bennytimz/bouncer/internal/report"
	"github.com/bennytimz/bouncer/internal/rules"
)

// ProtocolVersion is the newest MCP revision this server speaks. A client
// asking for an older one it lists in supported gets that one back.
const ProtocolVersion = "2025-06-18"

var supported = map[string]bool{"2025-06-18": true, "2025-03-26": true, "2024-11-05": true}

// Querier evaluates a read-only expression in a realm (vm/qeval).
type Querier interface {
	Query(ctx context.Context, path string, data []byte) ([]byte, error)
}

// Server answers MCP requests.
type Server struct {
	Registry string  // registry realm path
	Chain    Querier // for check
	Gno      string  // gno binary, for prove
	Version  string  // reported as serverInfo.version
	// Site is the web app's base URL, for Passport links.
	Site string
}

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Serve reads requests from in until EOF and writes responses to out.
func (s *Server) Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	enc := json.NewEncoder(out)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var req request
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			if err := enc.Encode(response{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{-32700, "parse error"}}); err != nil {
				return err
			}
			continue
		}
		res, rerr := s.handle(ctx, req)
		if len(req.ID) == 0 { // a notification: no response
			continue
		}
		resp := response{JSONRPC: "2.0", ID: req.ID, Result: res, Error: rerr}
		if rerr == nil && res == nil {
			resp.Result = struct{}{}
		}
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return sc.Err()
}

func (s *Server) handle(ctx context.Context, req request) (any, *rpcError) {
	switch req.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &p)
		v := ProtocolVersion
		if supported[p.ProtocolVersion] {
			v = p.ProtocolVersion
		}
		return map[string]any{
			"protocolVersion": v,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "bouncer", "title": "Bouncer", "version": s.Version},
			"instructions": "Bouncer checks Gno realms against the Gno security guide. Use scan on a package directory while writing code, " +
				"prove to get a working exploit for each finding (PROVEN) or NOT REPRODUCED, and check before integrating a deployed package. " +
				"A finding labelled PROVEN comes with an exploit that ran; a high score is not a guarantee of safety.",
		}, nil
	case "ping":
		return struct{}{}, nil
	case "notifications/initialized", "notifications/cancelled":
		return nil, nil
	case "tools/list":
		return map[string]any{"tools": tools}, nil
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, &rpcError{-32602, "invalid params"}
		}
		var out any
		var err error
		switch p.Name {
		case "scan":
			out, err = s.scan(p.Arguments)
		case "prove":
			out, err = s.prove(ctx, p.Arguments)
		case "check":
			out, err = s.check(ctx, p.Arguments)
		case "rules":
			out = s.rules()
		default:
			return nil, &rpcError{-32602, "unknown tool: " + p.Name}
		}
		if err != nil {
			return toolResult(map[string]string{"error": err.Error()}, true), nil
		}
		return toolResult(out, false), nil
	}
	if strings.HasPrefix(req.Method, "notifications/") {
		return nil, nil
	}
	return nil, &rpcError{-32601, "method not found: " + req.Method}
}

func toolResult(v any, isError bool) map[string]any {
	b, _ := json.MarshalIndent(v, "", "  ")
	r := map[string]any{"content": []map[string]any{{"type": "text", "text": string(b)}}, "isError": isError}
	if !isError {
		r["structuredContent"] = v
	}
	return r
}

var tools = []map[string]any{
	{
		"name":        "scan",
		"title":       "Scan a Gno package",
		"description": "Run Bouncer's rules on a local Gno package directory (with a gnomod.toml). Returns the findings, each with its rule, severity, file and line, message, fix and guide section. Fast; runs no code.",
		"inputSchema": obj(map[string]any{"path": str("Package directory on this machine")}, "path"),
		"annotations": map[string]any{"readOnlyHint": true, "openWorldHint": false},
	},
	{
		"name":  "prove",
		"title": "Prove findings with generated exploits",
		"description": "Scan a local Gno package, then write and run an attacker realm for every finding whose rule has a generator (B01, B03, B05), under gno test. " +
			"Each finding comes back PROVEN (with the exploit source and the state before and after), NOT REPRODUCED, or STATIC WARNING. Needs the gno toolchain; can take minutes.",
		"inputSchema": obj(map[string]any{"path": str("Package directory on this machine")}, "path"),
		"annotations": map[string]any{"readOnlyHint": true, "openWorldHint": false},
	},
	{
		"name":  "check",
		"title": "Check a deployed package against a policy",
		"description": "Ask the live Bouncer registry on the Gno testnet whether a deployed package passes an integration policy, the same Check() other realms call: " +
			"standard (score >= 75, no PROVEN Critical or High), strict (score >= 90, no PROVEN findings, verified dependencies, no open disputes) or custom with min_score. Returns pass, the score and the Passport link.",
		"inputSchema": obj(map[string]any{
			"pkgpath":   str("Deployed package path, such as gno.land/r/<address>/vault/v2"),
			"policy":    map[string]any{"type": "string", "enum": []string{"standard", "strict", "custom"}, "default": "standard"},
			"min_score": map[string]any{"type": "integer", "minimum": 0, "maximum": 100, "description": "Minimum score, for custom (default 75)"},
		}, "pkgpath"),
		"annotations": map[string]any{"readOnlyHint": true, "openWorldHint": true},
	},
	{
		"name":        "rules",
		"title":       "List Bouncer's rules",
		"description": "List every rule: ID, title, severity, the guide section it enforces (with a link) and whether Bouncer has an exploit generator for it.",
		"inputSchema": obj(map[string]any{}),
		"annotations": map[string]any{"readOnlyHint": true, "openWorldHint": false},
	},
}

func obj(props map[string]any, required ...string) map[string]any {
	o := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		o["required"] = required
	}
	return o
}

func str(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }

func pathArg(raw json.RawMessage) (string, error) {
	var a struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(raw, &a); err != nil || a.Path == "" {
		return "", fmt.Errorf("path is required")
	}
	return a.Path, nil
}

func (s *Server) scan(raw json.RawMessage) (any, error) {
	dir, err := pathArg(raw)
	if err != nil {
		return nil, err
	}
	pkg, err := parse.LoadDir(dir)
	if err != nil {
		return nil, err
	}
	return report.Scan(pkg, rules.All()), nil
}

func (s *Server) prove(ctx context.Context, raw json.RawMessage) (any, error) {
	dir, err := pathArg(raw)
	if err != nil {
		return nil, err
	}
	pkg, err := parse.LoadDir(dir)
	if err != nil {
		return nil, err
	}
	return prove.Prove(ctx, pkg, rules.Run(pkg, rules.All()), prove.Options{Gno: s.Gno})
}

var pkgPathRE = regexp.MustCompile(`^gno\.land/[rp]/[a-z0-9_][a-z0-9_./-]*$`)

// CheckResult is the check tool's answer.
type CheckResult struct {
	Package  string `json:"package"`
	Policy   string `json:"policy"`
	Pass     bool   `json:"pass"`
	Attested bool   `json:"attested"`
	Score    *int   `json:"score,omitempty"`
	Passport string `json:"passport"`
	Registry string `json:"registry"`
}

func (s *Server) check(ctx context.Context, raw json.RawMessage) (any, error) {
	var a struct {
		Pkgpath  string `json:"pkgpath"`
		Policy   string `json:"policy"`
		MinScore *int   `json:"min_score"`
	}
	if err := json.Unmarshal(raw, &a); err != nil {
		return nil, fmt.Errorf("invalid arguments: %v", err)
	}
	if !pkgPathRE.MatchString(a.Pkgpath) || strings.Contains(a.Pkgpath, "..") {
		return nil, fmt.Errorf("pkgpath must look like gno.land/r/<namespace>/<name>")
	}
	var policyExpr, name string
	switch a.Policy {
	case "", "standard":
		policyExpr, name = "Standard()", "standard"
	case "strict":
		policyExpr, name = "Strict()", "strict"
	case "custom":
		min := 75
		if a.MinScore != nil {
			min = *a.MinScore
		}
		if min < 0 || min > 100 {
			return nil, fmt.Errorf("min_score must be 0 to 100")
		}
		policyExpr, name = "Custom("+strconv.Itoa(min)+")", "custom("+strconv.Itoa(min)+")"
	default:
		return nil, fmt.Errorf("policy must be standard, strict or custom")
	}
	if s.Chain == nil {
		return nil, fmt.Errorf("no chain connection")
	}
	q := strconv.Quote(a.Pkgpath)
	out, err := s.Chain.Query(ctx, "vm/qeval", []byte(s.Registry+".Check("+q+", "+policyExpr+")"))
	if err != nil {
		return nil, err
	}
	pass, ok := parseBools(string(out))
	if !ok || len(pass) != 1 {
		return nil, fmt.Errorf("unexpected Check result: %.80q", out)
	}
	r := CheckResult{Package: a.Pkgpath, Policy: name, Pass: pass[0], Registry: s.Registry,
		Passport: strings.TrimSuffix(s.Site, "/") + "/p/" + a.Pkgpath}
	if out, err := s.Chain.Query(ctx, "vm/qeval", []byte(s.Registry+".Score("+q+")")); err == nil {
		if m := scoreRE.FindStringSubmatch(strings.TrimSpace(string(out))); m != nil && m[2] == "true" {
			n, _ := strconv.Atoi(m[1])
			r.Score, r.Attested = &n, true
		}
	}
	return r, nil
}

var (
	boolRE  = regexp.MustCompile(`\((true|false) bool\)`)
	scoreRE = regexp.MustCompile(`^\((-?[0-9]+) int\)\s*\((true|false) bool\)$`)
)

func parseBools(s string) ([]bool, bool) {
	ms := boolRE.FindAllStringSubmatch(s, -1)
	if ms == nil {
		return nil, false
	}
	var out []bool
	for _, m := range ms {
		out = append(out, m[1] == "true")
	}
	return out, true
}

type ruleOut struct {
	rules.Info
	GuideURL string `json:"guide_url"`
	Label    string `json:"label"` // what a finding of this rule can become
}

func (s *Server) rules() any {
	var out []ruleOut
	for _, in := range rules.Infos {
		l := "STATIC WARNING"
		if in.Generator {
			l = "PROVEN or NOT REPRODUCED"
		}
		out = append(out, ruleOut{in, in.GuideURL(), l})
	}
	return map[string]any{"rules": out}
}
