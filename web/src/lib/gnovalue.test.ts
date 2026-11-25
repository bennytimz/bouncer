import { describe, expect, it } from 'vitest'
import { parseResults } from './gnovalue'

// Shapes copied from real onyx-1 qeval responses.
describe('parseResults', () => {
  it('reads two results: a struct and a bool', () => {
    const out =
      '(struct{(7 uint64),("gno.land/r/x/vault/v1" string),(slice[(struct{("B01" string),(69 int),(true bool)} gno.land/r/x/bouncer/v2.Finding)] []gno.land/r/x/bouncer/v2.Finding),("g1ed4" .uverse.address),(1412170 int64)} gno.land/r/x/bouncer/v2.Attestation)\n(true bool)'
    const r = parseResults(out)
    expect(r).toHaveLength(2)
    expect(r[0].type).toBe('gno.land/r/x/bouncer/v2.Attestation')
    expect(r[0].value).toEqual([7, 'gno.land/r/x/vault/v1', [['B01', 69, true]], 'g1ed4', 1412170])
    expect(r[1].value).toBe(true)
  })

  it('unquotes Go strings', () => {
    const r = parseResults('("a\\nb\\t\\"c\\" \\\\ \\u00e9 \\xc3\\xa9" string)')
    expect(r[0].value).toBe('a\nb\t"c" \\ é é')
  })

  it('reads slices of strings and empty slices', () => {
    expect(parseResults('(slice[("a" string),("b" string)] []string)')[0].value).toEqual(['a', 'b'])
    expect(parseResults('(slice[] []string)')[0].value).toEqual([])
    expect(parseResults('(nil []string)')[0].value).toBeNull()
  })

  it('keeps parentheses inside strings and types', () => {
    const r = parseResults('("Deposit() (paid)" string)\n(nil func(int) bool)')
    expect(r[0].value).toBe('Deposit() (paid)')
    expect(r[1].type).toBe('func(int) bool')
  })

  it('reads negative numbers and empty output', () => {
    expect(parseResults('(-5 int)')[0].value).toBe(-5)
    expect(parseResults('')).toEqual([])
  })

  it('reads zero values printed without a value', () => {
    const r = parseResults('(struct{(0 uint64),( string),( .uverse.address)} x.Attestation)\n(false bool)')
    expect(r[0].value).toEqual([0, null, null])
    expect(r[1].value).toBe(false)
  })

  it('rejects garbage', () => {
    expect(() => parseResults('(struct{ int)')).toThrow()
  })
})
