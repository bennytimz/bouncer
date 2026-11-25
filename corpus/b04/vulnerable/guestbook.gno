// Package vulnerable is the B04 corpus fixture (security guide §5.8): a
// crossing function that reads its caller from unsafe.PreviousRealm(),
// skipping the frame check cur.IsCurrent() gives cur.Previous().
package vulnerable

import (
	"chain/runtime/unsafe"
	"strings"
)

var signers []address

// Sign adds the caller to the guestbook.
func Sign(cur realm) {
	signers = append(signers, unsafe.PreviousRealm().Address())
}

func Render(_ string) string {
	var b strings.Builder
	b.WriteString("# Guestbook\n\n")
	for _, s := range signers {
		b.WriteString("- " + s.String() + "\n")
	}
	return b.String()
}
