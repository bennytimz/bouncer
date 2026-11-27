import { Link } from 'wouter'
import { Page } from '../components/Layout'
import { PageHeader } from '../components/ui'
import { config } from '../config'
import { DISCLAIMER } from '../lib/score'

const gnoweb = (path: string) => `${config.gnoweb}/${path.replace(/^gno\.land\//, '')}`

export default function About() {
  const deployed: [string, string][] = [
    ['Registry (Passports, Check, Badge)', config.registry],
    ['Training Grounds', config.grounds],
    ['Demo vault with a proven bug', config.demo.vulnerable],
    ['Demo vault, fixed', config.demo.fixed],
    ['Lending desk (calls Check)', config.lending],
  ]
  return (
    <Page>
      <PageHeader eyebrow="About" title="About Bouncer">
        No exploit, no claim. Bouncer checks Gno.land realms against the Gno security guide, proves serious bugs with a working attacker realm, and records the
        verdict on-chain so other realms can check it before they integrate.
      </PageHeader>

      <div className="max-w-3xl space-y-12 leading-relaxed text-fg-muted">
        <section aria-labelledby="why">
          <h2 id="why" className="text-2xl font-semibold text-fg">
            Why it exists
          </h2>
          <p className="mt-4">
            On Gno.land, realms call each other directly, and the security guide lists bug classes that only exist in that model: a getter that leaks a pointer into
            state, a payment check that a <code>maketx run</code> script passes, a callback that runs with the realm’s authority. A scanner that only warns produces
            noise people learn to ignore. So Bouncer only calls a bug PROVEN when its own attacker realm made the bug happen, and it writes the verdict where other
            realms can read it.
          </p>
        </section>

        <section aria-labelledby="hackathon">
          <h2 id="hackathon" className="text-2xl font-semibold text-fg">
            Built for the Gnome Tavern hackathon
          </h2>
          <p className="mt-4">
            Bouncer is an entry in the Gnome Tavern hackathon on DoraHacks. Everything it shows runs on the {config.network} today; nothing is mocked. The scanner,
            prover and scanner bot are open source under Apache 2.0.
          </p>
        </section>

        <section aria-labelledby="independent" className="rounded-lg border border-ink-700 bg-ink-900 p-5">
          <h2 id="independent" className="text-lg font-semibold text-fg">
            Independent project
          </h2>
          <p className="mt-2">
            Bouncer is not affiliated with or endorsed by the Gno.land team. Its rules cite the{' '}
            <a href={config.guide} target="_blank" rel="noreferrer">
              Gno security guide
            </a>
            , written by the Gno core team; the interpretation, the mistakes and the scores are Bouncer’s own.
          </p>
          <p className="mt-3">{DISCLAIMER}</p>
        </section>

        <section aria-labelledby="deployed">
          <h2 id="deployed" className="text-2xl font-semibold text-fg">
            On-chain
          </h2>
          <p className="mt-4">The realms behind this site, readable in gnoweb without this app:</p>
          <ul className="mt-4 divide-y divide-ink-800 rounded-lg border border-ink-700">
            {deployed.map(([label, path]) => (
              <li key={path} className="flex flex-col gap-1 px-4 py-3 sm:flex-row sm:items-baseline sm:justify-between sm:gap-4">
                <span className="text-sm text-fg">{label}</span>
                <a href={gnoweb(path)} target="_blank" rel="noreferrer" className="break-all font-mono text-[13px]">
                  {path.replace(config.namespace, `${config.namespace.slice(0, 6)}…${config.namespace.slice(-4)}`)}
                </a>
              </li>
            ))}
          </ul>
          <p className="mt-3 text-sm">
            Scanner bot: <code className="break-all">{config.bot}</code>
          </p>
        </section>

        <section aria-labelledby="more">
          <h2 id="more" className="text-2xl font-semibold text-fg">
            More
          </h2>
          <ul className="mt-4 list-disc space-y-2 pl-5">
            <li>
              <Link to="/methodology">Methodology</Link>: labels, rules, the score formula and the limits.
            </li>
            <li>
              <Link to="/integrate">Integrate</Link>: <code>Check()</code> in a realm, the badge, the CI gate and the agent skill.
            </li>
            <li>
              <a href={config.repo} target="_blank" rel="noreferrer">
                Source code
              </a>{' '}
              {config.reportsPublic ? '' : '(goes public with the hackathon submission)'}
            </li>
          </ul>
        </section>
      </div>
    </Page>
  )
}
