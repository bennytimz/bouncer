import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { Link, useParams } from 'wouter'
import { Page } from '../components/Layout'
import { CopyButton, EmptyState, ErrorState, PageHeader, Skeleton, shortPath } from '../components/ui'
import { config } from '../config'
import { board, groundState, TARGETS, type Target } from '../lib/grounds'
import { adena, call, connect, realmReason } from '../lib/wallet'

export default function Grounds() {
  const { target } = useParams() as { target?: string }
  if (!target) return <Overview />
  const t = TARGETS.find((x) => x.id === target.toLowerCase())
  return t ? (
    <Ground t={t} />
  ) : (
    <Page>
      <EmptyState title={`No Training Ground called ${target}.`}>
        <Link className="link" to="/grounds">
          All Training Grounds
        </Link>
      </EmptyState>
    </Page>
  )
}

function useGround(t: Target) {
  return useQuery({ queryKey: ['ground', t.path], queryFn: ({ signal }) => groundState(t.path, signal), refetchInterval: 30_000 })
}

function NotLive() {
  return (
    <p className="text-sm text-fg-muted">
      Deployed to {config.chainId} and waiting for the testnet’s deploy approval. It opens here as soon as it is enabled.
    </p>
  )
}

function Status({ t }: { t: Target }) {
  const q = useGround(t)
  if (q.isPending) return <Skeleton className="h-5 w-40" />
  if (q.isError) return <span className="text-sm text-fg-muted">Status unavailable.</span>
  if (!q.data.live) return <span className="font-pixel text-xs tracking-wide text-fg-faint">NOT LIVE YET</span>
  return (
    <span className={`font-pixel text-xs tracking-wide ${q.data.broken ? 'text-brass-300' : 'text-fg-muted'}`}>
      {q.data.broken ? 'BROKEN' : 'INTACT'} · {q.data.hunters.length} {q.data.hunters.length === 1 ? 'hunter' : 'hunters'}
    </span>
  )
}

function Overview() {
  const b = useQuery({ queryKey: ['board', config.grounds], queryFn: ({ signal }) => board(signal), refetchInterval: 30_000 })
  return (
    <Page wide>
      <PageHeader eyebrow="Training Grounds" title="Break these on purpose">
        Live realms on {config.chainId} with exactly one bug each, the same bugs Bouncer proves. Exploit one, then claim from the address that did it to join the
        hunters board. Each ground keeps a private record of what really arrived, so only a real exploit can claim.
      </PageHeader>
      <ul className="grid grid-cols-1 gap-5 md:grid-cols-2">
        {TARGETS.map((t) => (
          <li key={t.id}>
            <Link to={`/grounds/${t.id}`} className="card group block h-full p-6 hover:border-brass-500">
              <div className="flex items-center justify-between">
                <span className="font-pixel text-sm tracking-[0.3em] text-brass-400">TARGET {t.rule}</span>
                <Status t={t} />
              </div>
              <h2 className="mt-4 font-pixel text-3xl text-fg group-hover:text-brass-300">{t.name}</h2>
              <p className="mt-3 text-fg-muted">{t.objective}</p>
              <p className="mt-4 font-mono text-xs text-fg-faint">{shortPath(t.path)}</p>
            </Link>
          </li>
        ))}
      </ul>

      <section className="mt-16" aria-labelledby="board-h">
        <h2 id="board-h" className="text-xl font-semibold text-fg">
          Hunters board
        </h2>
        <div className="mt-4">
          {b.isPending ? (
            <Skeleton className="h-16" />
          ) : b.isError ? (
            <ErrorState title="Could not read the hunters board." error={b.error} retry={() => b.refetch()} />
          ) : b.data === null ? (
            <EmptyState title="The board opens with the grounds.">
              <NotLive />
            </EmptyState>
          ) : b.data.length === 0 ? (
            <EmptyState title="Nobody has broken a ground yet.">The first claim goes at the top, for good.</EmptyState>
          ) : (
            <ol className="space-y-2">
              {b.data.map((e, i) => (
                <li key={`${e.hunter}-${e.ground}`} className="card flex flex-wrap items-center gap-x-4 gap-y-1 px-4 py-3 text-sm">
                  <span className="w-8 font-pixel text-brass-400">{i + 1}</span>
                  <code className="min-w-0 truncate font-mono text-fg">{e.hunter}</code>
                  <span className="font-pixel text-xs text-fg-muted">{e.ground}</span>
                  <span className="ml-auto text-xs text-fg-faint">block {e.height.toLocaleString('en-US')}</span>
                </li>
              ))}
            </ol>
          )}
        </div>
      </section>
    </Page>
  )
}

