import { useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Link } from 'wouter'
import { LabelChip, VERDICT_STYLE, VerdictIcon, shortPath } from '../components/ui'
import { VaultStory } from '../components/VaultStory'
import { config } from '../config'
import { statsOf, usePackages } from '../lib/queries'
import * as reg from '../lib/registry'
import { VERDICT_TEXT } from '../lib/score'

export default function Landing() {
  return (
    <>
      <Hero />
      <Stats />
      <Later h={1100}>
        <Story />
      </Later>
      <Later h={700}>
        <Evidence />
      </Later>
      <Later h={800}>
        <WhyGno />
      </Later>
      <Later h={700}>
        <Journey />
      </Later>
      <Later h={400}>
        <Cta />
      </Later>
    </>
  )
}

// Sections below the fold mount once the browser is idle, each in its own
// task, so the first paint is one small render instead of one long one.
// A reserved height keeps the scrollbar steady until they arrive.
function Later({ h, children }: { h: number; children: React.ReactNode }) {
  const [on, setOn] = useState(false)
  useEffect(() => {
    if (!window.requestIdleCallback) {
      const t = setTimeout(() => setOn(true), 0)
      return () => clearTimeout(t)
    }
    const id = window.requestIdleCallback(() => setOn(true), { timeout: 1500 })
    return () => window.cancelIdleCallback(id)
  }, [])
  return on ? <>{children}</> : <div aria-hidden style={{ height: h }} />
}

const PROOF_POINTS = [
  'Same source, same report, byte for byte',
  '0 false alarms on all 328 Gno example packages',
  'Enforced on-chain: a lending realm refused v1',
  'Mainnet census published as totals only',
]

function Hero() {
  return (
    <section className="relative overflow-hidden border-b border-ink-700">
      <div aria-hidden className="hero-glow absolute inset-0" />
      <div aria-hidden className="pixel-grid absolute inset-0" />
      <div className="relative mx-auto grid max-w-7xl items-center gap-12 px-4 pb-20 pt-16 sm:px-6 sm:pt-24 lg:grid-cols-[1.25fr_1fr] lg:pb-28">
        <div>
        <p className="eyebrow">Exploit-proven security for Gno.land realms · live on {config.chainId}</p>
        <h1 className="mt-6 max-w-4xl font-pixel text-[44px] leading-[1.02] tracking-tight text-fg sm:text-7xl lg:text-[88px]">
          No exploit,
          <br />
          <span className="text-brass-400">no claim.</span>
        </h1>
        <p className="mt-8 max-w-2xl text-lg leading-relaxed text-fg-muted">
          <strong className="font-semibold text-fg">Not an AI opinion. Evidence.</strong> Bouncer checks a realm against the Gno security guide, then tries to{' '}
          <strong className="font-medium text-fg">break it</strong>: it writes an attacker realm and runs
          it against the exact source. Its verdicts are deterministic and recorded on-chain, where other realms enforce them with{' '}
          <code className="font-mono text-[0.9em] text-fg">Check()</code> before they integrate.
        </p>
        <ul className="mt-7 grid max-w-2xl gap-x-6 gap-y-2 text-[15px] text-fg-muted sm:grid-cols-2">
          {PROOF_POINTS.map((p) => (
            <li key={p} className="flex gap-2">
              <span aria-hidden className="text-brass-400">✓</span>
              <span>{p}</span>
            </li>
          ))}
        </ul>
        <div className="mt-10 flex flex-wrap gap-3">
          <Link to="/explore" className="rounded-md bg-brass-400 px-5 py-3 font-medium text-ink-950 transition-colors hover:bg-brass-300">
            Explore Passports
          </Link>
          <Link to="/request" className="rounded-md border border-ink-500 px-5 py-3 font-medium text-fg transition-colors hover:border-brass-500">
            Request a scan
          </Link>
          <Link to={`/p/${config.demo.vulnerable}`} className="px-2 py-3 text-sm text-fg-muted underline decoration-ink-500 underline-offset-4 hover:text-fg">
            See a proven bug →
          </Link>
        </div>
        </div>
        <HeroCards />
      </div>
    </section>
  )
}

