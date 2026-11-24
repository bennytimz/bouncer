// PKGPATH: gno.land/r/demo/intruder
package intruder

// A foreign realm cannot use admin functions: the caller seen by Bouncer
// is this realm's address, which is not the admin.

import bouncer "gno.land/r/bouncer/v0"

func main(cur realm) {
	bouncer.AddAttester(cross(cur), cur.Address())
}

// Error:
// admin only
