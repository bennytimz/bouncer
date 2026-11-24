// Package report builds Bouncer's scan reports.
//
// A report is deterministic: the same source and rule set give the same
// bytes. It holds no timestamps, absolute paths or machine details.
package report

import (
	"bytes"
	"encoding/json"

	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/rules"
)

// Report is the result of scanning one package.
type Report struct {
	Package string `json:"package"`
	// Files lists the files scanned, so an empty or wrong scan is visible.
	Files    []string        `json:"files"`
	Findings []rules.Finding `json:"findings"`
}

// Scan runs rs over pkg.
func Scan(pkg *parse.Package, rs []rules.Rule) Report {
	return Report{
		Package:  pkg.Path,
		Files:    pkg.FileNames(),
		Findings: rules.Run(pkg, rs),
	}
}

// JSON encodes r with two-space indentation and a trailing newline.
// HTML escaping is off so messages read as written.
func (r Report) JSON() ([]byte, error) { return encode(r) }

func encode(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
