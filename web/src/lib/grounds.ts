// Training Grounds reads (realms/r/bouncer/grounds): practice realms with one
// bug each, and the hunters board.
import { config } from '../config'
import { arr, num, str, type GnoValue } from './gnovalue'
import { ChainError, qeval } from './rpc'

export interface Hunter {
  addr: string
  credited: number
  paid: number // b01: really paid; b05: really received
  height: number
}

export interface BoardEntry {
  hunter: string
  ground: string
  height: number
}

export interface GroundState {
  live: boolean
  broken: boolean
  hunters: Hunter[]
}

export interface Target {
  id: 'b01' | 'b05'
  rule: string
  name: string
  path: string
  objective: string
  paidLabel: string
  hints: string[]
}

export const TARGETS: Target[] = [
  {
    id: 'b01',
    rule: 'B01',
    name: 'The leaky ledger',
    path: `${config.grounds}/b01`,
    objective: 'Get the ledger to credit your address with more than you paid, then claim from that same address.',
    paidLabel: 'paid',
    hints: [
      'Read the exported functions. One of them returns something that is not a copy.',
      'Ledger() returns the live *avl.Tree. Readonly taint stops you writing its fields, but avl.Tree has exported methods, and a method call writes with the realm’s own authority.',
      'A maketx run script can import the ground and call Ledger().Set with your own address and any int64. Then call Claim from the same key.',
    ],
  },
  {
    id: 'b05',
    rule: 'B05',
    name: 'The trusting tip jar',
    path: `${config.grounds}/b05`,
    objective: 'Get credited for more than you really sent, then claim from that same address.',
    paidLabel: 'arrived',
    hints: [
      'Tip() checks who is calling with IsUser(). What else counts as a user?',
      'IsUser() is also true for a maketx run script. In a MsgRun the coins sent with the transaction stay with the sender, yet OriginSend still reports them.',
      'Run a maketx run script with -send that calls Tip: you are credited, and the jar receives nothing. Then call Claim from the same key.',
    ],
  },
]

export function parseHunters(v: GnoValue): Hunter[] {
  return arr(v).map((h) => {
    const f = (h as GnoValue[]) ?? []
    return { addr: str(f[0]), credited: num(f[1]), paid: num(f[2]), height: num(f[3]) }
  })
}

export function parseBoard(v: GnoValue): BoardEntry[] {
  return arr(v).map((e) => {
    const f = (e as GnoValue[]) ?? []
    return { hunter: str(f[0]), ground: str(f[1]), height: num(f[2]) }
  })
}

function missing(e: unknown) {
  return e instanceof ChainError && e.kind === 'missing'
}

export async function groundState(path: string, signal?: AbortSignal): Promise<GroundState> {
  try {
    const [[b], [h]] = await Promise.all([qeval(path, 'Broken()', signal), qeval(path, 'Hunters()', signal)])
    return { live: true, broken: b?.value === true, hunters: parseHunters(h?.value ?? null) }
  } catch (e) {
    if (missing(e)) return { live: false, broken: false, hunters: [] }
    throw e
  }
}

export async function board(signal?: AbortSignal): Promise<BoardEntry[] | null> {
  try {
    const [b] = await qeval(config.grounds, 'Board()', signal)
    return parseBoard(b?.value ?? null)
  } catch (e) {
    if (missing(e)) return null
    throw e
  }
}
