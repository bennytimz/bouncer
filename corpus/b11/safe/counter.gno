// Package safe counts views in a transaction; Render only reads.
package safe

import "strconv"

var views int

// Visit counts one view.
func Visit(cur realm) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	views++
}

func Render(path string) string {
	return "# Counter\n\nViews: " + strconv.Itoa(views) + "\n"
}
