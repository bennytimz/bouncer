package chain

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// Signer sends signed calls with the gnokey CLI.
type Signer struct {
	Gnokey    string // binary, default "gnokey"
	Home      string // gnokey home holding Key; "" for gnokey's default
	Key       string // key name or address
	Password  string // read by gnokey from stdin; never logged
	ChainID   string
	Remote    string
	GasFee    string // e.g. 1000000ugnot
	GasWanted string // e.g. 100000000
}

// Call invokes fn on pkgpath with string arguments and returns gnokey's
// output. An error carries gnokey's output, which never includes the
// password.
func (s Signer) Call(ctx context.Context, pkgpath, fn string, args ...string) (string, error) {
	bin := s.Gnokey
	if bin == "" {
		bin = "gnokey"
	}
	argv := []string{"maketx", "call",
		"-pkgpath", pkgpath, "-func", fn,
		"-gas-fee", s.GasFee, "-gas-wanted", s.GasWanted,
		"-broadcast", "-chainid", s.ChainID, "-remote", s.Remote,
		"-insecure-password-stdin"}
	if s.Home != "" {
		argv = append(argv, "-home", s.Home)
	}
	for _, a := range args {
		argv = append(argv, "-args", a)
	}
	argv = append(argv, s.Key)
	cmd := exec.CommandContext(ctx, bin, argv...)
	cmd.Stdin = strings.NewReader(s.Password + "\n")
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	text := out.String()
	if err != nil || !strings.Contains(text, "OK!") {
		return text, fmt.Errorf("%s.%s failed: %s", pkgpath, fn, lastLines(text, 6))
	}
	return text, nil
}

var uintResult = regexp.MustCompile(`(?m)^\((\d+) uint64\)`)

// Uint64Result extracts a "(N uint64)" return value from gnokey output.
func Uint64Result(out string) (string, error) {
	m := uintResult.FindStringSubmatch(out)
	if m == nil {
		return "", errors.New("no uint64 result in gnokey output")
	}
	return m[1], nil
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, " | ")
}
