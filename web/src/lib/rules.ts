// The rule set: facts about the scanner, not about any realm. The prose for
// each rule (meaning, danger, fix, why) lives on-chain in the registry's
// RuleGuidance. Rules added after the registry was deployed (B11, B13,
// B14) carry their guidance here until the next registry version stores it.
import type { Guidance } from './registry'

export const SECURITY_GUIDE = 'https://docs.gno.land/resources/gno-security-guide'
export const REVIEW_GUIDE = 'https://docs.gno.land/resources/gno-ai-contract-review'

export interface RuleMeta {
  id: string
  title: string
  severity: 'Critical' | 'High' | 'Medium'
  guide: string // sections of the Gno security guide
  catches: string // one line, for the gallery
  generator: boolean // Bouncer writes and runs an exploit for it
  ground?: string // Training Ground target
  guideName?: string // default: the security guide
  guideUrl?: string
  guidance?: Guidance // only for rules the registry has no guidance for
}

export const RULE_META: RuleMeta[] = [
  {
    id: 'B01',
    title: 'Getter returns a pointer into state',
    severity: 'High',
    guide: '§5.1, §5.1a',
    catches: 'An exported function hands out a pointer to the realm’s state whose type has a mutating method.',
    generator: true,
    ground: 'b01',
  },
  {
    id: 'B03',
    title: 'Caller-supplied callback runs with the realm’s authority',
    severity: 'Critical',
    guide: '§3C, §5.3',
    catches: 'A realm calls a function the caller passed in and hands it a reference to its own state.',
    generator: true,
  },
  {
    id: 'B04',
    title: 'unsafe.PreviousRealm() in a crossing function',
    severity: 'Medium',
    guide: '§5.8',
    catches: 'A crossing function reads its caller from unsafe.PreviousRealm() instead of cur.Previous().',
    generator: false,
  },
  {
    id: 'B05',
    title: 'IsUser() guards an OriginSend payment',
    severity: 'Critical',
    guide: '§5.5',
    catches: 'A payment check a maketx run script passes without paying the realm.',
    generator: true,
    ground: 'b05',
  },
  {
    id: 'B08',
    title: 'A realm value stored in state',
    severity: 'Medium',
    guide: '§5.7',
    catches: 'A realm value saved into package state, which panics when the transaction finalizes.',
    generator: false,
  },
  {
    id: 'B10',
    title: 'Imports the test20 test token',
    severity: 'Critical',
    guide: '§4',
    catches: 'An import of gno.land/r/tests/vm/test20, whose ledger anyone can mint from.',
    generator: false,
  },
  {
    id: 'B11',
    title: 'Render writes state',
    severity: 'Medium',
    guide: 'Render is a read',
    guideName: 'Gno docs: Render is a query',
    guideUrl: 'https://docs.gno.land/builders/getting-started',
    catches: 'Render changes package state: page views throw the write away, and any realm can call Render in a transaction to make it with no authority check.',
    generator: false,
    guidance: {
      title: 'Render writes state',
      severity: 'medium',
      guide: 'Render is a read',
      vulnerable: `var views int

func Render(path string) string {
	views++ // a query cannot save this
	return "Views: " + strconv.Itoa(views)
}`,
      meaning:
        'Render is how gnoweb and vm/qrender read a realm: it runs as a query, and a query’s writes are thrown away. A Render that changes package state shows numbers that never stick.',
      danger:
        'Render is also an ordinary exported function. Any realm can call it inside its own transaction, and then the write is saved, with no authority check at all. Bouncer’s corpus shows it: three calls from another realm leave the victim’s counter at 3.',
      fix: 'Keep Render read-only. Move the write into a crossing function that checks cur.IsCurrent(), and let Render only read.',
      example: `var views int

// Visit counts one view, in a transaction.
func Visit(cur realm) {
	if !cur.IsCurrent() {
		panic("not current")
	}
	views++
}

func Render(path string) string {
	return "Views: " + strconv.Itoa(views)
}`,
      why: 'A crossing function runs only in a transaction its caller signed, with the caller checked through cur. Render no longer writes, so no query and no other realm can change state through it.',
    },
  },
  {
    id: 'B13',
    title: 'Render writes the URL path unescaped',
    severity: 'Medium',
    guide: 'review §10',
    guideName: 'Contract review guide §10',
    guideUrl: REVIEW_GUIDE,
    catches: 'Render puts text from the URL path into its Markdown raw, so a crafted link adds headings, links or images to the realm’s own page.',
    generator: false,
    guidance: {
      title: 'Render writes the URL path unescaped',
      severity: 'medium',
      guide: 'review §10',
      vulnerable: `func Render(path string) string {
	return "# Hello, " + path + "!"
}`,
      meaning:
        'Render’s path is whatever follows the realm’s path in the URL. Writing it, or a segment or query value of it, straight into the Markdown lets the URL decide what the page says.',
      danger:
        'Anyone can craft a link to the realm’s own page that adds their own heading, link or image to it: a fake “send funds here” notice under a trusted realm’s name, or a broken table. The Gno contract review guide (§10) marks exactly this shape as wrong.',
      fix: 'Escape anything from the path with sanitize.InlineText from gno.land/p/nt/markdown/sanitize/v0, or show only values Render looked up itself.',
      example: `import "gno.land/p/nt/markdown/sanitize/v0"

func Render(path string) string {
	return "# Hello, " + sanitize.InlineText(path) + "!"
}`,
      why: 'sanitize.InlineText escapes Markdown syntax, so the visitor’s text is shown as text and cannot become a heading, link or image.',
    },
  },
  {
    id: 'B14',
    title: 'A transaction walks a tree anyone can grow',
    severity: 'Medium',
    guide: 'review §11',
    guideName: 'Contract review guide §11',
    guideUrl: REVIEW_GUIDE,
    catches: 'A state-changing function iterates every entry of an avl tree that any caller can add to, so enough entries make it fail for good.',
    generator: false,
    guidance: {
      title: 'A transaction walks a tree anyone can grow',
      severity: 'medium',
      guide: 'review §11',
      vulnerable: `func Join(cur realm) {
	members.Set(cur.Previous().Address().String(), 0)
}

func CloseRound(cur realm) {
	members.Iterate("", "", func(k string, v any) bool {
		active += v.(int) + 1
		return false
	})
}`,
      meaning:
        'Every tree node a transaction visits costs gas. When anyone can add entries and one function visits all of them, that function’s cost is set by whoever adds the most.',
      danger:
        'Past the gas limit the function can never run again, and whatever it guards (a payout, closing a round, a reset) is stuck for good. The review guide (§11) calls this attacker-influenced cost.',
      fix: 'Bound the work per call: walk a page at a time with IterateByOffset and a stored cursor, or keep a running total updated as entries are added.',
      example: `const page = 50

func CloseRound(cur realm) {
	n := 0
	members.IterateByOffset(cursor, page, func(k string, v any) bool {
		active += v.(int) + 1
		n++
		return false
	})
	cursor += n
	if cursor >= members.Size() {
		cursor = 0
	}
}`,
      why: 'Each call now does at most one page of work, whatever the tree’s size, so no number of entries can push it past the gas limit.',
    },
  },
]

export function ruleMeta(id: string): RuleMeta | undefined {
  return RULE_META.find((r) => r.id === id.toUpperCase())
}

// Rule sets attested before the current scanner: how many rules each ran.
// An attestation's text must name the rules that actually checked it.
const RULESET_SIZE: Record<string, number> = {
  '75942b5d4f00': 6, // B01-B10, every attestation on bouncer/v3 up to 2026-11-28
}

export function rulesIn(rulesetHash: string): number {
  return RULESET_SIZE[rulesetHash.slice(0, 12)] ?? RULE_META.length
}

// suppression returns the author's reason when the finding's code carries
// a "//bouncer:ignore <rule> <reason>" comment for its rule. The scanner
// still scores the finding; this only shows what the author says about it.
export function suppression(snippet: string, rule: string): string | null {
  for (const line of snippet.split('\n')) {
    const m = /\/\/\s*bouncer:ignore\s+(B\d\d)\s+(.+)$/.exec(line)
    if (m && m[1] === rule.toUpperCase()) return m[2].trim()
  }
  return null
}
