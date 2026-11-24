// Package safe is a B05 corpus fixture: a vault that credits deposits from
// the coins sent with the transaction (security guide §5.5).
package safe

import (
	"chain"
	"chain/banker"
	"chain/runtime/unsafe"
	"strconv"
	"strings"

	"gno.land/p/nt/avl/v0"
)

const alice = address("g1alice000000000000000000000000000000000")

var (
	balances = avl.NewTree() // address -> int64 ugnot owed to the depositor
	self     address         // this realm's address, for Render
)

func init(cur realm) {
	self = cur.Address()
	// Alice's earlier honest deposit. Tests issue the matching coins.
	balances.Set(string(alice), int64(500))
}

// Deposit credits the caller with the ugnot attached to the transaction.
func Deposit(cur realm) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	// IsUserCall() admits only a direct EOA call (maketx call), where the
	// -send coins are guaranteed to have landed at this realm. Keep this
	// guard and the OriginSend() amount check together.
	if !cur.Previous().IsUserCall() {
		panic("must be called by a user")
	}
	amount := unsafe.OriginSend().AmountOf("ugnot")
	if amount <= 0 {
		panic("send ugnot to deposit")
	}
	caller := string(cur.Previous().Address())
	balances.Set(caller, balanceOf(caller)+amount)
}

// Withdraw pays the caller back from the vault.
func Withdraw(cur realm, amount int64) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	caller := cur.Previous().Address()
	bal := balanceOf(string(caller))
	if amount <= 0 || amount > bal {
		panic("insufficient balance")
	}
	balances.Set(string(caller), bal-amount)
	bnk := banker.NewBanker(banker.BankerTypeRealmSend, cur)
	bnk.SendCoins(cur.Address(), caller, chain.Coins{chain.NewCoin("ugnot", amount)})
}

// BalanceOf returns the ledger balance of addr.
func BalanceOf(addr address) int64 {
	return balanceOf(string(addr))
}

func balanceOf(key string) int64 {
	if v := balances.Get(key); v != nil {
		return v.(int64)
	}
	return 0
}

func Render(_ string) string {
	var sb strings.Builder
	held := banker.NewReadonlyBanker().GetCoins(self).AmountOf("ugnot")
	sb.WriteString("vault holds: " + strconv.FormatInt(held, 10) + "ugnot\n")
	balances.Iterate("", "", func(key string, value any) bool {
		sb.WriteString(key + ": " + strconv.FormatInt(value.(int64), 10) + "\n")
		return false
	})
	return sb.String()
}
