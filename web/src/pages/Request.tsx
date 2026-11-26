import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Link, useLocation, useParams } from 'wouter'
import { Page } from '../components/Layout'
import { CopyButton, EmptyState, ErrorState, Loading, PackageLink, PageHeader, VerdictPill, shortPath } from '../components/ui'
import { config } from '../config'
import { fmtDate } from '../lib/format'
import { usePackages } from '../lib/queries'
import * as reg from '../lib/registry'
import { qfile } from '../lib/rpc'
import { adena, call, connect, realmReason, WalletError } from '../lib/wallet'

export default function Request() {
  const { id } = useParams() as { id?: string }
  return id ? <Tracker id={Number(id)} /> : <RequestForm />
}

// The registry's own rule (validPkgPath in the realm), so a bad path is
// caught before anyone signs anything.
export function pathProblem(p: string): string | null {
  if (!p) return null
  if (p.length > 200) return 'At most 200 characters.'
  if (!p.startsWith('gno.land/')) return 'Starts with gno.land/'
  const segs = p.slice('gno.land/'.length).split('/')
  if (segs[0] !== 'r' && segs[0] !== 'p') return 'A realm (gno.land/r/…) or a package (gno.land/p/…).'
  if (segs.length < 3) return 'Needs a namespace and a name, like gno.land/r/<you>/<name>.'
  if (segs.slice(1).some((s) => s === '')) return 'No empty path segments.'
  if (segs.slice(1).some((s) => !/^[a-z0-9_]+$/.test(s))) return 'Lowercase letters, digits and underscores only.'
  return null
}

function gnokeyCommand(pkgpath: string) {
  return [
    'gnokey maketx call \\',
    `  -pkgpath ${config.registry} \\`,
    `  -func RequestScan -args ${pkgpath || '<pkgpath>'} \\`,
    '  -gas-fee 1000000ugnot -gas-wanted 5000000 \\',
    `  -broadcast -chainid ${config.chainId} -remote ${config.rpc} \\`,
    '  <your-key>',
  ].join('\n')
}

type Phase = { kind: 'idle' } | { kind: 'busy'; step: string } | { kind: 'error'; message: string; existing?: reg.Request } | { kind: 'sent'; hash: string }

