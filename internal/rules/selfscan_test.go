package rules_test

import (
	"testing"

	"github.com/bennytimz/bouncer/internal/parse"
	"github.com/bennytimz/bouncer/internal/rules"
)

// Bouncer must pass its own scan (CLAUDE.md §4, §9): every on-chain package
// in realms/ scans clean with the full rule set, except the Training
// Grounds targets, which are vulnerable on purpose (TestGroundsKeepTheirBug).
func TestSelfScan(t *testing.T) {
	for _, dir := range []string{"../../realms/r/bouncer/v1", "../../realms/p/bouncer/badge/v0", "../../realms/r/bouncer/grounds"} {
		pkg, err := parse.LoadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range rules.Run(pkg, rules.All()) {
			t.Errorf("%s: %s %s:%d %s", pkg.Path, f.Rule, f.File, f.Line, f.Message)
		}
	}
}

// Each Training Ground has exactly the one bug it teaches.
func TestGroundsKeepTheirBug(t *testing.T) {
	for dir, rule := range map[string]string{"../../realms/r/bouncer/grounds/b01": "B01", "../../realms/r/bouncer/grounds/b05": "B05"} {
		pkg, err := parse.LoadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		fs := rules.Run(pkg, rules.All())
		if len(fs) != 1 || fs[0].Rule != rule {
			t.Errorf("%s: want exactly one %s finding, got %+v", dir, rule, fs)
		}
	}
}
