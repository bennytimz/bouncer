import { expect, test } from './fixtures'

const ROUTES = ['/', '/explore', '/wanted', '/grounds', '/census', '/integrate', '/methodology', '/about', '/request']

for (const r of ROUTES) {
  test(`${r} renders`, async ({ page }) => {
    await page.goto(r)
    await expect(page.locator('h1').first()).toBeVisible()
    await expect(page.getByRole('link', { name: 'Bouncer home' })).toBeVisible()
  })
}

test('unknown route is a 404 page', async ({ page }) => {
  await page.goto('/no/such/page')
  await expect(page.getByRole('heading', { name: 'Not on the list.' })).toBeVisible()
})
