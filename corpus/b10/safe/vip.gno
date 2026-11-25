// Package safe is the B10 fix: the VIP list uses the realm's own token,
// whose ledger stays in a lowercase variable, so only this realm mints.
package safe

import "gno.land/p/nt/grc20/v0"

const vipMinimum = 1000

var (
	token  *grc20.Token
	ledger *grc20.PrivateLedger // lowercase: only this realm mints
)

func init(cur realm) {
	token, ledger = grc20.NewToken("Lounge", "LNG", 4, 0, cur)
}

// IsVIP reports whether addr holds enough LNG.
func IsVIP(addr address) bool {
	return token.BalanceOf(addr) >= vipMinimum
}

func Render(_ string) string {
	return "# VIP lounge\n\nHold 1000 LNG to get in.\n"
}
