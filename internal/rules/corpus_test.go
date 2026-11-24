package rules_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/report"
	"github.com/bennytimz/bouncer/internal/rules"
)

var update = flag.Bool("update", false, "rewrite corpus/*/expected.json")

const corpusDir = "../../corpus"

// TestCorpus scans every corpus/<rule>/<fixture> package with all rules and
// requires the output to match corpus/<rule>/expected.json byte for byte.
func TestCorpus(t *testing.T) {
	ruleDirs, err := os.ReadDir(corpusDir)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, rd := range ruleDirs {
		if !rd.IsDir() {
			continue
		}
		n++
		ruleID := strings.ToUpper(rd.Name())
		t.Run(ruleID, func(t *testing.T) {
			dir := filepath.Join(corpusDir, rd.Name())
			// Fixtures: "vulnerable" and "safe" are required; any other
			// directory (such as "unseen") is another vulnerable fixture.
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			reports := map[string]report.Report{}
			for _, e := range entries {
				if !e.IsDir() {
					continue
				}
				pkg, err := parse.LoadDir(filepath.Join(dir, e.Name()))
				if err != nil {
					t.Fatalf("%s: %v", e.Name(), err)
				}
				reports[e.Name()] = report.Scan(pkg, rules.All())
			}
			for _, required := range []string{"vulnerable", "safe"} {
				if _, ok := reports[required]; !ok {
					t.Fatalf("missing corpus/%s/%s", rd.Name(), required)
				}
			}

			// Invariants that hold regardless of expected.json.
			for name, rep := range reports {
				c := count(rep, ruleID)
				if name == "safe" && c != 0 {
					t.Errorf("safe fixture has %d %s findings, want 0", c, ruleID)
				}
				if name != "safe" && c == 0 {
					t.Errorf("%s fixture has no %s finding", name, ruleID)
				}
			}

			got := encode(t, reports)
			path := filepath.Join(dir, "expected.json")
			if *update {
				if err := os.WriteFile(path, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("%v (run go test ./internal/rules -update)", err)
			}
			// Tolerate a CRLF checkout on Windows.
			want = bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))
			if !bytes.Equal(got, want) {
				t.Errorf("scanner output differs from %s\n--- got ---\n%s", filepath.ToSlash(path), got)
			}
		})
	}
	if n == 0 {
		t.Fatal("no corpus rule directories found")
	}
}

func count(r report.Report, rule string) int {
	c := 0
	for _, f := range r.Findings {
		if f.Rule == rule {
			c++
		}
	}
	return c
}

func encode(t *testing.T, v any) []byte {
	t.Helper()
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
