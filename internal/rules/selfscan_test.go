package rules_test

import (
	"testing"

	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/rules"
)

// Bouncer must pass its own scan (CLAUDE.md §4, §9): every on-chain package
// in realms/ scans clean with the full rule set.
func TestSelfScan(t *testing.T) {
	for _, dir := range []string{"../../realms/r/bouncer/v1"} {
		pkg, err := parse.LoadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range rules.Run(pkg, rules.All()) {
			t.Errorf("%s: %s %s:%d %s", pkg.Path, f.Rule, f.File, f.Line, f.Message)
		}
	}
}
