package report

import "github.com/bennytimz/bouncer/internal/rules"

// Labels, exactly as defined in CLAUDE.md §7. Use these words everywhere.
const (
	// Proven: the attacker changed the victim's state without authority.
	Proven = "PROVEN"
	// NotReproduced: the generated exploit did not land. The finding stays
	// a warning. Never describe it as safe or refuted.
	NotReproduced = "NOT REPRODUCED"
	// StaticWarning: the pattern matched but the rule has no generator.
	StaticWarning = "STATIC WARNING"
)

// Proof is the prover's outcome for one finding.
type Proof struct {
	Label string `json:"label"`
	// Reason explains a NOT REPRODUCED or STATIC WARNING label.
	Reason string `json:"reason,omitempty"`
	// Attempts is how many generated exploits were run.
	Attempts int `json:"attempts"`
	// The fields below describe the deciding attempt: the one that proved
	// the finding, or the last one tried.
	Attack string `json:"attack,omitempty"`
	// Setup is the honest-user call that seeded state before the attack
	// (and before Before was taken), or "" if none ran.
	Setup          string `json:"setup,omitempty"`
	Shape          string `json:"shape,omitempty"`
	AttackerFile   string `json:"attacker_file,omitempty"`
	AttackerSource string `json:"attacker_source,omitempty"`
	// Before and After are the victim's Render("") output around the attack.
	Before string `json:"before,omitempty"`
	After  string `json:"after,omitempty"`
	// Observations holds extra measurements, such as the realm's coin
	// balance before and after (B05).
	Observations map[string]string `json:"observations,omitempty"`
	// InfraRetries lists attempts run again because the toolchain, not
	// the exploit, failed (up to and including the deciding attempt).
	InfraRetries []string `json:"infra_retries,omitempty"`
}

// ProvedFinding is a finding with its proof.
type ProvedFinding struct {
	rules.Finding
	// Snippet is the vulnerable code, as shown on the Passport.
	Snippet string `json:"snippet,omitempty"`
	Proof   Proof  `json:"proof"`
}

// ProveReport is the result of proving one package's findings.
type ProveReport struct {
	Package  string          `json:"package"`
	Files    []string        `json:"files"`
	Findings []ProvedFinding `json:"findings"`
}

// JSON encodes r like Report.JSON.
func (r ProveReport) JSON() ([]byte, error) { return encode(r) }
