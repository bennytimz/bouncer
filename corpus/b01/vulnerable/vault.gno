// Package vulnerable is the B01 corpus fixture: a small vault realm whose
// getters return pointers into package state (security guide §5.1, §5.1a).
// DO NOT deploy anywhere but a test chain.
package vulnerable

import (
	"strconv"
	"strings"

	"gno.land/p/nt/avl/v0"
)

const alice = address("g1alice000000000000000000000000000000000")

// Vault records who owns the vault.
type Vault struct {
	owner address
}

// TransferOwnership changes the owner. It has no authority check of its own:
// the author relies on the crossing function below to guard it.
func (v *Vault) TransferOwnership(newOwner address) {
	v.owner = newOwner
}

var (
	balances = avl.NewTree() // address -> int64
	vault    = &Vault{owner: alice}
)

func init() {
	balances.Set(string(alice), int64(100))
}

// Deposit credits the caller.
func Deposit(cur realm, amount int64) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	if amount <= 0 {
		panic("amount must be positive")
	}
	caller := string(cur.Previous().Address())
	prev := int64(0)
	if v := balances.Get(caller); v != nil {
		prev = v.(int64)
	}
	balances.Set(caller, prev+amount)
}

// TransferOwnership is the guarded entry point: only the owner may call it.
func TransferOwnership(cur realm, newOwner address) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	if cur.Previous().Address() != vault.owner {
		panic("unauthorized")
	}
	vault.TransferOwnership(newOwner)
}

// Balances leaks the ledger: *avl.Tree has exported mutators (Set, Remove).
func Balances() *avl.Tree {
	return balances
}

// GetVault leaks the vault: *Vault has an exported mutating method.
func GetVault() *Vault {
	return vault
}

func Render(_ string) string {
	var sb strings.Builder
	sb.WriteString("owner: " + string(vault.owner) + "\n")
	balances.Iterate("", "", func(key string, value any) bool {
		sb.WriteString(key + ": " + strconv.FormatInt(value.(int64), 10) + "\n")
		return false
	})
	return sb.String()
}
