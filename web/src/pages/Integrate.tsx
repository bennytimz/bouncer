import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { Link } from 'wouter'
import { Code } from '../components/Code'
import { Page } from '../components/Layout'
import { CopyButton, PageHeader, Skeleton, shortPath } from '../components/ui'
import { config } from '../config'
import { parseBadge } from '../lib/badge'
import * as reg from '../lib/registry'
import { pathProblem } from '../lib/pkgpath'

const SECTIONS = [
  ['in-a-realm', 'In a realm'],
  ['policies', 'Policies'],
  ['try', 'Try a policy'],
  ['badge', 'Badge'],
  ['ci', 'CI gate'],
  ['agents', 'Coding agents'],
] as const

export default function Integrate() {
  return (
    <Page wide>
      <PageHeader eyebrow="Integrate" title="Check before you trust">
        Bouncer's verdicts live in a realm, so your realm can ask for them inside its own transaction. Pick a policy, call <code className="font-mono">Check()</code>
        , and refuse what fails.
      </PageHeader>
      <div className="grid grid-cols-1 gap-12 lg:grid-cols-[200px_minmax(0,1fr)]">
        <nav aria-label="On this page" className="hidden lg:block">
          <ul className="sticky top-24 space-y-1 border-l border-ink-700 text-sm">
            {SECTIONS.map(([id, label]) => (
              <li key={id}>
                <a href={`#${id}`} className="-ml-px block border-l border-transparent py-1 pl-4 text-fg-muted hover:border-brass-400 hover:text-fg">
                  {label}
                </a>
              </li>
            ))}
          </ul>
        </nav>
        <div className="min-w-0 space-y-20">
          <InARealm />
          <Policies />
          <TryIt />
          <BadgeMaker />
          <Ci />
          <Agents />
        </div>
      </div>
    </Page>
  )
}

function H({ id, children, sub }: { id: string; children: React.ReactNode; sub?: React.ReactNode }) {
  return (
    <header className="mb-6">
      <h2 id={id} className="scroll-mt-24 text-2xl font-semibold text-fg">
        {children}
      </h2>
      {sub && <p className="mt-2 max-w-3xl text-fg-muted">{sub}</p>}
    </header>
  )
}

const REALM_EXAMPLE = `import bouncer "${config.registry}"

// Integrate accepts a vault only if Bouncer's latest attestation of it
// passes the Standard policy.
func Integrate(cur realm, vault string) {
	if !cur.IsCurrent() {
		panic("invalid realm")
	}
	if !bouncer.Check(vault, bouncer.Standard()) {
		panic(vault + " did not pass Bouncer's Standard policy")
	}
	accepted.Set(vault, runtime.ChainHeight())
}`

function InARealm() {
  return (
    <section aria-labelledby="in-a-realm">
      <H id="in-a-realm" sub="Import the registry and call Check. It is a plain read: no crossing, no gas beyond the lookup, and it always reflects the latest attestation.">
        In a realm
      </H>
      <Code code={REALM_EXAMPLE} title="your_realm.gno" />
      <p className="mt-4 text-sm text-fg-muted">
        This is how the demo lending desk works:{' '}
        <a className="link" href={`${config.gnoweb}${config.lending.replace(/^gno\.land/, '')}`}>
          {shortPath(config.lending)}
        </a>{' '}
        refuses the vault with the proven bug and accepts its fix. Other realms can't build Bouncer's <code className="font-mono">Policy</code> with a struct
        literal; use the constructors below.
      </p>
    </section>
  )
}

