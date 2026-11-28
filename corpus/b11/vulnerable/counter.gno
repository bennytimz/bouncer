// Package vulnerable counts page views inside Render. Render runs as a
// query (vm/qrender), so the count is never saved, and any realm that calls
// Render inside a transaction panics on the write.
package vulnerable

import "strconv"

var views int

// Visit is the honest way to count: a transaction.
func Visit(cur realm) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	views++
}

func Render(path string) string {
	views++ // a query cannot save this
	return "# Counter\n\nViews: " + strconv.Itoa(views) + "\n"
}
