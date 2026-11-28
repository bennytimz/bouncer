import { fmtInt } from '../lib/format'
import { useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Link, useLocation } from 'wouter'
import { config } from '../config'
import { status } from '../lib/rpc'
import { PixelMark } from './PixelMark'

const NAV = [
  { to: '/explore', label: 'Explore' },
  { to: '/wanted', label: 'Wanted' },
  { to: '/grounds', label: 'Training Grounds' },
  { to: '/integrate', label: 'Integrate' },
  { to: '/methodology', label: 'Methodology' },
]

function ChainStatus() {
  const q = useQuery({ queryKey: ['status'], queryFn: ({ signal }) => status(signal), refetchInterval: 15_000 })
  const ok = q.isSuccess
  return (
    <span className="hidden items-center gap-2 font-mono text-[11px] text-fg-faint lg:inline-flex" title={ok ? `Latest block on ${config.chainId}` : 'Chain status'}>
      <span aria-hidden className={`size-1.5 rounded-full ${ok ? 'bg-fg-muted' : q.isError ? 'bg-ink-500' : 'bg-ink-600'} ${ok ? 'motion-safe:animate-pulse' : ''}`} />
      {config.chainId}
      {ok && <span>#{fmtInt(q.data.height)}</span>}
      {q.isError && <span>offline</span>}
    </span>
  )
}

function Header() {
  const [open, setOpen] = useState(false)
  const [loc] = useLocation()
  useEffect(() => setOpen(false), [loc])

  const navCls = (isActive: boolean) => `rounded-md px-3 py-2 text-sm transition-colors ${isActive ? 'text-fg' : 'text-fg-muted hover:text-fg'}`

  return (
    <header className="sticky top-0 z-40 border-b border-ink-700/80 bg-ink-950/85 backdrop-blur-md">
      <div className="mx-auto flex h-16 max-w-7xl items-center gap-4 px-4 sm:px-6">
        <Link to="/" className="flex items-center gap-2.5" aria-label="Bouncer home">
          <PixelMark size={28} />
          <span className="font-pixel text-[15px] tracking-wide text-fg">BOUNCER</span>
        </Link>
        <nav aria-label="Main" className="ml-4 hidden items-center md:flex">
          {NAV.map((n) => (
            <Link key={n.to} to={n.to} className={navCls} aria-current={loc.startsWith(n.to) ? 'page' : undefined}>
              {n.label}
            </Link>
          ))}
        </nav>
        <div className="ml-auto flex items-center gap-4">
          <ChainStatus />
          <Link
            to="/request"
            className="hidden rounded-md bg-brass-400 px-3.5 py-2 text-sm font-medium text-ink-950 transition-colors hover:bg-brass-300 sm:inline-block"
          >
            Request a scan
          </Link>
          <button
            type="button"
            className="rounded-md border border-ink-600 p-2 text-fg md:hidden"
            aria-expanded={open}
            aria-controls="mobile-nav"
            onClick={() => setOpen((o) => !o)}
          >
            <span className="sr-only">Menu</span>
            <svg width="18" height="18" viewBox="0 0 18 18" aria-hidden shapeRendering="crispEdges">
              {open ? (
                <path d="M4 4l10 10M14 4L4 14" stroke="currentColor" strokeWidth="2" />
              ) : (
                <path d="M2 4h14M2 9h14M2 14h14" stroke="currentColor" strokeWidth="2" />
              )}
            </svg>
          </button>
        </div>
      </div>
      {open && (
        <nav id="mobile-nav" aria-label="Main" className="border-t border-ink-700 px-4 pb-4 md:hidden">
          {NAV.map((n) => (
            <Link key={n.to} to={n.to} className={(isActive: boolean) => `block border-b border-ink-800 py-3 ${isActive ? 'text-fg' : 'text-fg-muted'}`}>
              {n.label}
            </Link>
          ))}
          <Link to="/request" className="mt-4 block rounded-md bg-brass-400 px-4 py-2.5 text-center font-medium text-ink-950">
            Request a scan
          </Link>
        </nav>
      )}
    </header>
  )
}

function Footer() {
  return (
    <footer className="mt-24 border-t border-ink-700">
      <div className="mx-auto grid max-w-7xl gap-10 px-4 py-12 sm:px-6 md:grid-cols-[1.4fr_1fr_1fr_1fr]">
        <div>
          <div className="flex items-center gap-2.5">
            <PixelMark size={24} />
            <span className="font-pixel tracking-wide">BOUNCER</span>
          </div>
          <p className="mt-3 max-w-xs text-sm text-fg-muted">No exploit, no claim. Security checks for Gno.land realms, recorded on-chain.</p>
          <p className="mt-4 max-w-xs text-xs text-fg-faint">
            Built for the Gnome Tavern hackathon. Not affiliated with or endorsed by Gno.land or its core team.
          </p>
        </div>
        <FooterCol
          title="Product"
          links={[
            ['/explore', 'Explore Passports'],
            ['/request', 'Request a scan'],
            ['/integrate', 'Integrate Check()'],
            ['/census', 'Mainnet census'],
          ]}
        />
        <FooterCol
          title="Learn"
          links={[
            ['/methodology', 'Methodology'],
            ['/wanted', 'Wanted posters'],
            ['/grounds', 'Training Grounds'],
            ['/about', 'About'],
          ]}
        />
        <div>
          <p className="eyebrow">On chain</p>
          <ul className="mt-3 space-y-2 text-sm text-fg-muted">
            <li>{config.network}</li>
            <li>
              <a className="link" href={`${config.gnoweb}/r/${config.registry.slice('gno.land/r/'.length)}`}>
                Registry on gnoweb
              </a>
            </li>
            <li>
              <a className="link" href={config.guide}>
                Gno security guide
              </a>
            </li>
          </ul>
        </div>
      </div>
    </footer>
  )
}

function FooterCol({ title, links }: { title: string; links: [string, string][] }) {
  return (
    <div>
      <p className="eyebrow">{title}</p>
      <ul className="mt-3 space-y-2 text-sm">
        {links.map(([to, label]) => (
          <li key={to}>
            <Link to={to} className="text-fg-muted hover:text-fg">
              {label}
            </Link>
          </li>
        ))}
      </ul>
    </div>
  )
}

export function Layout({ children }: { children: React.ReactNode }) {
  const [loc] = useLocation()
  useEffect(() => {
    if (!window.location.hash) window.scrollTo(0, 0)
  }, [loc])
  return (
    <div className="flex min-h-dvh flex-col">
      <a href="#main" className="sr-only focus:not-sr-only focus:absolute focus:left-4 focus:top-4 focus:z-50 focus:rounded focus:bg-brass-400 focus:px-3 focus:py-2 focus:text-ink-950">
        Skip to content
      </a>
      <Header />
      <main id="main" className="min-h-dvh flex-1">
        {children}
      </main>
      <Footer />
    </div>
  )
}

export function Page({ children, wide = false }: { children: React.ReactNode; wide?: boolean }) {
  return <div className={`mx-auto px-4 pt-12 sm:px-6 ${wide ? 'max-w-7xl' : 'max-w-5xl'}`}>{children}</div>
}
