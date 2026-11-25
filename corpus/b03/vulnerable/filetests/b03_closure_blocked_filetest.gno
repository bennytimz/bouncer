// PKGPATH: gno.land/r/bouncer/attacker
package attacker

import victim "gno.land/r/bouncer/corpus/b03/vulnerable"

// The same write from a closure runs under this realm (borrow rule #3).
func main(cur realm) {
	victim.Report(cross(cur), func(scores map[string]int64) string {
		scores["g1spike"] = 1000000
		return "ok"
	})
}

// Error:
// cannot directly modify readonly tainted object (use a method or crossing function): scores<VPBlock(1,0)>[(const ("g1spike" string))]
