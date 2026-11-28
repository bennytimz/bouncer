import { fmtInt } from '../lib/format'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { Link } from 'wouter'
import { Page } from '../components/Layout'
import { PageHeader, VERDICT_STYLE, VerdictIcon } from '../components/ui'
import { config } from '../config'
import { latestCensus, RULES, type Census as OnChain } from '../lib/registry'
import { VERDICT_TEXT } from '../lib/score'

// The census as shown: the registry's LatestCensus when it has one (bouncer/v3
// on), else the published numbers in config (docs/census.md). Realm sizes and
// the first run are never on-chain; they come from config either way.
interface View {
  source: 'chain' | 'docs'
  network: string
  window: string
  blocks: string
  active: number
  scanned: number
  files: number
  withFindings: number
  withProven: number
  criticalOrHigh: number
  meanScore: number
  grades: number[]
  verdicts: [keyof typeof VERDICT_TEXT, number][]
  rules: { rule: string; realms: number; findings: number; proven: number }[]
  rulesetHash: string
  height?: number
}

const C = config.census
const day = (unix: number) => new Date(unix * 1000).toISOString().slice(0, 10)

function fromDocs(): View {
  return {
    source: 'docs',
    network: C.network,
    window: `${C.from} to ${C.date}`,
    blocks: `${fmtInt(C.fromHeight)} to ${fmtInt(C.toHeight)}`,
    active: C.active,
    scanned: C.realms,
    files: C.files,
    withFindings: C.withFindings,
    withProven: 0,
    criticalOrHigh: 0,
    meanScore: C.meanScore,
    grades: [...C.grades],
    verdicts: [
      ['clear', C.realms],
      ['review', 0],
      ['not-recommended', 0],
    ],
    rules: RULES.map((rule) => ({ rule, realms: rule === 'B13' ? 1 : 0, findings: rule === 'B13' ? 1 : 0, proven: 0 })),
    rulesetHash: C.rulesetHash,
  }
}

function fromChain(c: OnChain): View {
  return {
    source: 'chain',
    network: c.network,
    window: `${day(c.from)} to ${day(c.to)}`,
    blocks: `${fmtInt(c.fromHeight + 1)} to ${fmtInt(c.toHeight)}`,
    active: c.active,
    scanned: c.scanned,
    files: c.files,
    withFindings: c.withFindings,
    withProven: c.withProven,
    criticalOrHigh: c.criticalOrHigh,
    meanScore: c.meanScore,
    grades: c.grades,
    verdicts: [
      ['clear', c.clear],
      ['review', c.review],
      ['not-recommended', c.notRecommended],
    ],
    rules: c.rules,
    rulesetHash: c.rulesetHash,
    height: c.height,
  }
}

