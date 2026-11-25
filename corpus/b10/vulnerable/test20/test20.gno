// Package test20 is a workspace stand-in for gno.land/r/tests/vm/test20,
// which is in the gno repo's examples but not on any chain gno test can
// fetch from. Like the real one, it exports its token's PrivateLedger, so
// anyone can mint (the real one also registers with grc20reg; that is left
// out here). Used only by the B10 corpus spike.
package test20

import "gno.land/p/nt/grc20/v0"

var (
	Token         *grc20.Token
	PrivateLedger *grc20.PrivateLedger
)

func init(cur realm) {
	Token, PrivateLedger = grc20.NewToken("Test20", "TST", 4, 0, cur)
}
