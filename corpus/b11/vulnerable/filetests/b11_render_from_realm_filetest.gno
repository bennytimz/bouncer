// PKGPATH: gno.land/r/bouncer/embed
package embed

import victim "gno.land/r/bouncer/corpus/b11/vulnerable"

// Any realm can call Render inside its own transaction. Each call writes
// the victim's state (see the storage delta), with no authority check;
// the same writes made by a gnoweb page view (a query) are thrown away.
func main(cur realm) {
	victim.Render("")
	victim.Render("")
	println(victim.Render(""))
}

// Output:
// # Counter
//
// Views: 3
