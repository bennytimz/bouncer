import { useQuery } from '@tanstack/react-query'
import { config } from '../config'
import { registryCalls, txHex, type RegistryCall } from './indexer'
import * as reg from './registry'
import { verifyReport } from './report'

// Every attested package, newest attestation first, with its latest
// attestation. The list comes from the indexer (every successful Attest
// call on the registry); the attestation itself is read from the chain.
export interface PackageRow {
  path: string
  latest: reg.Attestation
  requested: boolean // attested for a scan request (not just as a dependency)
  attestations: number
}

export async function fetchPackages(signal?: AbortSignal): Promise<PackageRow[]> {
  const calls = await registryCalls(['Attest', 'RequestScan'], signal)
  const requested = new Set(calls.filter((c) => c.func === 'RequestScan').map((c) => c.args[0]))
  const counts = new Map<string, number>()
  for (const c of calls) if (c.func === 'Attest') counts.set(c.args[0], (counts.get(c.args[0]) ?? 0) + 1)
  const rows = await Promise.all(
    [...counts.keys()].map(async (path) => {
      const latest = await reg.latest(path, signal)
      return latest ? { path, latest, requested: requested.has(path), attestations: counts.get(path)! } : null
    }),
  )
  return rows.filter((r): r is PackageRow => r !== null).sort((a, b) => b.latest.height - a.latest.height)
}

export function usePackages() {
  return useQuery({ queryKey: ['packages', config.registry], queryFn: ({ signal }) => fetchPackages(signal), staleTime: 60_000 })
}

export interface Stats {
  packages: number
  requested: number
  attestations: number
  proven: number // PROVEN findings in the latest attestations
  provenPackages: number
  findings: number
  clear: number
}

export function statsOf(rows: PackageRow[]): Stats {
  let proven = 0
  let provenPackages = 0
  let findings = 0
  for (const r of rows) {
    const p = r.latest.findings.filter((f) => f.label === 'PROVEN').length
    proven += p
    if (p) provenPackages++
    findings += r.latest.findings.length
  }
  return {
    packages: rows.length,
    requested: rows.filter((r) => r.requested).length,
    attestations: rows.reduce((a, r) => a + r.attestations, 0),
    proven,
    provenPackages,
    findings,
    clear: rows.filter((r) => r.latest.verdict === 'clear').length,
  }
}

export interface PassportData {
  history: reg.Attestation[] // oldest first
  versions: { path: string; latest: reg.Attestation | null }[]
  disputes: reg.Dispute[]
  replies: reg.Reply[]
}

export async function fetchPassport(pkgpath: string, signal?: AbortSignal): Promise<PassportData | null> {
  const [history, versionPaths, disputes, replies] = await Promise.all([
    reg.history(pkgpath, signal),
    reg.versions(pkgpath, signal),
    reg.disputesFor(pkgpath, signal),
    reg.replies(pkgpath, signal),
  ])
  if (!history.length) return null
  const versions = await Promise.all(
    (versionPaths.length ? versionPaths : [pkgpath]).map(async (path) => ({
      path,
      latest: path === pkgpath ? history[history.length - 1] : await reg.latest(path, signal),
    })),
  )
  return { history, versions, disputes, replies }
}

export function usePassport(pkgpath: string) {
  return useQuery({
    queryKey: ['passport', config.registry, pkgpath],
    queryFn: ({ signal }) => fetchPassport(pkgpath, signal),
    enabled: pkgpath.length > 0,
  })
}

// Transaction hashes of a package's Attest calls, by block height. The
// indexer may lag; missing hashes just render without a link.
export function useAttestTxs(pkgpath: string) {
  return useQuery({
    queryKey: ['attest-txs', config.registry, pkgpath],
    queryFn: async ({ signal }) => {
      const calls: RegistryCall[] = await registryCalls(['Attest'], signal)
      const m = new Map<number, string>()
      for (const c of calls) if (c.args[0] === pkgpath) m.set(c.height, txHex(c.hash))
      return m
    },
    staleTime: 120_000,
  })
}

export function useReport(uri: string | undefined, hash: string | undefined) {
  return useQuery({
    queryKey: ['report', uri, hash],
    queryFn: ({ signal }) => verifyReport(uri!, hash!, signal),
    enabled: !!uri && !!hash,
    staleTime: Infinity,
  })
}

export function useDepStatuses(paths: string[]) {
  return useQuery({
    queryKey: ['dep-status', config.registry, paths],
    queryFn: async ({ signal }) => {
      const out = new Map<string, string>()
      await Promise.all(paths.map(async (p) => out.set(p, await reg.depStatus(p, signal))))
      return out
    },
    enabled: paths.length > 0,
  })
}

export function useCheck(pkgpath: string, policy: reg.PolicyName) {
  return useQuery({ queryKey: ['check', config.registry, pkgpath, policy], queryFn: ({ signal }) => reg.check(pkgpath, policy, signal) })
}

// A rule's guidance, written once per rule in the registry.
export function useGuidance(rule: string) {
  return useQuery({ queryKey: ['guidance', config.registry, rule], queryFn: ({ signal }) => reg.ruleGuidance(rule, signal), staleTime: Infinity })
}
