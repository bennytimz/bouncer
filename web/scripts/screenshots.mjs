// Screenshots of every page at desktop and phone widths, for review.
//   node scripts/screenshots.mjs [baseURL] [outDir] [routes...]
import { chromium } from '@playwright/test'
import { mkdirSync } from 'node:fs'

const base = process.argv[2] ?? 'http://localhost:4173'
const out = process.argv[3] ?? 'shots'
const NS = 'g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj'
const routes = process.argv.slice(4).length
  ? process.argv.slice(4)
  : ['/', '/explore', `/p/gno.land/r/${NS}/vault/v1`, `/p/gno.land/r/${NS}/vault/v2`, '/request', '/wanted', '/wanted/B01', '/grounds', '/census', '/integrate', '/methodology', '/about', '/nope']
mkdirSync(out, { recursive: true })
const browser = await chromium.launch()
for (const [name, vp] of [['desktop', { width: 1440, height: 900 }], ['mobile', { width: 390, height: 844 }]]) {
  const page = await browser.newPage({ viewport: vp, deviceScaleFactor: name === 'mobile' ? 2 : 1 })
  const errors = []
  page.on('console', (m) => m.type() === 'error' && errors.push(m.text()))
  for (const r of routes) {
    await page.goto(base + r, { waitUntil: 'networkidle' })
    await page.waitForTimeout(1200)
    const file = `${out}/${name}-${(r.replace(/[^a-z0-9]+/gi, '_').replace(/^_|_$/g, '') || 'home').slice(0, 60)}.png`
    await page.screenshot({ path: file, fullPage: true })
    console.log(file, errors.length ? `ERRORS: ${errors.splice(0).join(' | ')}` : '')
  }
  await page.close()
}
await browser.close()
