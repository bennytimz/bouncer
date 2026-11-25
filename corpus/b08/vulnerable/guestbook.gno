// Package vulnerable is the B08 corpus fixture (security guide §5.7): a
// guestbook that remembers its last visitor as a realm value. Realm values
// cannot be persisted, so Visit always panics.
package vulnerable

import "strconv"

var (
	visits      int
	lastVisitor realm
)

// Visit records a visit.
func Visit(cur realm) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	visits++
	lastVisitor = cur.Previous()
}

func Render(_ string) string {
	return "# Guestbook\n\n" + strconv.Itoa(visits) + " visits\n"
}