function RequestForm() {
  const [path, setPath] = useState('')
  const [phase, setPhase] = useState<Phase>({ kind: 'idle' })
  const [, navigate] = useLocation()
  const qc = useQueryClient()
  const trimmed = path.trim()
  const problem = pathProblem(trimmed)
  const valid = trimmed !== '' && !problem

  // Is it deployed? qfile lists a package's files, or fails.
  const onChain = useQuery({
    queryKey: ['exists', trimmed],
    queryFn: ({ signal }) => qfile(trimmed, '', signal).then((t) => t.split('\n').filter((l) => l.endsWith('.gno')).length),
    enabled: valid,
    retry: false,
    staleTime: 60_000,
  })
  const pk = usePackages()
  const attested = pk.data?.find((r) => r.path === trimmed)

  async function submit(e: React.FormEvent) {
    e.preventDefault()
    if (!valid) return
    try {
      setPhase({ kind: 'busy', step: 'Connecting to Adena…' })
      const addr = await connect()
      setPhase({ kind: 'busy', step: 'Confirm the transaction in Adena…' })
      const hash = await call(addr, 'RequestScan', [trimmed])
      setPhase({ kind: 'busy', step: 'Waiting for the registry to record it…' })
      // The realm keeps one open request per address: find it.
      for (let i = 0; i < 20; i++) {
        const open = await reg.openRequests(200)
        const mine = open.find((r) => r.requester === addr && r.pkgPath === trimmed)
        if (mine) {
          qc.invalidateQueries({ queryKey: ['open-requests'] })
          navigate(`/request/${mine.id}`)
          return
        }
        await new Promise((r) => setTimeout(r, 2500))
      }
      setPhase({ kind: 'sent', hash })
    } catch (err) {
      const reason = realmReason(err)
      if (reason === 'you already have an open scan request') {
        const addr = await connect().catch(() => '')
        const existing = (await reg.openRequests(200).catch(() => [])).find((r) => r.requester === addr)
        setPhase({ kind: 'error', message: 'You already have an open scan request. Each address can have one at a time.', existing })
        return
      }
      setPhase({ kind: 'error', message: err instanceof WalletError || err instanceof Error ? err.message : String(err) })
    }
  }

  const hasWallet = adena() !== null
  return (
    <Page>
      <PageHeader eyebrow="Request a scan" title="Ask Bouncer to check a realm">
        Name a package deployed on {config.chainId}. The scanner bot fetches its source from the chain, checks it against the security guide, tries to prove what
        it finds, and records the result in the registry, where its Passport appears.
      </PageHeader>

      <div className="grid grid-cols-1 gap-8 lg:grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)]">
        <form onSubmit={submit} className="card self-start p-6" noValidate>
          <label htmlFor="pkgpath" className="block text-sm font-medium text-fg">
            Package path
          </label>
          <input
            id="pkgpath"
            value={path}
            onChange={(e) => {
              setPath(e.target.value)
              if (phase.kind === 'error') setPhase({ kind: 'idle' })
            }}
            placeholder="gno.land/r/<address>/<name>/v1"
            spellCheck={false}
            autoComplete="off"
            aria-invalid={!!problem}
            aria-describedby="pkgpath-help"
            className="mt-2 w-full rounded-md border border-ink-600 bg-ink-950 px-3 py-2.5 font-mono text-sm text-fg placeholder:text-fg-faint focus:border-brass-500 focus:outline-none aria-[invalid=true]:border-red/60"
          />
          <div id="pkgpath-help" className="mt-2 min-h-5 text-sm" aria-live="polite">
            {problem ? (
              <span className="text-red">{problem}</span>
            ) : !valid ? (
              <span className="text-fg-muted">
                Try the demo vault:{' '}
                <button type="button" className="link font-mono text-[13px]" onClick={() => setPath(config.demo.fixed)}>
                  {shortPath(config.demo.fixed)}
                </button>
              </span>
            ) : onChain.isPending ? (
              <span className="text-fg-muted">Looking for it on {config.chainId}…</span>
            ) : onChain.isError ? (
              <span className="text-orange">Not found on {config.chainId}. The bot can only scan deployed packages.</span>
            ) : (
              <span className="text-green">
                ✓ Deployed: {onChain.data} {onChain.data === 1 ? 'file' : 'files'}
              </span>
            )}
          </div>
          {attested && (
            <p className="mt-3 rounded-md border border-ink-600 bg-ink-850 p-3 text-sm text-fg-muted">
              Already has a Passport: <VerdictPill verdict={attested.latest.verdict} /> {attested.latest.score} / {attested.latest.grade}.{' '}
              <Link className="link" to={`/p/${trimmed}`}>
                Open it
              </Link>
              . A new request re-scans it; an unchanged package is closed as unchanged.
            </p>
          )}

          <button
            type="submit"
            disabled={!hasWallet || !valid || onChain.isError || phase.kind === 'busy'}
            className="mt-6 w-full rounded-md bg-brass-400 px-5 py-3 font-medium text-ink-950 transition-colors hover:bg-brass-300 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {phase.kind === 'busy' ? phase.step : 'Request with Adena'}
          </button>

          <div aria-live="assertive">
            {phase.kind === 'error' && (
              <div role="alert" className="mt-4 rounded-md border border-red/40 bg-red-tint p-3 text-sm text-fg">
                {phase.message}
                {phase.existing && (
                  <>
                    {' '}
                    <Link className="link" to={`/request/${phase.existing.id}`}>
                      Track request #{phase.existing.id}
                    </Link>{' '}
                    ({shortPath(phase.existing.pkgPath)}).
                  </>
                )}
              </div>
            )}
            {phase.kind === 'sent' && (
              <p className="mt-4 text-sm text-fg-muted">
                Sent{phase.hash && <> (tx <code className="font-mono">{phase.hash.slice(0, 12)}…</code>)</>}, but the registry hasn't shown it yet. Check the queue
                below in a minute.
              </p>
            )}
          </div>
          {!hasWallet && (
            <p className="mt-4 text-sm text-fg-muted">
              No Adena in this browser.{' '}
              <a className="link" href="https://adena.app" target="_blank" rel="noreferrer">
                Get Adena
              </a>
              , or use gnokey or the registry's own form.
            </p>
          )}
        </form>

        <aside className="space-y-4">
          <div className="card p-5">
            <h2 className="text-sm font-semibold text-fg">With gnokey</h2>
            <pre className="mt-3 overflow-x-auto rounded-md border border-ink-700 bg-ink-950 p-3 font-mono text-[12px] leading-5 text-fg-muted">
              {gnokeyCommand(valid ? trimmed : '')}
            </pre>
            <div className="mt-3">
              <CopyButton text={gnokeyCommand(valid ? trimmed : '<pkgpath>')} label="Copy command" />
            </div>
          </div>
          <div className="card p-5 text-sm text-fg-muted">
            <h2 className="font-semibold text-fg">On gnoweb</h2>
            <p className="mt-2">
              The registry's Noticeboard has the same request form, signed with your wallet:{' '}
              <a className="link" href={`${config.gnoweb}${config.registry.replace(/^gno\.land/, '')}`}>
                open the Noticeboard
              </a>
              .
            </p>
          </div>
          <div className="card p-5 text-sm text-fg-muted">
            <h2 className="font-semibold text-fg">Good to know</h2>
            <ul className="mt-2 list-disc space-y-1.5 pl-5">
              <li>One open request per address. Requesting is free apart from gas.</li>
              <li>Scans run in batches, so a request can wait a while before the bot picks it up.</li>
              <li>The bot never runs your code with secrets: the scan and proofs run in an isolated step.</li>
            </ul>
          </div>
        </aside>
      </div>

      <Queue />
    </Page>
  )
}

