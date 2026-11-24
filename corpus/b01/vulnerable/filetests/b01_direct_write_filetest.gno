// PKGPATH: gno.land/r/bouncer/attacker
package attacker

// Control: readonly taint (§2.4) blocks a *direct* write through the leaked
// pointer to an /r/ type with exported fields. B01 is about method dispatch,
// which taint does not block. This filetest pins the VM behaviour the rule
// depends on: a pointer with no mutating method is not exploitable this way.

import (
	"gno.land/p/nt/avl/v0"

	victim "gno.land/r/bouncer/corpus/b01/vulnerable"
)

func main(cur realm) {
	var t *avl.Tree = victim.Balances()
	*t = *avl.NewTree()
}

// Error:
// cannot directly modify readonly tainted object (use a method or crossing function): *(t<VPBlock(1,1)>)
