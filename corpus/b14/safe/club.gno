// Package safe closes a round a page at a time.
package safe

import (
	"strconv"

	"gno.land/p/nt/avl/v0"
)

const page = 50

var (
	members = avl.NewTree() // address -> points
	cursor  int             // next member to credit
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

// CloseRound credits at most one page of members per call.
func CloseRound(cur realm) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	n := 0
	members.IterateByOffset(cursor, page, func(k string, v any) bool {
		active += v.(int) + 1
		n++
		return false
	})
	cursor += n
	if cursor >= members.Size() {
		cursor = 0
		rounds++
	}
}

func Render(path string) string {
	return "# Club\n\nMembers: " + strconv.Itoa(members.Size()) + ", rounds: " + strconv.Itoa(rounds) + "\n"
}
