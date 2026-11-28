import { useMemo } from 'react'
import { Link, useParams } from 'wouter'
import { Code } from '../components/Code'
import { Page } from '../components/Layout'
import { EmptyState, LabelChip, PageHeader, SeverityChip, Skeleton, VerdictPill, shortPath } from '../components/ui'
import { config } from '../config'
import { usePackages, useGuidance, type PackageRow } from '../lib/queries'
import type { Finding } from '../lib/registry'
import { RULE_META, ruleMeta, type RuleMeta } from '../lib/rules'

export default function Wanted() {
  const { rule } = useParams() as { rule?: string }
  return rule ? <Poster id={rule} /> : <Gallery />
}

interface Sighting {
  row: PackageRow
  finding: Finding
}

// Packages whose latest attestation has the rule, PROVEN first.
function useSightings() {
  const pk = usePackages()
  const by = useMemo(() => {
    const m = new Map<string, Sighting[]>()
    for (const row of pk.data ?? []) {
      for (const finding of row.latest.findings) {
        const list = m.get(finding.rule) ?? []
        if (!list.some((s) => s.row.path === row.path)) list.push({ row, finding })
        m.set(finding.rule, list)
      }
    }
    for (const list of m.values()) list.sort((a, b) => Number(b.finding.label === 'PROVEN') - Number(a.finding.label === 'PROVEN') || a.row.path.localeCompare(b.row.path))
    return m
  }, [pk.data])
  return { by, pending: pk.isPending }
}

function Gallery() {
  const s = useSightings()
  return (
    <Page wide>
      <PageHeader eyebrow="Wanted" title="The bug classes Bouncer hunts">
        Each poster is one rule from the Gno security guide: what the bug looks like, why it is dangerous, and the fix. Three of them Bouncer can prove with a
        working exploit; the rest it reports as warnings.
      </PageHeader>
      <ul className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
        {RULE_META.map((r) => (
          <li key={r.id}>
            <PosterCard r={r} seen={s.by.get(r.id)?.length ?? 0} pending={s.pending} />
          </li>
        ))}
      </ul>
    </Page>
  )
}

function PosterCard({ r, seen, pending }: { r: RuleMeta; seen: number; pending: boolean }) {
  return (
    <Link
      to={`/wanted/${r.id}`}
      className="group relative block h-full overflow-hidden rounded-[10px] border border-brass-600/50 bg-ink-900 p-6 transition-colors hover:border-brass-400"
    >
      <div aria-hidden className="pointer-events-none absolute inset-2 rounded-md border border-dashed border-brass-600/25" />
      <div className="relative">
        <div className="flex items-center justify-between">
          <span className="font-pixel text-sm tracking-[0.3em] text-brass-400">WANTED</span>
          <SeverityChip severity={r.severity} />
        </div>
        <div className="mt-5 font-pixel text-6xl text-fg transition-colors group-hover:text-brass-300">{r.id}</div>
        <h2 className="mt-3 text-lg font-semibold leading-snug text-fg">{r.title}</h2>
        <p className="mt-2 text-sm leading-relaxed text-fg-muted">{r.catches}</p>
        <div className="mt-5 flex flex-wrap items-center gap-2 border-t border-ink-700 pt-4 text-xs">
          <ProofChip r={r} />
          <span className="ml-auto text-fg-faint">
            {pending ? '…' : seen === 0 ? 'not seen' : `seen in ${seen} ${seen === 1 ? 'package' : 'packages'}`}
          </span>
        </div>
      </div>
    </Link>
  )
}

// What Bouncer can do with a rule; red PROVEN stays for real findings.
function ProofChip({ r }: { r: RuleMeta }) {
  return r.generator ? (
    <span className="inline-block rounded-[3px] border border-brass-500/60 bg-brass-400/10 px-1.5 py-px font-pixel text-[11px] tracking-wide text-brass-300">
      PROVABLE · exploit generator
    </span>
  ) : (
    <span className="inline-block rounded-[3px] border border-ink-600 bg-ink-800 px-1.5 py-px font-pixel text-[11px] tracking-wide text-fg-muted">
      STATIC · no generator yet
    </span>
  )
}

