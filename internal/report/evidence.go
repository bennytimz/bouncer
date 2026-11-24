package report

import (
	"regexp"
	"strings"
)

// TestEnvNote is the report's note on the test environment. The Passport's
// evidence is a diff, so a row that only exists because of the test harness
// (the empty deployer) never shows there; the full output in the report
// still has it, and this note explains it.
const TestEnvNote = "Exploits run under gno test, which runs package init with an empty caller, so a deployer recorded in init appears as an empty address in the before and after output."

// Absent marks, in one column of the evidence diff, a line that exists
// only in the other column.
const Absent = "(absent)"

// maxDiffCells bounds the line-diff table; past it the diff falls back to
// trimming the common prefix and suffix.
const maxDiffCells = 4_000_000

var tableSep = regexp.MustCompile(`^\|(\s*:?-+:?\s*\|)+\s*$`)

// EvidenceDiff reduces the victim's Render() output before and after the
// attack to the lines that changed, for the Passport. Each changed run is
// shown with the header of the Markdown table it sits in; "..." marks lines
// left out, and Absent fills a side that has no line where the other has
// some. If nothing changed, both are returned whole: the proof then rests
// on another observation, and the reader should see the full page.
func EvidenceDiff(before, after string) (string, string) {
	if before == after {
		return before, after
	}
	b, a := strings.Split(before, "\n"), strings.Split(after, "\n")
	hunks := diffHunks(b, a)
	var ob, oa []string
	shownB := -1 // last line of b already shown
	for _, h := range hunks {
		next := shownB + 1 // first line of b not yet accounted for
		if ctx := tableHeader(b, h.b0); len(ctx) > 0 && ctx[0] >= next {
			if ctx[0] > next {
				ob, oa = append(ob, "..."), append(oa, "...")
			}
			for _, i := range ctx {
				ob, oa = append(ob, b[i]), append(oa, b[i])
			}
			next = ctx[1] + 1
		}
		if h.b0 > next {
			ob, oa = append(ob, "..."), append(oa, "...")
		}
		ob = appendSide(ob, b[h.b0:h.b1])
		oa = appendSide(oa, a[h.a0:h.a1])
		shownB = h.b1 - 1
		if h.b1 == h.b0 {
			shownB = h.b0 - 1
		}
	}
	if shownB < len(b)-1 && !(shownB == len(b)-2 && b[len(b)-1] == "") {
		ob, oa = append(ob, "..."), append(oa, "...")
	}
	return strings.Join(ob, "\n"), strings.Join(oa, "\n")
}

func appendSide(out, lines []string) []string {
	if len(lines) == 0 {
		return append(out, Absent)
	}
	return append(out, lines...)
}

// tableHeader returns the indexes of the header and separator lines of the
// Markdown table that line i of lines belongs to, or nil if it is not in a
// table (or is the header itself).
func tableHeader(lines []string, i int) []int {
	if i >= len(lines) || !strings.HasPrefix(lines[i], "|") {
		if i > 0 && i <= len(lines) && strings.HasPrefix(lines[i-1], "|") {
			i-- // a run appended at the end of a table
		} else {
			return nil
		}
	}
	for k := i; k >= 1; k-- {
		if !strings.HasPrefix(lines[k], "|") {
			return nil
		}
		if tableSep.MatchString(lines[k]) {
			if k == i {
				return nil
			}
			return []int{k - 1, k}
		}
	}
	return nil
}

// hunk is a changed run: b[b0:b1] was replaced by a[a0:a1].
type hunk struct{ b0, b1, a0, a1 int }

// diffHunks returns the changed runs between b and a, in order, using a
// longest-common-subsequence table (deterministic: ties prefer keeping b's
// lines first).
func diffHunks(b, a []string) []hunk {
	pre := 0
	for pre < len(b) && pre < len(a) && b[pre] == a[pre] {
		pre++
	}
	suf := 0
	for suf < len(b)-pre && suf < len(a)-pre && b[len(b)-1-suf] == a[len(a)-1-suf] {
		suf++
	}
	mb, ma := b[pre:len(b)-suf], a[pre:len(a)-suf]
	if len(mb)*len(ma) > maxDiffCells {
		return []hunk{{pre, len(b) - suf, pre, len(a) - suf}}
	}
	n, m := len(mb), len(ma)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if mb[i] == ma[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var hs []hunk
	i, j := 0, 0
	open := false
	var cur hunk
	flush := func() {
		if open {
			cur.b1, cur.a1 = pre+i, pre+j
			hs = append(hs, cur)
			open = false
		}
	}
	for i < n || j < m {
		switch {
		case i < n && j < m && mb[i] == ma[j]:
			flush()
			i, j = i+1, j+1
		default:
			if !open {
				cur, open = hunk{b0: pre + i, a0: pre + j}, true
			}
			if j >= m || (i < n && lcs[i+1][j] >= lcs[i][j+1]) {
				i++
			} else {
				j++
			}
		}
	}
	flush()
	return hs
}
