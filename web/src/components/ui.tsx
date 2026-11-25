import { useState, type ReactNode } from 'react'
import { Link } from 'react-router'
import { VERDICT_SHORT, VERDICT_TEXT, type Verdict } from '../lib/score'

// Verdict styling. Colour never stands alone: every use carries the icon
// and the words too.
export const VERDICT_STYLE: Record<Verdict, { fg: string; tint: string; border: string; icon: string }> = {
  'not-recommended': { fg: 'text-red', tint: 'bg-red-tint', border: 'border-red/40', icon: '✕' },
  review: { fg: 'text-orange', tint: 'bg-orange-tint', border: 'border-orange/40', icon: '!' },
  clear: { fg: 'text-green', tint: 'bg-green-tint', border: 'border-green/40', icon: '✓' },
}

export const VERDICT_HEX: Record<Verdict, string> = {
  'not-recommended': '#ff5d5d',
  review: '#ff8f3f',
  clear: '#46d18f',
}

export function VerdictIcon({ verdict, className = '' }: { verdict: Verdict; className?: string }) {
  const s = VERDICT_STYLE[verdict]
  return (
    <span
      aria-hidden
      className={`inline-grid size-5 shrink-0 place-items-center rounded-[3px] font-pixel text-[11px] leading-none ${s.tint} ${s.fg} border ${s.border} ${className}`}
    >
      {s.icon}
    </span>
  )
}

export function VerdictPill({ verdict, long = false }: { verdict: Verdict; long?: boolean }) {
  const s = VERDICT_STYLE[verdict]
  return (
    <span className={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-medium ${s.tint} ${s.fg} ${s.border}`}>
      <span aria-hidden className="font-pixel">{s.icon}</span>
      {long ? VERDICT_TEXT[verdict] : VERDICT_SHORT[verdict]}
    </span>
  )
}

// Finding labels: PROVEN is the loud one.
export function LabelChip({ label }: { label: string }) {
  const cls =
    label === 'PROVEN'
      ? 'border-red/50 bg-red-tint text-red'
      : label === 'NOT REPRODUCED'
        ? 'border-orange/40 bg-orange-tint text-orange'
        : 'border-ink-600 bg-ink-800 text-fg-muted'
  return <span className={`inline-block rounded-[3px] border px-1.5 py-px font-pixel text-[11px] tracking-wide ${cls}`}>{label}</span>
}

export function SeverityChip({ severity }: { severity: string }) {
  return (
    <span className="inline-block rounded-[3px] border border-ink-600 px-1.5 py-px font-mono text-[11px] uppercase tracking-wide text-fg-muted">
      {severity}
    </span>
  )
}

export function GradeBox({ grade, size = 'md' }: { grade: string; size?: 'md' | 'lg' }) {
  const s = size === 'lg' ? 'size-14 text-3xl' : 'size-8 text-base'
  return (
    <span className={`inline-grid place-items-center rounded-md border border-ink-600 bg-ink-850 font-pixel text-fg ${s}`} aria-label={`Grade ${grade}`}>
      {grade}
    </span>
  )
}

export function CopyButton({ text, label = 'Copy' }: { text: string; label?: string }) {
  const [done, setDone] = useState(false)
  return (
    <button
      type="button"
      onClick={async () => {
        await navigator.clipboard.writeText(text)
        setDone(true)
        setTimeout(() => setDone(false), 1500)
      }}
      className="rounded border border-ink-600 px-2 py-0.5 text-xs text-fg-muted transition-colors hover:border-brass-500 hover:text-fg"
      aria-label={`${label}: ${text.length > 60 ? text.slice(0, 60) + '…' : text}`}
    >
      {done ? 'Copied' : label}
    </button>
  )
}

// A hash or address: monospace, shortened in the middle, full on hover and
// for screen readers.
export function Mono({ value, keep = 10, copy = false, className = '' }: { value: string; keep?: number; copy?: boolean; className?: string }) {
  const short = value.length > keep * 2 + 1 ? `${value.slice(0, keep)}…${value.slice(-keep)}` : value
  return (
    <span className={`inline-flex items-center gap-2 ${className}`}>
      <code title={value} className="font-mono text-[13px] text-fg">
        <span aria-hidden>{short}</span>
        <span className="sr-only">{value}</span>
      </code>
      {copy && <CopyButton text={value} />}
    </span>
  )
}

export function Skeleton({ className = '' }: { className?: string }) {
  return <div aria-hidden className={`animate-pulse rounded bg-ink-800 ${className}`} />
}

export function Loading({ label }: { label: string }) {
  return (
    <div role="status" aria-live="polite" className="flex items-center gap-3 py-10 text-fg-muted">
      <span className="font-pixel text-brass-400 motion-safe:animate-pulse">■</span>
      {label}
    </div>
  )
}

export function ErrorState({ title, error, retry }: { title: string; error: unknown; retry?: () => void }) {
  return (
    <div role="alert" className="card border-ink-600 p-6">
      <p className="font-medium text-fg">{title}</p>
      <p className="mt-1 text-sm text-fg-muted">{error instanceof Error ? error.message : String(error)}</p>
      {retry && (
        <button type="button" onClick={retry} className="mt-4 rounded-md border border-brass-500 px-3 py-1.5 text-sm text-brass-300 hover:bg-brass-400/10">
          Try again
        </button>
      )}
    </div>
  )
}

export function EmptyState({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <div className="card border-dashed p-8 text-center">
      <p className="font-medium text-fg">{title}</p>
      {children && <div className="mt-2 text-sm text-fg-muted">{children}</div>}
    </div>
  )
}

export function PackageLink({ path, className = '' }: { path: string; className?: string }) {
  return (
    <Link to={`/p/${path}`} className={`font-mono text-[13px] text-fg hover:text-brass-300 ${className}`}>
      {shortPath(path)}
    </Link>
  )
}

// shortPath folds a long address namespace: gno.land/r/g19wmd…ugnj/vault/v1.
export function shortPath(path: string): string {
  return path.replace(/\/(g1[0-9a-z]{38})(?=\/|$)/, (_, a: string) => `/${a.slice(0, 6)}…${a.slice(-4)}`)
}

export function PageHeader({ eyebrow, title, children }: { eyebrow: string; title: ReactNode; children?: ReactNode }) {
  return (
    <header className="mb-10">
      <p className="eyebrow">{eyebrow}</p>
      <h1 className="mt-3 text-3xl font-semibold tracking-tight text-fg sm:text-4xl">{title}</h1>
      {children && <div className="mt-4 max-w-2xl text-fg-muted">{children}</div>}
    </header>
  )
}
