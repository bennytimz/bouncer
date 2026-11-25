package report

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/bennytimz/bouncer/internal/rules"
)

func TestSourceHashOrderAndContent(t *testing.T) {
	a := loadSrc(t, "package s\n")
	h1, h2 := SourceHash(a), SourceHash(a)
	if h1 != h2 || len(h1) != 64 {
		t.Fatal("unstable")
	}
	b := loadSrc(t, "package s\n\n")
	if SourceHash(b) == h1 {
		t.Fatal("content change not reflected")
	}
}

func TestDisplayExploit(t *testing.T) {
	src := "package attacker\n\tprintln(\"BOUNCER-abc:BEGIN-BEFORE\")\n\tx()\n\tprintln(\"BOUNCER-abc:OBS a\", 1)\n"
	if got := DisplayExploit(src); got != "package attacker\n\tx()" {
		t.Fatalf("%q", got)
	}
}

func TestFitEvidence(t *testing.T) {
	b, a := FitEvidence("x", "y", 10)
	if b != "x" || a != "y" {
		t.Fatal("short input changed")
	}
	var lines []string
	for i := 0; i < 200; i++ {
		lines = append(lines, "| row | 1000 |")
	}
	before := strings.Join(lines, "\n")
	after := strings.Join(append(append(append([]string{}, lines[:100]...), "| bouncer-probe | 0 |"), lines[100:]...), "\n")
	fb, fa := FitEvidence(before, after, 300)
	if len(fb) > 300 || len(fa) > 300 {
		t.Fatalf("too long: %d %d", len(fb), len(fa))
	}
	if !strings.Contains(fa, "| bouncer-probe | 0 |") || strings.Contains(fb, "bouncer-probe") {
		t.Fatalf("diff lost:\n%s\n---\n%s", fb, fa)
	}
	if !strings.HasPrefix(fa, "...\n") || !strings.HasSuffix(fa, "\n...") {
		t.Fatalf("cuts not marked:\n%s", fa)
	}
	// One enormous line is clipped on a rune boundary.
	fb, _ = FitEvidence(strings.Repeat("é", 1000), "z", 101)
	if len(fb) > 101 || !utf8.ValidString(fb) {
		t.Fatalf("len %d valid %v", len(fb), utf8.ValidString(fb))
	}
}

// A re-scan that needed an infrastructure retry must hash the same as one
// that did not: disputes are settled by comparing report hashes.
func TestFullReportIgnoresInfraRetries(t *testing.T) {
	f := ProvedFinding{Finding: rules.Finding{Rule: "B01", Severity: "high", File: "a.gno", Line: 3}, Proof: Proof{Label: Proven, Attempts: 2}}
	clean := FullReport{Package: "gno.land/r/demo/x", Findings: []ProvedFinding{f}}
	f.Proof.InfraRetries = []string{"attempt 1: [setup failed] on a cached dependency"}
	flaky := FullReport{Package: "gno.land/r/demo/x", Findings: []ProvedFinding{f}}
	a, _ := clean.JSON()
	b, _ := flaky.JSON()
	if Hash(a) != Hash(b) {
		t.Errorf("report hash depends on infrastructure retries:\n%s\n%s", a, b)
	}
	if len(flaky.Findings[0].Proof.InfraRetries) != 1 {
		t.Error("JSON must not modify the report it encodes")
	}
}
