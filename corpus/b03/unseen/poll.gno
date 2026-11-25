// Package unseen is a B03 fixture written after the generator: a poll
// whose Summary lets callers format the tally and pick a separator. The
// function does not cross, but it is declared in this realm, so it still
// runs under the realm's authority (borrow rule #1), and so does a /p/
// function it calls.
package unseen

import (
	"chain"
	"strconv"
	"strings"
)

var (
	options = []string{"yes", "no"}
	votes   = []int64{0, 0}
	voted   = map[string]bool{}
)

// Vote records one vote per address for option 0 or 1.
func Vote(cur realm, option int) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	if option < 0 || option >= len(options) {
		panic("no such option")
	}
	caller := cur.Previous().Address().String()
	if voted[caller] {
		panic("already voted")
	}
	voted[caller] = true
	votes[option]++
	chain.Emit("Voted", "option", options[option])
}

// Summary formats the tally with the caller's formatter and separator.
func Summary(format func(tally []int64) string, sep func() string) string {
	return format(votes) + sep()
}

func Render(_ string) string {
	var b strings.Builder
	b.WriteString("# Poll\n\n")
	for i, o := range options {
		b.WriteString("- " + o + ": " + strconv.FormatInt(votes[i], 10) + "\n")
	}
	return b.String()
}
