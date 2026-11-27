import { expect, test } from './fixtures'

test('the census shows totals and names no realm', async ({ page }) => {
  await page.goto('/census')
  await expect(page.getByRole('heading', { name: 'Mainnet, in aggregate' })).toBeVisible()
  await expect(page.getByText('Realms scanned', { exact: true })).toBeVisible()
  await expect(page.getByText('Every warning, checked by hand')).toBeVisible()
  await expect(page.getByRole('img', { name: /Realms by files scanned/ })).toBeVisible()
  await page.getByText('As a table').click()
  await expect(page.getByRole('cell', { name: '21+' })).toBeVisible()
  await expect(page.locator('main')).not.toContainText(/gno\.land\/r\/g1(?!9wmd)/)
})

test('about says the project is independent', async ({ page }) => {
  await page.goto('/about')
  await expect(page.getByText('not affiliated with or endorsed by the Gno.land team')).toBeVisible()
  await expect(page.getByRole('link', { name: /bouncer\/v2/ }).first()).toBeVisible()
})

test('a Passport shows its dependency tree from on-chain imports', async ({ page }) => {
  await page.goto('/p/gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v2')
  const tree = page.getByRole('list', { name: 'Dependency tree' })
  await expect(tree).toBeVisible({ timeout: 30_000 })
  await expect(tree.getByRole('link', { name: /avl\/v0/ }).first()).toBeVisible()
  await page.getByRole('button', { name: 'Expand all' }).click()
  await expect(tree.getByRole('button', { name: /^Collapse/ }).first()).toBeVisible()
})
