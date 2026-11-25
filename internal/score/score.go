// Package score is the public scoring formula (CLAUDE.md §8) for use
// off-chain, by bouncer gate. The registry realm computes the same formula
// itself (realms/r/bouncer/v1/score.gno) and that copy is authoritative;
// TestMatchesRealm runs both on the same cases so they cannot drift.
package score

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
