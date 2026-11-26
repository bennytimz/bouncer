import { config } from '../config'
import { parseResults, type Typed } from './gnovalue'

export class ChainError extends Error {
  kind: 'network' | 'query' | 'missing'
  constructor(message: string, kind: 'network' | 'query' | 'missing') {
    super(message)
    this.kind = kind
  }
}

function b64encode(s: string): string {
  const bytes = new TextEncoder().encode(s)
  let bin = ''
  for (const b of bytes) bin += String.fromCharCode(b)
  return btoa(bin)
}

function b64decode(s: string): string {
  const bin = atob(s)
  const bytes = new Uint8Array(bin.length)
  for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i)
  return new TextDecoder().decode(bytes)
}

let nextID = 1

// abciQuery runs one ABCI query (vm/qeval, vm/qrender, vm/qfile, ...) and
// returns the decoded response data.
export async function abciQuery(path: string, data: string, signal?: AbortSignal): Promise<string> {
  let res: Response
  try {
    res = await fetch(config.rpc, {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ jsonrpc: '2.0', id: nextID++, method: 'abci_query', params: { path, data: b64encode(data) } }),
      signal,
    })
  } catch (e) {
    if ((e as Error).name === 'AbortError') throw e
    throw new ChainError(`Cannot reach the ${config.network} RPC.`, 'network')
  }
  if (!res.ok) throw new ChainError(`The RPC answered HTTP ${res.status}.`, 'network')
  const body = await res.json()
  if (body.error) throw new ChainError(String(body.error.data ?? body.error.message), 'query')
  const r = body.result?.response?.ResponseBase
  if (!r) throw new ChainError('Unexpected RPC response.', 'network')
  if (r.Error) {
    const msg = String(r.Log || r.Error?.value || 'query failed')
    // A package that isn't on chain (yet): pages show this as a state.
    if (/InvalidPkgPathError|package not found/.test(msg)) throw new ChainError('Not deployed on ' + config.chainId + '.', 'missing')
    throw new ChainError(msg, 'query')
  }
  return r.Data ? b64decode(r.Data) : ''
}

// qeval evaluates expr inside pkgpath (a pure read) and parses the results.
export async function qeval(pkgpath: string, expr: string, signal?: AbortSignal): Promise<Typed[]> {
  return parseResults(await abciQuery('vm/qeval', `${pkgpath}.${expr}`, signal))
}

export async function qrender(pkgpath: string, path = '', signal?: AbortSignal): Promise<string> {
  return abciQuery('vm/qrender', `${pkgpath}:${path}`, signal)
}

// qfile lists a package's files (no name) or returns one file's source.
export async function qfile(pkgpath: string, file = '', signal?: AbortSignal): Promise<string> {
  return abciQuery('vm/qfile', file ? `${pkgpath}/${file}` : pkgpath, signal)
}

// latestHeight returns the chain's current block height and time.
export async function status(signal?: AbortSignal): Promise<{ height: number; time: string }> {
  const res = await fetch(config.rpc, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ jsonrpc: '2.0', id: nextID++, method: 'status', params: {} }),
    signal,
  })
  const body = await res.json()
  const s = body.result.sync_info
  return { height: Number(s.latest_block_height), time: s.latest_block_time }
}

// goString quotes s as a Go string literal, for qeval arguments.
export function goString(s: string): string {
  return JSON.stringify(s)
}
