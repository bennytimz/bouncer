// Everything network-specific lives here. Switching the app to another
// registry deploy is one line: `registry`.

const NS = 'g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj'

export const config = {
  network: 'onyx-1 testnet',
  chainId: 'onyx-1',
  rpc: 'https://rpc.onyx.testnets.gno.land:443',
  indexer: 'https://indexer.onyx.testnets.gno.land/graphql/query',
  gnoweb: 'https://latest.testnets.gno.land',
  site: 'https://bouncer-scan.vercel.app',

  namespace: NS,
  registry: `gno.land/r/${NS}/bouncer/v3`,
  grounds: `gno.land/r/${NS}/bouncer/grounds`,
  lending: `gno.land/r/${NS}/lending/v2`,
  bot: 'g1ed4syrr7g54yks8lv36ayluwt56c4ds6rv59m6',

  // Name of the policy option that tolerates disputes: bouncer/v2 has
  // WithOpenDisputes; v3 renames it WithDisputed.
  disputeOption: 'WithDisputed',

  // The demo story: a vault with a proven bug, and its fix.
  demo: {
    vulnerable: `gno.land/r/${NS}/vault/v1`,
    fixed: `gno.land/r/${NS}/vault/v2`,
  },

  // Mainnet census totals (docs/census.md). The registry stores the census
  // from bouncer/v3 on (LatestCensus); until then the app shows these.
  census: {
    network: 'gnoland-1',
    rulesetHash: 'e897a8b68d66',
    fromHeight: 1139719,
    toHeight: 1876537,
    from: '2026-10-28',
    date: '2026-11-28',
    windowDays: 30,
    ranked: 100,
    active: 55,
    realms: 55,
    files: 332,
    findings: 1,
    withFindings: 1,
    meanScore: 99.9,
    calls: 44791,
    grades: [55, 0, 0, 0, 0],
    // Realms by number of .gno files scanned (coarse buckets, no names).
    sizes: [
      ['1', 18],
      ['2–5', 12],
      ['6–10', 19],
      ['11–20', 4],
      ['21+', 2],
    ] as [string, number][],
    // First run: every finding was read by hand; all were false alarms.
    firstRun: { realms: 54, files: 342, flagged: 5, findings: 8, byRule: [['B03', 7], ['B05', 1]] as [string, number][] },
  },

  // Full JSON reports. The repo is private until Dec 16, so fetching them
  // fails until then; the app says "report not public yet".
  reportsPublic: false,
  repo: 'https://github.com/bennytimz/bouncer',
  guide: 'https://docs.gno.land/resources/gno-security-guide',
} as const

export type Config = typeof config
