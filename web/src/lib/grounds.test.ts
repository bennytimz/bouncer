import { describe, expect, it } from 'vitest'
import { parseResults } from './gnovalue'
import { parseBoard, parseHunters } from './grounds'

// Real qeval output from a local gnodev (onyx tree, 2026-11-27) after both
// grounds were broken and claimed by real transactions.
const B01 =
  '(slice[(struct{("g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5" .uverse.address),(1000000 int64),(500 int64),(11 int64)} gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/grounds/b01.Hunter)] []gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/grounds/b01.Hunter)'
const B05 =
  '(slice[(struct{("g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5" .uverse.address),(1000 int64),(0 int64),(7 int64)} gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/grounds/b05.Hunter)] []gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/grounds/b05.Hunter)'
const BOARD =
  '(slice[(struct{("g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5" .uverse.address),("B05" string),(7 int64)} gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/grounds.Entry),(struct{("g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5" .uverse.address),("B01" string),(11 int64)} gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/grounds.Entry)] []gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/grounds.Entry)'

describe('grounds parsing', () => {
  it('reads hunters', () => {
    expect(parseHunters(parseResults(B01)[0].value)).toEqual([
      { addr: 'g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5', credited: 1000000, paid: 500, height: 11 },
    ])
    expect(parseHunters(parseResults(B05)[0].value)).toEqual([
      { addr: 'g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5', credited: 1000, paid: 0, height: 7 },
    ])
    expect(parseHunters(parseResults('(slice[] []x.Hunter)')[0].value)).toEqual([])
  })

  it('reads the board', () => {
    expect(parseBoard(parseResults(BOARD)[0].value)).toEqual([
      { hunter: 'g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5', ground: 'B05', height: 7 },
      { hunter: 'g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5', ground: 'B01', height: 11 },
    ])
  })
})
