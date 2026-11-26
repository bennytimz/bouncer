import { useQuery } from '@tanstack/react-query'
import { useEffect, useRef, useState } from 'react'
import { Link } from 'wouter'
import { config } from '../config'
import { evidenceDiff } from '../lib/diff'
import { useCheck } from '../lib/queries'
import * as reg from '../lib/registry'
import { VERDICT_TEXT } from '../lib/score'
import { Skeleton, VERDICT_STYLE, VerdictIcon } from './ui'

// The demo story, from live chain data: vault/v1 leaks its ledger, Bouncer
// proves it, v2 fixes it, and Check() tells them apart.

const STEPS = [
  { key: 'bug', title: 'The leak', blurb: 'A getter hands out a live pointer to the vault’s ledger.' },
  { key: 'proof', title: 'The proof', blurb: 'Bouncer writes an attacker realm and runs it against this exact code.' },
  { key: 'verdict', title: 'The verdict', blurb: 'The grade looks fine. The bug is proven, so the verdict is red.' },
  { key: 'fix', title: 'The fix', blurb: 'v2 returns copies. Scanned again: clean.' },
  { key: 'check', title: 'Check()', blurb: 'Other realms ask the registry on-chain and refuse what fails.' },
] as const

const STEP_MS = 5200

export function VaultStory() {
  const v1 = useQuery({ queryKey: ['latest', config.registry, config.demo.vulnerable], queryFn: ({ signal }) => reg.latest(config.demo.vulnerable, signal) })
  const v2 = useQuery({ queryKey: ['latest', config.registry, config.demo.fixed], queryFn: ({ signal }) => reg.latest(config.demo.fixed, signal) })
  const [step, setStep] = useState(0)
  const [playing, setPlaying] = useState(true)
  const [inView, setInView] = useState(false)
  const box = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) setPlaying(false)
    const io = new IntersectionObserver(([e]) => setInView(e.isIntersecting), { threshold: 0.35 })
    if (box.current) io.observe(box.current)
    return () => io.disconnect()
  }, [])

  useEffect(() => {
    if (!playing || !inView) return
    const t = setTimeout(() => setStep((s) => (s + 1) % STEPS.length), STEP_MS)
    return () => clearTimeout(t)
  }, [step, playing, inView])

  const ready = v1.data && v2.data
  const f = v1.data?.findings.find((x) => x.label === 'PROVEN')

  return (
    <div ref={box} className="card relative overflow-hidden" onMouseEnter={() => setPlaying(false)} onFocus={() => setPlaying(false)}>
      <div className="flex border-b border-ink-700">
      <div role="tablist" aria-label="The vault story" className="flex min-w-0 flex-1 overflow-x-auto">
        {STEPS.map((s, i) => (
          <button
            key={s.key}
            role="tab"
            id={`story-tab-${s.key}`}
            aria-selected={i === step}
            aria-controls="story-panel"
            onClick={() => {
              setStep(i)
              setPlaying(false)
            }}
            className={`relative shrink-0 px-4 py-3 text-left text-sm transition-colors ${i === step ? 'text-fg' : 'text-fg-faint hover:text-fg-muted'}`}
          >
            <span className="mr-2 font-pixel text-xs text-brass-400">{String(i + 1).padStart(2, '0')}</span>
            {s.title}
            {i === step && (
              <span
                aria-hidden
                key={`${step}-${playing}`}
                className="absolute inset-x-0 bottom-0 h-0.5 origin-left bg-brass-400"
                style={{ animation: playing && inView ? `story-progress ${STEP_MS}ms linear forwards` : undefined, transform: playing && inView ? undefined : 'scaleX(1)' }}
              />
            )}
          </button>
        ))}

      </div>
        <button
          type="button"
          onClick={() => setPlaying((p) => !p)}
          className="shrink-0 border-l border-ink-700 px-4 text-xs text-fg-faint hover:text-fg"
          aria-label={playing ? 'Pause the story' : 'Play the story'}
        >
          {playing ? '❚❚' : '▶'}
        </button>
      </div>

      <div id="story-panel" role="tabpanel" aria-labelledby={`story-tab-${STEPS[step].key}`} className="min-h-[340px] p-5 sm:p-7">
        <p className="mb-5 text-[15px] text-fg-muted">{STEPS[step].blurb}</p>
        {!ready ? (
          v1.isError || v2.isError ? (
            <p className="text-sm text-fg-muted">The chain did not answer; the story needs the live attestations. Try reloading.</p>
          ) : (
            <Skeleton className="h-64" />
          )
        ) : (
          <div key={step} className="story-enter">
            {step === 0 && f && <Bug snippet={f.snippet} />}
            {step === 1 && f && <Proof before={f.before} after={f.after} attack={f.attack} />}
            {step === 2 && <Verdict a={v1.data!} />}
            {step === 3 && <Fixed v1={v1.data!} v2={v2.data!} />}
            {step === 4 && <CheckStep />}
          </div>
        )}
      </div>
    </div>
  )
}

