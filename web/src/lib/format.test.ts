import { describe, expect, it } from 'vitest'
import { fmtDate, fmtInt } from './format'

describe('format', () => {
  it('groups integers like en-US', () => {
    for (const n of [0, 7, 999, 1000, 12345, 1462142, 1873361, 1000000000]) expect(fmtInt(n)).toBe(n.toLocaleString('en-US'))
  })
  it('formats dates like en-GB in UTC', () => {
    const f = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' })
    for (let m = 0; m < 12; m++) {
      const t = Date.UTC(2026, m, 27, 23, 30) / 1000
      expect(fmtDate(t)).toBe(f.format(t * 1000))
    }
  })
})
