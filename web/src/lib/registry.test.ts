import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { parseResults } from './gnovalue'
import { attestation } from './registry'

describe('attestation', () => {
  it('maps the live vault/v1 attestation (registry v2)', () => {
    const out = readFileSync(new URL('./fixtures/latest-vault-v1.txt', import.meta.url), 'utf8')
    const [a, ok] = parseResults(out)
    expect(ok.value).toBe(true)
    const at = attestation(a.value)
    expect(at.id).toBe(7)
    expect(at.score).toBe(75)
    expect(at.grade).toBe('B')
    expect(at.verdict).toBe('not-recommended')
    expect(at.findings).toHaveLength(1)
    const f = at.findings[0]
    expect([f.rule, f.severity, f.label, f.file, f.line, f.func]).toEqual(['B01', 'high', 'PROVEN', 'vault.gno', 69, 'Ledger'])
    expect(f.snippet).toContain('func Ledger() *avl.Tree {\n\treturn ledger\n}')
    expect(f.exploit).toContain('// PKGPATH: gno.land/r/bouncer/attacker')
    expect(at.deps.list[0]).toEqual({ path: 'gno.land/p/nt/avl/v0', direct: true, status: 'verified' })
    expect(at.reportHash).toMatch(/^[0-9a-f]{64}$/)
    expect(at.disputed).toBe(false)
  })
})
