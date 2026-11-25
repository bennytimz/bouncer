// Against the live onyx-1 registry: LIVE=1 npx vitest run live
import { describe, expect, it } from 'vitest'
import { config } from '../config'
import { registryCalls } from './indexer'
import { apiVersion, check, latest, versions } from './registry'

describe.runIf(process.env.LIVE)('live registry', () => {
  it('reads the demo story', async () => {
    expect(await apiVersion()).toBeGreaterThanOrEqual(2)
    const v1 = await latest(config.demo.vulnerable)
    expect(v1?.verdict).toBe('not-recommended')
    expect(await check(config.demo.vulnerable, 'Standard')).toBe(false)
    expect(await check(config.demo.fixed, 'Standard')).toBe(true)
    expect(await versions(config.demo.fixed)).toEqual([config.demo.vulnerable, config.demo.fixed])
    expect(await latest('gno.land/r/nobody/none')).toBeNull()
  }, 30000)

  it('lists attestations from the indexer', async () => {
    const calls = await registryCalls(['Attest'])
    expect(calls.map((c) => c.args[0])).toContain(config.demo.vulnerable)
  }, 60000)
})
