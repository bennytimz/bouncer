// Package vulnerable is the B10 corpus fixture (security guide §4): a VIP
// list that trusts balances of the test20 token. test20's PrivateLedger is
// exported on purpose, so anyone can mint TST and become a VIP.
package vulnerable

import "gno.land/r/tests/vm/test20"

const vipMinimum = 1000

// IsVIP reports whether addr holds enough TST.
func IsVIP(addr address) bool {
	return test20.Token.BalanceOf(addr) >= vipMinimum
}

func Render(_ string) string {
	return "# VIP lounge\n\nHold " + "1000" + " TST to get in.\n"
}
