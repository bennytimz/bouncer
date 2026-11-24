// Package unseen is a B05 corpus fixture written after the B05 generator,
// to check that the generator handles code it was not built against.
// A ticket desk: users pay ticketPrice ugnot per seat.
package unseen

import (
	"chain/runtime/unsafe"
	"strconv"
	"strings"

	"gno.land/p/nt/avl/v0"
)

const ticketPrice = 2_500_000 // ugnot per seat

type event struct {
	title   string
	seats   int
	holders *avl.Tree // address -> int (tickets held)
}

var events = avl.NewTree() // event id -> *event

func init() {
	events.Set("gnome-con", &event{title: "Gnome Con 2026", seats: 3, holders: avl.NewTree()})
	events.Set("tavern-night", &event{title: "Tavern Night", seats: 40, holders: avl.NewTree()})
}

// BuyTicket sells one seat for eventID to the caller.
func BuyTicket(cur realm, eventID string) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	caller := cur.Previous()
	if !caller.IsUser() {
		panic("tickets are sold to people, not contracts")
	}
	if unsafe.OriginSend().AmountOf("ugnot") != ticketPrice {
		panic("send exactly the ticket price")
	}
	v := events.Get(eventID)
	if v == nil {
		panic("no such event")
	}
	ev := v.(*event)
	if ev.seats == 0 {
		panic("sold out")
	}
	ev.seats--
	who := string(caller.Address())
	held := 0
	if h := ev.holders.Get(who); h != nil {
		held = h.(int)
	}
	ev.holders.Set(who, held+1)
}

func Render(_ string) string {
	var sb strings.Builder
	sb.WriteString("# Ticket desk\n\nPrice: " + strconv.Itoa(ticketPrice) + "ugnot\n\n")
	events.Iterate("", "", func(id string, v any) bool {
		ev := v.(*event)
		sb.WriteString("## " + ev.title + " (" + id + ")\n\nSeats left: " + strconv.Itoa(ev.seats) + "\n\n")
		ev.holders.Iterate("", "", func(who string, n any) bool {
			sb.WriteString("- " + who + ": " + strconv.Itoa(n.(int)) + "\n")
			return false
		})
		return false
	})
	return sb.String()
}
