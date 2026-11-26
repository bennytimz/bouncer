import { expect, test } from './fixtures'

test('the calculator follows the public formula', async ({ page }) => {
  await page.goto('/methodology')
  const s = page.getByTestId('calc-score')
  await expect(s).toHaveText('75') // one PROVEN High: the demo vault
  await page.getByRole('button', { name: 'One more: PROVEN Critical' }).click()
  await expect(s).toHaveText('35')
  await page.getByRole('button', { name: 'One fewer: PROVEN Critical' }).click()
  await page.getByRole('button', { name: 'One fewer: PROVEN High' }).click()
  for (let i = 0; i < 7; i++) await page.getByRole('button', { name: 'One more: Unverified dependency' }).click()
  await expect(s).toHaveText('90') // unverified dependencies cap at -10
  await expect(page.getByText('No known Critical or High issues')).toBeVisible()
})
