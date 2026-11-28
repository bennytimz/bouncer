import { useState } from 'react'
import { Link } from 'wouter'
import { Page } from '../components/Layout'
import { LabelChip, PageHeader, SeverityChip, VERDICT_STYLE, VerdictIcon } from '../components/ui'
import { config } from '../config'
import { REVIEW_GUIDE, RULE_META } from '../lib/rules'
import { DEDUCTIONS, DISCLAIMER, grade, score, verdict, VERDICT_TEXT, type ScoredFinding } from '../lib/score'
import facts from '../snapshot/facts.json'

const TOC = [
  ['labels', 'Labels'],
  ['rules', 'Rules'],
  ['score', 'Score, grade, verdict'],
  ['proof', 'How a proof runs'],
  ['reproduce', 'Reproducing a result'],
  ['validation', 'How we checked it'],
  ['limits', 'Limits'],
] as const

export default function Methodology() {
  return (
    <Page wide>
      <PageHeader eyebrow="Methodology" title="How Bouncer decides">
        Every number on a Passport comes from a public, deterministic process: fixed rules, a fixed formula, and exploits that either land or don't. This page is
        the whole of it.
      </PageHeader>
      <div className="grid grid-cols-1 gap-12 lg:grid-cols-[200px_minmax(0,1fr)]">
        <nav aria-label="On this page" className="hidden lg:block">
          <ul className="sticky top-24 space-y-1 border-l border-ink-700 text-sm">
            {TOC.map(([id, label]) => (
              <li key={id}>
                <a href={`#${id}`} className="-ml-px block border-l border-transparent py-1 pl-4 text-fg-muted hover:border-brass-400 hover:text-fg">
                  {label}
                </a>
              </li>
            ))}
          </ul>
        </nav>
        <div className="min-w-0 max-w-4xl space-y-20">
          <Labels />
          <Rules />
          <Scoring />
          <Proof />
          <Reproduce />
          <Validation />
          <Limits />
        </div>
      </div>
    </Page>
  )
}

function S({ id, title, children, defer = true }: { id: string; title: string; children: React.ReactNode; defer?: boolean }) {
  return (
    <section aria-labelledby={id} className={defer ? 'defer' : ''}>
      <h2 id={id} className="scroll-mt-24 text-2xl font-semibold text-fg">
        {title}
      </h2>
      <div className="mt-5 space-y-4 leading-relaxed text-fg-muted">{children}</div>
    </section>
  )
}

function Labels() {
  const rows: [string, string][] = [
    ['PROVEN', 'The generated attacker realm changed the victim’s state without authority. The Passport carries the attacker source and the state before and after.'],
    ['NOT REPRODUCED', 'The rule has a generator, but the exploit didn’t compile or didn’t land. The finding stays a warning. It is never called safe or refuted.'],
    ['STATIC WARNING', 'The pattern matched and the rule has no generator yet.'],
  ]
  return (
    <S id="labels" title="Labels" defer={false}>
      <dl className="space-y-3">
        {rows.map(([l, d]) => (
          <div key={l} className="card grid grid-cols-1 gap-3 p-4 sm:grid-cols-[170px_1fr] sm:items-baseline">
            <dt>
              <LabelChip label={l} />
            </dt>
            <dd className="text-fg">{d}</dd>
          </div>
        ))}
      </dl>
      <blockquote className="border-l-2 border-brass-400 pl-5 text-fg">
        “Every finding labelled PROVEN includes an exploit that reproduces the reported behaviour under the tested conditions.”
      </blockquote>
      <p>That is the only promise. Bouncer never claims the scanner as a whole has no false positives, and never that a high score means a realm is safe.</p>
    </S>
  )
}

