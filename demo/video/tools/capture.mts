// Full-page captures of the live site and gnoweb for the demo video, at 2x,
// plus the boxes (CSS px, page coordinates) of the elements the camera visits.
//   cd web && npx tsx ../demo/video/tools/capture.mts
import { chromium, type Page } from '@playwright/test'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'

const OUT = new URL('../build/shots/', import.meta.url).pathname
mkdirSync(OUT, { recursive: true })
const SITE = 'https://bouncer-scan.vercel.app'
const NS = 'g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj'
const P = (p: string) => `gno.land/r/${NS}/${p}`
const GW = 'https://onyx.testnets.gno.land'

// The smallest visible element whose text contains needle (nth match).
async function box(page: Page, needle: string, nth = 0) {
  const b = await page.evaluate(
    ([needle, nth]) => {
      const hits: { el: Element; a: number }[] = []
      for (const el of document.querySelectorAll('body *')) {
        const r = el.getBoundingClientRect()
        if (!r.width || !r.height || !(el.textContent ?? '').includes(needle as string)) continue
        hits.push({ el, a: r.width * r.height })
      }
      // keep only innermost matches
      const inner = hits.filter((h) => !hits.some((o) => o.el !== h.el && h.el.contains(o.el)))
      inner.sort((a, b) => a.el.getBoundingClientRect().top - b.el.getBoundingClientRect().top)
      const h = inner[nth as number]
      if (!h) return null
      const r = h.el.getBoundingClientRect()
      return { x: r.left + scrollX, y: r.top + scrollY, w: r.width, h: r.height }
    },
    [needle, nth] as const,
  )
  if (!b) throw new Error(`not found: ${needle}`)
  return b
}
async function sel(page: Page, css: string) {
  const b = await page.locator(css).first().boundingBox()
  if (!b) throw new Error(`no box: ${css}`)
  const sy = await page.evaluate(() => scrollY)
  return { x: b.x, y: b.y + sy, w: b.width, h: b.height }
}

type Shot = { name: string; url: string; prep?: (p: Page) => Promise<void>; targets: (p: Page) => Promise<Record<string, unknown>>; full?: boolean }
const shots: Shot[] = [
  {
    name: 'landing', url: `${SITE}/`, full: false,
    targets: async (p) => ({ title: await sel(p, 'h1'), cards: await box(p, 'vault/v1', 1) }),
  },
  {
    name: 'source', url: `${GW}/r/${NS}/vault/v1$source&file=vault.gno`,
    targets: async (p) => ({ ledgerVar: await box(p, 'ledger = avl.NewTree()'), getter: await box(p, 'func Ledger()'), ret: await box(p, 'return ledger') }),
  },
  {
    name: 'request', url: `${SITE}/request`,
    prep: async (p) => {
      await p.locator('input').first().fill(P('vault/v1'))
      await p.waitForTimeout(2500)
    },
    targets: async (p) => ({ input: await sel(p, 'input'), title: await sel(p, 'h1') }),
  },
  {
    name: 'pass-v1', url: `${SITE}/p/${P('vault/v1')}`,
    prep: async (p) => { await p.getByText('The attacker realm').first().click(); await p.waitForTimeout(800) },
    targets: async (p) => ({
      title: await sel(p, 'h1'),
      dial: await sel(p, 'svg'),
      verdict: await box(p, 'Not recommended for integration'),
      means: await box(p, 'What it means'),
      vuln: await box(p, 'Vulnerable code'),
      fix: await box(p, 'Why it works.'),
      proven: await box(p, 'Bouncer wrote an attacker realm'),
      before: await box(p, 'Before the attack'),
      after: await box(p, 'After the attack'),
      attacker: await box(p, 'The attacker realm'),
      versions: await sel(p, '#versions'),
    }),
  },
  {
    name: 'pass-v2', url: `${SITE}/p/${P('vault/v2')}`,
    targets: async (p) => ({ title: await sel(p, 'h1'), dial: await sel(p, 'svg'), versions: await sel(p, '#versions') }),
  },
  {
    name: 'pass-self', url: `${SITE}/p/${P('bouncer/v3')}`,
    targets: async (p) => ({ title: await sel(p, 'h1'), dial: await sel(p, 'svg') }),
  },
  {
    name: 'integrate-v1', url: `${SITE}/integrate`,
    prep: async (p) => { await p.getByRole('button', { name: 'vault/v1' }).click(); await p.waitForTimeout(3000) },
    targets: async (p) => ({ realm: await sel(p, '#in-a-realm'), policies: await sel(p, '#policies'), try: await sel(p, '#try'), badge: await sel(p, '#badge'), ci: await sel(p, '#ci'), agents: await sel(p, '#agents') }),
  },
  {
    name: 'integrate-v2', url: `${SITE}/integrate`,
    prep: async (p) => { await p.getByRole('button', { name: 'vault/v2' }).click(); await p.waitForTimeout(3000) },
    targets: async (p) => ({ try: await sel(p, '#try'), badge: await sel(p, '#badge') }),
  },
  { name: 'lending', url: `${GW}/r/${NS}/lending/v2`, targets: async (p) => ({ title: await sel(p, 'h1') }) },
  { name: 'grounds', url: `${SITE}/grounds`, targets: async (p) => ({ title: await sel(p, 'h1'), board: await box(p, 'Hunters board') }) },
  { name: 'method', url: `${SITE}/methodology#evidence`, targets: async (p) => ({ title: await sel(p, 'h1'), examples: await box(p, 'Gno’s own examples.'), census: await box(p, 'Mainnet census.') }) },
  { name: 'census', url: `${SITE}/census`, targets: async (p) => ({ title: await sel(p, 'h1'), chart: await box(p, 'What was scanned') }) },
]

const b = await chromium.launch()
const meta: Record<string, unknown> = {}
const only = process.argv.slice(2)
for (const s of shots) {
  if (only.length && !only.includes(s.name)) continue
  const page = await b.newPage({ viewport: { width: 1600, height: 900 }, deviceScaleFactor: 2 })
  await page.goto(s.url, { waitUntil: 'networkidle' })
  await page.waitForTimeout(2500)
  // mount deferred sections and lazy content
  await page.evaluate(async () => { for (let y = 0; y < document.body.scrollHeight; y += 600) { scrollTo(0, y); await new Promise((r) => setTimeout(r, 60)) } scrollTo(0, 0) })
  await page.waitForTimeout(1500)
  // content-visibility: auto leaves offscreen sections blank in a full-page shot
  await page.addStyleTag({ content: '.defer, * { content-visibility: visible !important; }' })
  await page.waitForTimeout(300)
  if (s.prep) await s.prep(page)
  await page.evaluate(() => scrollTo(0, 0))
  await page.waitForTimeout(500)
  const targets = await s.targets(page)
  const size = await page.evaluate(() => ({ w: document.documentElement.scrollWidth, h: document.body.scrollHeight }))
  await page.screenshot({ path: `${OUT}${s.name}.png`, fullPage: s.full !== false, timeout: 120_000 })
  meta[s.name] = { url: s.url, size, targets }
  console.log(s.name, JSON.stringify(size))
  await page.close()
  const file = `${OUT}meta.json`
  let prev = {}
  try { prev = JSON.parse(readFileSync(file, 'utf8')) } catch {}
  writeFileSync(file, JSON.stringify({ ...prev, ...meta }, null, 1))
}
await b.close()
