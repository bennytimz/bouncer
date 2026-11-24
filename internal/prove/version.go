package prove

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"sort"
	"strings"

	"github.com/bennytimz/bouncer/internal/rules"
)

// proverSources is the code that decides labels: the runner and every
// generator. Tests are left out of the fingerprint.
//
//go:embed *.go gen/*.go
var proverSources embed.FS

// Fingerprint is the sha256 of the prover's non-test sources, hex encoded.
// Any change to how exploits are generated or judged changes it.
func Fingerprint() string {
	h := sha256.New()
	var names []string
	_ = fs.WalkDir(proverSources, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && !strings.HasSuffix(p, "_test.go") {
			names = append(names, p)
		}
		return nil
	})
	sort.Strings(names)
	for _, n := range names {
		src, _ := proverSources.ReadFile(n)
		h.Write([]byte(n + "\n"))
		h.Write(src)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// ToolVersion is the scanner version recorded in attestations: the release
// plus the prover fingerprint, e.g. "0.1.0+prove.3f2a9c1e5b". Two
// attestations with the same ToolVersion and rule-set hash ran the same
// rules and the same prover.
func ToolVersion() string {
	return rules.ScannerVersion + "+prove." + Fingerprint()[:10]
}
