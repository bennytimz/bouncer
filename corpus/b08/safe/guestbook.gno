// Package safe is the B08 fix: the guestbook stores the visitor's address.
package safe

import "strconv"

var (
	visits      int
	lastVisitor address
)

// Visit records a visit.
func Visit(cur realm) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	visits++
	lastVisitor = cur.Previous().Address()
}

func Render(_ string) string {
	return "# Guestbook\n\n" + strconv.Itoa(visits) + " visits, last by " + lastVisitor.String() + "\n"
}
