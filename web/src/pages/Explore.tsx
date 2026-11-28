import { useMemo } from 'react'
import { Link, useSearchParams } from 'wouter'
import { Page } from '../components/Layout'
import { EmptyState, ErrorState, LabelChip, PageHeader, Skeleton, VERDICT_STYLE, VerdictPill, shortPath } from '../components/ui'
import { config } from '../config'
import { usePackages, type PackageRow } from '../lib/queries'
import { VERDICT_SHORT, type Verdict } from '../lib/score'
import { fmtDate } from '../lib/format'

const VERDICTS: Verdict[] = ['not-recommended', 'review', 'clear']
const GRADES = ['A', 'B', 'C', 'D', 'F']
const SORTS = {
  recent: 'Newest attestation',
  'score-asc': 'Score, lowest first',
  'score-desc': 'Score, highest first',
  name: 'Package path',
} as const
type Sort = keyof typeof SORTS

export default function Explore() {
  const [params, setParams] = useSearchParams()
  const q = params.get('q') ?? ''
  const verdict = params.get('verdict') ?? ''
  const grade = params.get('grade') ?? ''
  const kind = params.get('kind') ?? 'requested'
  const sort = (params.get('sort') as Sort) in SORTS ? (params.get('sort') as Sort) : 'recent'
  const pk = usePackages()

  const set = (k: string, v: string) => {
    const next = new URLSearchParams(params)
    if (v) next.set(k, v)
    else next.delete(k)
    setParams(next, { replace: true })
  }

  const rows = useMemo(() => {
    let r = pk.data ?? []
    if (kind === 'requested') r = r.filter((x) => x.requested)
    if (kind === 'dependencies') r = r.filter((x) => !x.requested)
    if (verdict) r = r.filter((x) => x.latest.verdict === verdict)
    if (grade) r = r.filter((x) => x.latest.grade === grade)
    if (q) {
      const needle = q.toLowerCase()
      r = r.filter((x) => x.path.toLowerCase().includes(needle))
    }
    const s = [...r]
    if (sort === 'score-asc') s.sort((a, b) => a.latest.score - b.latest.score)
    if (sort === 'score-desc') s.sort((a, b) => b.latest.score - a.latest.score)
    if (sort === 'name') s.sort((a, b) => a.path.localeCompare(b.path))
    return s
  }, [pk.data, kind, verdict, grade, q, sort])

  const all = pk.data ?? []
  const nReq = all.filter((r) => r.requested).length

  return (
    <Page wide>
      <PageHeader eyebrow="Explore" title="Every Passport">
        Every package Bouncer has attested on {config.chainId}, read live from the registry. Realms someone asked to have scanned are shown first; the
        packages they import are attested too, so dependency trust stays live.
      </PageHeader>

      <div className="card grid grid-cols-2 gap-3 p-4 lg:flex lg:flex-row lg:items-end lg:gap-4">
        <label className="col-span-2 flex-1">
          <span className="mb-1 block text-xs text-fg-muted">Search by package path</span>
          <input
            type="search"
            value={q}
            onChange={(e) => set('q', e.target.value)}
            placeholder="vault, gno.land/r/…"
            className="w-full rounded-md border border-ink-600 bg-ink-950 px-3 py-2 font-mono text-sm text-fg placeholder:text-fg-faint focus:border-brass-500 focus:outline-none"
          />
        </label>
        <Select label="Show" value={kind} onChange={(v) => set('kind', v === 'requested' ? '' : v)} options={[['requested', `Requested realms (${nReq})`], ['dependencies', `Dependencies (${all.length - nReq})`], ['all', `Everything (${all.length})`]]} />
        <Select label="Verdict" value={verdict} onChange={(v) => set('verdict', v)} options={[['', 'Any verdict'], ...VERDICTS.map((v) => [v, VERDICT_SHORT[v]] as [string, string])]} />
        <Select label="Grade" value={grade} onChange={(v) => set('grade', v)} options={[['', 'Any grade'], ...GRADES.map((g) => [g, `Grade ${g}`] as [string, string])]} />
        <Select label="Sort" value={sort} onChange={(v) => set('sort', v === 'recent' ? '' : v)} options={Object.entries(SORTS)} />
      </div>

      <div className="mt-6" aria-live="polite">
        {pk.isPending ? (
          <div className="space-y-2" role="status">
            <span className="sr-only">Reading every attestation from the chain…</span>
            {[0, 1, 2, 3].map((i) => (
              <Skeleton key={i} className="h-16" />
            ))}
          </div>
        ) : pk.isError ? (
          <ErrorState title="Could not list the attested packages." error={pk.error} retry={() => pk.refetch()} />
        ) : rows.length === 0 ? (
          <EmptyState title={all.length ? 'Nothing matches these filters.' : 'Nothing attested yet.'}>
            {all.length ? (
              <button type="button" className="link" onClick={() => setParams({}, { replace: true })}>
                Clear filters
              </button>
            ) : (
              <Link className="link" to="/request">
                Request the first scan
              </Link>
            )}
          </EmptyState>
        ) : (
          <>
            <p className="mb-3 text-sm text-fg-muted">
              {rows.length} {rows.length === 1 ? 'package' : 'packages'}
            </p>
            <ul className="space-y-2">
              {rows.map((r) => (
                <Row key={r.path} r={r} />
              ))}
            </ul>
          </>
        )}
      </div>
    </Page>
  )
}

