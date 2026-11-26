import { expect, test } from './fixtures'

test('the grounds list both targets and their state', async ({ page }) => {
  await page.goto('/grounds')
  await expect(page.getByRole('link', { name: /The leaky ledger/ })).toBeVisible()
  await expect(page.getByRole('link', { name: /The trusting tip jar/ })).toBeVisible()
  await expect(page.getByText(/NOT LIVE YET|INTACT|BROKEN/).first()).toBeVisible()
})

test('hints come one at a time', async ({ page }) => {
  await page.goto('/grounds/b01')
  await page.getByRole('button', { name: /Show a hint/ }).click()
  await expect(page.getByRole('button', { name: /Another hint \(2 left\)/ })).toBeVisible()
})
