package rules

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"sort"
)

// ScannerVersion is Bouncer's version, recorded in every attestation.
const ScannerVersion = "0.1.0"

// ruleSources is the code that decides findings. Every rule file is listed
// (TestRuleSourcesCoverRules checks), so changing any rule changes
// RulesetHash.
//
//go:embed rules.go b01.go b03.go b04.go b05.go b08.go b10.go b11.go b13.go b14.go
var ruleSources embed.FS

// RulesetHash is the sha256 of the scanner version and the rule sources,
// hex encoded. Two scans with the same hash ran the same rules.
func RulesetHash() string {
	h := sha256.New()
	h.Write([]byte("bouncer " + ScannerVersion + "\n"))
	names, _ := fs.Glob(ruleSources, "*.go")
	sort.Strings(names)
	for _, n := range names {
		src, _ := ruleSources.ReadFile(n)
		h.Write([]byte(n + "\n"))
		h.Write(src)
	}
	return hex.EncodeToString(h.Sum(nil))
}
