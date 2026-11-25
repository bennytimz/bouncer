package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGateExitCodes(t *testing.T) {
	summary := filepath.Join(t.TempDir(), "summary.md")
	cases := []struct {
		args []string
		code int
		out  string
	}{
		{[]string{"-prove=false", "../../corpus/b03/safe"}, 0, "PASS"},
		// Unproven, the B03 critical warning costs 15: 85 passes custom(75)...
		{[]string{"-prove=false", "../../corpus/b03/vulnerable"}, 0, "STATIC WARNING"},
		// ...but not a stricter bar.
		{[]string{"-prove=false", "-min-score", "90", "../../corpus/b03/vulnerable"}, 1, "below the policy minimum 90"},
		{[]string{"-prove=false", "-policy", "strict", "../../corpus/b03/safe"}, 1, "not checked"},
		{[]string{"-prove=false", "-summary", summary, "../../corpus/b03/safe", "../../corpus/b03/vulnerable"}, 0, ""},
		{[]string{"-policy", "lenient", "../../corpus/b03/safe"}, 2, ""},
		{[]string{"-parallel", "9", "../../corpus/b03/safe"}, 2, ""},
		{[]string{}, 2, ""},
		{[]string{"-prove=false", "no/such/dir"}, 2, ""},
	}
	for _, c := range cases {
		var stdout, stderr bytes.Buffer
		code := run(append([]string{"gate"}, c.args...), &stdout, &stderr)
		if code != c.code || !strings.Contains(stdout.String(), c.out) {
			t.Errorf("gate %q: exit %d, want %d\nstdout: %s\nstderr: %s", c.args, code, c.code, stdout.String(), stderr.String())
		}
	}
	md, err := os.ReadFile(summary)
	if err != nil || !strings.Contains(string(md), "## Bouncer gate") || strings.Count(string(md), "✅ pass") != 2 {
		t.Errorf("summary: %v\n%s", err, md)
	}
}
