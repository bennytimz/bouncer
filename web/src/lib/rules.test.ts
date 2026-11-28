import { describe, expect, it } from 'vitest'
import { RULE_META, ruleMeta, rulesIn, suppression } from './rules'
import { RULES } from './registry'

describe('rules', () => {
  it('lists every rule the census parses, with guidance for rules newer than the registry', () => {
    expect(RULE_META.map((r) => r.id)).toEqual([...RULES])
    for (const id of ['B11', 'B13', 'B14']) {
      const g = ruleMeta(id)?.guidance
      expect(g?.vulnerable && g.example && g.meaning && g.danger && g.fix && g.why).toBeTruthy()
    }
    expect(ruleMeta('b13')?.guideUrl).toContain('contract-review')
  })

  it('counts the rules an attestation was actually scanned with', () => {
    expect(rulesIn('75942b5d4f003aa6dbf3562f3aba9cc7c1b509a66361e5be91e26b3661c82eb4')).toBe(6)
    expect(rulesIn('e897a8b68d66a32fceed361eb64b4c413ad2fcda2ce15df2e547b1d003d18f77')).toBe(RULE_META.length)
  })

  it('reads author suppressions for the finding’s rule only', () => {
    const code = 'func Render(path string) string {\n\t//bouncer:ignore B13 shows the visitor their own text\n\treturn path\n}'
    expect(suppression(code, 'B13')).toBe('shows the visitor their own text')
    expect(suppression(code, 'b13')).toBe('shows the visitor their own text')
    expect(suppression(code, 'B11')).toBeNull()
    expect(suppression('x++ // bouncer:ignore B11 on purpose', 'B11')).toBe('on purpose')
    expect(suppression('//bouncer:ignore B11', 'B11')).toBeNull()
  })
})