function Rules() {
  return (
    <S id="rules" title="Rules">
      <p>
        Each rule enforces a section of the{' '}
        <a className="link" href={config.guide}>
          Gno security guide
        </a>{' '}
        (“§”) or the{' '}
        <a className="link" href={REVIEW_GUIDE}>
          Gno contract review guide
        </a>{' '}
        (“review”). The analysis is syntax-level, without a full type checker, and errs toward silence: when a pattern is ambiguous, the rule doesn’t flag it.
      </p>
      <div className="overflow-x-auto rounded-[10px] border border-ink-700">
        <table className="w-full min-w-[560px] text-left text-sm">
          <thead className="bg-ink-900 text-xs text-fg-muted">
            <tr>
              <th scope="col" className="px-4 py-3 font-medium">Rule</th>
              <th scope="col" className="px-4 py-3 font-medium">Catches</th>
              <th scope="col" className="px-4 py-3 font-medium">Guide</th>
              <th scope="col" className="px-4 py-3 font-medium">Severity</th>
              <th scope="col" className="px-4 py-3 font-medium">Proof</th>
            </tr>
          </thead>
          <tbody>
            {RULE_META.map((r) => (
              <tr key={r.id} className="border-t border-ink-700 align-top">
                <td className="px-4 py-3">
                  <Link className="link font-mono" to={`/wanted/${r.id}`}>
                    {r.id}
                  </Link>
                </td>
                <td className="px-4 py-3 text-fg">{r.title}</td>
                <td className="whitespace-nowrap px-4 py-3 font-mono text-xs">{r.guide}</td>
                <td className="px-4 py-3">
                  <SeverityChip severity={r.severity} />
                </td>
                <td className="whitespace-nowrap px-4 py-3 text-xs">{r.generator ? 'exploit generator' : 'static'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </S>
  )
}

type Counts = Record<'pc' | 'ph' | 'c' | 'h' | 'm' | 'da' | 'ia' | 'u', number>

const KNOBS: [keyof Counts, string, string][] = [
  ['pc', 'PROVEN Critical', `−${DEDUCTIONS.provenCritical}`],
  ['ph', 'PROVEN High', `−${DEDUCTIONS.provenHigh}`],
  ['c', 'Critical warning', `−${DEDUCTIONS.critical}`],
  ['h', 'High warning', `−${DEDUCTIONS.high}`],
  ['m', 'Medium warning', `−${DEDUCTIONS.medium}`],
  ['da', 'Direct dependency at risk', `−${DEDUCTIONS.directAtRisk}`],
  ['ia', 'Indirect dependency at risk', `−${DEDUCTIONS.indirectAtRisk}`],
  ['u', 'Unverified dependency', `−${DEDUCTIONS.unverified}, max −${DEDUCTIONS.unverifiedCap}`],
]

function Scoring() {
  // The demo vault v1: one PROVEN High.
  const [n, setN] = useState<Counts>({ pc: 0, ph: 1, c: 0, h: 0, m: 0, da: 0, ia: 0, u: 0 })
  const fs: ScoredFinding[] = [
    ...Array(n.pc).fill({ severity: 'critical', label: 'PROVEN' }),
    ...Array(n.ph).fill({ severity: 'high', label: 'PROVEN' }),
    ...Array(n.c).fill({ severity: 'critical', label: 'STATIC WARNING' }),
    ...Array(n.h).fill({ severity: 'high', label: 'STATIC WARNING' }),
    ...Array(n.m).fill({ severity: 'medium', label: 'STATIC WARNING' }),
  ]
  const s = score(fs, { directAtRisk: n.da, indirectAtRisk: n.ia, unverified: n.u })
  const v = verdict(fs)
  const st = VERDICT_STYLE[v]
  return (
    <S id="score" title="Score, grade, verdict">
      <p>
        Start at 100 and deduct; the floor is 0. The registry computes it on-chain from the findings an attester submits: attesters can’t submit a score. Grades:
        A ≥ 90, B ≥ 75, C ≥ 60, D ≥ 40, F below. The verdict ignores the score: any PROVEN Critical or High is red, any Critical or High warning is orange,
        otherwise green. That is why the demo vault scores a B and is still red.
      </p>
      <div className="card grid grid-cols-1 gap-6 p-6 md:grid-cols-[minmax(0,1fr)_260px]">
        <fieldset>
          <legend className="text-sm font-medium text-fg">Calculator</legend>
          <ul className="mt-3 divide-y divide-ink-700">
            {KNOBS.map(([k, label, pts]) => (
              <li key={k} className="flex items-center gap-3 py-2 text-sm">
                <span className="flex-1 text-fg">{label}</span>
                <span className="w-24 text-right font-mono text-xs text-fg-faint">{pts}</span>
                <span className="inline-flex items-center rounded-md border border-ink-600">
                  <button type="button" aria-label={`One fewer: ${label}`} className="px-2.5 py-1 text-fg-muted hover:text-fg disabled:opacity-40" disabled={n[k] === 0} onClick={() => setN({ ...n, [k]: n[k] - 1 })}>
                    −
                  </button>
                  <output aria-label={label} className="w-7 text-center font-mono text-fg">
                    {n[k]}
                  </output>
                  <button type="button" aria-label={`One more: ${label}`} className="px-2.5 py-1 text-fg-muted hover:text-fg disabled:opacity-40" disabled={n[k] >= 9} onClick={() => setN({ ...n, [k]: n[k] + 1 })}>
                    +
                  </button>
                </span>
              </li>
            ))}
          </ul>
        </fieldset>
        <div className="flex flex-col items-center justify-center rounded-md border border-ink-700 bg-ink-950 p-6 text-center" aria-live="polite">
          <div className="flex items-baseline gap-3">
            <span className={`font-pixel text-6xl ${st.fg}`} data-testid="calc-score">
              {s}
            </span>
            <span className="font-pixel text-3xl text-fg">{grade(s)}</span>
          </div>
          <div className={`mt-4 flex items-center gap-2 text-sm ${st.fg}`}>
            <VerdictIcon verdict={v} /> {VERDICT_TEXT[v]}
          </div>
        </div>
      </div>
      <p className="text-sm italic">{DISCLAIMER}</p>
    </S>
  )
}

function Proof() {
  return (
    <S id="proof" title="How a proof runs">
      <ol className="list-decimal space-y-3 pl-5">
        <li>
          For a finding whose rule has a generator, Bouncer writes an attacker: a filetest realm, or for B05 a test that plays a <code className="font-mono">maketx run</code>{' '}
          caller. It imports the victim and does what the bug allows.
        </li>
        <li>
          Each attempt runs in its own temporary copy of the package under Gno’s own test VM (<code className="font-mono">gno test</code>), on the toolchain the
          chain runs. One attempt failing to compile can’t affect another.
        </li>
        <li>
          Some bugs need state first (no balance, nothing to steal). An attempt may start with an honest user calling one of the target’s own public functions,
          chosen by shape, never by name. The same attack also runs without the setup, so a setup can never cost a proof.
        </li>
        <li>
          PROVEN means the victim’s state changed without authority: its <code className="font-mono">Render()</code> or a public getter, read before and after,
          differs. The evidence and the attacker source go into the report and onto the Passport.
        </li>
        <li>A cross-realm panic aborts the whole transaction, so a proof is a clean pass or fail; there is no partial success.</li>
      </ol>
    </S>
  )
}

function Reproduce() {
  return (
    <S id="reproduce" title="Reproducing a result">
      <p>
        Same source, same rule set, same scanner and toolchain: same report, byte for byte. Each attestation records the source hash, the rule-set hash, the
        scanner version, the Gno toolchain version and the report’s sha256, so anyone can fetch the source from the chain, run{' '}
        <code className="font-mono text-fg">bouncer scan</code> and <code className="font-mono text-fg">bouncer prove</code>, and compare hashes.
      </p>
      <p>
        Disagree with an attestation? Dispute it on the Passport. The bot re-scans under the attestation’s exact conditions: a different report hash upholds the
        dispute, the same hash rejects it. Because reports are deterministic, a dispute is settled by a fact rather than an opinion.
      </p>
    </S>
  )
}

function Validation() {
  const rows = facts.corpus
  const proven = rows.filter((r) => r.result.startsWith('PROVEN')).length
  return (
    <S id="validation" title="How we checked it">
      <p>
        <strong className="font-medium text-fg">The corpus.</strong> Every rule has a vulnerable fixture, a safe one (the fix) and, for rules with a generator, an
        “unseen” vulnerable realm written after the generator, to check it wasn’t fitted to the first. CI runs the scanner and the prover on all of them and
        regenerates this table; it fails if the table is stale. {proven} of {proven} provable findings are PROVEN, and every safe fixture is clean.
      </p>
      <div className="overflow-x-auto rounded-[10px] border border-ink-700">
        <table className="w-full min-w-[520px] text-left text-sm">
          <thead className="bg-ink-900 text-xs text-fg-muted">
            <tr>
              <th scope="col" className="px-4 py-2.5 font-medium">Fixture</th>
              <th scope="col" className="px-4 py-2.5 font-medium">Finding</th>
              <th scope="col" className="px-4 py-2.5 font-medium">Result</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((r, i) => (
              <tr key={i} className="border-t border-ink-700">
                <td className="px-4 py-2 font-mono text-xs text-fg">{r.fixture}</td>
                <td className="px-4 py-2 font-mono text-xs">{r.finding}</td>
                <td className="px-4 py-2 text-xs">
                  {r.result.startsWith('PROVEN') ? (
                    <span className="text-fg">
                      <LabelChip label="PROVEN" /> {r.result.replace(/^PROVEN ?/, '')}
                    </span>
                  ) : r.result.startsWith('STATIC') ? (
                    <LabelChip label="STATIC WARNING" />
                  ) : (
                    <span className="text-green">✓ {r.result}</span>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p>
        <strong className="font-medium text-fg">Gno’s own examples.</strong> All 328 packages in Gno’s <code className="font-mono">examples/</code>, with all
        nine rules: 21 findings in 14 packages, every one checked by hand and a true match, so 0 false alarms. The seven false alarms found while building
        the rules were fixed, each with a regression test. What remains: the VM’s deliberately vulnerable test realms, and archived or tutorial realms that
        echo the URL into their page.
      </p>
      <p>
        <strong className="font-medium text-fg">Mainnet census.</strong> The {config.census.realms} realms called on {config.census.network} in the last{' '}
        {config.census.windowDays} days ({config.census.files} files). The first run raised {config.census.firstRun.findings} warnings; every one was checked by
        hand, all were false alarms, and the rules were fixed. The latest run, with all nine rules: {config.census.findings} finding
        {config.census.findings === 1 ? '' : 's'}, checked by hand and real. The census publishes totals only and names no realm.{' '}
        <Link className="link" to="/census">
          The census
        </Link>
      </p>
      <p>
        <strong className="font-medium text-fg">Bouncer itself.</strong> The registry passes its own scan with 100 / A, and went through a security review
        against the guide’s checklist, which found and fixed two ways to make other people’s reads cost more gas.{' '}
        <Link className="link" to={`/p/${config.registry}`}>
          The registry’s Passport
        </Link>
      </p>
    </S>
  )
}

function Limits() {
  return (
    <S id="limits" title="Limits">
      <ul className="list-disc space-y-2 pl-5">
        <li>Nine rules cover part of the security guide, not all of it. No finding means none of these nine patterns, nothing more.</li>
        <li>
          An author can mark a finding as intended with <code className="font-mono">//bouncer:ignore B13 reason</code>. It is never hidden and never counts as
          resolved: it stays in the score and on the Passport, marked “suppressed by author” with the reason.
        </li>
        <li>The analysis reads syntax, not types. It is tuned to stay quiet when unsure, so it will miss some real bugs.</li>
        <li>A NOT REPRODUCED finding may still be real: the generated exploit is one attempt, not a search.</li>
        <li>Proofs run in Gno’s test VM, where a package’s init sees an empty caller; evidence is shown as a diff so this doesn’t matter for what is proved.</li>
        <li>An attestation describes one exact source. A new version needs a new scan; the Passport keeps every version side by side.</li>
      </ul>
    </S>
  )
}
