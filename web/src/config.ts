// Everything network-specific lives here. Switching the app to another
// registry deploy is one line: `registry`.

const NS = 'g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj'

export const config = {
  network: 'onyx-1 testnet',
  chainId: 'onyx-1',
  rpc: 'https://rpc.onyx.testnets.gno.land:443',
  indexer: 'https://indexer.onyx.testnets.gno.land/graphql/query',
  gnoweb: 'https://latest.testnets.gno.land',

  namespace: NS,
  registry: `gno.land/r/${NS}/bouncer/v2`,
  grounds: `gno.land/r/${NS}/bouncer/grounds`,
  lending: `gno.land/r/${NS}/lending/v1`,
  bot: 'g1ed4syrr7g54yks8lv36ayluwt56c4ds6rv59m6',

  // Name of the policy option that tolerates disputes: bouncer/v2 has
  // WithOpenDisputes; v3 renames it WithDisputed.
  disputeOption: 'WithOpenDisputes',

  // The demo story: a vault with a proven bug, and its fix.
  demo: {
    vulnerable: `gno.land/r/${NS}/vault/v1`,
    fixed: `gno.land/r/${NS}/vault/v2`,
  },

  // Mainnet census totals (docs/census.md). The registry stores the census
  // from bouncer/v3 on (LatestCensus); until then the app shows these.
  census: {
    network: 'gnoland-1',
    realms: 55,
    files: 343,
    findings: 0,
    firstRunWarnings: 8,
    windowDays: 30,
    date: '2026-11-25',
  },

  // Full JSON reports. The repo is private until Dec 16, so fetching them
  // fails until then; the app says "report not public yet".
  reportsPublic: false,
  repo: 'https://github.com/bennytimz/bouncer',
  guide: 'https://docs.gno.land/resources/gno-security-guide',
} as const

export type Config = typeof config
