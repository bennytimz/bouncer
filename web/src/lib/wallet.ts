// Adena wallet, through the object it injects as window.adena
// (docs.adena.app/integrations; checked against the extension's
// inject/executor source). Every call resolves to the same envelope, success
// or not; match failures on `type`, since codes are shared.
import { config } from '../config'
import { txHex } from './indexer'

interface Envelope<T = Record<string, unknown>> {
  code: number
  status: 'success' | 'failure'
  type: string
  message: string
  data: T
}

interface Adena {
  AddEstablish(name: string): Promise<Envelope>
  GetAccount(): Promise<Envelope<{ address?: string; chainId?: string; status?: string }>>
  SwitchNetwork(chainId: string): Promise<Envelope>
  AddNetwork(n: { chainId: string; chainName: string; rpcUrl: string }): Promise<Envelope>
  DoContract(tx: { messages: { type: string; value: Record<string, unknown> }[]; memo?: string }): Promise<Envelope<{ hash?: string; height?: string }>>
  On(event: 'changedAccount' | 'changedNetwork', cb: (v: string) => void): void
}

declare global {
  interface Window {
    adena?: Adena
  }
}

export class WalletError extends Error {
  type: string
  constructor(type: string, message: string) {
    super(message)
    this.type = type
  }
}

// Messages people can act on, by Adena error type.
const FRIENDLY: Record<string, string> = {
  CONNECTION_REJECTED: 'You declined the connection in Adena.',
  WALLET_LOCKED: 'Adena is locked. Unlock it and try again.',
  NO_ACCOUNT: 'Adena has no account yet. Create or import one first.',
  TRANSACTION_REJECTED: 'You declined the transaction in Adena.',
  SWITCH_NETWORK_REJECTED: `You declined switching Adena to ${config.chainId}.`,
  ADD_NETWORK_REJECTED: `You declined adding ${config.chainId} to Adena.`,
  NETWORK_TIMEOUT: 'The network did not answer in time. Try again.',
  UNRESOLVED_TRANSACTION_EXISTS: 'Adena has another request waiting. Finish or close it first.',
}

function ok<T>(r: Envelope<T>, allow: string[] = []): Envelope<T> {
  if (r.status === 'success' || allow.includes(r.type)) return r
  throw new WalletError(r.type, FRIENDLY[r.type] ?? r.message ?? 'Adena returned an error.')
}

export function adena(): Adena | null {
  return typeof window !== 'undefined' ? (window.adena ?? null) : null
}

// connect asks Adena for this site and makes sure it is on our chain; it
// returns the account address.
export async function connect(): Promise<string> {
  const w = adena()
  if (!w) throw new WalletError('NOT_INSTALLED', 'Adena is not installed in this browser.')
  ok(await w.AddEstablish('Bouncer'), ['ALREADY_CONNECTED'])
  let acct = ok(await w.GetAccount())
  if (acct.data.chainId && acct.data.chainId !== config.chainId) {
    const sw = await w.SwitchNetwork(config.chainId)
    if (sw.status !== 'success') {
      if (sw.type !== 'UNADDED_NETWORK') ok(sw)
      ok(await w.AddNetwork({ chainId: config.chainId, chainName: `${config.chainId} testnet`, rpcUrl: config.rpc }), ['NETWORK_ALREADY_EXISTS'])
      ok(await w.SwitchNetwork(config.chainId), ['REDUNDANT_CHANGE_REQUEST'])
    }
    acct = ok(await w.GetAccount())
  }
  const addr = acct.data.address
  if (!addr) throw new WalletError('NO_ACCOUNT', FRIENDLY.NO_ACCOUNT)
  return addr
}

// call sends one MsgCall and returns the tx hash in hex. The transaction
// may still fail on-chain; the caller confirms through the registry.
export async function call(caller: string, func: string, args: string[], send = '', pkg: string = config.registry): Promise<string> {
  const w = adena()
  if (!w) throw new WalletError('NOT_INSTALLED', 'Adena is not installed in this browser.')
  const r = ok(
    await w.DoContract({
      messages: [{ type: '/vm.m_call', value: { caller, send, pkg_path: pkg, func, args } }],
      memo: '',
    }),
  )
  return r.data.hash ? txHex(r.data.hash) : ''
}

// The registry panics with a message; Adena wraps it in its own text. Pull
// out the realm's reason when it is there.
export function realmReason(e: unknown): string | null {
  const m = e instanceof Error ? e.message : String(e)
  for (const k of ['you already have an open scan request', 'invalid package path', 'no open scan request', 'already on the hunters board', 'not broken for your address', 'a dispute needs a deposit', 'a dispute needs a report that differs', 'already have an open dispute', 'no attestation to dispute']) if (m.includes(k)) return k
  return null
}
