// Link previews. Crawlers don't run JavaScript, so after `vite build` this
// writes one HTML file per shareable route (a copy of index.html with its own
// title, description and og:image) and renders each route's 1200×630 card
// with Playwright. Vercel serves dist/census.html at /census (cleanUrls); the
// app itself is unchanged, every route still boots the same bundle.
//
// Passports get a card with their score, grade and verdict from the build
// snapshot (dated on the card; the page itself is always live).
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { dirname } from 'node:path'
import { chromium } from '@playwright/test'
import { markRects } from '../src/components/PixelMark'
import { config } from '../src/config'
import { RULE_META } from '../src/lib/rules'

const dist = new URL('../dist/', import.meta.url)
const SITE = config.site

interface Card {
  route: string // '/', '/census', '/p/gno.land/...'
  title: string // <title> and og:title
  description: string
  heading: string // big text on the card
  sub: string
  eyebrow: string
  score?: { score: number; grade: string; verdict: string }
}

const VERDICT: Record<string, { text: string; color: string }> = {
  'not-recommended': { text: 'Not recommended for integration', color: '#ff5d5d' },
  review: { text: 'Review before integration', color: '#ff8f3f' },
  clear: { text: 'No known Critical or High issues', color: '#46d18f' },
}

const cards: Card[] = [
  {
    route: '/',
    title: 'Bouncer · No exploit, no claim.',
    description: 'Security checks for Gno.land realms, with proof. Every PROVEN finding comes with a working exploit, and the verdict lives on-chain.',
    eyebrow: 'Security checks for Gno.land realms',
    heading: 'No exploit, no claim.',
    sub: 'Bouncer scans realms against the Gno security guide, proves serious bugs with a working attacker realm, and records the verdict on-chain.',
  },
  {
    route: '/explore',
    title: 'Explore Passports · Bouncer',
    description: 'Every package Bouncer has attested on-chain, with its score, grade and verdict.',
    eyebrow: 'Explore',
    heading: 'Security Passports',
    sub: 'Every package Bouncer has attested on-chain: score, grade, verdict and proof.',
  },
  {
    route: '/request',
    title: 'Request a scan · Bouncer',
    description: 'Ask Bouncer to scan a realm. The request goes on-chain and the scanner bot picks it up.',
    eyebrow: 'Request a scan',
    heading: 'Get your realm checked',
    sub: 'One on-chain request. The bot scans, tries to exploit what it finds, and attests the result.',
  },
  {
    route: '/wanted',
    title: 'Wanted: the bug classes · Bouncer',
    description: 'The bug classes Bouncer hunts, each with the vulnerable code, the fix and why it works.',
    eyebrow: 'Wanted',
    heading: 'The bug classes Bouncer hunts',
    sub: 'Leaky getters, trusting payment guards, borrowed authority: the code, the fix, and why it works.',
  },
  {
    route: '/grounds',
    title: 'Training Grounds · Bouncer',
    description: 'Live practice realms with one real bug each. Break one, claim it, get on the hunters board.',
    eyebrow: 'Training Grounds',
    heading: 'Break it yourself',
    sub: 'Live realms on the testnet with one real bug each. Exploit one and claim it from the address that broke it.',
  },
  {
    route: '/census',
    title: 'Mainnet census · Bouncer',
    description: `Bouncer scanned the ${config.census.realms} most active realms on Gno.land mainnet. Totals only, no realm named.`,
    eyebrow: 'Census',
    heading: `${config.census.realms} mainnet realms, in aggregate`,
    sub: `${config.census.files} files read. ${config.census.firstRun.findings} first-run warnings, each checked by hand. Totals only: no realm is named.`,
  },
  {
    route: '/integrate',
    title: 'Integrate · Bouncer',
    description: 'Refuse risky packages on-chain with Check(), add a live badge, gate CI, or give your agent the skill.',
    eyebrow: 'Integrate',
    heading: 'Check before you integrate',
    sub: 'bouncer.Check(pkg, bouncer.Standard()) in your realm, a live badge, a CI gate and an agent skill.',
  },
  {
    route: '/methodology',
    title: 'Methodology · Bouncer',
    description: 'Labels, rules, the public score formula, how proofs run and what Bouncer does not claim.',
    eyebrow: 'Methodology',
    heading: 'How Bouncer decides',
    sub: 'Fixed rules, a public formula, and exploits that either land or don’t.',
  },
  {
    route: '/about',
    title: 'About · Bouncer',
    description: 'Bouncer is an independent entry in the Gnome Tavern hackathon. Not affiliated with the Gno.land team.',
    eyebrow: 'About',
    heading: 'About Bouncer',
    sub: 'An independent entry in the Gnome Tavern hackathon. Everything runs on the onyx-1 testnet today.',
  },
]

