// Typed reads of the Bouncer registry realm over vm/qeval.
//
// Structs come back positionally; each type's field list below is in
// declaration order. Newer registry deploys only append fields, so the
// mapper takes the longest list that fits and older deploys leave the
// appended fields at their zero value.

import { config } from '../config'
import { arr, bool, num, str, type GnoValue } from './gnovalue'
import { qeval, qrender, goString } from './rpc'
import { asVerdict, type Verdict } from './score'

export interface Finding {
  rule: string
  severity: string
  label: string
  file: string
  line: number
  func: string
  detailed: boolean
  snippet: string
  attack: string
  exploit: string
  before: string
  after: string
}

export interface Dep {
  path: string
  direct: boolean
  status: string // verified, at-risk, unverified
}

export interface Deps {
  directAtRisk: number
  indirectAtRisk: number
  unverified: number
  list: Dep[]
}

export interface Attestation {
  id: number
  pkgPath: string
  sourceHash: string
  scannerVersion: string
  rulesetHash: string
  toolchain: string
  reportHash: string
  reportURI: string
  findings: Finding[]
  deps: Deps
  score: number
  grade: string
  verdict: Verdict
  attester: string
  height: number
  time: number // unix seconds
  disputed: boolean // registry API 3
}

export interface Guidance {
  title: string
  severity: string // API 3
  guide: string
  vulnerable: string // API 3
  meaning: string
  danger: string
  fix: string
  example: string
  why: string
}

export interface Request {
  id: number
  pkgPath: string
  requester: string
  height: number
  status: string
  note: string
  attestation: number // the attestation that answered it (registry API 3; 0 before)
}

export interface Dispute {
  id: number
  pkgPath: string
  attestationID: number
  reportHash: string
  note: string
  filer: string
  deposit: number
  height: number
  status: string // v2: "open" / "resolved" (derived)
  rescanHash: string
  resolution: string
  settledBy: string
}

export interface Reply {
  author: string
  note: string
  successor: string
  height: number
}

// zip maps a positional struct onto names. lists holds the field lists of
// every known deploy, shortest first.
function zip(v: GnoValue, ...lists: string[][]): Record<string, GnoValue> {
  const vals = arr(v)
  const names = lists.find((l) => l.length === vals.length) ?? lists[lists.length - 1]
  const out: Record<string, GnoValue> = {}
  names.forEach((n, i) => (out[n] = vals[i] ?? null))
  return out
}

const F_FINDING = ['rule', 'severity', 'label', 'file', 'line', 'func', 'detailed', 'snippet', 'attack', 'exploit', 'before', 'after']
const F_ATTEST_V2 = ['id', 'pkgPath', 'sourceHash', 'scannerVersion', 'rulesetHash', 'toolchain', 'reportHash', 'reportURI', 'findings', 'deps', 'score', 'grade', 'verdict', 'attester', 'height', 'time']
const F_ATTEST_V3 = [...F_ATTEST_V2, 'disputed']
const F_GUIDE_V2 = ['title', 'guide', 'meaning', 'danger', 'fix', 'example', 'why']
const F_GUIDE_V3 = ['title', 'severity', 'guide', 'vulnerable', 'meaning', 'danger', 'fix', 'example', 'why']
const F_REQUEST = ['id', 'pkgPath', 'requester', 'height', 'status', 'note', 'attestation']
const F_DISPUTE_V2 = ['id', 'pkgPath', 'attestationID', 'reportHash', 'note', 'filer', 'height', 'resolved', 'resolution']
const F_DISPUTE_V3 = ['id', 'pkgPath', 'attestationID', 'reportHash', 'note', 'filer', 'deposit', 'height', 'status', 'rescanHash', 'resolution', 'settledBy']
const F_REPLY = ['author', 'note', 'successor', 'height']

function finding(v: GnoValue): Finding {
  const f = zip(v, F_FINDING)
  return {
    rule: str(f.rule), severity: str(f.severity), label: str(f.label), file: str(f.file), line: num(f.line),
    func: str(f.func), detailed: bool(f.detailed), snippet: str(f.snippet), attack: str(f.attack),
    exploit: str(f.exploit), before: str(f.before), after: str(f.after),
  }
}

