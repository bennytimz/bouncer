import { expect, test } from './fixtures'

test('Check() runs live: the proven vault fails, its fix passes', async ({ page }) => {
  await page.goto('/integrate')
  const result = page.getByRole('region', { name: 'Try a policy' }).getByText(/^(true ✓|false ✕)$/)
  await expect(result).toHaveText('false ✕')
  await page.getByRole('button', { name: 'vault/v2' }).click()
  await expect(result).toHaveText('true ✓')
  await page.getByRole('radio', { name: 'Custom' }).click()
  await expect(page.getByText(/bouncer\.Check\(".*vault\/v2", bouncer\.Custom\(75\)\)/)).toBeVisible()
})

test('the badge maker shows the live badge', async ({ page }) => {
  await page.goto('/integrate')
  await expect(page.getByRole('region', { name: 'Badge' }).getByRole('img')).toBeVisible()
})
