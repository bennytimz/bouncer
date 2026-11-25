// Package gate decides whether a package passes an integration policy, the
// way the registry's Check() would decide for an attestation of it. It is
// what bouncer gate and the GitHub Action run on a pull request, before
// anything is deployed.
package gate

import (
	"fmt"
	"strings"

	"github.com/bennytimz/bouncer/internal/report"
	"github.com/bennytimz/bouncer/internal/score"
)

// Dependency statuses, as the registry's DepStatus returns them.
const (
	DepVerified   = "verified"
	DepAtRisk     = "at-risk"
	DepUnverified = "unverified"
)

// Policy mirrors the registry's Policy. Disputes do not apply: there is
// no attestation yet to dispute.
type Policy struct {
	Name                string
	MinScore            int
	AllowProvenCritical bool
	AllowProvenOther    bool
	RequireVerifiedDeps bool
}

// Strict and Standard are the registry's policies of the same names.
func Strict() Policy { return Policy{Name: "strict", MinScore: 90, RequireVerifiedDeps: true} }

func Standard() Policy { return Policy{Name: "standard", MinScore: 75, AllowProvenOther: true} }

// Custom is the registry's Custom(minScore): no PROVEN findings at all.
func Custom(minScore int) Policy { return Policy{Name: "custom", MinScore: minScore} }

// PolicyByName returns strict, standard or custom (at minScore).
func PolicyByName(name string, minScore int) (Policy, error) {
	switch name {
	case "strict":
		return Strict(), nil
	case "standard":
		return Standard(), nil
	case "custom":
		return Custom(minScore), nil
	}
	return Policy{}, fmt.Errorf("unknown policy %q (strict, standard or custom)", name)
}

// Dep is one dependency and its trust status.
type Dep struct {
	Path   string `json:"path"`
	Direct bool   `json:"direct"`
	Status string `json:"status"`
}

// Result is the gate's decision for one package.
type Result struct {
	Package string `json:"package"`
	Policy  string `json:"policy"`
	// Proved is false when the prover did not run: every finding is then
	// a STATIC WARNING, and no PROVEN rule of the policy can fail.
	Proved   bool                   `json:"proved"`
	Findings []report.ProvedFinding `json:"findings"`
	// DepsChecked is false when no registry was asked: dependencies then
	// cost nothing and RequireVerifiedDeps fails.
	DepsChecked bool     `json:"deps_checked"`
	Deps        []Dep    `json:"dependencies,omitempty"`
	Score       int      `json:"score"`
	Grade       string   `json:"grade"`
	Verdict     string   `json:"verdict"`
	Pass        bool     `json:"pass"`
	Reasons     []string `json:"reasons,omitempty"` // why it failed
}

// Evaluate scores the findings and dependencies and applies p.
func Evaluate(pkg string, fs []report.ProvedFinding, proved bool, deps []Dep, depsChecked bool, p Policy) Result {
	r := Result{Package: pkg, Policy: p.Name, Proved: proved, Findings: fs, DepsChecked: depsChecked, Deps: deps}
	if r.Findings == nil {
		r.Findings = []report.ProvedFinding{}
	}
	sf := make([]score.Finding, len(fs))
	for i, f := range fs {
		sf[i] = score.Finding{Severity: f.Severity, Label: f.Proof.Label}
	}
	var d score.Deps
	for _, dep := range deps {
		switch {
		case dep.Status == DepAtRisk && dep.Direct:
			d.DirectAtRisk++
		case dep.Status == DepAtRisk:
			d.IndirectAtRisk++
		case dep.Status == DepUnverified:
			d.Unverified++
		}
	}
	r.Score = score.Score(sf, d)
	r.Grade = score.Grade(r.Score)
	r.Verdict = score.Verdict(sf)

	if r.Score < p.MinScore {
		r.Reasons = append(r.Reasons, fmt.Sprintf("score %d is below the policy minimum %d", r.Score, p.MinScore))
	}
	for _, f := range fs {
		if f.Proof.Label != report.Proven {
			continue
		}
		crit := f.Severity == score.Critical
		if (crit && !p.AllowProvenCritical) || (!crit && !p.AllowProvenOther) {
			r.Reasons = append(r.Reasons, fmt.Sprintf("PROVEN %s %s at %s:%d", f.Severity, f.Rule, f.File, f.Line))
		}
	}
	if p.RequireVerifiedDeps {
		if !depsChecked {
			r.Reasons = append(r.Reasons, "the policy requires verified dependencies, but they were not checked (run with -deps against a registry with API 2)")
		}
		for _, dep := range deps {
			if dep.Status != DepVerified {
				r.Reasons = append(r.Reasons, fmt.Sprintf("dependency %s is %s", dep.Path, dep.Status))
			}
		}
	}
	r.Pass = len(r.Reasons) == 0
	return r
}

