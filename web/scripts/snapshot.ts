// Build-time snapshot of the registry reads the first screen needs. The app
// seeds react-query with it, already stale, so pages paint at once and then
// refresh from the chain. Run before every build: npm run snapshot.
import { writeFileSync } from 'node:fs'
import { config } from '../src/config'
import { fetchPackages, fetchPassport } from '../src/lib/queries'
import * as reg from '../src/lib/registry'

type Entry = [unknown[], unknown]
const out: Entry[] = []
const R = config.registry

const target = new URL('../src/snapshot/data.json', import.meta.url)
let packages
try {
  packages = await fetchPackages()
} catch (e) {
  // No chain, no snapshot: the app then loads everything live.
  console.warn(`snapshot: registry unreachable (${e}); writing an empty snapshot`)
  writeFileSync(target, JSON.stringify({ registry: '', at: 0, entries: [] }))
  process.exit(0)
}
out.push([['packages', R], packages])
for (const p of packages) out.push([['latest', R, p.path], p.latest])

// Passports of requested realms (dependencies load on demand).
for (const p of packages.filter((x) => x.requested)) {
  out.push([['passport', R, p.path], await fetchPassport(p.path)])
}
for (const rule of reg.RULES) out.push([['guidance', R, rule], await reg.ruleGuidance(rule)])
for (const path of [config.demo.vulnerable, config.demo.fixed]) out.push([['check', R, path, 'Standard'], await reg.check(path, 'Standard')])

const snap = { registry: R, at: Date.now(), entries: out }
writeFileSync(target, JSON.stringify(snap))
console.log(`snapshot: ${out.length} entries, ${(JSON.stringify(snap).length / 1024).toFixed(1)} KB`)
