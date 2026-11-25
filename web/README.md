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