for (const r of RULE_META) {
  cards.push({
    route: `/wanted/${r.id.toLowerCase()}`,
    title: `Wanted: ${r.id}, ${r.title} · Bouncer`,
    description: r.catches,
    eyebrow: `Wanted · ${r.id} · ${r.severity}`,
    heading: r.title,
    sub: r.catches,
  })
}

// Passports from the build snapshot.
interface Pkg {
  path: string
  latest: { score: number; grade: string; verdict: string; findings?: { rule: string; label: string }[] }
}
const snap = JSON.parse(readFileSync(new URL('../src/snapshot/data.json', import.meta.url), 'utf8')) as { at: number; entries: [unknown[], unknown][] }
const pkgs = (snap.entries?.find(([k]) => k[0] === 'packages')?.[1] as Pkg[] | undefined) ?? []
const asOf = new Date(snap.at || Date.now()).toISOString().slice(0, 10)
const short = (p: string) => p.replace(/\/(g1[0-9a-z]{38})(?=\/|$)/, (_, a: string) => `/${a.slice(0, 6)}…${a.slice(-4)}`)
for (const p of pkgs) {
  const l = p.latest
  const proven = (l.findings ?? []).filter((f) => f.label === 'PROVEN').map((f) => f.rule)
  const v = VERDICT[l.verdict] ?? VERDICT.clear
  cards.push({
    route: `/p/${p.path}`,
    title: `${short(p.path)}: ${l.score} / ${l.grade} · Bouncer Passport`,
    description: `${v.text}. Score ${l.score}, grade ${l.grade}${proven.length ? `; ${proven.join(', ')} PROVEN with a working exploit` : ''}. Live on-chain Passport.`,
    eyebrow: 'Security Passport',
    heading: short(p.path),
    sub: proven.length ? `${proven.join(', ')} PROVEN with a working exploit. Do not integrate.` : 'No findings with Bouncer’s current rules.',
    score: { score: l.score, grade: l.grade, verdict: l.verdict },
  })
}

// --- card rendering ---

const font = (rel: string) => `data:font/woff2;base64,${readFileSync(new URL(rel, import.meta.url)).toString('base64')}`
const FONTS = `
@font-face { font-family: Plex; font-weight: 400; src: url(${font('../node_modules/@fontsource/ibm-plex-sans/files/ibm-plex-sans-latin-400-normal.woff2')}); }
@font-face { font-family: Plex; font-weight: 600; src: url(${font('../node_modules/@fontsource/ibm-plex-sans/files/ibm-plex-sans-latin-600-normal.woff2')}); }
@font-face { font-family: Pixel; src: url(${font('../src/assets/fonts/DepartureMono-Regular.woff2')}); }
`
const mark = `<svg width="56" height="56" viewBox="0 0 16 16" shape-rendering="crispEdges">${markRects()
  .map((r) => `<rect x="${r.x}" y="${r.y}" width="${r.w}" height="1" fill="${r.c}"/>`)
  .join('')}</svg>`
const esc = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;')

