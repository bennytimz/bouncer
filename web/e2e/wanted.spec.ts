import { expect, test } from './fixtures'

test('the gallery has a poster for every rule', async ({ page }) => {
  await page.goto('/wanted')
  for (const r of ['B01', 'B03', 'B04', 'B05', 'B08', 'B10', 'B11', 'B13', 'B14']) await expect(page.getByRole('link', { name: new RegExp(`^WANTED.*${r}`) })).toBeVisible()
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

test("a rule newer than the registry shows the app's own guidance", async ({ page }) => {
  await page.goto('/wanted/b13')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Render writes the URL path unescaped')
  await expect(page.getByText('sanitize.InlineText(path)').first()).toBeVisible()
  await expect(page.getByRole('link', { name: 'Contract review guide §10' })).toHaveAttribute('href', /contract-review/)
})
