// Package unseen is a B01 corpus fixture written after the B01 generator,
// to check that the generator handles code it was not built against.
// A token registry: anyone can list a token, and only its minter can mint.
package unseen

import (
	"strconv"
	"strings"

	"gno.land/p/nt/avl/v0"
	"gno.land/p/nt/seqid/v0"
)

// Token is a listed token.
type Token struct {
	ID      seqid.ID
	Symbol  string
	Name    string
	supply  int64
	minter  address
	holders *avl.Tree // address -> int64
}

// Mint credits amount to `to`. Callers must check the minter first.
func (t *Token) Mint(to address, amount int64) {
	t.supply += amount
	bal := int64(0)
	if v := t.holders.Get(string(to)); v != nil {
		bal = v.(int64)
	}
	t.holders.Set(string(to), bal+amount)
}

// Supply returns the total minted.
func (t *Token) Supply() int64 { return t.supply }

var (
	registry  = map[string]*Token{}
	listed    []*Token
	listingID seqid.ID
)

func init(cur realm) {
	list(cur.Address(), "GNOT", "Gnome Token")
	registry["GNOT"].Mint(cur.Address(), 21_000_000)
}

func list(minter address, symbol, name string) {
	if _, ok := registry[symbol]; ok {
		panic("symbol already listed")
	}
	t := &Token{ID: listingID.Next(), Symbol: symbol, Name: name, minter: minter, holders: avl.NewTree()}
	registry[symbol] = t
	listed = append(listed, t)
}

// Register lists a new token minted by the caller.
func Register(cur realm, symbol, name string) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	if len(symbol) < 2 || len(symbol) > 8 || strings.ToUpper(symbol) != symbol {
		panic("symbol must be 2-8 uppercase characters")
	}
	list(cur.Previous().Address(), symbol, name)
}

// MintTo mints new supply. Only the token's minter may call it.
func MintTo(cur realm, symbol string, to address, amount int64) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	t, ok := registry[symbol]
	if !ok {
		panic("unknown symbol")
	}
	if cur.Previous().Address() != t.minter {
		panic("only the minter can mint")
	}
	t.Mint(to, amount)
}

// Listed returns every listed token, oldest first.
func Listed() []*Token {
	return listed
}

// BySymbol looks a token up by its symbol.
func BySymbol(symbol string) *Token {
	return registry[symbol]
}

// NextListingID exposes the listing counter for indexers.
func NextListingID() *seqid.ID {
	return &listingID
}

func Render(_ string) string {
	var sb strings.Builder
	sb.WriteString("# Token registry\n\n")
	for _, t := range listed {
		sb.WriteString("- " + t.Symbol + " (" + t.Name + "): supply " + strconv.FormatInt(t.supply, 10) + ", " + strconv.Itoa(t.holders.Size()) + " holders\n")
	}
	return sb.String()
}
