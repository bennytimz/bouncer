package sarif_test

import (
	"encoding/json"
	"testing"

	"github.com/bennytimz/bouncer/internal/rules"
	"github.com/bennytimz/bouncer/internal/sarif"
)

func TestBuild(t *testing.T) {
	b, err := sarif.Build([]sarif.Entry{
		{Dir: "./demo/vault/v1", Label: "PROVEN", Attack: "called Ledger().Set", Finding: rules.Finding{
			Rule: "B01", Severity: rules.High, File: "vault.gno", Line: 69, Column: 2, Message: "Ledger returns the tree.", Fix: "Return a copy."}},
		{Dir: "", Finding: rules.Finding{
			Rule: "B13", Severity: rules.Medium, File: "x.gno", Line: 3, Message: "m", Fix: "f", Suppressed: "on purpose"}},
	}, "0.1.0")
	if err != nil {
		t.Fatal(err)
	}
	var log struct {
		Schema  string `json:"$schema"`
		Version string `json:"version"`
		Runs    []struct {
			Tool struct {
				Driver struct {
					Name  string
					Rules []struct {
						ID         string
						Properties map[string]any
					}
				}
			}
			Results []struct {
				RuleID    string
				RuleIndex int
				Level     string
				Message   struct{ Text string }
				Locations []struct {
					PhysicalLocation struct {
						ArtifactLocation struct{ URI, URIBaseID string }
						Region           struct{ StartLine, StartColumn int }
					}
				}
				Suppressions []struct{ Kind, Justification string }
			}
		}
	}
	if err := json.Unmarshal(b, &log); err != nil {
		t.Fatal(err)
	}
	if log.Version != "2.1.0" || log.Schema != sarif.Schema || len(log.Runs) != 1 {
		t.Fatalf("header: %+v", log)
	}
	run := log.Runs[0]
	if run.Tool.Driver.Name != "Bouncer" || len(run.Tool.Driver.Rules) != len(rules.Infos) {
		t.Fatalf("driver: %+v", run.Tool.Driver)
	}
	for _, r := range run.Tool.Driver.Rules {
		if r.Properties["security-severity"] == nil {
			t.Errorf("%s has no security-severity", r.ID)
		}
	}
	if len(run.Results) != 2 {
		t.Fatalf("%d results", len(run.Results))
	}
	r0, r1 := run.Results[0], run.Results[1]
	if loc := r0.Locations[0].PhysicalLocation; loc.ArtifactLocation.URI != "demo/vault/v1/vault.gno" || loc.ArtifactLocation.URIBaseID != "%SRCROOT%" || loc.Region.StartLine != 69 || loc.Region.StartColumn != 2 {
		t.Errorf("location: %+v", loc)
	}
	if r0.Level != "error" || r0.Message.Text != "PROVEN: Ledger returns the tree. Fix: Return a copy. Exploit: called Ledger().Set" {
		t.Errorf("result 0: %+v", r0)
	}
	if run.Tool.Driver.Rules[r0.RuleIndex].ID != "B01" || run.Tool.Driver.Rules[r1.RuleIndex].ID != "B13" {
		t.Error("ruleIndex does not point at the rule")
	}
	if r1.Level != "warning" || r1.Locations[0].PhysicalLocation.ArtifactLocation.URI != "x.gno" {
		t.Errorf("result 1: %+v", r1)
	}
	if len(r1.Suppressions) != 1 || r1.Suppressions[0].Kind != "inSource" || r1.Suppressions[0].Justification != "on purpose" {
		t.Errorf("suppressions: %+v", r1.Suppressions)
	}
}

func TestEmpty(t *testing.T) {
	b, err := sarif.Build(nil, "0.1.0")
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	if rs := v["runs"].([]any)[0].(map[string]any)["results"].([]any); len(rs) != 0 {
		t.Errorf("results: %v", rs)
	}
}
