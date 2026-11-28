import { useQuery, useQueryClient } from '@tanstack/react-query'
import { fmtDate, fmtInt } from '../lib/format'
import { DISCLAIMER } from '../lib/score'
import { useGuidance } from '../lib/queries'
import { ruleMeta, rulesIn, suppression } from '../lib/rules'
import { parseBadge } from '../lib/badge'
import { useState } from 'react'
import { Link, useParams } from 'wouter'
import { Code } from '../components/Code'
import { Page } from '../components/Layout'
import { ScoreDial } from '../components/ScoreDial'
import {
  CopyButton,
  EmptyState,
  ErrorState,
  LabelChip,
  Mono,
  PackageLink,
  SeverityChip,
  Skeleton,
  VERDICT_STYLE,
  VerdictIcon,
  VerdictPill,
  shortPath,
} from '../components/ui'
import { config } from '../config'
import { describeChanges, diffFindings, evidenceDiff, type EvidenceLine } from '../lib/diff'
import { useAttestTxs, useDepStatuses, usePassport, useReport } from '../lib/queries'
import { edgesOf } from '../lib/imports'
import { adena, call, connect, realmReason, WalletError } from '../lib/wallet'
import * as reg from '../lib/registry'
import { DEDUCTIONS, deduction, VERDICT_TEXT } from '../lib/score'

export { DISCLAIMER }

export { fmtDate }

function gnowebPath(pkgpath: string): string {
  return config.gnoweb + pkgpath.replace(/^gno\.land/, '')
}

