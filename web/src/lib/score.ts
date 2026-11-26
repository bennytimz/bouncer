// The public scoring formula, as the registry realm computes it
// (realms/r/bouncer/*/attest.gno, mirrored in internal/score). The
// methodology calculator and the Passport's "why this score" use it; the
// score shown for a package always comes from the chain.

export type Severity = 'critical' | 'high' | 'medium'
export type Label = 'PROVEN' | 'NOT REPRODUCED' | 'STATIC WARNING'
export type Verdict = 'not-recommended' | 'review' | 'clear'

export interface ScoredFinding {
  severity: string
  label: string
}

export interface DepCounts {
  directAtRisk: number
  indirectAtRisk: number
  unverified: number
}

export const DEDUCTIONS = {
  provenCritical: 40,
  provenHigh: 25,
  critical: 15,
  high: 10,
  medium: 5,
  directAtRisk: 10,
  indirectAtRisk: 5,
  unverified: 2,
  unverifiedCap: 10,
} as const

export function deduction(f: ScoredFinding): number {
  const proven = f.label === 'PROVEN'
  if (proven && f.severity === 'critical') return DEDUCTIONS.provenCritical
  if (proven && f.severity === 'high') return DEDUCTIONS.provenHigh
  if (f.severity === 'critical') return DEDUCTIONS.critical
  if (f.severity === 'high') return DEDUCTIONS.high
  return DEDUCTIONS.medium
}

export function depDeduction(d: DepCounts): number {
  return (
    DEDUCTIONS.directAtRisk * d.directAtRisk +
    DEDUCTIONS.indirectAtRisk * d.indirectAtRisk +
    Math.min(DEDUCTIONS.unverified * d.unverified, DEDUCTIONS.unverifiedCap)
  )
}

export function score(fs: ScoredFinding[], d: DepCounts): number {
  const s = 100 - fs.reduce((a, f) => a + deduction(f), 0) - depDeduction(d)
  return Math.max(s, 0)
}

export function grade(s: number): string {
  if (s >= 90) return 'A'
  if (s >= 75) return 'B'
  if (s >= 60) return 'C'
  if (s >= 40) return 'D'
  return 'F'
}

export function verdict(fs: ScoredFinding[]): Verdict {
  let v: Verdict = 'clear'
  for (const f of fs) {
    if (f.severity !== 'critical' && f.severity !== 'high') continue
    if (f.label === 'PROVEN') return 'not-recommended'
    v = 'review'
  }
  return v
}

export const VERDICT_TEXT: Record<Verdict, string> = {
  'not-recommended': 'Not recommended for integration',
  review: 'Review before integration',
  clear: 'No known Critical or High issues',
}

export const VERDICT_SHORT: Record<Verdict, string> = {
  'not-recommended': 'Not recommended',
  review: 'Review',
  clear: 'Clear',
}

export function asVerdict(v: string): Verdict {
  return v === 'not-recommended' || v === 'review' ? v : 'clear'
}

// Shown wherever a score is.
export const DISCLAIMER = 'A high score means Bouncer found no issues with its current rules. It is not a guarantee of safety.'