// Two live Passports, stacked: the proven bug in front, its fix behind.
function HeroCards() {
  const v1 = useQuery({ queryKey: ['latest', config.registry, config.demo.vulnerable], queryFn: ({ signal }) => reg.latest(config.demo.vulnerable, signal) })
  const v2 = useQuery({ queryKey: ['latest', config.registry, config.demo.fixed], queryFn: ({ signal }) => reg.latest(config.demo.fixed, signal) })
  if (!v1.data || !v2.data) return <div aria-hidden className="hidden h-[25rem] lg:block" />
  return (
    <div className="relative hidden h-[25rem] lg:block" aria-label="Live Passports of the demo vault">
      <HeroCard a={v2.data} className="right-0 top-0 rotate-[3deg] opacity-80" />
      <HeroCard a={v1.data} className="left-0 top-[9.5rem] -rotate-[2deg] shadow-2xl shadow-black/60" stamp />
    </div>
  )
}

function HeroCard({ a, className, stamp }: { a: reg.Attestation; className: string; stamp?: boolean }) {
  const s = VERDICT_STYLE[a.verdict]
  const f = a.findings[0]
  return (
    <Link to={`/p/${a.pkgPath}`} className={`card absolute block w-[360px] p-5 transition-transform hover:-translate-y-1 ${className}`}>
      <div className="flex items-center justify-between">
        <span className="eyebrow !text-fg-faint">Passport</span>
        <span className="font-mono text-[11px] text-fg-faint">#{a.id}</span>
      </div>
      <div className="mt-2 truncate font-mono text-sm text-fg">{shortPath(a.pkgPath)}</div>
      <div className="mt-4 flex items-baseline gap-3">
        <span className={`font-pixel text-6xl ${s.fg}`}>{a.score}</span>
        <span className="font-pixel text-3xl text-fg">{a.grade}</span>
      </div>
      <div className={`mt-3 flex items-center gap-2 text-sm ${s.fg}`}>
        <VerdictIcon verdict={a.verdict} /> {VERDICT_TEXT[a.verdict]}
      </div>
      <div className="mt-4 border-t border-ink-700 pt-3 font-mono text-xs text-fg-muted">
        {f ? `${f.rule} · ${f.file}:${f.line} in ${f.func}()` : 'no findings · B01 resolved'}
      </div>
      {stamp && f?.label === 'PROVEN' && <span className="stamp stamp-in absolute right-6 top-[6.5rem] text-lg">PROVEN</span>}
    </Link>
  )
}

function Stats() {
  const pk = usePackages()
  const s = pk.data ? statsOf(pk.data) : null
  const items: [string, string | number | null, string][] = [
    ['Realms scanned on request', s?.requested ?? null, 'attested by the scanner bot'],
    ['Exploits proven', s?.proven ?? null, 'with a working attacker realm'],
    ['Attestations on-chain', s?.attestations ?? null, `realms + dependencies, ${config.chainId}`],
    ['Mainnet realms checked', config.census.realms, `most active, ${config.census.windowDays}-day census`],
  ]
  return (
    <section aria-label="Live numbers" className="border-b border-ink-700 bg-ink-900/60">
      <dl className="mx-auto grid max-w-7xl grid-cols-2 px-4 sm:px-6 lg:grid-cols-4">
        {items.map(([label, value, note], i) => (
          <div key={label} className={`py-8 pr-4 ${i > 0 ? 'lg:border-l lg:border-ink-700 lg:pl-8' : ''} ${i % 2 ? 'border-l border-ink-700 pl-4 lg:pl-8' : ''} ${i > 1 ? 'border-t border-ink-700 lg:border-t-0' : ''}`}>
            <dt className="text-sm text-fg-muted">{label}</dt>
            <dd className="mt-2 font-pixel text-4xl text-fg tabular-nums sm:text-5xl">
              {value ?? (pk.isError ? '–' : <span className="inline-block h-10 w-14 animate-pulse rounded bg-ink-800 align-middle" />)}
            </dd>
            <dd className="mt-1 text-xs text-fg-faint">{note}</dd>
          </div>
        ))}
      </dl>
    </section>
  )
}

