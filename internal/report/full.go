package report

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"
	"strings"

	"github.com/bennytimz/bouncer/internal/deps"
	"github.com/bennytimz/bouncer/internal/parse"
)

// FullReport is the complete, published result of one scan. Its sha256 is
// the attestation's report hash.
type FullReport struct {
	Package        string          `json:"package"`
	SourceHash     string          `json:"source_hash"`
	ScannerVersion string          `json:"scanner_version"`
	RulesetHash    string          `json:"ruleset_hash"`
	Toolchain      string          `json:"toolchain"`
	Files          []string        `json:"files"`
	Findings       []ProvedFinding `json:"findings"`
	// Dependencies is the import tree sent to the registry (gno.land
	// packages only). Their trust is read from the registry, not here.
	Dependencies []Dep `json:"dependencies,omitempty"`
	// TestEnvironment explains artifacts of the test harness in the
	// before and after output (TestEnvNote).
	TestEnvironment string `json:"test_environment,omitempty"`
	Disclaimer      string `json:"disclaimer"`
}

// Disclaimer is the same sentence every Passport shows.
const Disclaimer = "A high score means Bouncer found no issues with its current rules. It is not a guarantee of safety."

// JSON encodes r deterministically. Infrastructure retries are left out:
// they record toolchain flakes, not the result, and two honest scans of the
// same source must produce the same bytes (a dispute is settled by
// comparing report hashes).
func (r FullReport) JSON() ([]byte, error) {
	fs := make([]ProvedFinding, len(r.Findings))
	copy(fs, r.Findings)
	for i := range fs {
		fs[i].Proof.InfraRetries = nil
	}
	r.Findings = fs
	return encode(r)
}

// Hash is the hex sha256 of b.
func Hash(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// SourceHash is the sha256 of a package's production files: for each file
// in name order, its name, a newline, its length, a newline and its bytes.
func SourceHash(pkg *parse.Package) string {
	files := append([]*parse.File(nil), pkg.Files...)
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	h := sha256.New()
	for _, f := range files {
		h.Write([]byte(f.Name + "\n" + strconv.Itoa(len(f.Src)) + "\n"))
		h.Write(f.Src)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// DisplayExploit is the attacker source as the Passport shows it: the
// lines that print Bouncer's evidence markers are removed. The report keeps
// the exact source that ran.
func DisplayExploit(src string) string {
	var out []string
	for _, l := range strings.Split(src, "\n") {
		if strings.Contains(l, `"BOUNCER-`) {
			continue
		}
		out = append(out, l)
	}
	return strings.TrimRight(strings.Join(out, "\n"), "\n")
}

// FitEvidence shortens before and after to at most max bytes each, keeping
// the lines where they differ and a little context, with "..." marking
// cuts. Short inputs come back unchanged.
func FitEvidence(before, after string, max int) (string, string) {
	if len(before) <= max && len(after) <= max {
		return before, after
	}
	b, a := strings.Split(before, "\n"), strings.Split(after, "\n")
	pre := 0
	for pre < len(b) && pre < len(a) && b[pre] == a[pre] {
		pre++
	}
	suf := 0
	for suf < len(b)-pre && suf < len(a)-pre && b[len(b)-1-suf] == a[len(a)-1-suf] {
		suf++
	}
	for ctx := 3; ctx >= 0; ctx-- {
		fb, fa := window(b, pre, suf, ctx), window(a, pre, suf, ctx)
		if len(fb) <= max && len(fa) <= max {
			return fb, fa
		}
	}
	return clipBytes(window(b, pre, suf, 0), max), clipBytes(window(a, pre, suf, 0), max)
}

func window(lines []string, pre, suf, ctx int) string {
	from := max(pre-ctx, 0)
	to := min(len(lines)-suf+ctx, len(lines))
	var out []string
	if from > 0 {
		out = append(out, "...")
	}
	out = append(out, lines[from:to]...)
	if to < len(lines) {
		out = append(out, "...")
	}
	return strings.Join(out, "\n")
}

func clipBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	s = s[:n-4]
	for len(s) > 0 && s[len(s)-1]&0xC0 == 0x80 { // inside a UTF-8 sequence
		s = s[:len(s)-1]
	}
	if len(s) > 0 && s[len(s)-1] >= 0xC0 { // a lead byte with its tail cut
		s = s[:len(s)-1]
	}
	return s + "\n..."
}

// Dep is one dependency in a report (see internal/deps).
type Dep = deps.Dep
