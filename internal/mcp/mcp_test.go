package mcp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/bennytimz/bouncer/internal/mcp"
)

type fakeChain struct{ asked []string }

func (f *fakeChain) Query(_ context.Context, path string, data []byte) ([]byte, error) {
	f.asked = append(f.asked, path+" "+string(data))
	switch {
	case strings.Contains(string(data), ".Check("):
		return []byte("(false bool)"), nil
	case strings.Contains(string(data), ".Score("):
		return []byte("(75 int)\n(true bool)"), nil
	}
	return nil, nil
}

func session(t *testing.T, s *mcp.Server, lines ...string) []map[string]any {
	t.Helper()
	var out bytes.Buffer
	if err := s.Serve(context.Background(), strings.NewReader(strings.Join(lines, "\n")+"\n"), &out); err != nil {
		t.Fatal(err)
	}
	var resps []map[string]any
	dec := json.NewDecoder(&out)
	for dec.More() {
		var m map[string]any
		if err := dec.Decode(&m); err != nil {
			t.Fatal(err)
		}
		resps = append(resps, m)
	}
	return resps
}

func toolJSON(t *testing.T, resp map[string]any) (map[string]any, bool) {
	t.Helper()
	res := resp["result"].(map[string]any)
	text := res["content"].([]any)[0].(map[string]any)["text"].(string)
	var v map[string]any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatalf("tool text is not JSON: %v\n%s", err, text)
	}
	return v, res["isError"].(bool)
}

func TestHandshakeAndList(t *testing.T) {
	rs := session(t, &mcp.Server{Version: "test"},
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":"p","method":"ping"}`,
		`{"jsonrpc":"2.0","id":3,"method":"resources/list"}`,
		`not json`,
	)
	if len(rs) != 5 { // the notification gets no response
		t.Fatalf("%d responses: %v", len(rs), rs)
	}
	init := rs[0]["result"].(map[string]any)
	if init["protocolVersion"] != "2025-03-26" {
		t.Errorf("protocol: %v", init["protocolVersion"])
	}
	if init["serverInfo"].(map[string]any)["name"] != "bouncer" {
		t.Errorf("serverInfo: %v", init["serverInfo"])
	}
	var names []string
	for _, tl := range rs[1]["result"].(map[string]any)["tools"].([]any) {
		m := tl.(map[string]any)
		names = append(names, m["name"].(string))
		if m["inputSchema"].(map[string]any)["type"] != "object" {
			t.Errorf("%s: inputSchema is not an object", m["name"])
		}
	}
	if strings.Join(names, ",") != "scan,prove,check,rules" {
		t.Errorf("tools: %v", names)
	}
	if rs[2]["id"] != "p" || rs[2]["error"] != nil {
		t.Errorf("ping: %v", rs[2])
	}
	if rs[3]["error"].(map[string]any)["code"].(float64) != -32601 {
		t.Errorf("unknown method: %v", rs[3])
	}
	if rs[4]["error"].(map[string]any)["code"].(float64) != -32700 {
		t.Errorf("parse error: %v", rs[4])
	}
}

func TestUnknownProtocolVersionGetsOurs(t *testing.T) {
	rs := session(t, &mcp.Server{}, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"1999-01-01"}}`)
	if rs[0]["result"].(map[string]any)["protocolVersion"] != mcp.ProtocolVersion {
		t.Errorf("got %v", rs[0])
	}
}

func TestScanTool(t *testing.T) {
	rs := session(t, &mcp.Server{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"scan","arguments":{"path":"../../corpus/b13/vulnerable"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"scan","arguments":{"path":"../../corpus/b13/safe"}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"scan","arguments":{}}}`,
	)
	v, isErr := toolJSON(t, rs[0])
	fs := v["findings"].([]any)
	if isErr || len(fs) != 1 || fs[0].(map[string]any)["rule"] != "B13" {
		t.Errorf("vulnerable: %v", v)
	}
	if rs[0]["result"].(map[string]any)["structuredContent"] == nil {
		t.Error("no structuredContent")
	}
	v, _ = toolJSON(t, rs[1])
	if len(v["findings"].([]any)) != 0 {
		t.Errorf("safe: %v", v)
	}
	v, isErr = toolJSON(t, rs[2])
	if !isErr || v["error"] != "path is required" {
		t.Errorf("missing path: %v", v)
	}
}

func TestCheckTool(t *testing.T) {
	fc := &fakeChain{}
	s := &mcp.Server{Registry: "gno.land/r/x/bouncer/v3", Chain: fc, Site: "https://site"}
	rs := session(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"check","arguments":{"pkgpath":"gno.land/r/x/vault/v1"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"check","arguments":{"pkgpath":"gno.land/r/x/vault/v1","policy":"custom","min_score":60}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"check","arguments":{"pkgpath":"gno.land/r/x\") + Admin(\""}}}`,
	)
	v, isErr := toolJSON(t, rs[0])
	if isErr || v["pass"] != false || v["score"].(float64) != 75 || v["attested"] != true || v["policy"] != "standard" || v["passport"] != "https://site/p/gno.land/r/x/vault/v1" {
		t.Errorf("standard: %v", v)
	}
	if got := fc.asked[0]; got != `vm/qeval gno.land/r/x/bouncer/v3.Check("gno.land/r/x/vault/v1", Standard())` {
		t.Errorf("query: %s", got)
	}
	if got := fc.asked[2]; got != `vm/qeval gno.land/r/x/bouncer/v3.Check("gno.land/r/x/vault/v1", Custom(60))` {
		t.Errorf("custom query: %s", got)
	}
	if _, isErr := toolJSON(t, rs[2]); !isErr {
		t.Error("an expression in pkgpath was accepted")
	}
	if len(fc.asked) != 4 {
		t.Errorf("queries: %v", fc.asked)
	}
}

func TestRulesTool(t *testing.T) {
	rs := session(t, &mcp.Server{}, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"rules","arguments":{}}}`)
	v, _ := toolJSON(t, rs[0])
	got := v["rules"].([]any)
	if len(got) < 9 || got[0].(map[string]any)["id"] != "B01" || got[0].(map[string]any)["label"] != "PROVEN or NOT REPRODUCED" {
		t.Errorf("rules: %v", got)
	}
}
