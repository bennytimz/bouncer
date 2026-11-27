// Package score is the public scoring formula (CLAUDE.md §8) and the
// integration policies, for use off-chain by bouncer gate. The registry
// realm has the same formula and policies (realms/r/bouncer/v3/score.gno,
// reads.gno), and that copy is authoritative; TestMatchesRealm runs both on
// the same cases so they cannot drift.
package score

import "strconv"

// Labels and severities, as the prover and the realm write them.
const (
	Proven   = "PROVEN"
	Critical = "critical"
	High     = "high"
)

// Verdicts, as the realm stores them.
const (
	NotRecommended = "not-recommended" // any PROVEN Critical or High
	Review         = "review"          // any Critical or High warning
	Clear          = "clear"           // no known Critical or High issues
)

// Finding is what the formula reads from a finding.
type Finding struct {
	Severity string
	Label    string
}

// Deps are the dependency counts the formula reads.
type Deps struct {
	DirectAtRisk   int
	IndirectAtRisk int
	Unverified     int
}

// Score starts at 100, deducts per finding and dependency, and floors at 0.
func Score(fs []Finding, d Deps) int {
	s := 100
	for _, f := range fs {
		proven := f.Label == Proven
		switch {
		case proven && f.Severity == Critical:
			s -= 40
		case proven && f.Severity == High:
			s -= 25
		case f.Severity == Critical:
			s -= 15
		case f.Severity == High:
			s -= 10
		default: // medium, proven or not
			s -= 5
		}
	}
	s -= 10 * d.DirectAtRisk
	s -= 5 * d.IndirectAtRisk
	s -= min(2*d.Unverified, 10)
	return max(s, 0)
}

// Grade maps a score to A to F.
func Grade(score int) string {
	switch {
	case score >= 90:
		return "A"
	case score >= 75:
		return "B"
	case score >= 60:
		return "C"
	case score >= 40:
		return "D"
	}
	return "F"
}

// Verdict depends only on Critical and High findings.
func Verdict(fs []Finding) string {
	v := Clear
	for _, f := range fs {
		if f.Severity != Critical && f.Severity != High {
			continue
		}
		if f.Label == Proven {
			return NotRecommended
		}
		v = Review
	}
	return v
}

// Policy mirrors the registry's Policy (disputes aside: they only exist
// on chain). No policy accepts a red verdict.
type Policy struct {
	Name                string
	MinScore            int
	AllowProvenMedium   bool
	RequireVerifiedDeps bool
}

// Strict, Standard and Custom are the registry's policies.
func Strict() Policy { return Policy{Name: "strict", MinScore: 90, RequireVerifiedDeps: true} }

func Standard() Policy { return Policy{Name: "standard", MinScore: 75, AllowProvenMedium: true} }

func Custom(minScore int) Policy { return Policy{Name: "custom", MinScore: minScore} }

// WithProvenMedium allows PROVEN medium findings.
func (p Policy) WithProvenMedium() Policy { p.AllowProvenMedium = true; return p }

// WithVerifiedDeps requires every dependency to be verified.
func (p Policy) WithVerifiedDeps() Policy { p.RequireVerifiedDeps = true; return p }

// Allows is the registry's allows(): the policy decision on findings and
// dependency counts.
func Allows(p Policy, fs []Finding, d Deps) bool { return len(Refusals(p, fs, d)) == 0 }

// Refusals lists why p refuses, in the order the registry checks; empty
// means it allows.
func Refusals(p Policy, fs []Finding, d Deps) []string {
	var out []string
	if Verdict(fs) == NotRecommended {
		out = append(out, "the verdict is red (a PROVEN Critical or High finding); no policy accepts that")
	}
	if s := Score(fs, d); s < p.MinScore {
		out = append(out, "score "+itoa(s)+" is below the policy minimum "+itoa(p.MinScore))
	}
	if !p.AllowProvenMedium {
		for _, f := range fs {
			if f.Label == Proven && f.Severity != Critical && f.Severity != High {
				out = append(out, "a PROVEN "+f.Severity+" finding (the policy allows none)")
				break
			}
		}
	}
	if p.RequireVerifiedDeps && (d.DirectAtRisk > 0 || d.IndirectAtRisk > 0 || d.Unverified > 0) {
		out = append(out, "a dependency is at risk or unverified")
	}
	return out
}

func itoa(n int) string { return strconv.Itoa(n) }