function Bug({ snippet }: { snippet: string }) {
  const lines = snippet.split('\n')
  return (
    <div className="overflow-x-auto whitespace-pre rounded-md border border-ink-700 bg-ink-950 p-4 font-mono text-[13px] leading-6">
      <div className="mb-2 text-xs text-fg-faint">vault/v1 · vault.gno</div>
      <div className="text-fg-faint">var ledger = avl.NewTree() // address → balance, private</div>
      <div className="h-3" />
      {lines.map((l, i) => (
        <div key={i} className={/return ledger/.test(l) ? 'story-hl -mx-4 px-4 text-fg' : l.trim().startsWith('//') ? 'text-fg-faint' : 'text-fg'}>
          {l.replace(/\t/g, '    ') || ' '}
        </div>
      ))}
      <div className="mt-4 text-xs text-brass-300">↑ returns the live tree. avl.Tree has Set(): any realm can call it.</div>
    </div>
  )
}

function Proof({ before, after, attack }: { before: string; after: string; attack: string }) {
  const d = evidenceDiff(before, after)
  const rows = (lines: typeof d.after) => lines.filter((l) => l.kind !== 'gap' && !/^\|\s*-+/.test(l.text))
  return (
    <div className="space-y-4">
      <div className="grid gap-3 md:grid-cols-2 [&>*]:min-w-0">
        <Ledger title="Ledger before" lines={rows(d.before)} />
        <Ledger title="Ledger after the attack" lines={rows(d.after)} stamp />
      </div>
      <p className="text-xs text-fg-faint">Setup and attack, as recorded: {attack}.</p>
    </div>
  )
}

function Ledger({ title, lines, stamp }: { title: string; lines: { text: string; kind: string }[]; stamp?: boolean }) {
  const cells = (t: string) => t.split('|').slice(1, -1).map((c) => c.trim())
  return (
    <div className="relative rounded-md border border-ink-700 bg-ink-950">
      <div className="border-b border-ink-700 px-4 py-2 text-xs text-fg-muted">{title}</div>
      <table className="w-full table-fixed font-mono text-[12.5px]">
        <tbody>
          {lines.map((l, i) => {
            const c = l.text.startsWith('|') ? cells(l.text) : [l.text]
            const head = i === 0 && l.text.startsWith('|')
            return (
              <tr key={i} className={l.kind === 'added' ? 'story-row-in bg-red-tint text-red' : l.kind === 'removed' ? 'text-fg-faint' : head ? 'text-fg-muted' : 'text-fg'}>
                {c.map((x, j) => (
                  <td key={j} className={`truncate px-4 py-1.5 ${j > 0 ? 'w-44 text-right' : ''}`} title={x}>
                    {x === '(absent)' ? <span className="italic">no attacker entry</span> : x}
                  </td>
                ))}
              </tr>
            )
          })}
        </tbody>
      </table>
      {stamp && (
        <span className="stamp stamp-in absolute -right-1 -top-3 text-base" aria-label="Proven">
          PROVEN
        </span>
      )}
    </div>
  )
}

