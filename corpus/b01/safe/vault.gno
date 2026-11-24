// Package safe is the B01 corpus fixture with the fix applied: getters return
// plain values or copies, and mutators are unexported (security guide §5.1).
package safe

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

func (v *Vault) transferOwnership(newOwner address) {
	v.owner = newOwner
}

// Entry is a copy of one ledger row.
type Entry struct {
	Addr   address
	Amount int64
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

// TransferOwnership is the only way to change the owner.
func TransferOwnership(cur realm, newOwner address) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	if cur.Previous().Address() != vault.owner {
		panic("unauthorized")
	}
	vault.transferOwnership(newOwner)
}

// Balances returns a copy of the ledger.
func Balances() []Entry {
	out := make([]Entry, 0, balances.Size())
	balances.Iterate("", "", func(key string, value any) bool {
		out = append(out, Entry{Addr: address(key), Amount: value.(int64)})
		return false
	})
	return out
}

// Owner returns the owner address (a value, not a pointer).
func Owner() address {
	return vault.owner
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