function cardHTML(c: Card): string {
  const v = c.score ? (VERDICT[c.score.verdict] ?? VERDICT.clear) : null
  const long = c.heading.length > 34
  return `<!doctype html><html><head><style>${FONTS}
  * { margin: 0; box-sizing: border-box; }
  body { width: 1200px; height: 630px; background: #0e0d0b; color: #ede7d9; font-family: Plex, sans-serif; overflow: hidden; position: relative; }
  .grid { position: absolute; inset: 0; background-image: linear-gradient(to right, #2f2a2088 1px, transparent 1px), linear-gradient(to bottom, #2f2a2088 1px, transparent 1px); background-size: 48px 48px; mask-image: radial-gradient(80% 90% at 75% 20%, #000 0%, transparent 75%); }
  .glow { position: absolute; inset: 0; background: radial-gradient(55% 60% at 82% 15%, #d9b26226, transparent 70%); }
  .wrap { position: absolute; inset: 64px 72px; display: flex; flex-direction: column; }
  .brand { display: flex; align-items: center; gap: 18px; font-family: Pixel; font-size: 30px; letter-spacing: 0.14em; color: #ecd29a; }
  .eyebrow { margin-top: 56px; font-family: Pixel; font-size: 22px; letter-spacing: 0.12em; text-transform: uppercase; color: #a39c8b; }
  h1 { margin-top: 18px; font-weight: 600; font-size: ${long ? 54 : 72}px; line-height: 1.08; letter-spacing: -0.02em; max-width: ${c.score ? 760 : 1000}px; overflow-wrap: anywhere; }
  .sub { margin-top: 24px; font-size: 28px; line-height: 1.4; color: #a39c8b; max-width: ${c.score ? 740 : 960}px; }
  .foot { margin-top: auto; display: flex; justify-content: space-between; font-family: Pixel; font-size: 20px; letter-spacing: 0.08em; color: #958e7c; }
  .score { position: absolute; right: 72px; top: 150px; width: 300px; border: 2px solid ${v?.color ?? '#403a2d'}; border-radius: 14px; background: #17150f; padding: 28px; text-align: center; }
  .score .n { font-family: Pixel; font-size: 120px; line-height: 1; }
  .score .g { margin-top: 6px; font-family: Pixel; font-size: 32px; color: #a39c8b; }
  .score .v { margin-top: 20px; font-size: 22px; line-height: 1.3; color: ${v?.color}; font-weight: 600; }
  </style></head><body><div class="grid"></div><div class="glow"></div>
  <div class="wrap">
    <div class="brand">${mark}BOUNCER</div>
    <div class="eyebrow">${esc(c.eyebrow)}</div>
    <h1>${esc(c.heading)}</h1>
    <div class="sub">${esc(c.sub)}</div>
    <div class="foot"><span>${esc(SITE.replace(/^https:\/\//, ''))}</span><span>${c.score ? `as of ${asOf} · ` : ''}${esc(config.network)}</span></div>
  </div>
  ${
    c.score && v
      ? `<div class="score"><div class="n">${c.score.score}</div><div class="g">GRADE ${esc(c.score.grade)}</div><div class="v">${esc(v.text)}</div></div>`
      : ''
  }
  </body></html>`
}

// --- per-route HTML ---

const slug = (route: string) => (route === '/' ? 'default' : route.slice(1).replace(/[^a-zA-Z0-9._-]+/g, '_'))
const base = readFileSync(new URL('index.html', dist), 'utf8')

function routeHTML(c: Card): string {
  const img = `${SITE}/og/${slug(c.route)}.png`
  const url = `${SITE}${c.route === '/' ? '/' : encodeURI(c.route)}`
  const set = (html: string, re: RegExp, tag: string) => (re.test(html) ? html.replace(re, tag) : html.replace('</head>', `    ${tag}\n  </head>`))
  let h = base
  h = h.replace(/<title>[^<]*<\/title>/, `<title>${esc(c.title)}</title>`)
  h = set(h, /<meta name="description"[^>]*>/, `<meta name="description" content="${esc(c.description)}" />`)
  h = set(h, /<meta property="og:title"[^>]*>/, `<meta property="og:title" content="${esc(c.title)}" />`)
  h = set(h, /<meta property="og:description"[^>]*>/, `<meta property="og:description" content="${esc(c.description)}" />`)
  h = set(h, /<meta property="og:image"[^>]*>/, `<meta property="og:image" content="${img}" />`)
  h = set(h, /<meta property="og:url"[^>]*>/, `<meta property="og:url" content="${url}" />`)
  h = set(h, /<meta property="og:image:width"[^>]*>/, `<meta property="og:image:width" content="1200" />`)
  h = set(h, /<meta property="og:image:height"[^>]*>/, `<meta property="og:image:height" content="630" />`)
  h = set(h, /<meta name="twitter:image"[^>]*>/, `<meta name="twitter:image" content="${img}" />`)
  return h
}

const write = (rel: string, data: string | Buffer) => {
  const u = new URL(rel, dist)
  mkdirSync(dirname(u.pathname), { recursive: true })
  writeFileSync(u, data)
}

const browser = await chromium.launch()
const page = await browser.newPage({ viewport: { width: 1200, height: 630 } })
for (const c of cards) {
  await page.setContent(cardHTML(c), { waitUntil: 'load' })
  await page.evaluate(() => document.fonts.ready)
  write(`og/${slug(c.route)}.png`, await page.screenshot({ type: 'png' }))
  if (c.route === '/') write('index.html', routeHTML(c))
  else write(`${decodeURIComponent(c.route.slice(1))}.html`, routeHTML(c))
}
await browser.close()
console.log(`og: ${cards.length} cards and route pages (${pkgs.length} Passports, snapshot ${asOf})`)