function Select({ label, value, onChange, options }: { label: string; value: string; onChange: (v: string) => void; options: [string, string][] }) {
  return (
    <label>
      <span className="mb-1 block text-xs text-fg-muted">{label}</span>
      <select
        value={value}
        onChange={(e) => onChange(e.target.value)}
        className="w-full rounded-md border border-ink-600 bg-ink-950 px-3 py-2 text-sm text-fg focus:border-brass-500 focus:outline-none lg:w-auto"
      >
        {options.map(([v, l]) => (
          <option key={v} value={v}>
            {l}
          </option>
        ))}
      </select>
    </label>
  )
}

function Row({ r }: { r: PackageRow }) {
  const a = r.latest
  const s = VERDICT_STYLE[a.verdict]
  const proven = a.findings.filter((f) => f.label === 'PROVEN').length
  const warnings = a.findings.length - proven
  return (
    <li>
      <Link
        to={`/p/${r.path}`}
        className="card group grid grid-cols-[auto_1fr] items-center gap-x-4 gap-y-2 px-4 py-3 transition-colors hover:border-ink-500 sm:grid-cols-[auto_1fr_auto_auto]"
      >
        <span className={`font-pixel text-2xl tabular-nums ${s.fg} w-12 text-right`} aria-label={`Score ${a.score}`}>
          {a.score}
        </span>
        <span className="min-w-0">
          <span className="block break-all font-mono text-sm text-fg group-hover:text-brass-300 sm:truncate">{shortPath(r.path)}</span>
          <span className="mt-0.5 block text-xs text-fg-faint">
            Grade {a.grade} · #{a.id} · {fmtDate(a.time)}
            {!r.requested && ' · dependency'}
            {r.path.startsWith(`${config.grounds}/`) && ' · Training Ground, vulnerable on purpose'}
          </span>
        </span>
        <span className="col-span-2 flex flex-wrap gap-1.5 sm:col-span-1">
          {proven > 0 && <LabelChip label="PROVEN" />}
          {warnings > 0 && <span className="text-xs text-fg-muted">{warnings} warning{warnings > 1 ? 's' : ''}</span>}
          {a.findings.length === 0 && <span className="text-xs text-fg-faint">no findings</span>}
        </span>
        <span className="col-span-2 sm:col-span-1">
          <VerdictPill verdict={a.verdict} />
        </span>
      </Link>
    </li>
  )
}
