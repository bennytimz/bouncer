// Package vulnerable is the B03 corpus fixture (security guide §3C, §5.3):
// a scoreboard that lets other code format its own report over the
// scores. Report invokes the caller's function while holding this realm's
// authority, so a top-level function from a /p/ package can write the
// scores map it is handed. (A closure, or a function declared in another
// realm, would run under its own realm and hit readonly taint.)
package vulnerable

import (
	"chain"
	"strconv"
	"strings"
)

var scores = map[string]int64{} // player -> points; only Play changes it

// Play adds one point for the caller.
func Play(cur realm) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	caller := cur.Previous().Address().String()
	scores[caller]++
	chain.Emit("Played", "player", caller)
}

// Report formats the scores with the caller's own formatter.
func Report(cur realm, format func(scores map[string]int64) string) string {
	if !cur.IsCurrent() {
		panic("not current")
	}
	return format(scores)
}

func Render(_ string) string {
	var b strings.Builder
	b.WriteString("# Scores\n\n")
	keys := make([]string, 0, len(scores))
	for k := range scores {
		keys = append(keys, k)
	}
	// Insertion sort keeps Render deterministic.
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	for _, k := range keys {
		b.WriteString("- " + k + ": " + strconv.FormatInt(scores[k], 10) + "\n")
	}
	return b.String()
}
