// Package safe is the B04 fix: check cur.IsCurrent(), then take the
// caller from cur.Previous().
package safe

import "strings"

var signers []address

// Sign adds the caller to the guestbook.
func Sign(cur realm) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	signers = append(signers, cur.Previous().Address())
}

func Render(_ string) string {
	var b strings.Builder
	b.WriteString("# Guestbook\n\n")
	for _, s := range signers {
		b.WriteString("- " + s.String() + "\n")
	}
	return b.String()
}
