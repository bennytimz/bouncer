// Package sarif writes Bouncer findings as SARIF 2.1.0, the format GitHub
// code scanning reads (upload it with github/codeql-action/upload-sarif).
package sarif

import (
	"encoding/json"
	"path"
	"strings"

	"github.com/bennytimz/bouncer/internal/rules"
)

// Schema is the SARIF 2.1.0 JSON schema.
const Schema = "https://json.schemastore.org/sarif-2.1.0.json"

// Entry is one finding to report.
type Entry struct {
	// Dir is the package directory, relative to the repository root, so
	// GitHub can place the finding on the file ("" for the root).
	Dir     string
	Finding rules.Finding
	// Label is PROVEN, NOT REPRODUCED or STATIC WARNING ("" when the
	// prover did not run). Attack is the PROVEN exploit's one-line summary.
	Label  string
	Attack string
}

type log struct {
	Schema  string `json:"$schema"`
	Version string `json:"version"`
	Runs    []run  `json:"runs"`
}

type run struct {
	Tool    tool     `json:"tool"`
	Results []result `json:"results"`
}

type tool struct {
	Driver driver `json:"driver"`
}

type driver struct {
	Name           string `json:"name"`
	InformationURI string `json:"informationUri"`
	Version        string `json:"version"`
	Rules          []rule `json:"rules"`
}

type text struct {
	Text string `json:"text"`
}

type rule struct {
	ID                   string         `json:"id"`
	Name                 string         `json:"name"`
	ShortDescription     text           `json:"shortDescription"`
	FullDescription      text           `json:"fullDescription"`
	HelpURI              string         `json:"helpUri"`
	Help                 text           `json:"help"`
	DefaultConfiguration config         `json:"defaultConfiguration"`
	Properties           map[string]any `json:"properties"`
}

type config struct {
	Level string `json:"level"`
}

type result struct {
	RuleID       string         `json:"ruleId"`
	RuleIndex    int            `json:"ruleIndex"`
	Level        string         `json:"level"`
	Message      text           `json:"message"`
	Locations    []location     `json:"locations"`
	Suppressions []suppression  `json:"suppressions,omitempty"`
	Properties   map[string]any `json:"properties,omitempty"`
}

type location struct {
	PhysicalLocation physical `json:"physicalLocation"`
}

type physical struct {
	ArtifactLocation artifact `json:"artifactLocation"`
	Region           region   `json:"region"`
}

type artifact struct {
	URI       string `json:"uri"`
	URIBaseID string `json:"uriBaseId"`
}

type region struct {
	StartLine   int `json:"startLine"`
	StartColumn int `json:"startColumn,omitempty"`
}

type suppression struct {
	Kind          string `json:"kind"`
	Justification string `json:"justification"`
}

// level and security-severity (GitHub's 0-10 scale) for a severity.
func level(sev string) (string, string) {
	switch sev {
	case rules.Critical:
		return "error", "9.5"
	case rules.High:
		return "error", "8.0"
	}
	return "warning", "5.0"
}

// Build returns the SARIF log for entries. version is the scanner version.
func Build(entries []Entry, version string) ([]byte, error) {
	d := driver{Name: "Bouncer", InformationURI: "https://bouncer-scan.vercel.app/methodology", Version: version, Rules: []rule{}}
	index := map[string]int{}
	for _, in := range rules.Infos {
		lvl, sec := level(in.Severity)
		index[in.ID] = len(d.Rules)
		d.Rules = append(d.Rules, rule{
			ID:                   in.ID,
			Name:                 in.Title,
			ShortDescription:     text{in.Title},
			FullDescription:      text{in.Catches},
			HelpURI:              "https://bouncer-scan.vercel.app/wanted/" + strings.ToLower(in.ID),
			Help:                 text{in.Catches + " Guide: " + in.Guide + " (" + in.GuideURL() + ")."},
			DefaultConfiguration: config{lvl},
			Properties:           map[string]any{"tags": []string{"security", "gno"}, "security-severity": sec, "precision": "high"},
		})
	}
	results := []result{}
	for _, e := range entries {
		f := e.Finding
		lvl, _ := level(f.Severity)
		msg := f.Message + " Fix: " + f.Fix
		if e.Label != "" {
			msg = e.Label + ": " + msg
		}
		if e.Attack != "" {
			msg += " Exploit: " + e.Attack
		}
		r := result{
			RuleID:    f.Rule,
			RuleIndex: index[f.Rule],
			Level:     lvl,
			Message:   text{msg},
			Locations: []location{{physical{
				ArtifactLocation: artifact{URI: path.Join(strings.TrimPrefix(e.Dir, "./"), f.File), URIBaseID: "%SRCROOT%"},
				Region:           region{StartLine: f.Line, StartColumn: f.Column},
			}}},
		}
		if e.Label != "" {
			r.Properties = map[string]any{"label": e.Label}
		}
		if f.Suppressed != "" {
			r.Suppressions = []suppression{{Kind: "inSource", Justification: f.Suppressed}}
		}
		results = append(results, r)
	}
	b, err := json.MarshalIndent(log{Schema: Schema, Version: "2.1.0", Runs: []run{{Tool: tool{d}, Results: results}}}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}
