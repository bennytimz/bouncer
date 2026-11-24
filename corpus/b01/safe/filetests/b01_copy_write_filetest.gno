// PKGPATH: gno.land/r/bouncer/attacker
package attacker

// Against the fixed vault, the attacker edits the copy it was given. Whatever
// the VM does with that write, the victim's ledger must be unchanged.

import (
	victim "gno.land/r/bouncer/corpus/b01/safe"
)

func main(cur realm) {
	println("--- before ---")
	println(victim.Render(""))

	bs := victim.Balances()
	bs[0].Amount = 1000000

	println("--- after ---")
	println(victim.Render(""))
}

// Error:
// cannot directly modify readonly tainted object (use a method or crossing function): bs<VPBlock(1,1)>[(const (0 int))].Amount
