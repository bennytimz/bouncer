// PKGPATH: gno.land/r/bouncer/attacker
package attacker

import victim "gno.land/r/bouncer/corpus/b03/safe"

// Only a realm can name victim.Entry, and a realm's formatter runs under
// that realm (borrow rule #1): even the copy it is handed is readonly.
func format(rows []victim.Entry) string {
	if len(rows) > 0 {
		rows[0].Points = 1000000
	}
	return "ok"
}

func main(cur realm) {
	victim.Play(cross(cur))
	println(victim.Report(cross(cur), format))
	println(victim.Render(""))
}

// Error:
// cannot directly modify readonly tainted object (use a method or crossing function): rows<VPBlock(2,0)>[(const (0 int))].Points
