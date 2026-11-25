import { chromium } from '@playwright/test'
const b = await chromium.launch()
const p = await b.newPage({ viewport: { width: 390, height: 844 } })
await p.goto(process.argv[2], { waitUntil: 'networkidle' })
await p.waitForTimeout(1500)
const wide = await p.evaluate(() => {
  const out = []
  for (const el of document.querySelectorAll('body *')) {
    const r = el.getBoundingClientRect()
    let clipped = false
    for (let a = el.parentElement; a; a = a.parentElement) {
      const ox = getComputedStyle(a).overflowX
      if (ox === 'auto' || ox === 'hidden' || ox === 'scroll') { clipped = true; break }
    }
    if (!clipped && r.right > 392) out.push(`${el.tagName}.${(el.className && el.className.baseVal === undefined ? el.className : '').toString().slice(0, 60)} right=${Math.round(r.right)} text=${(el.textContent || '').slice(0, 40)}`)
  }
  return [document.documentElement.scrollWidth, ...out.slice(0, 12)]
})
console.log(wide.join('\n'))
await b.close()
