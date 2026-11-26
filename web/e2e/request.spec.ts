import { expect, test } from './fixtures'

const VAULT = 'gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v2'

// A stand-in for the Adena extension: connects, then answers DoContract the
// way the test asks. Nothing is signed or sent.
function stubAdena(doContract: object) {
  return `window.adena = {
    AddEstablish: async () => ({ code: 0, status: 'success', type: 'CONNECTION_SUCCESS', message: '', data: {} }),
    GetAccount: async () => ({ code: 0, status: 'success', type: 'GET_ACCOUNT', message: '', data: { address: 'g1testtesttesttesttesttesttesttesttest00', chainId: 'onyx-1' } }),
    SwitchNetwork: async () => ({ code: 0, status: 'success', type: 'SWITCH_NETWORK_SUCCESS', message: '', data: {} }),
    AddNetwork: async () => ({ code: 0, status: 'success', type: 'ADD_NETWORK_SUCCESS', message: '', data: {} }),
    DoContract: async () => (${JSON.stringify(doContract)}),
    On: () => {},
  }`
}

test('checks the path before anything is signed', async ({ page }) => {
  await page.goto('/request')
  const input = page.getByLabel('Package path')
  await input.fill('gno.land/r/Bad/x')
  await expect(page.getByText('Lowercase letters, digits and underscores only.')).toBeVisible()
  await input.fill(VAULT)
  await expect(page.getByText(/Deployed: \d+ files?/)).toBeVisible()
  await expect(page.getByText('Already has a Passport')).toBeVisible()
  await expect(page.getByText(`-args ${VAULT}`)).toBeVisible()
})

test('without Adena the button is off and gnokey is offered', async ({ page }) => {
  await page.goto('/request')
  await page.getByLabel('Package path').fill(VAULT)
  await expect(page.getByRole('button', { name: 'Request with Adena' })).toBeDisabled()
  await expect(page.getByRole('link', { name: 'Get Adena' })).toBeVisible()
})

test('a declined transaction says so', async ({ page }) => {
  await page.addInitScript(stubAdena({ code: 4000, status: 'failure', type: 'TRANSACTION_REJECTED', message: 'The transaction has been rejected by the user.', data: {} }))
  await page.goto('/request')
  await page.getByLabel('Package path').fill(VAULT)
  await page.getByRole('button', { name: 'Request with Adena' }).click()
  await expect(page.getByRole('alert')).toHaveText('You declined the transaction in Adena.')
})

test("the registry's one-open-request rule is explained", async ({ page }) => {
  await page.addInitScript(
    stubAdena({ code: 4001, status: 'failure', type: 'TRANSACTION_FAILED', message: 'panic: you already have an open scan request', data: {} }),
  )
  await page.goto('/request')
  await page.getByLabel('Package path').fill(VAULT)
  await page.getByRole('button', { name: 'Request with Adena' }).click()
  await expect(page.getByRole('alert')).toContainText('You already have an open scan request.')
})

test('the tracker shows a finished request', async ({ page }) => {
  await page.goto('/request/1')
  await expect(page.getByRole('heading', { level: 1 })).toContainText('vault/v2')
  await expect(page.getByRole('link', { name: 'Open the Passport' })).toBeVisible()
})