export default function Passport() {
  const splat = decodeURIComponent((useParams() as Record<string, string>)['*'] ?? '')
  const m = /^(.*?)(?:@(\d+))?$/.exec(splat)!
  const pkgpath = m[1].replace(/\/+$/, '')
  const atID = m[2] ? Number(m[2]) : null
  const q = usePassport(pkgpath)

  if (!/^gno\.land\/[pr]\/[a-z0-9_./-]+$/i.test(pkgpath)) {
    return (
      <Page>
        <ErrorState title="That is not a package path." error={`Expected something like gno.land/r/<namespace>/<name>, got "${pkgpath}".`} />
      </Page>
    )
  }
  if (q.isPending) return <PassportSkeleton pkgpath={pkgpath} />
  if (q.isError)
    return (
      <Page>
        <ErrorState title="Could not read this Passport from the chain." error={q.error} retry={() => q.refetch()} />
      </Page>
    )
  if (!q.data)
    return (
      <Page>
        <p className="eyebrow">Security Passport</p>
        <h1 className="mt-3 break-all font-mono text-xl text-fg sm:text-2xl">{pkgpath}</h1>
        <div className="mt-10">
          <EmptyState title="Bouncer has not attested this package yet.">
            <p>
              Ask for a scan: the bot fetches the source from the chain, scans it, tries to prove what it finds, and posts the result here.
            </p>
            <Link to={`/request?pkg=${encodeURIComponent(pkgpath)}`} className="mt-4 inline-block rounded-md bg-brass-400 px-4 py-2 font-medium text-ink-950">
              Request a scan
            </Link>
          </EmptyState>
        </div>
      </Page>
    )

  const data = q.data
  const current = data.history[data.history.length - 1]
  const a = atID ? data.history.find((h) => h.id === atID) ?? current : current
  const isOld = a.id !== current.id

  return (
    <Page wide>
      <article aria-labelledby="pp-title">
        <header>
          <p className="eyebrow">Security Passport</p>
          <h1 id="pp-title" className="mt-3 break-all font-mono text-xl font-medium text-fg sm:text-2xl">
            <span className="sm:hidden" title={pkgpath}>
              {shortPath(pkgpath)}
            </span>
            <span className="hidden sm:inline">{pkgpath}</span>
          </h1>
          <div className="mt-3 flex flex-wrap gap-x-5 gap-y-2 text-sm text-fg-muted">
            <span>
              Attestation #{a.id} · {fmtDate(a.time)} · block {fmtInt(a.height)}
            </span>
            <a className="link" href={gnowebPath(pkgpath)}>
              Realm on gnoweb
            </a>
            <a className="link" href={`${gnowebPath(pkgpath)}$source`}>
              Source
            </a>
          </div>
          {pkgpath.startsWith(`${config.grounds}/`) && (
            <p className="mt-4 rounded-md border border-brass-600 bg-ink-850 px-4 py-2 text-sm text-fg-muted">
              This is a Training Ground: its bug is there on purpose, for practice.{' '}
              <Link className="link" to={`/grounds/${pkgpath.slice(config.grounds.length + 1)}`}>
                Try to break it yourself
              </Link>
            </p>
          )}
          {isOld && (
            <p className="mt-4 rounded-md border border-ink-600 bg-ink-850 px-4 py-2 text-sm text-fg-muted">
              You are viewing an older attestation (#{a.id}).{' '}
              <Link className="link" to={`/p/${pkgpath}`}>
                See the latest (#{current.id})
              </Link>
            </p>
          )}
        </header>

        <section className="mt-10 grid gap-8 lg:grid-cols-[auto_1fr]" aria-label="Verdict">
          <div className="card flex items-center justify-center p-6">
            <ScoreDial score={a.score} grade={a.grade} verdict={a.verdict} />
          </div>
          <Summary a={a} data={data} pkgpath={pkgpath} />
        </section>

        <p className="mt-6 text-sm italic text-fg-faint">{DISCLAIMER}</p>

        <ScoreBreakdown a={a} />
        <Findings a={a} />
        <Versions data={data} pkgpath={pkgpath} />
        <Dependencies deps={a.deps} pkgpath={pkgpath} />
        <AttestationDetails a={a} history={data.history} pkgpath={pkgpath} />
        <Disputes data={data} pkgpath={pkgpath} current={current} />
        <BadgeSection pkgpath={pkgpath} />
      </article>
    </Page>
  )
}

function PassportSkeleton({ pkgpath }: { pkgpath: string }) {
  return (
    <Page wide>
      <p className="eyebrow">Security Passport</p>
      <h1 className="mt-3 break-all font-mono text-xl text-fg sm:text-2xl">{pkgpath}</h1>
      <div role="status" aria-live="polite" className="sr-only">
        Reading the Passport from the chain…
      </div>
      <div className="mt-10 grid gap-8 lg:grid-cols-[auto_1fr]">
        <Skeleton className="h-52 w-80" />
        <Skeleton className="h-52" />
      </div>
      <Skeleton className="mt-10 h-72" />
    </Page>
  )
}

function Section({ id, title, children, aside }: { id: string; title: string; children: React.ReactNode; aside?: React.ReactNode }) {
  return (
    <section id={id} aria-labelledby={`${id}-h`} className="defer mt-16 scroll-mt-24">
      <div className="mb-5 flex flex-wrap items-end justify-between gap-3">
        <h2 id={`${id}-h`} className="text-xl font-semibold text-fg">
          <a href={`#${id}`} className="hover:text-brass-300">
            {title}
          </a>
        </h2>
        {aside}
      </div>
      {children}
    </section>
  )
}

// The summary box: what was found in one paragraph, and what to do.
function Summary({ a, data, pkgpath }: { a: reg.Attestation; data: { versions: { path: string; latest: reg.Attestation | null }[] }; pkgpath: string }) {
  const s = VERDICT_STYLE[a.verdict]
  const proven = a.findings.filter((f) => f.label === 'PROVEN')
  const warnings = a.findings.length - proven.length
  const idx = data.versions.findIndex((v) => v.path === pkgpath)
  const prev = idx > 0 ? data.versions[idx - 1] : null
  const newerClean = data.versions.slice(idx + 1).filter((v) => v.latest?.verdict === 'clear').pop()
  const resolved = prev?.latest ? diffFindings(prev.latest.findings, a.findings).filter((c) => c.kind === 'resolved') : []
  const first = proven[0]

  return (
    <div className={`rounded-[10px] border ${s.border} ${s.tint} p-6`}>
      <div className="flex items-center gap-3">
        <VerdictIcon verdict={a.verdict} className="!size-7 !text-sm" />
        <h2 className={`text-lg font-semibold ${s.fg}`}>{VERDICT_TEXT[a.verdict]}</h2>
      </div>
      <div className="mt-3 space-y-3 text-[15px] leading-relaxed text-fg">
        {a.verdict === 'not-recommended' && first && (
          <>
            <p>
              Bouncer ran a working exploit against this exact source: <strong>{first.rule}</strong> ({first.severity}) at{' '}
              <code className="font-mono text-sm">
                {first.file}:{first.line}
                {first.func && ` in ${first.func}()`}
              </code>
              . {proven.length === 1 ? '1 finding is' : `${proven.length} findings are`} PROVEN
              {warnings > 0 && `, ${warnings} more ${warnings === 1 ? 'is a warning' : 'are warnings'}`}.
            </p>
            <p>
              <strong>Do not integrate this version.</strong> Every Bouncer policy refuses it. The fix for each finding is below.
            </p>
          </>
        )}
        {a.verdict === 'review' && (
          <p>
            {warnings === 1 ? 'A Critical or High warning' : `${warnings} warnings`} matched a known bug pattern, but Bouncer has no working exploit for{' '}
            {warnings === 1 ? 'it' : 'them'}. Read each finding before you integrate.
          </p>
        )}
        {a.verdict === 'clear' && (
          <p>
            Bouncer's {rulesIn(a.rulesetHash)} rules found nothing Critical or High in this exact source.
            {a.findings.length > 0 && ` ${a.findings.length} lower-severity ${a.findings.length === 1 ? 'finding is' : 'findings are'} listed below.`}
          </p>
        )}
        {resolved.length > 0 && prev && (
          <p>
            <strong>Fixed since </strong>
            <PackageLink path={prev.path} />: {resolved.map((r) => r.rule).join(' and ')} {resolved.length === 1 ? 'was' : 'were'} PROVEN there and{' '}
            {resolved.length === 1 ? 'is' : 'are'} gone here.
          </p>
        )}
        {a.verdict !== 'clear' && newerClean && (
          <p>
            A newer version, <PackageLink path={newerClean.path} />, has no known Critical or High issues.
          </p>
        )}
        {a.disputed && (
          <p>
            <strong>Disputed.</strong> A re-scan under the same conditions produced a different report, so this attestation is marked disputed.
          </p>
        )}
      </div>
    </div>
  )
}

function ScoreBreakdown({ a }: { a: reg.Attestation }) {
  const d = { directAtRisk: a.deps.directAtRisk, indirectAtRisk: a.deps.indirectAtRisk, unverified: a.deps.unverified }
  const rows: [string, number][] = a.findings.map((f) => [`${f.rule} · ${f.severity} · ${f.label}`, deduction(f)])
  if (d.directAtRisk) rows.push([`${d.directAtRisk} direct dependency at risk`, DEDUCTIONS.directAtRisk * d.directAtRisk])
  if (d.indirectAtRisk) rows.push([`${d.indirectAtRisk} indirect dependency at risk`, DEDUCTIONS.indirectAtRisk * d.indirectAtRisk])
  if (d.unverified) rows.push([`${d.unverified} unverified dependenc${d.unverified === 1 ? 'y' : 'ies'} (max 10)`, Math.min(DEDUCTIONS.unverified * d.unverified, DEDUCTIONS.unverifiedCap)])
  const total = rows.reduce((s, r) => s + r[1], 0)
  return (
    <details className="card mt-6 px-5 py-4 [&_summary::-webkit-details-marker]:hidden">
      <summary className="cursor-pointer select-none text-sm text-fg-muted hover:text-fg">
        Why {a.score}? The public formula, applied to this attestation
      </summary>
      <table className="mt-4 w-full text-sm">
        <tbody className="font-mono">
          <tr>
            <td className="py-1 text-fg-muted">Start</td>
            <td className="py-1 text-right text-fg">100</td>
          </tr>
          {rows.map(([k, v], i) => (
            <tr key={i}>
              <td className="py-1 text-fg-muted">{k}</td>
              <td className="py-1 text-right text-fg">−{v}</td>
            </tr>
          ))}
          <tr className="border-t border-ink-700">
            <td className="pt-2 text-fg">Score (floor 0)</td>
            <td className="pt-2 text-right text-fg">{Math.max(100 - total, 0)}</td>
          </tr>
        </tbody>
      </table>
      <p className="mt-3 text-xs text-fg-faint">
        The registry computes the score itself; attesters cannot submit one. <Link className="link" to="/methodology#score-calculator">Try the calculator</Link>
      </p>
    </details>
  )
}


function Findings({ a }: { a: reg.Attestation }) {
  return (
    <Section id="findings" title={`Findings (${a.findings.length})`}>
      {a.findings.length === 0 ? (
        <EmptyState title="No findings with the current rules.">
          Bouncer checked this exact source against {rulesIn(a.rulesetHash)} rules from the Gno security guides.
        </EmptyState>
      ) : (
        <div className="space-y-8">
          {a.findings.map((f, i) => (
            <FindingCard key={i} n={i + 1} f={f} />
          ))}
        </div>
      )}
    </Section>
  )
}

function FindingCard({ n, f }: { n: number; f: reg.Finding }) {
  const g = useGuidance(f.rule)
  const meta = ruleMeta(f.rule)
  const gd = g.data ?? meta?.guidance ?? null
  const suppressed = f.snippet ? suppression(f.snippet, f.rule) : null
  const isProven = f.label === 'PROVEN'
  const location = `${f.file}:${f.line}${f.func ? ` in ${f.func}()` : ''}`
  return (
    <article className={`card overflow-hidden ${isProven ? 'border-red/30' : ''}`} aria-labelledby={`f${n}`}>
      <header className="flex flex-wrap items-center gap-3 border-b border-ink-700 px-5 py-4">
        <span className="font-pixel text-fg-faint">#{n}</span>
        <h3 id={`f${n}`} className="text-base font-semibold text-fg">
          <Link to={`/wanted/${f.rule}`} className="hover:text-brass-300">
            {f.rule}
          </Link>
          {gd && <span className="font-normal text-fg-muted"> · {gd.title}</span>}
        </h3>
        <div className="ml-auto flex items-center gap-2">
          <SeverityChip severity={f.severity} />
          <LabelChip label={f.label} />
        </div>
      </header>
      {suppressed && (
        <p className="border-b border-ink-700 bg-ink-900/60 px-5 py-3 text-sm text-fg-muted">
          <span className="mr-2 rounded border border-ink-500 px-1.5 py-0.5 font-mono text-[11px] uppercase tracking-wide text-fg">Suppressed by author</span>
          “{suppressed}” <span className="text-fg-faint">Still scored; not counted as resolved.</span>
        </p>
      )}
      <div className="space-y-6 p-5">
        <p className="font-mono text-sm text-fg-muted">
          {location}
          {gd?.guide && (
            <>
              {' · '}
              <a className="link" href={meta?.guideUrl ?? config.guide}>
                {meta?.guideName ?? `security guide ${gd.guide}`}
              </a>
            </>
          )}
        </p>
        {gd && (
          <div className="grid gap-5 md:grid-cols-2 [&>*]:min-w-0">
            <div>
              <h4 className="eyebrow">What it means</h4>
              <p className="mt-2 text-[15px] leading-relaxed text-fg">{gd.meaning}</p>
            </div>
            <div>
              <h4 className="eyebrow !text-red">Why it is dangerous</h4>
              <p className="mt-2 text-[15px] leading-relaxed text-fg">{gd.danger}</p>
            </div>
          </div>
        )}
        {(f.snippet || gd?.example) && (
          <div className="grid gap-4 lg:grid-cols-2 [&>*]:min-w-0">
            {f.snippet && (
              <div>
                <h4 className="mb-2 flex items-center gap-2 text-sm text-fg-muted">
                  <VerdictIcon verdict="not-recommended" /> Vulnerable code · <span className="font-mono text-xs">{f.file}</span>
                </h4>
                <Code code={f.snippet} title={f.file} />
              </div>
            )}
            {gd?.example && (
              <div>
                <h4 className="mb-2 flex items-center gap-2 text-sm text-fg-muted">
                  <VerdictIcon verdict="clear" /> The fix
                </h4>
                <Code code={gd.example} title="the fix" />
              </div>
            )}
          </div>
        )}
        {gd && (
          <div className="rounded-md border border-ink-700 bg-ink-850 p-4 text-[15px] leading-relaxed">
            <p className="text-fg">
              <strong>Fix. </strong>
              {gd.fix}
            </p>
            <p className="mt-2 text-fg-muted">
              <strong className="text-fg">Why it works. </strong>
              {gd.why}
            </p>
          </div>
        )}
        {isProven && f.detailed && <Proof f={f} />}
        {!isProven && f.label === 'NOT REPRODUCED' && (
          <p className="text-sm text-fg-muted">
            <strong className="text-orange">Not reproduced.</strong> Bouncer's generated exploit did not land. This stays a warning: it is not evidence that the code is safe.
          </p>
        )}
        {f.label === 'STATIC WARNING' && (
          <p className="text-sm text-fg-muted">
            <strong className="text-fg">Static warning.</strong> The pattern matched; Bouncer has no exploit generator for this rule yet.
          </p>
        )}
      </div>
    </article>
  )
}

function Proof({ f }: { f: reg.Finding }) {
  const [open, setOpen] = useState(false)
  const d = evidenceDiff(f.before, f.after)
  const lines = f.exploit.split('\n').length
  return (
    <div className="space-y-4">
      <div className="flex items-start gap-3">
        <span className="stamp mt-0.5">PROVEN</span>
        <p className="text-[15px] leading-relaxed text-fg">
          Bouncer wrote an attacker realm and ran it against this exact source: {f.attack}.
        </p>
      </div>
      <div className="grid gap-4 md:grid-cols-2 [&>*]:min-w-0">
        <EvidencePanel title="Before the attack" lines={d.before} />
        <EvidencePanel title="After the attack" lines={d.after} />
      </div>
      <p className="text-xs text-fg-faint">Only the lines that changed are kept, with their table header; ··· marks lines left out.</p>
      <details className="group card overflow-hidden" onToggle={(e) => setOpen((e.target as HTMLDetailsElement).open)}>
        <summary className="flex cursor-pointer select-none items-center gap-3 px-4 py-3 text-sm text-fg hover:bg-ink-850 [&::-webkit-details-marker]:hidden">
          <span className="font-pixel text-brass-400 transition-transform group-open:rotate-90">›</span>
          The attacker realm <span className="text-fg-faint">({lines} lines, Gno)</span>
        </summary>
        <div className="border-t border-ink-700 p-3">
          <p className="px-1 pb-3 text-xs text-fg-faint">Lines that print Bouncer's evidence markers are left out; the full report has the exact source.</p>
          {open && <Code code={f.exploit} title="attacker_test.gno" />}
        </div>
      </details>
    </div>
  )
}

function EvidencePanel({ title, lines }: { title: string; lines: EvidenceLine[] }) {
  return (
    <figure className="card overflow-hidden">
      <figcaption className="border-b border-ink-700 px-4 py-2 text-xs text-fg-muted">{title}</figcaption>
      <pre className="overflow-x-auto py-2 font-mono text-[12.5px] leading-6">
        {lines.map((l, i) => (
          <div
            key={i}
            className={`relative px-4 ${l.kind === 'added' ? 'bg-red-tint text-red' : l.kind === 'removed' ? 'bg-ink-800 text-fg-muted line-through decoration-fg-faint' : l.kind === 'gap' ? 'text-fg-faint' : 'text-fg'}`}
          >
            <span aria-hidden className="mr-3 inline-block w-3 select-none text-fg-faint">
              {l.kind === 'added' ? '+' : l.kind === 'removed' ? '−' : ' '}
            </span>
            {l.kind === 'gap' ? '···' : l.text || ' '}
            {l.kind === 'added' && <span className="sr-only"> (added by the attack)</span>}
            {l.kind === 'removed' && <span className="sr-only"> (gone after the attack)</span>}
          </div>
        ))}
      </pre>
    </figure>
  )
}

function Versions({ data, pkgpath }: { data: { versions: { path: string; latest: reg.Attestation | null }[] }; pkgpath: string }) {
  const vs = data.versions.filter((v) => v.latest)
  if (vs.length < 2) return null
  return (
    <Section id="versions" title="Versions">
      <p className="mb-6 max-w-2xl text-sm text-fg-muted">
        Packages on Gno cannot be overwritten, so each fix ships at a new path, and each attestation stays true for the code it describes.
      </p>
      <ol className="grid gap-4 md:grid-cols-[repeat(auto-fit,minmax(240px,1fr))]">
        {vs.map((v, i) => {
          const a = v.latest!
          const changes = i > 0 ? diffFindings(vs[i - 1].latest!.findings, a.findings) : []
          const here = v.path === pkgpath
          const s = VERDICT_STYLE[a.verdict]
          return (
            <li key={v.path} className="relative">
              {i > 0 && <span aria-hidden className="absolute -left-4 top-10 hidden h-px w-4 bg-ink-600 md:block" />}
              <Link
                to={`/p/${v.path}`}
                aria-current={here ? 'page' : undefined}
                className={`card block p-5 transition-colors hover:border-ink-500 ${here ? '!border-brass-500/60' : ''}`}
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="font-pixel text-lg text-fg">{v.path.split('/').pop()}</span>
                  {here && <span className="text-xs text-brass-400">this page</span>}
                </div>
                <div className="mt-3 flex items-baseline gap-2">
                  <span className={`font-pixel text-3xl ${s.fg}`}>{a.score}</span>
                  <span className="text-fg-muted">· {a.grade}</span>
                </div>
                <div className="mt-2">
                  <VerdictPill verdict={a.verdict} />
                </div>
                <p className="mt-3 text-sm text-fg-muted">
                  {i === 0
                    ? 'First version scanned'
                    : changes.length === 0
                      ? 'No rule changes'
                      : changes.map((c) => (
                          <span key={c.rule} className={`mr-2 inline-block font-mono text-xs ${c.kind === 'resolved' ? 'text-green' : c.kind === 'new' ? 'text-red' : 'text-fg-muted'}`}>
                            {c.rule} {c.kind}
                          </span>
                        ))}
                </p>
              </Link>
            </li>
          )
        })}
      </ol>
    </Section>
  )
}

const DEP_STYLE: Record<string, { label: string; cls: string; icon: string }> = {
  verified: { label: 'Verified', cls: 'text-green border-green/40 bg-green-tint', icon: '✓' },
  'at-risk': { label: 'At risk', cls: 'text-red border-red/40 bg-red-tint', icon: '✕' },
  unverified: { label: 'Unverified', cls: 'text-fg-muted border-ink-600 bg-ink-800', icon: '?' },
}

function DepChip({ status }: { status: string }) {
  const s = DEP_STYLE[status] ?? DEP_STYLE.unverified
  return (
    <span className={`inline-flex items-center gap-1 rounded-full border px-2 py-px text-xs ${s.cls}`}>
      <span aria-hidden className="font-pixel">{s.icon}</span>
      {s.label}
    </span>
  )
}

function Dependencies({ deps, pkgpath }: { deps: reg.Deps; pkgpath: string }) {
  const [filter, setFilter] = useState<string>('all')
  const live = useDepStatuses(deps.list.map((d) => d.path))
  const paths = deps.list.map((d) => d.path)
  const tree = useQuery({
    queryKey: ['edges', paths],
    queryFn: ({ signal }) => edgesOf(paths, signal),
    enabled: paths.length > 0,
    staleTime: Infinity,
    retry: 1,
  })
  if (!deps.list.length)
    return (
      <Section id="dependencies" title="Dependencies">
        <EmptyState title="No dependencies recorded.">This package imports nothing outside the standard library, or was attested without a dependency list.</EmptyState>
      </Section>
    )
  const status = (d: reg.Dep) => live.data?.get(d.path) || d.status
  const groups: [string, reg.Dep[]][] = [
    ['Direct imports', deps.list.filter((d) => d.direct)],
    ['Indirect (imported by a dependency)', deps.list.filter((d) => !d.direct)],
  ]
  const counts = { all: deps.list.length, verified: 0, 'at-risk': 0, unverified: 0 } as Record<string, number>
  for (const d of deps.list) counts[status(d)] = (counts[status(d)] ?? 0) + 1
  return (
    <Section
      id="dependencies"
      title="Dependencies"
      aside={
        <div role="group" aria-label="Filter dependencies" className="flex flex-wrap gap-1">
          {(['all', 'verified', 'at-risk', 'unverified'] as const).map((k) => (
            <button
              key={k}
              type="button"
              aria-pressed={filter === k}
              onClick={() => setFilter(k)}
              className={`rounded-md border px-2.5 py-1 text-xs ${filter === k ? 'border-brass-500 text-fg' : 'border-ink-600 text-fg-muted hover:text-fg'}`}
            >
              {k === 'all' ? 'All' : DEP_STYLE[k].label} ({counts[k] ?? 0})
            </button>
          ))}
        </div>
      }
    >
      <p className="mb-5 max-w-2xl text-sm text-fg-muted">
        Status is live: it follows the registry's latest attestation of each dependency. A dependency at risk does not mean this package is exploitable; an unverified one has
        not been scanned yet, which is not a finding.
      </p>
      <div className="card p-5">
        {tree.data ? (
          <DepTree root={pkgpath} deps={deps.list} edges={tree.data} status={status} filter={filter} />
        ) : (
          <>
            <div className="font-mono text-sm text-fg">{shortPath(pkgpath)}</div>
            {groups.map(([title, list]) => {
              const shown = list.filter((d) => filter === 'all' || status(d) === filter)
              if (!list.length) return null
              return (
                <div key={title} className="ml-2 mt-3 border-l border-ink-600 pl-5">
                  <div className="relative -ml-5 pl-5 text-xs text-fg-faint before:absolute before:left-0 before:top-2 before:h-px before:w-4 before:bg-ink-600">{title}</div>
                  <ul className="mt-1">
                    {shown.map((d) => (
                      <li key={d.path} className="relative flex flex-wrap items-center gap-3 py-1.5 pl-5 before:absolute before:left-0 before:top-1/2 before:h-px before:w-4 before:bg-ink-600">
                        <PackageLink path={d.path} />
                        <DepChip status={status(d)} />
                      </li>
                    ))}
                    {!shown.length && <li className="py-1.5 pl-5 text-xs text-fg-faint">None with this status.</li>}
                  </ul>
                </div>
              )
            })}
            <p className="mt-3 text-xs text-fg-faint" aria-live="polite">
              {tree.isPending ? 'Reading import edges from the chain…' : tree.isError ? 'Could not read import edges; showing direct and indirect groups.' : ''}
            </p>
          </>
        )}
        <p className="mt-4 text-xs text-fg-faint">
          Score impact: −{DEDUCTIONS.directAtRisk} per direct at risk, −{DEDUCTIONS.indirectAtRisk} per indirect at risk, −{DEDUCTIONS.unverified} per unverified (max −
          {DEDUCTIONS.unverifiedCap}).
        </p>
      </div>
    </Section>
  )
}

// DepTree: who imports whom, from the packages' own source. Each node shows its
// live status; a collapsed node that hides an at-risk or unverified package
// says so. The filter dims the rest instead of hiding it, so the path to a
// package stays visible.
const WORST: Record<string, number> = { verified: 0, unverified: 1, 'at-risk': 2 }

function DepTree({
  root,
  deps,
  edges,
  status,
  filter,
}: {
  root: string
  deps: reg.Dep[]
  edges: Map<string, string[]>
  status: (d: reg.Dep) => string
  filter: string
}) {
  const byPath = new Map(deps.map((d) => [d.path, d]))
  const kids = (p: string) => (p === root ? deps.filter((d) => d.direct).map((d) => d.path) : (edges.get(p) ?? []).filter((x) => byPath.has(x)))
  // Indirect packages no edge reaches (should not happen) still get shown.
  const reached = new Set<string>()
  const walk = (p: string, seen: Set<string>) => {
    for (const k of kids(p)) if (!seen.has(k)) (reached.add(k), walk(k, new Set([...seen, k])))
  }
  walk(root, new Set([root]))
  const orphans = deps.filter((d) => !reached.has(d.path)).map((d) => d.path)
  const [open, setOpen] = useState<Set<string>>(() => new Set([root]))
  const toggle = (key: string) => setOpen((o) => (o.has(key) ? new Set([...o].filter((k) => k !== key)) : new Set([...o, key])))
  const worst = (p: string, seen: Set<string>): string => {
    let w = 'verified'
    for (const k of kids(p)) {
      if (seen.has(k)) continue
      const d = byPath.get(k)!
      for (const s of [status(d), worst(k, new Set([...seen, k]))]) if (WORST[s] > WORST[w]) w = s
    }
    return w
  }
  const allKeys = () => {
    const keys = new Set<string>()
    const go = (p: string, key: string, seen: Set<string>) => {
      keys.add(key)
      for (const k of kids(p)) if (!seen.has(k)) go(k, `${key}>${k}`, new Set([...seen, k]))
    }
    go(root, root, new Set([root]))
    return keys
  }

  const node = (p: string, key: string, seen: Set<string>, depth: number): React.ReactNode => {
    const children = kids(p).filter((k) => !seen.has(k))
    const isOpen = open.has(key)
    const d = byPath.get(p)
    const s = d ? status(d) : null
    const hidden = !isOpen && children.length ? worst(p, seen) : 'verified'
    const dim = filter !== 'all' && d && s !== filter
    return (
      <li key={key} className={depth ? 'relative pl-5 before:absolute before:left-0 before:top-[1.1rem] before:h-px before:w-4 before:bg-ink-600' : ''}>
        <div className={`flex flex-wrap items-center gap-2 py-1.5 ${dim ? 'opacity-40' : ''}`}>
          {children.length ? (
            <button
              type="button"
              aria-expanded={isOpen}
              aria-label={`${isOpen ? 'Collapse' : 'Expand'} ${shortPath(p)}`}
              onClick={() => toggle(key)}
              className="grid h-5 w-5 place-items-center rounded border border-ink-600 font-mono text-xs text-fg-muted hover:border-brass-500 hover:text-fg"
            >
              {isOpen ? '−' : '+'}
            </button>
          ) : (
            <span aria-hidden className="inline-block w-5" />
          )}
          {depth ? <PackageLink path={p} /> : <span className="font-mono text-sm text-fg">{shortPath(p)}</span>}
          {s && <DepChip status={s} />}
          {d && depth === 1 && <span className="text-xs text-fg-faint">direct</span>}
          {!isOpen && children.length > 0 && (
            <span className="text-xs text-fg-faint">
              {children.length} import{children.length === 1 ? '' : 's'}
              {hidden !== 'verified' && <span className={hidden === 'at-risk' ? 'text-red' : ''}>, {hidden === 'at-risk' ? 'one at risk' : 'not all verified'}</span>}
            </span>
          )}
        </div>
        {isOpen && children.length > 0 && (
          <ul className="ml-2.5 border-l border-ink-600">{children.map((k) => node(k, `${key}>${k}`, new Set([...seen, k]), depth + 1))}</ul>
        )}
      </li>
    )
  }

  return (
    <div>
      <div className="mb-2 flex gap-3 text-xs">
        <button type="button" className="text-brass-400 hover:text-brass-300" onClick={() => setOpen(allKeys())}>
          Expand all
        </button>
        <button type="button" className="text-brass-400 hover:text-brass-300" onClick={() => setOpen(new Set([root]))}>
          Collapse
        </button>
      </div>
      <ul aria-label="Dependency tree">{node(root, root, new Set([root]), 0)}</ul>
      {orphans.length > 0 && (
        <div className="mt-3 text-xs text-fg-faint">
          Also recorded: {orphans.map((p) => shortPath(p)).join(', ')}
        </div>
      )}
      <p className="mt-3 text-xs text-fg-faint">Edges read from each package’s source on-chain; statuses from the registry.</p>
    </div>
  )
}

function ReportState({ a }: { a: reg.Attestation }) {
  const r = useReport(a.reportURI, a.reportHash)
  if (!a.reportURI) return <span className="text-fg-muted">no report link</span>
  if (r.isPending) return <span className="text-fg-muted">checking…</span>
  if (r.isError) return <span className="text-fg-muted">could not check</span>
  const d = r.data
  switch (d.state) {
    case 'private':
      return (
        <span className="text-fg-muted" title="The report lives on the repository's reports branch, which opens with the repository.">
          report not public yet
        </span>
      )
    case 'verified':
      return (
        <span className="inline-flex items-center gap-2 text-green">
          <span aria-hidden className="font-pixel">✓</span> hash verified in your browser ·{' '}
          <a className="link" href={d.url}>
            full report
          </a>
        </span>
      )
    case 'mismatch':
      return <span className="text-red">✕ hash mismatch: the report at the link is not the one attested</span>
    default:
      return <span className="text-fg-muted">report unreachable ({d.reason})</span>
  }
}

function AttestationDetails({ a, history, pkgpath }: { a: reg.Attestation; history: reg.Attestation[]; pkgpath: string }) {
  const txs = useAttestTxs(pkgpath)
  const tx = txs.data?.get(a.height)
  const rows: [string, React.ReactNode][] = [
    ['Attested', `${fmtDate(a.time)} · block ${fmtInt(a.height)}`],
    ['Transaction', tx ? <Mono value={tx} copy /> : <span className="text-fg-muted">{txs.isPending ? 'looking up…' : 'not indexed yet'}</span>],
    ['Attester', <Mono value={a.attester} keep={12} copy />],
    ['Source hash', <Mono value={a.sourceHash} copy />],
    ['Report hash', <Mono value={a.reportHash} copy />],
    ['Report', <ReportState a={a} />],
    ['Scanner', <code className="font-mono text-[13px]">{a.scannerVersion}</code>],
    ['Rule set', <Mono value={a.rulesetHash} copy />],
    ['Gno toolchain', <code className="font-mono text-[13px]">{a.toolchain}</code>],
  ]
  return (
    <Section id="attestation" title="Attestation">
      <div className="card overflow-hidden">
        <dl className="divide-y divide-ink-700">
          {rows.map(([k, v]) => (
            <div key={k} className="grid gap-1 px-5 py-3 sm:grid-cols-[180px_1fr] sm:gap-4">
              <dt className="text-sm text-fg-muted">{k}</dt>
              <dd className="min-w-0 break-all text-sm text-fg">{v}</dd>
            </div>
          ))}
        </dl>
      </div>
      <p className="mt-3 text-sm text-fg-muted">
        Reproduce it: fetch the source at this hash, run <code className="font-mono">bouncer scan</code> and <code className="font-mono">bouncer prove</code> with the same scanner
        and toolchain, and compare report hashes. <Link className="link" to="/methodology#reproduce">How</Link>
      </p>
      {history.length > 1 && (
        <div className="mt-8">
          <h3 className="mb-3 text-sm font-semibold text-fg">Scan history of this path</h3>
          <ol className="card divide-y divide-ink-700">
            {[...history].reverse().map((h, i, arr) => {
              const prev = arr[i + 1]
              return (
                <li key={h.id} className="flex flex-wrap items-center gap-4 px-5 py-3 text-sm">
                  <Link to={`/p/${pkgpath}@${h.id}`} className="font-mono text-fg hover:text-brass-300">
                    #{h.id}
                  </Link>
                  <span className="text-fg-muted">{fmtDate(h.time)}</span>
                  <span className="font-pixel">
                    {h.score} · {h.grade}
                  </span>
                  <VerdictPill verdict={h.verdict} />
                  <span className="text-fg-muted">{prev ? describeChanges(diffFindings(prev.findings, h.findings)) : 'first scan'}</span>
                </li>
              )
            })}
          </ol>
        </div>
      )}
    </Section>
  )
}

function Disputes({ data, pkgpath, current }: { data: { disputes: reg.Dispute[]; replies: reg.Reply[] }; pkgpath: string; current: reg.Attestation }) {
  // Filing needs registry API 3 (refundable deposit, settled by a re-scan).
  const api = useQuery({ queryKey: ['api', config.registry], queryFn: ({ signal }) => reg.apiVersion(signal), staleTime: Infinity })
  const canFile = (api.data ?? 0) >= 3
  if (!data.disputes.length && !data.replies.length && !canFile) return null
  return (
    <Section id="disputes" title="Disputes and replies">
      <div className="space-y-3">
        {data.replies.map((r, i) => (
          <div key={`r${i}`} className="card p-4 text-sm">
            <p className="text-fg-muted">
              Author reply · <Mono value={r.author} keep={8} />
            </p>
            <p className="mt-2 whitespace-pre-wrap text-fg">{r.note}</p>
            {r.successor && (
              <p className="mt-2">
                Newer version: <PackageLink path={r.successor} />
              </p>
            )}
          </div>
        ))}
        {data.disputes
          .slice(-10)
          .reverse()
          .map((d) => (
            <div key={d.id} className="card p-4 text-sm">
              <p className="text-fg-muted">
                Dispute #{d.id} on attestation #{d.attestationID} · <span className="text-fg">{d.status}</span>
              </p>
              <p className="mt-2 whitespace-pre-wrap text-fg">{d.note}</p>
              {d.resolution && <p className="mt-2 text-fg-muted">Resolution: {d.resolution}</p>}
            </div>
          ))}
        {!data.disputes.length && !data.replies.length && <p className="text-sm text-fg-muted">No disputes or author replies.</p>}
      </div>
      {canFile && <DisputeForm pkgpath={pkgpath} current={current} />}
    </Section>
  )
}

const HEX64 = /^[0-9a-f]{64}$/
const DEPOSIT = '1000000ugnot'

function disputeCommand(pkgpath: string, hash: string, note: string) {
  const q = (s: string) => `'${s.replace(/'/g, `'\\''`)}'`
  return [
    'gnokey maketx call \\',
    `  -pkgpath ${config.registry} \\`,
    `  -func Dispute -args ${pkgpath} -args ${hash || '<report-hash>'} -args ${q(note || '<what differs>')} \\`,
    `  -send ${DEPOSIT} -gas-fee 1000000ugnot -gas-wanted 10000000 \\`,
    `  -broadcast -chainid ${config.chainId} -remote ${config.rpc} \\`,
    '  <your-key>',
  ].join('\n')
}

type DisputePhase = { kind: 'idle' } | { kind: 'busy' } | { kind: 'error'; message: string } | { kind: 'sent'; hash: string }

function DisputeForm({ pkgpath, current }: { pkgpath: string; current: reg.Attestation }) {
  const [hash, setHash] = useState('')
  const [note, setNote] = useState('')
  const [phase, setPhase] = useState<DisputePhase>({ kind: 'idle' })
  const qc = useQueryClient()
  const h = hash.trim().toLowerCase()
  const noteBytes = new TextEncoder().encode(note).length
  const problem = !HEX64.test(h)
    ? 'The report hash is the sha256 of your report: 64 lowercase hex characters.'
    : h === current.reportHash
      ? 'That is the attested report itself: a dispute needs a report that differs.'
      : noteBytes < 1 || noteBytes > 280
        ? 'Say what differs, in 1 to 280 bytes.'
        : null
  const submit = async () => {
    setPhase({ kind: 'busy' })
    try {
      const addr = await connect()
      const tx = await call(addr, 'Dispute', [pkgpath, h, note], DEPOSIT)
      setPhase({ kind: 'sent', hash: tx })
      setTimeout(() => qc.invalidateQueries({ queryKey: ['passport'] }), 8000)
    } catch (e) {
      const reason = realmReason(e)
      setPhase({ kind: 'error', message: reason ?? (e instanceof WalletError || e instanceof Error ? e.message : String(e)) })
    }
  }
  return (
    <details className="card mt-6 p-5">
      <summary className="cursor-pointer font-medium text-fg">Dispute this result</summary>
      <div className="mt-4 space-y-4 text-sm text-fg-muted">
        <p>
          Ran Bouncer on this exact source (<code className="font-mono">{current.scannerVersion}</code>, rule set{' '}
          <code className="font-mono">{current.rulesetHash.slice(0, 12)}</code>) and got a different report? File its hash with a refundable deposit of 1 GNOT.
          The bot re-runs the scan under the attested conditions: a different report upholds the dispute, marks the attestation <em>disputed</em> and refunds you;
          the same report rejects it and the deposit stays. An open dispute changes no policy.
        </p>
        <label className="block">
          <span className="text-fg">Your report hash</span>
          <input
            value={hash}
            onChange={(e) => setHash(e.currentTarget.value)}
            spellCheck={false}
            className="mt-1 w-full rounded-md border border-ink-600 bg-ink-950 px-3 py-2 font-mono text-[13px] text-fg"
            placeholder="sha256 of your report JSON"
          />
        </label>
        <label className="block">
          <span className="text-fg">What differs</span>
          <textarea
            value={note}
            onChange={(e) => setNote(e.currentTarget.value)}
            rows={3}
            className="mt-1 w-full rounded-md border border-ink-600 bg-ink-950 px-3 py-2 text-fg"
            placeholder="e.g. B01 at vault.gno:69 does not reproduce: Ledger() returns a copy"
          />
          <span className="mt-1 block text-xs text-fg-faint">{noteBytes} / 280 bytes</span>
        </label>
        {(hash || note) && problem && <p className="text-orange">{problem}</p>}
        <div className="flex flex-wrap items-center gap-3">
          <button
            type="button"
            disabled={!!problem || !adena() || phase.kind === 'busy'}
            onClick={submit}
            className="rounded-md bg-brass-400 px-4 py-2 font-medium text-ink-950 hover:bg-brass-300 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {phase.kind === 'busy' ? 'Waiting for Adena…' : 'File with Adena (1 GNOT deposit)'}
          </button>
          {!adena() && <span className="text-xs">Adena is not installed: use gnokey below.</span>}
        </div>
        <div aria-live="polite">
          {phase.kind === 'error' && <p className="text-red">{phase.message}</p>}
          {phase.kind === 'sent' && <p className="text-green">Sent{phase.hash ? ` (tx ${phase.hash.slice(0, 12)}…)` : ''}. The dispute appears above once the block is in.</p>}
        </div>
        <div>
          <p className="text-fg">With gnokey (a direct call: a run script cannot send the deposit)</p>
          <pre className="mt-2 overflow-x-auto rounded-md border border-ink-700 bg-ink-950 p-3 font-mono text-[12px] text-fg">{disputeCommand(pkgpath, HEX64.test(h) ? h : '', note)}</pre>
          <div className="mt-2">
            <CopyButton text={disputeCommand(pkgpath, HEX64.test(h) ? h : '', note)} label="Copy command" />
          </div>
        </div>
      </div>
    </details>
  )
}

export { parseBadge }

function BadgeSection({ pkgpath }: { pkgpath: string }) {
  const q = useQuery({ queryKey: ['badge', config.registry, pkgpath], queryFn: ({ signal }) => reg.badge(pkgpath, signal) })
  const b = q.data ? parseBadge(q.data) : null
  const line = `out += bouncer.Badge("${pkgpath}")`
  return (
    <Section id="badge" title="Live badge">
      <div className="card grid gap-6 p-5 md:grid-cols-[auto_1fr] md:items-center">
        <div className="flex min-h-12 items-center rounded-md border border-ink-700 bg-ink-950 px-5 py-4">
          {b ? <img src={b.src} alt={b.alt} width={200} height={20} /> : <Skeleton className="h-5 w-[200px]" />}
        </div>
        <div className="min-w-0">
          <p className="text-sm text-fg-muted">
            One line in your realm's <code className="font-mono">Render</code> shows this badge, and it updates with every attestation:
          </p>
          <div className="mt-3 flex items-center gap-3 overflow-x-auto rounded-md border border-ink-700 bg-ink-950 px-3 py-2">
            <code className="whitespace-nowrap font-mono text-[13px] text-fg">{line}</code>
            <CopyButton text={line} />
          </div>
          <p className="mt-2 text-xs text-fg-faint">
            Import <code className="break-all font-mono">{config.registry}</code>. <Link className="link" to="/integrate#badge-generator">Badge generator</Link>
          </p>
        </div>
      </div>
    </Section>
  )
}
