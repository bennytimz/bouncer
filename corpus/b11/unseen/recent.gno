// Package unseen remembers the last page each visitor opened, from Render.
package unseen

import (
	"strings"

	"gno.land/p/nt/avl/v0"
)

var lastPage = avl.NewTree() // page -> times opened

func Render(path string) string {
	n := 0
	if v := lastPage.Get(path); v != nil {
		n = v.(int)
	}
	lastPage.Set(path, n+1) // thrown away by queries, saved by any realm's call
	var b strings.Builder
	b.WriteString("# Pages\n\n")
	lastPage.Iterate("", "", func(k string, v any) bool {
		b.WriteString("- page\n")
		return false
	})
	return b.String()
}
