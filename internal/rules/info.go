package rules

import "strings"

// Info describes a rule for people and tools (SARIF, the MCP server).
// It does not affect findings, so it is not part of the rule-set hash.
type Info struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Severity string `json:"severity"`
	// Guide names the guide section the rule enforces: "§5.1" is the Gno
	// security guide, "review §10" the Gno contract review guide.
	Guide   string `json:"guide"`
	Catches string `json:"catches"`
	// Generator is true when Bouncer writes and runs an exploit for it.
	Generator bool `json:"generator"`
}

// Guide links.
const (
	SecurityGuideURL = "https://docs.gno.land/resources/gno-security-guide"
	ReviewGuideURL   = "https://docs.gno.land/resources/gno-ai-contract-review"
)

// Infos lists every rule in All, in the same order.
var Infos = []Info{
	{"B01", "Getter returns a pointer into state", High, "§5.1, §5.1a", "An exported function hands out a pointer to the realm's state whose type has a mutating method.", true},
	{"B03", "Caller-supplied callback runs with the realm's authority", Critical, "§3C, §5.3", "A realm calls a function the caller passed in and hands it a reference to its own state.", true},
	{"B04", "unsafe.PreviousRealm() in a crossing function", Medium, "§5.8", "A crossing function reads its caller from unsafe.PreviousRealm() instead of cur.Previous().", false},
	{"B05", "IsUser() guards an OriginSend payment", Critical, "§5.5", "A payment check a maketx run script passes without paying the realm.", true},
	{"B08", "A realm value stored in state", Medium, "§5.7", "A realm value saved into package state, which panics when the transaction finalizes.", false},
	{"B10", "Imports the test20 test token", Critical, "§4", "An import of gno.land/r/tests/vm/test20, whose ledger anyone can mint from.", false},
	{"B11", "Render writes state", Medium, "Render is a read", "Render changes package state: page views throw the write away, and any realm can call Render in a transaction to make it with no authority check.", false},
	{"B13", "Render writes the URL path unescaped", Medium, "review §10", "Render puts text from the URL path into its Markdown raw, so a crafted link adds headings, links or images to the realm's own page.", false},
	{"B14", "A transaction walks a tree anyone can grow", Medium, "review §11", "A state-changing function iterates every entry of an avl tree that any caller can add to, so enough entries make it fail for good.", false},
}

// InfoFor returns the Info for a rule ID.
func InfoFor(id string) (Info, bool) {
	for _, i := range Infos {
		if i.ID == id {
			return i, true
		}
	}
	return Info{}, false
}

// GuideURL returns the document a rule's Guide field refers to: the
// security guide for "§..." sections, the contract review guide otherwise.
func (i Info) GuideURL() string {
	if strings.HasPrefix(i.Guide, "§") {
		return SecurityGuideURL
	}
	return ReviewGuideURL
}
