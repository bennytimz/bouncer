// Package unseen shows profiles; its not-found page echoes the URL.
package unseen

import (
	"strings"

	"gno.land/p/nt/avl/v0"
	"gno.land/p/nt/ufmt/v0"
)

var bios = avl.NewTree() // name -> bio

// SetBio stores the caller's bio under their address.
func SetBio(cur realm, bio string) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	bios.Set(cur.Previous().Address().String(), len(bio))
}

func Render(path string) string {
	parts := strings.Split(path, "/")
	name := strings.TrimSpace(parts[0])
	if !bios.Has(name) {
		return ufmt.Sprintf("## No profile for %s\n", name)
	}
	return "## Profile\n"
}
