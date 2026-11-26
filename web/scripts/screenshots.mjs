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
    await page.waitForTimeout(2200)
    // Scroll through like a reader: deferred sections (content-visibility)
    // and lazy code highlighting only render once they come near the screen.
    await page.evaluate(async () => {
      for (let y = 0; y < document.body.scrollHeight; y += innerHeight / 2) {
        scrollTo(0, y)
        await new Promise((r) => setTimeout(r, 120))
      }
      scrollTo(0, 0)
    })
    // A full-page capture paints off-screen areas too; deferred sections
    // would come out blank, so render them all for the capture.
    await page.addStyleTag({ content: '.defer{content-visibility:visible!important}' })
    await page.waitForTimeout(800)
    const file = `${out}/${name}-${(r.replace(/[^a-z0-9]+/gi, '_').replace(/^_|_$/g, '') || 'home').slice(-48)}.png`
    await page.screenshot({ path: file, fullPage: true })
    console.log(file, errors.length ? `ERRORS: ${errors.splice(0).join(' | ')}` : '')
  }
  await page.close()
}
await browser.close()
