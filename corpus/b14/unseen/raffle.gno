// Package unseen sells raffle tickets; drawing counts them all.
package unseen

import "gno.land/p/nt/avl/v0"

var (
	tickets = avl.NewTree() // buyer -> count
	winner  string
)

// Buy records a ticket for the caller.
func Buy(cur realm) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	who := cur.Previous().Address().String()
	n := 0
	if v := tickets.Get(who); v != nil {
		n = v.(int)
	}
	tickets.Set(who, n+1)
}

// Draw picks the buyer with the most tickets.
func Draw(cur realm) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	best := -1
	tickets.ReverseIterate("", "", func(k string, v any) bool {
		if v.(int) > best {
			best, winner = v.(int), k
		}
		return false
	})
}

func Render(path string) string {
	return "# Raffle\n\nWinner: " + winner + "\n"
}
