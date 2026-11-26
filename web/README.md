# bouncer-scan: the Bouncer web app

A thin client over the live registry realm. Everything stays on-chain:
reads go to the onyx RPC (`vm/qeval`, `vm/qrender`) and the tx-indexer,
writes go through the Adena wallet. Network, registry path and RPC live in
`src/config.ts` (switching registry deploys is one line).

```
npm install
npm run dev          # local dev server
npm test             # unit tests (qeval parser, registry mapping, formula)
npm run test:live    # the same reads against the live onyx-1 registry
npm run build        # static build in dist/
npm run e2e          # Playwright against the production build + live chain
npm run shots        # screenshots of every page, desktop and phone
```

Deploys to Vercel as a prebuilt static folder (`dist/`, which carries
`vercel.json` for SPA routes and security headers); no source is uploaded.

## Performance

Lighthouse 90+ (mobile preset) on the landing page and a Passport:

- React's API on **Preact** (`preact/compat`, aliased in `vite.config.ts`)
  and **wouter** for routing: the main bundle is about 41 KB gzipped.
- `npm run build` first runs `npm run snapshot` (`scripts/snapshot.ts`), which
  reads the registry and writes `src/snapshot/data.json` (gitignored). The
  app seeds its query cache with it, dated when it was taken, so the first
  screen paints immediately and every query still refetches from the chain.
  If the RPC is down at build time the snapshot is empty and pages load live.
- Below-the-fold sections use `content-visibility: auto` (`.defer`); code is
  highlighted only near the screen and when the main thread is idle.
- First-screen fonts are preloaded (a small plugin in `vite.config.ts`), and
  `<main>` is at least one screen tall, so nothing shifts while pages load.

`bash scripts/lighthouse.sh <url>...` runs Lighthouse three times per URL and
prints the median (`PRESET=desktop` for desktop). Results vary a lot on a
busy machine: read the median, not single runs.