export default function Census() {
  const q = useQuery({ queryKey: ['census', config.registry], queryFn: ({ signal }) => latestCensus(signal), staleTime: 5 * 60_000 })
  const v = q.data ? fromChain(q.data) : fromDocs()
  return (
    <Page wide>
      <PageHeader eyebrow="Census" title="Mainnet, in aggregate">
        Bouncer scanned every realm on Gno.land mainnet ({v.network}) that anyone called in the 30 days to {v.window.split(' to ')[1]}. Totals only: no realm is
        named here, on-chain or in the repo.
      </PageHeader>

      <dl className="grid grid-cols-2 gap-px overflow-hidden rounded-lg border border-ink-700 bg-ink-700 lg:grid-cols-4">
        {(
          [
            ['Realms scanned', v.scanned, `of ${v.active} with any call in the window`],
            ['Files read', v.files, '.gno files, tests left out'],
            ['Realms with a finding', v.withFindings, `${v.withProven} with a PROVEN one`],
            ['Mean score', v.meanScore.toFixed(1), 'dependencies left out'],
          ] as const
        ).map(([label, value, note]) => (
          <div key={label} className="bg-ink-900 p-5 sm:p-6">
            <dt className="text-sm text-fg-muted">{label}</dt>
            <dd className="mt-2 font-pixel text-4xl text-fg tabular-nums sm:text-5xl">{value}</dd>
            <dd className="mt-1 text-xs text-fg-faint">{note}</dd>
          </div>
        ))}
      </dl>
      <p className="mt-3 text-xs text-fg-faint">
        {v.source === 'chain' ? (
          <>
            Read live from the registry’s <code>LatestCensus()</code>, published at block {v.height ? fmtInt(v.height) : ''}.
          </>
        ) : (
          <>Published numbers from the census report; the registry stores them on-chain from its next deploy.</>
        )}{' '}
        Blocks {v.blocks}, rule set <code>{v.rulesetHash.slice(0, 12)}</code>.
      </p>

      <div className="mt-14 grid grid-cols-1 gap-10 lg:grid-cols-2">
        <section aria-labelledby="first-run" className="defer">
          <h2 id="first-run" className="text-2xl font-semibold text-fg">
            Every warning, checked by hand
          </h2>
          <p className="mt-3 leading-relaxed text-fg-muted">
            The first run flagged {C.firstRun.findings} findings in {C.firstRun.flagged} realms, all orange “review” warnings, none PROVEN. Before anything was
            published, each one was read by hand. All {C.firstRun.findings} were false alarms, in three shapes. The rules were fixed, each with a regression test,
            and the rerun found nothing. With B11, B13 and B14 added, the latest run raised {C.findings} warning{C.findings === 1 ? '' : 's'} (B13), read by hand
            too: a real match, low impact. It goes to the realm’s author privately.
          </p>
          <div className="mt-6 grid grid-cols-2 gap-4">
            <div className="card p-5">
              <p className="text-sm text-fg-muted">First run</p>
              <p className="mt-2 font-pixel text-5xl text-orange tabular-nums">{C.firstRun.findings}</p>
              <p className="mt-1 text-xs text-fg-faint">
                warnings: {C.firstRun.byRule.map(([r, n]) => `${n} ${r}`).join(', ')}
              </p>
            </div>
            <div className="card p-5">
              <p className="text-sm text-fg-muted">After the fixes</p>
              <p className="mt-2 font-pixel text-5xl text-fg tabular-nums">0</p>
              <p className="mt-1 text-xs text-fg-faint">same rules, same realms</p>
            </div>
          </div>
          <ul className="mt-6 space-y-3 text-sm leading-relaxed text-fg-muted">
            <li className="card p-4">
              <strong className="font-medium text-fg">B05, 1 warning.</strong> A helper that <em>refuses</em> attached coins. Nothing is credited, so a run script
              has nothing to bypass. Now: reading <code>OriginSend()</code> only as <code>len(…)</code>, <code>.IsZero()</code> or <code>.IsEmpty()</code> is not a
              payment.
            </li>
            <li className="card p-4">
              <strong className="font-medium text-fg">B03, 5 warnings.</strong> Iterate-style methods on an internal tree wrapper that no outside caller can reach.
              Now: a method counts only if an exported variable or getter hands out its type.
            </li>
            <li className="card p-4">
              <strong className="font-medium text-fg">B03, 2 warnings.</strong> A callback wrapped in a closure and called later, behind the realm’s own path
              check. Now: calls inside a function literal are not counted, a limit written into the rule.
            </li>
          </ul>
        </section>

        <section aria-labelledby="sizes" className="defer">
          <h2 id="sizes" className="text-2xl font-semibold text-fg">
            What was scanned
          </h2>
          <p className="mt-3 leading-relaxed text-fg-muted">
            Realms by the number of <code>.gno</code> files Bouncer read. Almost half of them have six files or more.
          </p>
          <SizeChart data={C.sizes} />
        </section>
      </div>

      <div className="mt-14 grid grid-cols-1 gap-10 lg:grid-cols-2">
        <section aria-labelledby="rules" className="defer">
          <h2 id="rules" className="text-2xl font-semibold text-fg">
            By rule
          </h2>
          <div className="mt-5 overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="text-fg-muted">
                <tr className="border-b border-ink-700">
                  <th className="py-2 pr-4 font-medium">Rule</th>
                  <th className="py-2 pr-4 text-right font-medium">Realms</th>
                  <th className="py-2 pr-4 text-right font-medium">Findings</th>
                  <th className="py-2 text-right font-medium">PROVEN</th>
                </tr>
              </thead>
              <tbody className="tabular-nums text-fg">
                {v.rules.map((r) => (
                  <tr key={r.rule} className="border-b border-ink-800">
                    <td className="py-2 pr-4">
                      <Link to={`/wanted/${r.rule.toLowerCase()}`}>{r.rule}</Link>
                    </td>
                    <td className="py-2 pr-4 text-right">{r.realms}</td>
                    <td className="py-2 pr-4 text-right">{r.findings}</td>
                    <td className="py-2 text-right">{r.proven}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>

        <section aria-labelledby="grades" className="defer">
          <h2 id="grades" className="text-2xl font-semibold text-fg">
            Grades and verdicts
          </h2>
          <dl className="mt-5 grid grid-cols-5 gap-2 text-center">
            {['A', 'B', 'C', 'D', 'F'].map((g, i) => (
              <div key={g} className="card py-3">
                <dt className="font-pixel text-sm text-fg-muted">{g}</dt>
                <dd className="mt-1 font-pixel text-2xl text-fg tabular-nums">{v.grades[i] ?? 0}</dd>
              </div>
            ))}
          </dl>
          <ul className="mt-4 space-y-2">
            {v.verdicts.map(([verdict, n]) => (
              <li key={verdict} className={`flex items-center gap-3 rounded-md border px-4 py-2.5 text-sm ${VERDICT_STYLE[verdict].border}`}>
                <VerdictIcon verdict={verdict} />
                <span className="flex-1 text-fg">{VERDICT_TEXT[verdict]}</span>
                <span className="font-pixel text-fg tabular-nums">{n}</span>
              </li>
            ))}
          </ul>
        </section>
      </div>

      <aside className="mt-14 max-w-3xl rounded-lg border border-ink-700 bg-ink-900 p-5 text-sm leading-relaxed text-fg-muted">
        <p>
          <strong className="font-medium text-fg">What this does not say.</strong> A realm without findings is not proven safe: it means Bouncer’s current rules
          found nothing. Scores here leave out dependencies. Any real finding on a live realm goes to its author privately, never to this page. See the{' '}
          <Link to="/methodology">methodology</Link> for the rules and their limits.
        </p>
      </aside>
    </Page>
  )
}

// SizeChart: one series, so one hue and no legend; the heading names it.
// Bars carry their value on top (five bars) and a hover tooltip; the table
// below gives the same numbers without the chart.
const BAR = '#b8913f' // brass, inside the dark lightness band (dataviz validator)

function SizeChart({ data }: { data: [string, number][] }) {
  const [hover, setHover] = useState<number | null>(null)
  const max = Math.max(...data.map(([, n]) => n))
  const W = 480
  const H = 220
  const pad = { l: 8, r: 8, t: 24, b: 32 }
  const slot = (W - pad.l - pad.r) / data.length
  const bw = Math.min(56, slot * 0.6)
  const y = (n: number) => pad.t + (H - pad.t - pad.b) * (1 - n / max)
  const total = data.reduce((s, [, n]) => s + n, 0)
  return (
    <figure className="mt-5">
      <div className="relative">
        <svg viewBox={`0 0 ${W} ${H}`} className="w-full" role="img" aria-label={`Realms by files scanned: ${data.map(([k, n]) => `${k} files, ${n} realms`).join('; ')}`}>
          <line x1={pad.l} x2={W - pad.r} y1={H - pad.b} y2={H - pad.b} stroke="var(--color-ink-600)" strokeWidth={1} />
          {data.map(([k, n], i) => {
            const cx = pad.l + slot * i + slot / 2
            const top = y(n)
            const h = H - pad.b - top
            const r = Math.min(4, h / 2)
            return (
              <g key={k} onMouseEnter={() => setHover(i)} onMouseLeave={() => setHover(null)}>
                <rect x={pad.l + slot * i} y={pad.t} width={slot} height={H - pad.t - pad.b} fill="transparent" />
                <path
                  d={`M${cx - bw / 2},${H - pad.b} V${top + r} Q${cx - bw / 2},${top} ${cx - bw / 2 + r},${top} H${cx + bw / 2 - r} Q${cx + bw / 2},${top} ${cx + bw / 2},${top + r} V${H - pad.b} Z`}
                  fill={BAR}
                  opacity={hover === null || hover === i ? 1 : 0.55}
                />
                <text x={cx} y={top - 7} textAnchor="middle" className="fill-fg text-[12px] tabular-nums">
                  {n}
                </text>
                <text x={cx} y={H - pad.b + 18} textAnchor="middle" className="fill-fg-muted text-[12px]">
                  {k}
                </text>
              </g>
            )
          })}
        </svg>
        {hover !== null && (
          <div
            role="status"
            className="pointer-events-none absolute -translate-x-1/2 rounded-md border border-ink-600 bg-ink-850 px-3 py-2 text-xs text-fg shadow-lg"
            style={{ left: `${((pad.l + slot * hover + slot / 2) / W) * 100}%`, top: 0 }}
          >
            <span className="font-medium">{data[hover][1]} realms</span> with {data[hover][0]} files ({Math.round((data[hover][1] / total) * 100)}%)
          </div>
        )}
      </div>
      <figcaption className="mt-1 text-center text-xs text-fg-faint">files per realm</figcaption>
      <details className="mt-3 text-sm">
        <summary className="cursor-pointer text-fg-muted">As a table</summary>
        <table className="mt-2 w-full text-left">
          <thead className="text-fg-muted">
            <tr className="border-b border-ink-700">
              <th className="py-1.5 font-medium">Files</th>
              <th className="py-1.5 text-right font-medium">Realms</th>
            </tr>
          </thead>
          <tbody className="tabular-nums text-fg">
            {data.map(([k, n]) => (
              <tr key={k} className="border-b border-ink-800">
                <td className="py-1.5">{k}</td>
                <td className="py-1.5 text-right">{n}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </details>
    </figure>
  )
}