function Poster({ id }: { id: string }) {
  const r = ruleMeta(id)
  const g = useGuidance(r?.id ?? '')
  const s = useSightings()
  if (!r)
    return (
      <Page>
        <EmptyState title={`No poster for ${id}.`}>
          <Link className="link" to="/wanted">
            All Wanted posters
          </Link>
        </EmptyState>
      </Page>
    )
  const seen = s.by.get(r.id) ?? []
  // Rules newer than the registry carry their guidance in the app.
  const gd = g.data ?? r.guidance ?? null
  // The registry stores the vulnerable example from v3 on; before that, show
  // the snippet of a real sighting.
  const bug = gd?.vulnerable || seen.find((x) => x.finding.snippet)?.finding.snippet || ''

  return (
    <Page>
      <nav className="mb-6 text-sm">
        <Link className="text-fg-muted hover:text-fg" to="/wanted">
          ← All posters
        </Link>
      </nav>
      <header className="relative overflow-hidden rounded-[10px] border border-brass-600/50 bg-ink-900 p-8 sm:p-10">
        <div aria-hidden className="pointer-events-none absolute inset-2 rounded-md border border-dashed border-brass-600/25" />
        <div aria-hidden className="hero-glow absolute inset-0 opacity-60" />
        <div className="relative">
          <p className="font-pixel text-sm tracking-[0.3em] text-brass-400">WANTED</p>
          <div className="mt-4 flex flex-wrap items-end gap-x-6 gap-y-3">
            <span className="font-pixel text-7xl leading-none text-fg sm:text-8xl">{r.id}</span>
            <div className="flex gap-2 pb-2">
              <SeverityChip severity={r.severity} />
              <ProofChip r={r} />
            </div>
          </div>
          <h1 className="mt-5 max-w-2xl text-2xl font-semibold leading-snug text-fg sm:text-3xl">{r.title}</h1>
          <p className="mt-3 max-w-2xl text-fg-muted">
            {r.catches}{' '}
            <a className="link" href={r.guideUrl ?? config.guide}>
              {r.guideName ?? `Security guide ${r.guide}`}
            </a>
            .
          </p>
          <p className="mt-3 text-sm text-fg-muted">
            {r.generator
              ? 'Bouncer writes an attacker realm for this rule and runs it; when it lands, the finding is PROVEN.'
              : 'Bouncer reports this rule as a STATIC WARNING: the pattern matched, and there is no exploit generator for it yet.'}
          </p>
        </div>
      </header>

      {g.isPending && !r.guidance ? (
        <div className="mt-10 space-y-3">
          <Skeleton className="h-6 w-1/3" />
          <Skeleton className="h-40" />
        </div>
      ) : !gd ? (
        <div className="card mt-10 p-6 text-sm text-fg-muted">
          The registry on {config.chainId} has no guidance for {r.id} yet; it is published with the next registry version.
        </div>
      ) : (
        <>
          <section className="mt-10 grid grid-cols-1 gap-6 md:grid-cols-2 [&>*]:min-w-0" aria-label="The bug and the fix">
            <div>
              <h2 className="mb-3 flex items-center gap-2 text-sm font-medium text-red">
                <span aria-hidden className="font-pixel">✕</span> The bug
              </h2>
              {bug ? <Code code={bug} title="vulnerable" /> : <p className="text-sm text-fg-muted">No example yet.</p>}
            </div>
            <div>
              <h2 className="mb-3 flex items-center gap-2 text-sm font-medium text-green">
                <span aria-hidden className="font-pixel">✓</span> The fix
              </h2>
              <Code code={gd.example} title="fixed" />
            </div>
          </section>

          <section className="mt-10 grid grid-cols-1 gap-6 md:grid-cols-2" aria-label="Explanation">
            <div className="card p-6">
              <h2 className="eyebrow">What it means</h2>
              <p className="mt-3 leading-relaxed text-fg">{gd.meaning}</p>
            </div>
            <div className="card border-red/40 bg-red-tint p-6">
              <h2 className="eyebrow !text-red">Why it is dangerous</h2>
              <p className="mt-3 leading-relaxed text-fg">{gd.danger}</p>
            </div>
            <div className="card border-green/40 bg-green-tint p-6 md:col-span-2">
              <h2 className="eyebrow !text-green">The fix</h2>
              <p className="mt-3 leading-relaxed text-fg">{gd.fix}</p>
              <p className="mt-3 leading-relaxed text-fg-muted">
                <strong className="font-medium text-fg">Why it works.</strong> {gd.why}
              </p>
            </div>
          </section>
        </>
      )}

      <section className="defer mt-14" aria-labelledby="seen-h">
        <h2 id="seen-h" className="text-xl font-semibold text-fg">
          Where Bouncer has seen it
        </h2>
        <p className="mt-2 text-sm text-fg-muted">Packages on {config.chainId} whose latest attestation has this finding, proven ones first.</p>
        <div className="mt-4">
          {s.pending ? (
            <Skeleton className="h-16" />
          ) : seen.length === 0 ? (
            <EmptyState title="Not seen in any attested package.">Good news, or nobody has asked yet.</EmptyState>
          ) : (
            <ul className="space-y-2">
              {seen.slice(0, 20).map(({ row, finding }) => (
                <li key={row.path}>
                  <Link to={`/p/${row.path}`} className="card flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3 hover:border-ink-500">
                    <span className="min-w-0 break-all font-mono text-sm text-fg">{shortPath(row.path)}</span>
                    <span className="font-mono text-xs text-fg-faint">
                      {finding.file}:{finding.line} in {finding.func}()
                    </span>
                    <span className="ml-auto flex items-center gap-2">
                      <LabelChip label={finding.label} />
                      <VerdictPill verdict={row.latest.verdict} />
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </div>
      </section>

      {r.ground && (
        <section className="defer mt-14 card flex flex-wrap items-center gap-6 p-6" aria-label="Training Ground">
          <div className="flex-1">
            <p className="eyebrow">Training Ground</p>
            <p className="mt-2 text-fg">Practice on a live realm with exactly this bug, and claim it once your exploit lands.</p>
          </div>
          <Link to={`/grounds/${r.ground}`} className="rounded-md border border-brass-500 px-4 py-2.5 text-sm font-medium text-brass-300 hover:bg-brass-400/10">
            Break the {r.id} ground
          </Link>
        </section>
      )}
    </Page>
  )
}