function deps(v: GnoValue): Deps {
  const d = arr(v)
  return {
    directAtRisk: num(d[0]), indirectAtRisk: num(d[1]), unverified: num(d[2]),
    list: arr(d[3]).map((x) => {
      const e = arr(x)
      return { path: str(e[0]), direct: bool(e[1]), status: str(e[2]) }
    }),
  }
}

export function attestation(v: GnoValue): Attestation {
  const a = zip(v, F_ATTEST_V2, F_ATTEST_V3)
  return {
    id: num(a.id), pkgPath: str(a.pkgPath), sourceHash: str(a.sourceHash), scannerVersion: str(a.scannerVersion),
    rulesetHash: str(a.rulesetHash), toolchain: str(a.toolchain), reportHash: str(a.reportHash), reportURI: str(a.reportURI),
    findings: arr(a.findings).map(finding), deps: deps(a.deps), score: num(a.score), grade: str(a.grade),
    verdict: asVerdict(str(a.verdict)), attester: str(a.attester), height: num(a.height), time: num(a.time),
    disputed: bool(a.disputed),
  }
}

function guidance(v: GnoValue): Guidance {
  const g = zip(v, F_GUIDE_V2, F_GUIDE_V3)
  return {
    title: str(g.title), severity: str(g.severity), guide: str(g.guide), vulnerable: str(g.vulnerable),
    meaning: str(g.meaning), danger: str(g.danger), fix: str(g.fix), example: str(g.example), why: str(g.why),
  }
}

export function request(v: GnoValue): Request {
  const r = zip(v, F_REQUEST)
  return { id: num(r.id), pkgPath: str(r.pkgPath), requester: str(r.requester), height: num(r.height), status: str(r.status), note: str(r.note), attestation: num(r.attestation ?? 0) }
}

export function dispute(v: GnoValue): Dispute {
  const d = zip(v, F_DISPUTE_V2, F_DISPUTE_V3)
  const status = d.status != null ? str(d.status) : bool(d.resolved) ? 'resolved' : 'open'
  return {
    id: num(d.id), pkgPath: str(d.pkgPath), attestationID: num(d.attestationID), reportHash: str(d.reportHash),
    note: str(d.note), filer: str(d.filer), deposit: num(d.deposit), height: num(d.height), status,
    rescanHash: str(d.rescanHash), resolution: str(d.resolution), settledBy: str(d.settledBy),
  }
}

function reply(v: GnoValue): Reply {
  const r = zip(v, F_REPLY)
  return { author: str(r.author), note: str(r.note), successor: str(r.successor), height: num(r.height) }
}

const R = () => config.registry

export async function apiVersion(signal?: AbortSignal): Promise<number> {
  return num((await qeval(R(), 'APIVersion()', signal))[0]?.value ?? 0)
}

export async function latest(pkgpath: string, signal?: AbortSignal): Promise<Attestation | null> {
  const [a, ok] = await qeval(R(), `Latest(${goString(pkgpath)})`, signal)
  return ok?.value === true ? attestation(a.value) : null
}

export async function history(pkgpath: string, signal?: AbortSignal): Promise<Attestation[]> {
  const [h] = await qeval(R(), `History(${goString(pkgpath)})`, signal)
  return arr(h?.value ?? null).map(attestation)
}

export async function versions(pkgpath: string, signal?: AbortSignal): Promise<string[]> {
  const [v] = await qeval(R(), `Versions(${goString(pkgpath)})`, signal)
  return arr(v?.value ?? null).map(str)
}

export async function depStatus(pkgpath: string, signal?: AbortSignal): Promise<string> {
  return str((await qeval(R(), `DepStatus(${goString(pkgpath)})`, signal))[0]?.value ?? '')
}

export type PolicyName = 'Strict' | 'Standard'

export async function check(pkgpath: string, policy: PolicyName | string, signal?: AbortSignal): Promise<boolean> {
  const expr = /^(Strict|Standard)$/.test(policy) ? `${policy}()` : policy
  return (await qeval(R(), `Check(${goString(pkgpath)}, ${expr})`, signal))[0]?.value === true
}

