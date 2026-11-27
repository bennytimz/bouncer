import { describe, expect, it } from 'vitest'
import { parseResults } from './gnovalue'
import { dispute, parseCensus, request } from './registry'

// Real qeval output from bouncer/v3 on a local gnodev (onyx tree, 2026-11-28):
// a published census, a dispute filed with its 1 GNOT deposit, and a request
// closed as unchanged.
const CENSUS =
  '(struct{("gnoland-1" string),("75942b5d4f003aa6dbf3562f3aba9cc7c1b509a66361e5be91e26b3661c82eb4" string),(1086254 int64),(1822769 int64),(1793000000 int64),(1795600000 int64),(55 int),(55 int),(55 int),(0 int),(343 int),(0 int),(0 int),(0 int),(1000 int),(array[(55 int),(0 int),(0 int),(0 int),(0 int)] [5]int),(55 int),(0 int),(0 int),(slice[(struct{("B01" string),(0 int),(0 int),(0 int)} gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3.CensusRule),(struct{("B03" string),(0 int),(0 int),(0 int)} gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3.CensusRule),(struct{("B04" string),(0 int),(0 int),(0 int)} gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3.CensusRule),(struct{("B05" string),(0 int),(0 int),(0 int)} gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3.CensusRule),(struct{("B08" string),(0 int),(0 int),(0 int)} gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3.CensusRule),(struct{("B10" string),(0 int),(0 int),(0 int)} gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3.CensusRule)] []gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3.CensusRule),("g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5" .uverse.address),(11 int64)} gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3.Census)'
const DISPUTES =
  '(slice[(struct{(1 uint64),("gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v1" string),(1 uint64),("dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd" string),("B01 does not reproduce for me" string),("g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5" .uverse.address),(1000000 int64),(13 int64),("open" string),( string),( string),( .uverse.address)} gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3.DisputeRecord)] []gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3.DisputeRecord)'
const REQUEST =
  '(struct{(2 uint64),("gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v1" string),("g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5" .uverse.address),(7 int64),("closed" string),("Unchanged since its latest attestation." string),(1 uint64)} gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3.Request)\n(true bool)'

describe('registry v3 shapes', () => {
  it('reads LatestCensus', () => {
    const c = parseCensus(parseResults(CENSUS)[0].value)
    expect(c).toMatchObject({ network: 'gnoland-1', fromHeight: 1086254, toHeight: 1822769, scanned: 55, files: 343, meanScore: 100, clear: 55, height: 11 })
    expect(c.grades).toEqual([55, 0, 0, 0, 0])
    expect(c.rules.map((r) => r.rule)).toEqual(['B01', 'B03', 'B04', 'B05', 'B08', 'B10'])
  })

  it('reads a deposit-backed dispute with unset fields', () => {
    const [d] = (parseResults(DISPUTES)[0].value as unknown[]).map((v) => dispute(v as never))
    expect(d).toMatchObject({ id: 1, attestationID: 1, status: 'open', note: 'B01 does not reproduce for me', resolution: '' })
  })

  it('reads the attestation a request points at', () => {
    const r = request(parseResults(REQUEST)[0].value)
    expect(r).toMatchObject({ id: 2, status: 'closed', attestation: 1 })
  })
})
