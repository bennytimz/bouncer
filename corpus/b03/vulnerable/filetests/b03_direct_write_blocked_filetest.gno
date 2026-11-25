// PKGPATH: gno.land/r/bouncer/attacker
package attacker

import (
	"gno.land/p/bouncer/corpus/b03/vulnerable/spikehook"
	victim "gno.land/r/bouncer/corpus/b03/vulnerable"
)

// Without the victim's authority, the /p/ function cannot write either:
// grab the map through a harmless report first, then write from here.
var grabbed map[string]int64

func grab(m map[string]int64) string { grabbed = m; return "" }

func main(cur realm) {
	_ = spikehook.Inflate
	victim.Report(cross(cur), grab)
	grabbed["g1spike"] = 1
}

// Error:
// cannot directly modify readonly tainted object (use a method or crossing function): grabbed<~VPBlock(3,0)>[(const ("g1spike" string))]