export async function badge(pkgpath: string, signal?: AbortSignal): Promise<string> {
  return str((await qeval(R(), `Badge(${goString(pkgpath)})`, signal))[0]?.value ?? '')
}

export async function ruleGuidance(rule: string, signal?: AbortSignal): Promise<Guidance | null> {
  const [g, ok] = await qeval(R(), `RuleGuidance(${goString(rule)})`, signal)
  return ok?.value === true ? guidance(g.value) : null
}

export async function getRequest(id: number, signal?: AbortSignal): Promise<Request | null> {
  const [r, ok] = await qeval(R(), `GetRequest(${id})`, signal)
  return ok?.value === true ? request(r.value) : null
}

export async function openRequests(limit = 50, signal?: AbortSignal): Promise<Request[]> {
  const [r] = await qeval(R(), `OpenRequests(${limit})`, signal)
  return arr(r?.value ?? null).map(request)
}

export async function disputesFor(pkgpath: string, signal?: AbortSignal): Promise<Dispute[]> {
  const [d] = await qeval(R(), `DisputesFor(${goString(pkgpath)})`, signal)
  return arr(d?.value ?? null).map(dispute)
}

export async function replies(pkgpath: string, signal?: AbortSignal): Promise<Reply[]> {
  const [r] = await qeval(R(), `Replies(${goString(pkgpath)})`, signal)
  return arr(r?.value ?? null).map(reply)
}

export async function attesters(signal?: AbortSignal): Promise<string[]> {
  const [a] = await qeval(R(), 'Attesters()', signal)
  return arr(a?.value ?? null).map(str)
}

export async function renderPage(path: string, signal?: AbortSignal): Promise<string> {
  return qrender(R(), path, signal)
}

// The rules Bouncer runs, in poster order.
export const RULES = ['B01', 'B03', 'B04', 'B05', 'B08', 'B10', 'B11', 'B13', 'B14'] as const

// Score is the latest attestation's score, or null if there is none.
export async function score(pkgpath: string, signal?: AbortSignal): Promise<number | null> {
  const [n, ok] = await qeval(R(), `Score(${goString(pkgpath)})`, signal)
  return ok?.value === true ? num(n.value) : null
}

// Census is the latest mainnet census, from bouncer/v3 on (LatestCensus).
export interface CensusRule {
  rule: string
  realms: number
  findings: number
  proven: number
}

export interface Census {
  network: string
  rulesetHash: string
  fromHeight: number
  toHeight: number
  from: number // unix seconds
  to: number
  ranked: number
  active: number
  scanned: number
  unavailable: number
  files: number
  withFindings: number
  withProven: number
  criticalOrHigh: number
  meanScore: number
  grades: number[] // A, B, C, D, F
  clear: number
  review: number
  notRecommended: number
  rules: CensusRule[]
  attester: string
  height: number
}

export function parseCensus(v: GnoValue): Census {
  const f = arr(v)
  return {
    network: str(f[0]),
    rulesetHash: str(f[1]),
    fromHeight: num(f[2]),
    toHeight: num(f[3]),
    from: num(f[4]),
    to: num(f[5]),
    ranked: num(f[6]),
    active: num(f[7]),
    scanned: num(f[8]),
    unavailable: num(f[9]),
    files: num(f[10]),
    withFindings: num(f[11]),
    withProven: num(f[12]),
    criticalOrHigh: num(f[13]),
    meanScore: num(f[14]) / 10,
    grades: arr(f[15]).map(num),
    clear: num(f[16]),
    review: num(f[17]),
    notRecommended: num(f[18]),
    rules: arr(f[19]).map((r) => {
      const x = arr(r)
      return { rule: str(x[0]), realms: num(x[1]), findings: num(x[2]), proven: num(x[3]) }
    }),
    attester: str(f[20]),
    height: num(f[21]),
  }
}

// latestCensus is null on registries before v3, or before the first census.
export async function latestCensus(signal?: AbortSignal): Promise<Census | null> {
  try {
    const [c, ok] = await qeval(R(), 'LatestCensus()', signal)
    return ok?.value === true ? parseCensus(c.value) : null
  } catch {
    return null
  }
}