function SectionHead({ eyebrow, title, children }: { eyebrow: string; title: string; children?: React.ReactNode }) {
  return (
    <div className="max-w-2xl">
      <p className="eyebrow">{eyebrow}</p>
      <h2 className="mt-3 text-3xl font-semibold tracking-tight text-fg sm:text-4xl">{title}</h2>
      {children && <div className="mt-4 text-fg-muted">{children}</div>}
    </div>
  )
}

function Story() {
  return (
    <section className="defer mx-auto max-w-7xl px-4 py-24 sm:px-6">
      <SectionHead eyebrow="One vault, start to finish" title="From proven theft to a clean bill.">
        This is the real attestation of a demo vault on {config.chainId}, read live from the registry: the bug, the exploit Bouncer ran, the verdict, the fix, and the check
        another realm makes before it trusts the vault.
      </SectionHead>
      <div className="mt-10">
        <VaultStory />
      </div>
    </section>
  )
}

function Evidence() {
  return (
    <section className="defer border-y border-ink-700 bg-ink-900/40">
      <div className="mx-auto max-w-7xl px-4 py-24 sm:px-6">
        <SectionHead eyebrow="Evidence, not opinion" title="Three labels. One promise.">
          A pattern match is a guess, and an opinion can’t be re-run. Bouncer separates what it matched from what it proved, says which is which every time,
          and gives the same answer for the same code.
        </SectionHead>
        <div className="mt-10 grid gap-4 md:grid-cols-3">
          <LabelCard label="PROVEN" title="The exploit ran." body="Bouncer’s attacker realm changed the victim’s state without authority. The Passport carries the attacker source and the state before and after." />
          <LabelCard
            label="NOT REPRODUCED"
            title="The exploit didn’t land."
            body="The pattern matched but the generated attack failed. It stays a warning. Bouncer never calls it safe or refuted."
          />
          <LabelCard label="STATIC WARNING" title="The pattern matched." body="A rule from the security guide matched, and Bouncer has no exploit generator for it yet. A warning, weighted lower." />
        </div>
        <blockquote className="mt-10 border-l-2 border-brass-400 pl-6">
          <p className="max-w-3xl text-xl leading-relaxed text-fg">
            “Every finding labelled PROVEN includes an exploit that reproduces the reported behaviour under the tested conditions.”
          </p>
          <footer className="mt-3 text-sm text-fg-muted">
            The only promise Bouncer makes. A high score is not a guarantee of safety. <Link className="link" to="/methodology">Methodology</Link>
          </footer>
        </blockquote>
      </div>
    </section>
  )
}

function LabelCard({ label, title, body }: { label: string; title: string; body: string }) {
  return (
    <div className="card p-6">
      <LabelChip label={label} />
      <h3 className="mt-4 text-lg font-semibold text-fg">{title}</h3>
      <p className="mt-2 text-[15px] leading-relaxed text-fg-muted">{body}</p>
    </div>
  )
}

const WHY = [
  {
    t: 'The source is on-chain',
    b: 'Every Gno package’s source can be fetched from the chain itself. Bouncer scans exactly what is deployed, and the attestation records its hash.',
  },
  {
    t: 'Packages can’t be overwritten',
    b: 'A path holds one version forever; fixes ship at a new /vN. So an attestation stays true for the code it describes, and history is a real timeline.',
  },
  {
    t: 'Realms can ask, on-chain',
    b: 'A lending realm calls bouncer.Check(vault, bouncer.Standard()) inside its own transaction and refuses a vault that fails. Trust becomes composable.',
  },
  {
    t: 'Bugs specific to interrealm calls',
    b: 'Readonly taint, crossing functions, MsgRun callers: the rules come from the Gno security guide, and the exploits run in Gno’s own test VM.',
  },
]

