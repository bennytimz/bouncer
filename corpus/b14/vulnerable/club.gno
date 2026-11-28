// Package vulnerable lets anyone join; closing the round visits every
// member in one transaction.
package vulnerable

import (
	"strconv"

	"gno.land/p/nt/avl/v0"
)

var (
	members = avl.NewTree() // address -> points
	rounds  int
	active  int // points handed out
)

// Join adds the caller.
func Join(cur realm) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	members.Set(cur.Previous().Address().String(), 0)
}

// CloseRound hands every member a point.
func CloseRound(cur realm) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	members.Iterate("", "", func(k string, v any) bool {
		active += v.(int) + 1
		return false
	})
	rounds++
}

func Render(path string) string {
	return "# Club\n\nMembers: " + strconv.Itoa(members.Size()) + ", rounds: " + strconv.Itoa(rounds) + "\n"
}
