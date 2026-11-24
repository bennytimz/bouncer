// PKGPATH: gno.land/r/bouncer/attacker
package attacker

// The guarded entry point still rejects the attacker on the fixed vault.

import (
	victim "gno.land/r/bouncer/corpus/b01/safe"
)

func main(cur realm) {
	victim.TransferOwnership(cross(cur), cur.Address())
}

// Error:
// unauthorized
