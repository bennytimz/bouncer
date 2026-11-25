// Screenshot each step of the landing page's vault story.
import { chromium } from '@playwright/test'
const [base = 'http://localhost:4173', out = 'shots', width = '1440'] = process.argv.slice(2)
const b = await chromium.launch()
const p = await b.newPage({ viewport: { width: Number(width), height: 900 } })
await p.goto(base + '/', { waitUntil: 'networkidle' })
const tabs = p.getByRole('tab')
for (let i = 0; i < 5; i++) {
  await tabs.nth(i).click()
  await p.waitForTimeout(2600)
  await p.getByRole('tabpanel').screenshot({ path: `${out}/story-${width}-${i + 1}.png` })
}
await b.close()