function Ground({ t }: { t: Target }) {
  const q = useGround(t)
  const [shown, setShown] = useState(0)
  const live = q.data?.live === true
  return (
    <Page>
      <nav className="mb-6 text-sm">
        <Link className="text-fg-muted hover:text-fg" to="/grounds">
          ← All Training Grounds
        </Link>
      </nav>
      <header className="card relative overflow-hidden p-8">
        <div aria-hidden className="pixel-grid absolute inset-0 opacity-60" />
        <div className="relative">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <span className="font-pixel text-sm tracking-[0.3em] text-brass-400">TARGET {t.rule}</span>
            <Status t={t} />
          </div>
          <h1 className="mt-4 font-pixel text-4xl text-fg sm:text-5xl">{t.name}</h1>
          <p className="mt-4 max-w-2xl text-lg text-fg">{t.objective}</p>
          <p className="mt-3 text-sm text-fg-muted">
            The bug:{' '}
            <Link className="link" to={`/wanted/${t.rule}`}>
              Wanted poster {t.rule}
            </Link>{' '}
            · The realm:{' '}
            <a className="link font-mono text-[13px]" href={`${config.gnoweb}${t.path.replace(/^gno\.land/, '')}`}>
              {shortPath(t.path)}
            </a>
          </p>
        </div>
      </header>

      {q.data && !q.data.live && (
        <div className="card mt-6 p-5">
          <NotLive />
        </div>
      )}

      <section className="mt-10 grid grid-cols-1 gap-6 md:grid-cols-2" aria-label="Rules and hints">
        <div className="card p-6">
          <h2 className="font-semibold text-fg">House rules</h2>
          <ul className="mt-3 list-disc space-y-2 pl-5 text-sm text-fg-muted">
            <li>Testnet only. Anything you send to the ground stays there: there is no withdrawal.</li>
            <li>Claim from the same address that broke it. One claim per address.</li>
            <li>The ground checks its private record, so honest deposits never count.</li>
          </ul>
        </div>
        <div className="card p-6">
          <h2 className="font-semibold text-fg">Hints</h2>
          <ol className="mt-3 space-y-3 text-sm">
            {t.hints.slice(0, shown).map((h, i) => (
              <li key={i} className="flex gap-3">
                <span className="font-pixel text-brass-400">{i + 1}</span>
                <span className="text-fg">{h}</span>
              </li>
            ))}
          </ol>
          {shown < t.hints.length && (
            <button type="button" onClick={() => setShown(shown + 1)} className="mt-4 rounded-md border border-ink-600 px-3 py-1.5 text-sm text-fg-muted hover:border-brass-500 hover:text-fg">
              {shown === 0 ? 'Show a hint' : 'Another hint'} ({t.hints.length - shown} left)
            </button>
          )}
        </div>
      </section>

      <Claim t={t} live={live} onClaimed={() => q.refetch()} />

      <section className="mt-12" aria-labelledby="hunters-h">
        <h2 id="hunters-h" className="text-xl font-semibold text-fg">
          Hunters
        </h2>
        <div className="mt-4">
          {q.isPending ? (
            <Skeleton className="h-16" />
          ) : q.isError ? (
            <ErrorState title="Could not read the ground." error={q.error} retry={() => q.refetch()} />
          ) : !q.data.live ? (
            <EmptyState title="Not live yet." />
          ) : q.data.hunters.length === 0 ? (
            <EmptyState title="Unbroken so far.">Be the first.</EmptyState>
          ) : (
            <ol className="space-y-2">
              {q.data.hunters.map((h, i) => (
                <li key={h.addr} className="card flex flex-wrap items-center gap-x-4 gap-y-1 px-4 py-3 text-sm">
                  <span className="w-8 font-pixel text-brass-400">{i + 1}</span>
                  <code className="min-w-0 truncate font-mono text-fg">{h.addr}</code>
                  <span className="text-xs text-fg-muted">
                    credited {h.credited.toLocaleString('en-US')} · {t.paidLabel} {h.paid.toLocaleString('en-US')} ugnot
                  </span>
                  <span className="ml-auto text-xs text-fg-faint">block {h.height.toLocaleString('en-US')}</span>
                </li>
              ))}
            </ol>
          )}
        </div>
      </section>
    </Page>
  )
}

function Claim({ t, live, onClaimed }: { t: Target; live: boolean; onClaimed: () => void }) {
  const [state, setState] = useState<{ kind: 'idle' | 'busy' | 'done' | 'error'; msg?: string }>({ kind: 'idle' })
  const cmd = `gnokey maketx call -pkgpath ${t.path} -func Claim \\\n  -gas-fee 1000000ugnot -gas-wanted 5000000 \\\n  -broadcast -chainid ${config.chainId} -remote ${config.rpc} <your-key>`
  async function claim() {
    try {
      setState({ kind: 'busy', msg: 'Confirm in Adena…' })
      const addr = await connect()
      await call(addr, 'Claim', [], '', t.path)
      setState({ kind: 'done', msg: 'Claimed. You’re on the board.' })
      onClaimed()
    } catch (e) {
      const r = realmReason(e)
      const msg =
        r === 'not broken for your address'
          ? 'The ground isn’t broken for this address yet: claim from the key that ran the exploit.'
          : r === 'already on the hunters board'
            ? 'This address is already on the hunters board.'
            : e instanceof Error
              ? e.message
              : String(e)
      setState({ kind: 'error', msg })
    }
  }
  return (
    <section className="card mt-6 p-6" aria-labelledby="claim-h">
      <h2 id="claim-h" className="font-semibold text-fg">
        Claim
      </h2>
      <p className="mt-2 text-sm text-fg-muted">Broke it? Claim from the same address.</p>
      <div className="mt-4 grid grid-cols-1 gap-4 md:grid-cols-[auto_minmax(0,1fr)] md:items-start">
        <button
          type="button"
          onClick={claim}
          disabled={!live || !adena() || state.kind === 'busy'}
          className="rounded-md bg-brass-400 px-5 py-3 font-medium text-ink-950 hover:bg-brass-300 disabled:cursor-not-allowed disabled:opacity-50"
        >
          {state.kind === 'busy' ? state.msg : 'Claim with Adena'}
        </button>
        <div className="min-w-0">
          <pre className="overflow-x-auto rounded-md border border-ink-700 bg-ink-950 p-3 font-mono text-[12px] leading-5 text-fg-muted">{cmd}</pre>
          <div className="mt-2">
            <CopyButton text={cmd.replace(/\\\n\s*/g, '')} label="Copy command" />
          </div>
        </div>
      </div>
      <div aria-live="polite">
        {state.kind === 'done' && <p className="mt-4 text-sm text-brass-300">✓ {state.msg}</p>}
        {state.kind === 'error' && (
          <p role="alert" className="mt-4 text-sm text-red">
            {state.msg}
          </p>
        )}
      </div>
    </section>
  )
}
