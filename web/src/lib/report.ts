import { config } from '../config'

export type ReportCheck =
  | { state: 'private' } // the repo is not public yet
  | { state: 'verified'; url: string; bytes: number; report: unknown }
  | { state: 'mismatch'; url: string; got: string }
  | { state: 'unreachable'; url: string; reason: string }

export async function sha256Hex(data: ArrayBuffer): Promise<string> {
  const d = await crypto.subtle.digest('SHA-256', data)
  return Array.from(new Uint8Array(d), (b) => b.toString(16).padStart(2, '0')).join('')
}

// reportURL turns a stored report URI into a fetchable https URL.
export function reportURL(uri: string): string {
  if (uri.startsWith('ipfs://')) return `https://ipfs.io/ipfs/${uri.slice(7)}`
  return uri
}

// verifyReport fetches the full JSON report and checks its sha256 against
// the hash the attestation recorded on chain.
export async function verifyReport(uri: string, hash: string, signal?: AbortSignal): Promise<ReportCheck> {
  if (!config.reportsPublic && uri.includes('raw.githubusercontent.com')) return { state: 'private' }
  const url = reportURL(uri)
  let res: Response
  try {
    res = await fetch(url, { signal })
  } catch (e) {
    if ((e as Error).name === 'AbortError') throw e
    return { state: 'unreachable', url, reason: 'network error' }
  }
  if (!res.ok) return { state: 'unreachable', url, reason: `HTTP ${res.status}` }
  const buf = await res.arrayBuffer()
  const got = await sha256Hex(buf)
  if (got !== hash) return { state: 'mismatch', url, got }
  let report: unknown = null
  try {
    report = JSON.parse(new TextDecoder().decode(buf))
  } catch {
    /* the hash matched; the bytes are what was attested */
  }
  return { state: 'verified', url, bytes: buf.byteLength, report }
}
