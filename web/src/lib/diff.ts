import type { Attestation, Finding } from './registry'

// The same rules as the realm's diffFindings: a rule that was PROVEN and is
// gone is "resolved"; a warning that is gone is only "no longer detected",
// since a missing warning proves nothing.
export interface RuleChange {
  rule: string
  kind: 'resolved' | 'no longer detected' | 'new'
}

export function diffFindings(prev: Finding[], next: Finding[]): RuleChange[] {
  const has = new Set(next.map((f) => f.rule))
  const had = new Set(prev.map((f) => f.rule))
  const proven = new Set(prev.filter((f) => f.label === 'PROVEN').map((f) => f.rule))
  const out: RuleChange[] = []
  const done = new Set<string>()
  for (const f of prev) {
    if (has.has(f.rule) || done.has(f.rule)) continue
    done.add(f.rule)
    out.push({ rule: f.rule, kind: proven.has(f.rule) ? 'resolved' : 'no longer detected' })
  }
  for (const f of next) {
    if (had.has(f.rule) || done.has(f.rule)) continue
    done.add(f.rule)
    out.push({ rule: f.rule, kind: 'new' })
  }
  return out
}

export function describeChanges(c: RuleChange[]): string {
  return c.length ? c.map((x) => `${x.rule} ${x.kind}`).join(', ') : 'no rule changes'
}

// Evidence lines: the prover stores only changed lines plus their table
// header, with "..." for lines left out.
export interface EvidenceLine {
  text: string
  kind: 'same' | 'gap' | 'added' | 'removed'
}

export function evidenceDiff(before: string, after: string): { before: EvidenceLine[]; after: EvidenceLine[] } {
  const b = before.split('\n')
  const a = after.split('\n')
  const bs = new Set(b)
  const as = new Set(a)
  const mark = (lines: string[], other: Set<string>, changed: 'added' | 'removed'): EvidenceLine[] =>
    lines.map((text) => ({ text, kind: text.trim() === '...' ? 'gap' : other.has(text) ? 'same' : changed }))
  return { before: mark(b, as, 'removed'), after: mark(a, bs, 'added') }
}

export function proven(a: Attestation): Finding[] {
  return a.findings.filter((f) => f.label === 'PROVEN')
}
