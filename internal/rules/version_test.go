package rules

import (
	"io/fs"
	"strings"
	"testing"
)

func TestRuleSourcesCoverRules(t *testing.T) {
	for _, r := range All() {
		name := strings.ToLower(r.ID()) + ".go"
		if _, err := fs.Stat(ruleSources, name); err != nil {
			t.Errorf("rule %s: %s is not embedded in ruleSources (version.go)", r.ID(), name)
		}
	}
}

func TestRulesetHashStable(t *testing.T) {
	a, b := RulesetHash(), RulesetHash()
	if a != b || len(a) != 64 {
		t.Fatalf("%q %q", a, b)
	}
}
