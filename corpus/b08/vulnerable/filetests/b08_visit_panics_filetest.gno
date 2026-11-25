// PKGPATH: gno.land/r/bouncer/visitor
package visitor

import victim "gno.land/r/bouncer/corpus/b08/vulnerable"

// Every Visit aborts when the realm value is persisted.
func main(cur realm) {
	victim.Visit(cross(cur))
}

// Error:
// cannot persist realm value: realm values are ephemeral and tied to a call frame