function WhyGno() {
  return (
    <section className="defer mx-auto max-w-7xl px-4 py-24 sm:px-6">
      <SectionHead eyebrow="Why it only works here" title="Built on what makes Gno different." />
      <div className="mt-10 grid gap-px overflow-hidden rounded-[10px] border border-ink-700 bg-ink-700 sm:grid-cols-2">
        {WHY.map((w, i) => (
          <div key={w.t} className="bg-ink-950 p-7">
            <span className="font-pixel text-sm text-brass-400">{String(i + 1).padStart(2, '0')}</span>
            <h3 className="mt-3 text-lg font-semibold text-fg">{w.t}</h3>
            <p className="mt-2 text-[15px] leading-relaxed text-fg-muted">{w.b}</p>
          </div>
        ))}
      </div>
    </section>
  )
}

const JOURNEY = [
  ['Request', 'The author asks for a scan from a form, signed with their wallet.'],
  ['Scan', 'The bot fetches the source from the chain and checks it against nine rules from the Gno security guides.'],
  ['Prove', 'For bugs it can exploit, it writes an attacker realm and runs it in Gno’s test VM.'],
  ['Passport', 'Each finding gets its meaning, danger, fix and proof on a public page.'],
  ['Attest', 'The registry stores the result and computes the score itself. Fixes get scanned again.'],
  ['Verify', 'Other realms call Check() and refuse packages that fail their policy.'],
]

function Journey() {
  return (
    <section className="defer border-t border-ink-700">
      <div className="mx-auto max-w-7xl px-4 py-24 sm:px-6">
        <SectionHead eyebrow="How it works" title="Six steps, all on-chain but one." >
          Only the scanning runs off-chain, in a public GitHub Action. Everything a realm relies on lives in the registry.
        </SectionHead>
        <ol className="mt-12 grid gap-x-6 gap-y-10 sm:grid-cols-2 lg:grid-cols-3">
          {JOURNEY.map(([t, b], i) => (
            <li key={t} className="relative pl-14">
              <span aria-hidden className="absolute left-0 top-0 grid size-10 place-items-center rounded-md border border-ink-600 bg-ink-900 font-pixel text-brass-400">
                {i + 1}
              </span>
              <h3 className="text-lg font-semibold text-fg">{t}</h3>
              <p className="mt-1 text-[15px] leading-relaxed text-fg-muted">{b}</p>
            </li>
          ))}
        </ol>
      </div>
    </section>
  )
}

function Cta() {
  return (
    <section className="defer mx-auto max-w-7xl px-4 sm:px-6">
      <div className="card relative overflow-hidden p-10 sm:p-14">
        <div aria-hidden className="hero-glow absolute inset-0 opacity-70" />
        <div className="relative grid gap-8 lg:grid-cols-[1fr_auto] lg:items-center">
          <div>
            <h2 className="font-pixel text-3xl text-fg sm:text-4xl">Put your realm at the door.</h2>
            <p className="mt-3 max-w-xl text-fg-muted">Request a scan for a realm you deployed, or gate your own integrations with one line of Gno.</p>
          </div>
          <div className="flex flex-wrap gap-3">
            <Link to="/request" className="rounded-md bg-brass-400 px-5 py-3 font-medium text-ink-950 hover:bg-brass-300">
              Request a scan
            </Link>
            <Link to="/integrate" className="rounded-md border border-ink-500 px-5 py-3 font-medium text-fg hover:border-brass-500">
              Integrate Check()
            </Link>
          </div>
        </div>
      </div>
    </section>
  )
}