function Queue() {
  const q = useQuery({ queryKey: ['open-requests', config.registry], queryFn: ({ signal }) => reg.openRequests(50, signal), refetchInterval: 20_000 })
  return (
    <section className="mt-16" aria-labelledby="queue-h">
      <h2 id="queue-h" className="text-xl font-semibold text-fg">
        Waiting for the bot
      </h2>
      <div className="mt-4">
        {q.isPending ? (
          <Loading label="Reading the queue…" />
        ) : q.isError ? (
          <ErrorState title="Could not read the queue." error={q.error} retry={() => q.refetch()} />
        ) : q.data.length === 0 ? (
          <EmptyState title="The queue is empty.">Every request so far has been scanned.</EmptyState>
        ) : (
          <ul className="space-y-2">
            {q.data.map((r) => (
              <li key={r.id} className="card flex flex-wrap items-center gap-x-4 gap-y-1 px-4 py-3 text-sm">
                <Link className="font-mono text-fg-faint hover:text-fg" to={`/request/${r.id}`}>
                  #{r.id}
                </Link>
                <span className="font-mono text-fg">{shortPath(r.pkgPath)}</span>
                <span className="ml-auto text-xs text-fg-faint">block {r.height.toLocaleString('en-US')}</span>
              </li>
            ))}
          </ul>
        )}
      </div>
    </section>
  )
}

const STAGES = ['Requested', 'Waiting for the bot', 'Scanned and attested', 'Passport'] as const

