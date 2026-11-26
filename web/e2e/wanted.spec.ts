import { expect, test } from './fixtures'

test('the gallery has a poster for every rule', async ({ page }) => {
  await page.goto('/wanted')
  for (const r of ['B01', 'B03', 'B04', 'B05', 'B08', 'B10']) await expect(page.getByRole('link', { name: new RegExp(`^WANTED.*${r}`) })).toBeVisible()
})

test('a poster shows the bug, the fix and where it was seen', async ({ page }) => {
  await page.goto('/wanted/B01')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Getter returns a pointer into state')
  await expect(page.getByText('return ledger').first()).toBeVisible()
  await expect(page.getByText('func Balances() []Entry')).toBeVisible()
  await expect(page.getByRole('link', { name: /vault\/v1/ })).toBeVisible()
})

test('an unknown rule says so', async ({ page }) => {
  await page.goto('/wanted/B99')
  await expect(page.getByText('No poster for B99.')).toBeVisible()
})
