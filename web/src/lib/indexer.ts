import { config } from '../config'

// The onyx tx-indexer (GraphQL). Used for what the registry does not store:
// transaction hashes, and the list of packages ever attested.

export interface RegistryCall {
  hash: string // base64, as the indexer gives it
  height: number
  func: string
  args: string[]
  caller: string
}

async function gql<T>(query: string, signal?: AbortSignal): Promise<T> {
  const res = await fetch(config.indexer, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ query }),
    signal,
  })
  if (!res.ok) throw new Error(`Indexer answered HTTP ${res.status}`)
  const body = await res.json()
  if (body.errors) throw new Error(body.errors[0]?.message ?? 'indexer error')
  return body.data as T
}

// registryCalls returns successful calls of the given functions on the
// registry, oldest first.
export async function registryCalls(funcs: string[], signal?: AbortSignal): Promise<RegistryCall[]> {
  const q = `{ getTransactions(where: {success: {eq: true}, messages: {value: {MsgCall: {pkg_path: {eq: ${JSON.stringify(config.registry)}}}}}}) {
    hash block_height messages { value { ... on MsgCall { func args caller pkg_path } } } } }`
  const data = await gql<{ getTransactions: { hash: string; block_height: number; messages: { value: { func?: string; args?: string[]; caller?: string; pkg_path?: string } }[] }[] }>(q, signal)
  const out: RegistryCall[] = []
  for (const t of data.getTransactions ?? []) {
    for (const m of t.messages) {
      const v = m.value
      if (v.pkg_path !== config.registry || !v.func || !funcs.includes(v.func)) continue
      out.push({ hash: t.hash, height: t.block_height, func: v.func, args: v.args ?? [], caller: v.caller ?? '' })
    }
  }
  out.sort((a, b) => a.height - b.height)
  return out
}

// txHex turns the indexer's base64 hash into the usual hex form.
export function txHex(b64: string): string {
  return Array.from(atob(b64), (c) => c.charCodeAt(0).toString(16).padStart(2, '0')).join('')
}
