// PKGPATH: gno.land/r/bouncer/attacker
package attacker

// Control: the intended, guarded entry point rejects the attacker. This shows
// the owner change in b01_owner_exploit needed authority the attacker lacks.

import (
	victim "gno.land/r/bouncer/corpus/b01/vulnerable"
)

func main(cur realm) {
	victim.TransferOwnership(cross(cur), cur.Address())
}

// Error:
// unauthorized