function Verdict({ a }: { a: reg.Attestation }) {
  const s = VERDICT_STYLE[a.verdict]
  return (
    <div className="flex flex-col items-start gap-6 sm:flex-row sm:items-center">
      <div className="flex items-baseline gap-4">
        <span className={`font-pixel text-7xl ${s.fg}`}>{a.score}</span>
        <span className="font-pixel text-5xl text-fg">{a.grade}</span>
      </div>
      <div className={`rounded-md border ${s.border} ${s.tint} px-4 py-3`}>
        <div className={`flex items-center gap-2 font-medium ${s.fg}`}>
          <VerdictIcon verdict={a.verdict} /> {VERDICT_TEXT[a.verdict]}
        </div>
        <p className="mt-1 max-w-sm text-sm text-fg-muted">
          A B usually passes. Not here: any PROVEN Critical or High finding makes the verdict red, and every policy refuses it.
        </p>
        <Link to={`/p/${a.pkgPath}`} className="link mt-2 inline-block text-sm">
          Open the Passport
        </Link>
      </div>
    </div>
  )
}

function Fixed({ v1, v2 }: { v1: reg.Attestation; v2: reg.Attestation }) {
  return (
    <div className="grid items-center gap-4 sm:grid-cols-[1fr_auto_1fr]">
      <MiniCard a={v1} label="vault/v1" />
      <div className="text-center font-pixel text-sm text-green">B01 resolved →</div>
      <MiniCard a={v2} label="vault/v2" highlight />
    </div>
  )
}

function MiniCard({ a, label, highlight }: { a: reg.Attestation; label: string; highlight?: boolean }) {
  const s = VERDICT_STYLE[a.verdict]
  return (
    <Link to={`/p/${a.pkgPath}`} className={`block rounded-md border bg-ink-950 p-4 hover:border-ink-500 ${highlight ? s.border : 'border-ink-700'}`}>
      <div className="font-mono text-xs text-fg-muted">{label}</div>
      <div className="mt-2 flex items-baseline gap-2">
        <span className={`font-pixel text-4xl ${s.fg}`}>{a.score}</span>
        <span className="font-pixel text-xl text-fg">{a.grade}</span>
      </div>
      <div className={`mt-2 flex items-center gap-2 text-sm ${s.fg}`}>
        <VerdictIcon verdict={a.verdict} /> {VERDICT_TEXT[a.verdict]}
      </div>
      <div className="mt-2 text-xs text-fg-faint">{a.findings.length ? `${a.findings.length} finding, PROVEN` : 'no findings'}</div>
    </Link>
  )
}

function CheckStep() {
  const c1 = useCheck(config.demo.vulnerable, 'Standard')
  const c2 = useCheck(config.demo.fixed, 'Standard')
  const line = (path: string, r: typeof c1) => (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-1 py-1.5">
      <span>
        <span className="text-fg-muted">bouncer.Check(</span>
        <span className="text-fg">"…/{path.split('/').slice(-2).join('/')}"</span>
        <span className="text-fg-muted">, bouncer.Standard())</span>
      </span>
      <span className="text-fg-faint">→</span>
      {r.isPending ? (
        <span className="text-fg-faint">asking the chain…</span>
      ) : r.data ? (
        <span className="story-row-in font-pixel text-green">true ✓ accepted</span>
      ) : (
        <span className="story-row-in font-pixel text-red">false ✕ refused</span>
      )}
    </div>
  )
  return (
    <div className="space-y-4">
      <div className="rounded-md border border-ink-700 bg-ink-950 p-4 font-mono text-[13px]">
        <div className="mb-2 text-xs text-fg-faint">live vm/qeval on {config.chainId}</div>
        {line(config.demo.vulnerable, c1)}
        {line(config.demo.fixed, c2)}
      </div>
      <p className="text-sm text-fg-muted">
        A lending realm calls this before it accepts a vault. <Link className="link" to="/integrate#check">Add it to your realm</Link>
      </p>
    </div>
  )
}