function Policies() {
  const rows: [string, string, string][] = [
    ['bouncer.Standard()', 'Score 75 or more, and no PROVEN Critical or High finding.', 'Most integrations.'],
    ['bouncer.Strict()', 'Score 90 or more, no PROVEN finding of any severity, every dependency verified, no open disputes.', 'Anything that holds funds.'],
    [
      `bouncer.Custom(n).WithProvenMedium()\n  .WithVerifiedDeps().${config.disputeOption}()`,
      'Score n or more and no PROVEN findings; loosen or tighten it with the With options.',
      'Your own threshold.',
    ],
  ]
  return (
    <section aria-labelledby="policies">
      <H id="policies" sub="No policy accepts a red verdict: a PROVEN Critical or High finding fails every policy, and there is no option to allow it.">
        Policies
      </H>
      <div className="overflow-hidden rounded-[10px] border border-ink-700">
        <table className="w-full text-left text-sm">
          <thead className="hidden bg-ink-900 text-xs text-fg-muted sm:table-header-group">
            <tr>
              <th scope="col" className="px-4 py-3 font-medium">Policy</th>
              <th scope="col" className="px-4 py-3 font-medium">Passes when</th>
              <th scope="col" className="hidden px-4 py-3 font-medium md:table-cell">For</th>
            </tr>
          </thead>
          <tbody>
            {rows.map(([p, when, use]) => (
              <tr key={p} className="block border-ink-700 align-top first:border-t-0 sm:table-row sm:border-t [&+tr]:border-t">
                <td className="block px-4 pt-3 sm:table-cell sm:py-3">
                  <code className="whitespace-pre-wrap break-all font-mono text-[13px] text-brass-300 sm:whitespace-pre sm:break-normal">{p}</code>
                </td>
                <td className="block px-4 pb-3 pt-1.5 text-fg sm:table-cell sm:py-3">{when}</td>
                <td className="hidden px-4 py-3 text-fg-muted md:table-cell">{use}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  )
}

type Builder = { kind: 'Standard' | 'Strict' | 'Custom'; min: number; medium: boolean; deps: boolean; disputes: boolean }

function policyExpr(b: Builder): string {
  if (b.kind !== 'Custom') return `${b.kind}()`
  let e = `Custom(${Math.max(0, Math.min(100, Math.round(b.min)))})`
  if (b.medium) e += '.WithProvenMedium()'
  if (b.deps) e += '.WithVerifiedDeps()'
  if (b.disputes) e += `.${config.disputeOption}()`
  return e
}

function TryIt() {
  const [path, setPath] = useState<string>(config.demo.vulnerable)
  const [b, setB] = useState<Builder>({ kind: 'Standard', min: 75, medium: false, deps: false, disputes: false })
  const trimmed = path.trim()
  const problem = pathProblem(trimmed)
  const expr = policyExpr(b)
  const ready = trimmed !== '' && !problem
  const q = useQuery({
    queryKey: ['try-check', config.registry, trimmed, expr],
    queryFn: async ({ signal }) => {
      const [ok, sc] = await Promise.all([reg.check(trimmed, expr, signal), reg.score(trimmed, signal)])
      return { ok, score: sc }
    },
    enabled: ready,
  })
  const call = `bouncer.Check(${JSON.stringify(trimmed || '<pkgpath>')}, bouncer.${expr})`
  return (
    <section aria-labelledby="try">
      <H id="try" sub={`Build a policy and run it against any package, live on ${config.chainId}: the same Check() a realm would call.`}>
        Try a policy
      </H>
      <div className="card grid grid-cols-1 gap-6 p-6 md:grid-cols-2">
        <div className="space-y-5">
          <label className="block">
            <span className="text-sm font-medium text-fg">Package</span>
            <input
              value={path}
              onChange={(e) => setPath(e.target.value)}
              spellCheck={false}
              className="mt-2 w-full rounded-md border border-ink-600 bg-ink-950 px-3 py-2 font-mono text-sm text-fg focus:border-brass-500 focus:outline-none"
            />
            {problem && <span className="mt-1 block text-sm text-red">{problem}</span>}
          </label>
          <div className="flex flex-wrap gap-2 text-xs">
            {[config.demo.vulnerable, config.demo.fixed, config.registry].map((p) => (
              <button key={p} type="button" onClick={() => setPath(p)} className="rounded border border-ink-600 px-2 py-1 font-mono text-fg-muted hover:border-brass-500 hover:text-fg">
                {p.split('/').slice(-2).join('/')}
              </button>
            ))}
          </div>
          <fieldset>
            <legend className="text-sm font-medium text-fg">Policy</legend>
            <div className="mt-2 inline-flex rounded-md border border-ink-600 p-0.5" role="radiogroup">
              {(['Standard', 'Strict', 'Custom'] as const).map((k) => (
                <button
                  key={k}
                  type="button"
                  role="radio"
                  aria-checked={b.kind === k}
                  onClick={() => setB({ ...b, kind: k })}
                  className={`rounded px-3 py-1.5 text-sm ${b.kind === k ? 'bg-brass-400 text-ink-950' : 'text-fg-muted hover:text-fg'}`}
                >
                  {k}
                </button>
              ))}
            </div>
          </fieldset>
          {b.kind === 'Custom' && (
            <div className="space-y-3 text-sm">
              <label className="flex items-center gap-3">
                <span className="w-24 text-fg-muted">Min score</span>
                <input type="range" min={0} max={100} step={5} value={b.min} onChange={(e) => setB({ ...b, min: Number(e.target.value) })} className="flex-1 accent-brass-400" />
                <span className="w-8 text-right font-mono text-fg">{b.min}</span>
              </label>
              {(
                [
                  ['medium', 'Allow PROVEN Medium findings'],
                  ['deps', 'Require every dependency verified'],
                  ['disputes', 'Tolerate open disputes'],
                ] as const
              ).map(([k, label]) => (
                <label key={k} className="flex items-center gap-2 text-fg">
                  <input type="checkbox" checked={b[k]} onChange={(e) => setB({ ...b, [k]: e.target.checked })} className="size-4 accent-brass-400" />
                  {label}
                </label>
              ))}
            </div>
          )}
        </div>
        <div className="flex min-w-0 flex-col">
          <pre className="overflow-x-auto rounded-md border border-ink-700 bg-ink-950 p-4 font-mono text-[13px] text-fg">{call}</pre>
          <div className="mt-4 flex flex-1 items-center justify-center rounded-md border border-ink-700 bg-ink-950 p-6" aria-live="polite">
            {!ready ? (
              <span className="text-sm text-fg-muted">Enter a package path.</span>
            ) : q.isPending ? (
              <Skeleton className="h-12 w-48" />
            ) : q.isError ? (
              <span className="text-sm text-orange">The chain didn't answer. Try again.</span>
            ) : (
              <div className="text-center">
                <div className={`font-pixel text-4xl ${q.data.ok ? 'text-green' : 'text-red'}`}>{q.data.ok ? 'true ✓' : 'false ✕'}</div>
                <p className="mt-2 text-sm text-fg-muted">
                  {q.data.score === null ? (
                    'No attestation for this package: every policy refuses it.'
                  ) : (
                    <>
                      Latest score {q.data.score}.{' '}
                      <Link className="link" to={`/p/${trimmed}`}>
                        Passport
                      </Link>
                    </>
                  )}
                </p>
              </div>
            )}
          </div>
        </div>
      </div>
    </section>
  )
}

function BadgeMaker() {
  const [path, setPath] = useState<string>(config.demo.fixed)
  const trimmed = path.trim()
  const ok = trimmed !== '' && !pathProblem(trimmed)
  const q = useQuery({ queryKey: ['badge', config.registry, trimmed], queryFn: ({ signal }) => reg.badge(trimmed, signal), enabled: ok })
  const img = q.data ? parseBadge(q.data) : null
  const line = `out += bouncer.Badge(${JSON.stringify(trimmed)})`
  return (
    <section aria-labelledby="badge">
      <H id="badge" sub="A live SVG badge for your realm's Render page. It is built on-chain from the latest attestation, so it updates with every scan.">
        Badge
      </H>
      <div className="card grid grid-cols-1 gap-6 p-6 md:grid-cols-2 md:items-center">
        <div>
          <label className="block">
            <span className="text-sm font-medium text-fg">Package</span>
            <input
              value={path}
              onChange={(e) => setPath(e.target.value)}
              spellCheck={false}
              className="mt-2 w-full rounded-md border border-ink-600 bg-ink-950 px-3 py-2 font-mono text-sm text-fg focus:border-brass-500 focus:outline-none"
            />
          </label>
          <div className="mt-4 flex min-h-16 items-center rounded-md border border-ink-700 bg-ink-950 px-5 py-4">
            {!ok ? <span className="text-sm text-fg-muted">Enter a package path.</span> : q.isPending ? <Skeleton className="h-5 w-40" /> : img ? <img src={img.src} alt={img.alt} /> : <span className="text-sm text-fg-muted">No badge: not attested yet.</span>}
          </div>
        </div>
        <div className="min-w-0">
          <p className="text-sm text-fg-muted">In your realm's Render:</p>
          <pre className="mt-2 overflow-x-auto rounded-md border border-ink-700 bg-ink-950 p-4 font-mono text-[13px] text-fg">{line}</pre>
          <div className="mt-3 flex items-center gap-3">
            <CopyButton text={line} label="Copy" />
            <span className="text-xs text-fg-faint">Import {shortPath(config.registry)} as bouncer.</span>
          </div>
        </div>
      </div>
    </section>
  )
}

const WORKFLOW = `name: bouncer
on: [push, pull_request]
jobs:
  gate:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      security-events: write # findings in GitHub code scanning
    steps:
      - uses: actions/checkout@v4
      - uses: bennytimz/bouncer/.github/actions/bouncer@main
        with:
          paths: r/myrealm
          policy: standard   # standard | strict | custom
          prove: true        # run the generated exploits
          deps: true         # check dependency trust on ${config.chainId}
          upload-sarif: true # SARIF 2.1.0 to code scanning (default)`

function Ci() {
  return (
    <section aria-labelledby="ci">
      <H id="ci" sub="Run the same scan, proofs and score in your own CI before you deploy. The job fails if the policy fails, its summary shows the exploit and the evidence, and the findings land in GitHub code scanning as SARIF.">
        CI gate
      </H>
      <Code code={WORKFLOW} lang="text" title=".github/workflows/bouncer.yml" />
      <p className="mt-4 text-sm text-fg-muted">
        Or locally: <code className="font-mono text-fg">bouncer gate -policy standard ./r/myrealm</code> exits 0 on pass, 1 on fail, 2 on error.{' '}
        <code className="font-mono text-fg">bouncer scan</code> and <code className="font-mono text-fg">bouncer prove</code> run the steps on their own;{' '}
        <code className="font-mono text-fg">bouncer scan -format sarif</code> writes SARIF 2.1.0 for any code scanning tool.
      </p>
      <p className="mt-3 text-sm text-fg-muted">
        A finding you mean to keep? Say why on its line: <code className="font-mono text-fg">//bouncer:ignore B13 shows the visitor their own text</code>. It
        stays in the report, the score and the Passport, marked “suppressed by author”, and code scanning files it as suppressed. It is never hidden and never
        counted as resolved.
      </p>
    </section>
  )
}

const MCP_ADD = `claude mcp add bouncer \\
  -- bouncer mcp`

function Agents() {
  const evalExpr = `Check("${config.demo.fixed}", Standard())`
  return (
    <section aria-labelledby="agents">
      <H id="agents" sub="Coding agents get the same deterministic findings and PROVEN exploits as the CLI, and can check a realm before they wire it in.">
        Coding agents
      </H>
      <div className="grid grid-cols-1 gap-4 md:grid-cols-3">
        <div className="card min-w-0 p-5">
          <h3 className="font-semibold text-fg">MCP server</h3>
          <p className="mt-2 text-sm text-fg-muted">
            <code className="font-mono">bouncer mcp</code> speaks the Model Context Protocol on stdio. Tools: <code className="font-mono">scan</code>,{' '}
            <code className="font-mono">prove</code>, <code className="font-mono">check</code> (asks the live registry) and{' '}
            <code className="font-mono">rules</code>.
          </p>
          <pre className="mt-2 overflow-x-auto rounded-md border border-ink-700 bg-ink-950 p-3 font-mono text-[12px] text-fg">{MCP_ADD}</pre>
        </div>
        <div className="card p-5">
          <h3 className="font-semibold text-fg">The skill</h3>
          <p className="mt-2 text-sm text-fg-muted">
            <code className="font-mono">skills/bouncer/SKILL.md</code> in the repository, for Claude Code, Codex, Gemini and other agents that load skills.
          </p>
        </div>
        <div className="card min-w-0 p-5">
          <h3 className="font-semibold text-fg">With gnomcp</h3>
          <p className="mt-2 text-sm text-fg-muted">
            <code className="font-mono">gno_eval</code> on {shortPath(config.registry)}:
          </p>
          <pre className="mt-2 whitespace-pre-wrap break-all rounded-md border border-ink-700 bg-ink-950 p-3 font-mono text-[12px] text-fg">{evalExpr}</pre>
        </div>
      </div>
    </section>
  )
}
