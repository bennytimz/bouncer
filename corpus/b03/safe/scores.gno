// Package safe is the B03 corpus fix: the formatter's parameter type is
// declared in this realm, so a /p/ package (which cannot import a realm)
// cannot supply one, and the formatter gets a copy, not the live map.
package safe

import (
	"chain"
	"strconv"
	"strings"
)

var scores = map[string]int64{} // player -> points; only Play changes it

// Entry is one row of the scoreboard, as handed to a formatter.
type Entry struct {
	Player string
	Points int64
}

// Play adds one point for the caller.
func Play(cur realm) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	caller := cur.Previous().Address().String()
	scores[caller]++
	chain.Emit("Played", "player", caller)
}

// Report formats a copy of the scores with the caller's own formatter.
// Only code that can name Entry (this realm, or another realm, whose
// functions run under their own realm) can supply one.
func Report(cur realm, format func(rows []Entry) string) string {
	if !cur.IsCurrent() {
		panic("not current")
	}
	return format(rows())
}

func rows() []Entry {
	keys := make([]string, 0, len(scores))
	for k := range scores {
		keys = append(keys, k)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	out := make([]Entry, len(keys))
	for i, k := range keys {
		out[i] = Entry{k, scores[k]}
	}
	return out
}

func Render(_ string) string {
	var b strings.Builder
	b.WriteString("# Scores\n\n")
	for _, e := range rows() {
		b.WriteString("- " + e.Player + ": " + strconv.FormatInt(e.Points, 10) + "\n")
	}
	return b.String()
}