function Tracker({ id }: { id: number }) {
  const q = useQuery({
    queryKey: ['request', config.registry, id],
    queryFn: ({ signal }) => reg.getRequest(id, signal),
    refetchInterval: (query) => (query.state.data?.status === 'open' ? 10_000 : false),
  })
  const r = q.data
  const att = useQuery({
    queryKey: ['latest', config.registry, r?.pkgPath],
    queryFn: ({ signal }) => reg.latest(r!.pkgPath, signal),
    enabled: r?.status === 'attested',
  })
  const queue = useQuery({
    queryKey: ['open-requests', config.registry],
    queryFn: ({ signal }) => reg.openRequests(50, signal),
    enabled: r?.status === 'open',
    refetchInterval: 20_000,
  })
  // Elapsed-time line refreshes on its own.
  const [, tick] = useState(0)
  useEffect(() => {
    const t = setInterval(() => tick((n) => n + 1), 30_000)
    return () => clearInterval(t)
  }, [])

  if (q.isPending) return <Page><Loading label={`Reading request #${id}…`} /></Page>
  if (q.isError) return <Page><ErrorState title={`Could not read request #${id}.`} error={q.error} retry={() => q.refetch()} /></Page>
  if (!r)
    return (
      <Page>
        <EmptyState title={`There is no request #${id}.`}>
          <Link className="link" to="/request">
            Request a scan
          </Link>
        </EmptyState>
      </Page>
    )

  const stage = r.status === 'attested' ? (att.data ? 3 : 2) : r.status === 'open' ? 1 : 0
  const pos = queue.data ? queue.data.findIndex((x) => x.id === r.id) : -1

  return (
    <Page>
      <PageHeader eyebrow={`Scan request #${r.id}`} title={<span className="break-all font-mono text-2xl sm:text-3xl">{shortPath(r.pkgPath)}</span>}>
        Requested at block {r.height.toLocaleString('en-US')} by <code className="font-mono text-[13px]">{r.requester.slice(0, 10)}…</code>
      </PageHeader>

      {r.status === 'cancelled' || r.status === 'closed' ? (
        <div className="card p-6">
          <p className="font-medium text-fg">{r.status === 'cancelled' ? 'The requester withdrew this request.' : 'The bot closed this request without a scan.'}</p>
          {r.note && <p className="mt-2 text-sm text-fg-muted">Note: {r.note}</p>}
          <Link className="link mt-4 inline-block text-sm" to="/request">
            Make a new request
          </Link>
        </div>
      ) : (
        <ol className="grid gap-3 sm:grid-cols-4" aria-label="Progress">
          {STAGES.map((s, i) => {
            const done = i < stage || (i === stage && stage === 3)
            const now = i === stage && !done
            return (
              <li
                key={s}
                aria-current={now ? 'step' : undefined}
                className={`card p-4 ${done ? 'border-green/40' : now ? 'border-brass-500' : 'opacity-60'}`}
              >
                <span className={`font-pixel text-sm ${done ? 'text-green' : now ? 'text-brass-400' : 'text-fg-faint'}`}>
                  {done ? '✓' : String(i + 1).padStart(2, '0')}
                </span>
                <p className="mt-2 font-medium text-fg">{s}</p>
                <p className="mt-1 text-xs text-fg-muted">
                  {i === 0 && `block ${r.height.toLocaleString('en-US')}`}
                  {i === 1 && now && (pos >= 0 ? `${pos === 0 ? 'next in line' : `${pos} ahead`} · checking every 10 s` : 'checking every 10 s')}
                  {i === 2 && att.data && `attestation #${att.data.id} · ${fmtDate(att.data.time)}`}
                  {i === 3 && att.data && 'ready'}
                </p>
              </li>
            )
          })}
        </ol>
      )}

      {r.status === 'open' && (
        <p className="mt-6 text-sm text-fg-muted">
          This page updates by itself. Scans run in batches; when the bot picks this up it scans, tries to prove what it finds, and attests. You can close this tab
          and come back to <code className="font-mono">/request/{r.id}</code>.
        </p>
      )}

      {att.data && (
        <div className="card mt-8 flex flex-wrap items-center gap-6 p-6">
          <span className="font-pixel text-5xl text-fg">{att.data.score}</span>
          <div>
            <VerdictPill verdict={att.data.verdict} long />
            <p className="mt-2 text-sm text-fg-muted">
              Grade {att.data.grade} · {att.data.findings.length} {att.data.findings.length === 1 ? 'finding' : 'findings'}
            </p>
          </div>
          <Link to={`/p/${r.pkgPath}`} className="ml-auto rounded-md bg-brass-400 px-5 py-3 font-medium text-ink-950 hover:bg-brass-300">
            Open the Passport
          </Link>
        </div>
      )}
      {r.status === 'attested' && !att.data && !att.isPending && (
        <p className="mt-6 text-sm text-fg-muted">
          Attested. <PackageLink path={r.pkgPath} />
        </p>
      )}
    </Page>
  )
}