var verdictText = map[string]string{
	score.NotRecommended: "🔴 Not recommended for integration",
	score.Review:         "🟠 Review before integration",
	score.Clear:          "🟢 No known Critical or High issues",
}

// Text is the plain summary printed in the job log.
func (r Result) Text() string {
	var b strings.Builder
	status := "PASS"
	if !r.Pass {
		status = "FAIL"
	}
	fmt.Fprintf(&b, "%s %s: %d / %s, %s (policy %s)\n", status, r.Package, r.Score, r.Grade, verdictText[r.Verdict], r.Policy)
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "  %s:%d: %s [%s] %s: %s\n", f.File, f.Line, f.Rule, f.Severity, f.Proof.Label, f.Message)
		if f.Proof.Label == report.Proven && f.Proof.Attack != "" {
			fmt.Fprintf(&b, "    exploit: %s\n", f.Proof.Attack)
		}
		fmt.Fprintf(&b, "    fix: %s\n", f.Fix)
	}
	for _, d := range r.Deps {
		if d.Status != DepVerified {
			fmt.Fprintf(&b, "  dependency %s: %s\n", d.Path, d.Status)
		}
	}
	for _, s := range r.Reasons {
		fmt.Fprintf(&b, "  fails: %s\n", s)
	}
	if !r.Proved && len(r.Findings) > 0 {
		b.WriteString("  note: the prover did not run, so every finding is a STATIC WARNING\n")
	}
	if !r.DepsChecked {
		b.WriteString("  note: dependencies were not checked against a registry\n")
	}
	return b.String()
}

// Markdown renders results for a GitHub job summary or PR comment.
func Markdown(rs []Result) string {
	var b strings.Builder
	b.WriteString("## Bouncer gate\n\n")
	b.WriteString("| Package | Score | Verdict | Policy | Result |\n| --- | --- | --- | --- | --- |\n")
	for _, r := range rs {
		res := "✅ pass"
		if !r.Pass {
			res = "❌ fail"
		}
		fmt.Fprintf(&b, "| `%s` | %d / %s | %s | %s | %s |\n", r.Package, r.Score, r.Grade, verdictText[r.Verdict], r.Policy, res)
	}
	for _, r := range rs {
		if len(r.Findings) == 0 && len(r.Reasons) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n### `%s`\n\n", r.Package)
		if len(r.Findings) > 0 {
			b.WriteString("| Finding | Where | Label | Fix |\n| --- | --- | --- | --- |\n")
			for _, f := range r.Findings {
				fmt.Fprintf(&b, "| %s (%s) | `%s:%d` %s | %s | %s |\n", f.Rule, f.Severity, f.File, f.Line, cell(f.Func), f.Proof.Label, cell(f.Fix))
			}
			b.WriteString("\n")
		}
		for _, f := range r.Findings {
			if f.Proof.Label != report.Proven {
				continue
			}
			before, after := report.EvidenceDiff(f.Proof.Before, f.Proof.After)
			fmt.Fprintf(&b, "<details><summary>%s at %s:%d is PROVEN: %s</summary>\n\n", f.Rule, f.File, f.Line, html(f.Proof.Attack))
			fmt.Fprintf(&b, "Render() before:\n\n```\n%s\n```\n\nafter:\n\n```\n%s\n```\n\nexploit:\n\n```go\n%s\n```\n\n</details>\n\n", before, after, report.DisplayExploit(f.Proof.AttackerSource))
		}
		for _, s := range r.Reasons {
			fmt.Fprintf(&b, "- fails: %s\n", s)
		}
	}
	b.WriteString("\n> " + report.Disclaimer + "\n")
	return b.String()
}

func cell(s string) string {
	return strings.NewReplacer("|", `\|`, "\n", " ").Replace(s)
}

func html(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}
