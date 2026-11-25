// Package chain reads from and writes to a Gno chain: ABCI queries over the
// RPC's HTTP endpoint for reads, and the gnokey CLI for signed calls.
package chain

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Client queries a node's RPC.
type Client struct {
	RPC  string // e.g. https://rpc.onyx.testnets.gno.land:443
	HTTP *http.Client
}

// NewClient returns a Client with a 30s timeout.
func NewClient(rpc string) *Client {
	return &Client{RPC: strings.TrimRight(rpc, "/"), HTTP: &http.Client{Timeout: 30 * time.Second}}
}

type abciResponse struct {
	Result struct {
		Response struct {
			ResponseBase struct {
				Error json.RawMessage `json:"Error"`
				Data  string          `json:"Data"`
				Log   string          `json:"Log"`
			} `json:"ResponseBase"`
		} `json:"response"`
	} `json:"result"`
	Error json.RawMessage `json:"error"`
}

// Query runs an ABCI query and returns its data.
func (c *Client) Query(ctx context.Context, path string, data []byte) ([]byte, error) {
	u := c.RPC + "/abci_query?path=" + url.QueryEscape(strconv.Quote(path)) + "&data=0x" + hex.EncodeToString(data)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", path, resp.StatusCode)
	}
	var r abciResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("%s: bad response: %w", path, err)
	}
	if len(r.Error) > 0 && string(r.Error) != "null" {
		return nil, fmt.Errorf("%s: %s", path, r.Error)
	}
	base := r.Result.Response.ResponseBase
	if len(base.Error) > 0 && string(base.Error) != "null" {
		msg := strings.TrimSpace(base.Log)
		if msg == "" {
			msg = string(base.Error)
		}
		return nil, fmt.Errorf("%s: %s", path, errorMessage(msg))
	}
	return base64.StdEncoding.DecodeString(base.Data)
}

// EvalString evaluates expr in pkgpath (vm/qeval) and returns its string
// result. expr must return exactly one string.
func (c *Client) EvalString(ctx context.Context, pkgpath, expr string) (string, error) {
	out, err := c.Query(ctx, "vm/qeval", []byte(pkgpath+"."+expr))
	if err != nil {
		return "", err
	}
	return ParseStringResult(string(out))
}

// ParseStringResult decodes a qeval result of the form ("..." string).
func ParseStringResult(s string) (string, error) {
	s = strings.TrimSpace(s)
	inner, ok := strings.CutPrefix(s, "(")
	if ok {
		inner, ok = strings.CutSuffix(inner, " string)")
	}
	if !ok {
		return "", fmt.Errorf("not a single string result: %.80q", s)
	}
	return strconv.Unquote(inner)
}

var safeFileName = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*\.gno$`)

// FetchPackage writes pkgpath's production .gno files into dir (vm/qfile),
// plus a fresh gnomod.toml naming pkgpath. The chain's own gnomod.toml is
// not used: Bouncer runs this code, so nothing in it may point the
// toolchain elsewhere. It returns the file names written.
func (c *Client) FetchPackage(ctx context.Context, pkgpath, dir string) ([]string, error) {
	list, err := c.Query(ctx, "vm/qfile", []byte(pkgpath))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, name := range strings.Split(strings.TrimSpace(string(list)), "\n") {
		if !safeFileName.MatchString(name) || strings.HasSuffix(name, "_test.gno") || strings.HasSuffix(name, "_filetest.gno") {
			continue
		}
		names = append(names, name)
	}
	if len(names) == 0 {
		return nil, errors.New("the package has no .gno source files on chain")
	}
	if len(names) > 200 {
		return nil, fmt.Errorf("the package has %d files; the bot scans at most 200", len(names))
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	for _, name := range names {
		src, err := c.Query(ctx, "vm/qfile", []byte(pkgpath+"/"+name))
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(dir, name), src, 0o644); err != nil {
			return nil, err
		}
	}
	mod := "module = " + strconv.Quote(pkgpath) + "\ngno = \"0.9\"\n"
	if err := os.WriteFile(filepath.Join(dir, "gnomod.toml"), []byte(mod), 0o644); err != nil {
		return nil, err
	}
	return names, nil
}

var traceMsg = regexp.MustCompile(`(?m)^\s+\d+\s+\S+ - (.+)$`)

// errorMessage picks the human message out of a node's error log: the
// first "Msg Traces" entry, or else the first line that is not a banner.
func errorMessage(log string) string {
	if m := traceMsg.FindStringSubmatch(log); m != nil {
		return strings.TrimSpace(m[1])
	}
	for _, l := range strings.Split(log, "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "--=") {
			return l
		}
	}
	return "unknown error"
}

var intResult = regexp.MustCompile(`^\((-?[0-9]+) int\)$`)

// EvalInt evaluates expr in pkgpath (vm/qeval); expr must return one int.
func (c *Client) EvalInt(ctx context.Context, pkgpath, expr string) (int, error) {
	out, err := c.Query(ctx, "vm/qeval", []byte(pkgpath+"."+expr))
	if err != nil {
		return 0, err
	}
	m := intResult.FindStringSubmatch(strings.TrimSpace(string(out)))
	if m == nil {
		return 0, fmt.Errorf("not a single int result: %.80q", out)
	}
	return strconv.Atoi(m[1])
}
