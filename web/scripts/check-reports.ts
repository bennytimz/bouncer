// For every attested package on the registry, fetch the latest attestation's
// report from its link and check that its sha256 matches the on-chain hash.
//   cd web && npx tsx scripts/check-reports.ts
import { createHash } from 'node:crypto'
import { fetchPackages } from '../src/lib/queries'

const rows = await fetchPackages()
let bad = 0
for (const r of rows) {
  const a = r.latest
  const res = await fetch(a.reportURI)
  if (!res.ok) {
    bad++
    console.log(`FAIL ${a.pkgPath}: HTTP ${res.status} ${a.reportURI}`)
    continue
  }
  const sum = createHash('sha256').update(Buffer.from(await res.arrayBuffer())).digest('hex')
  const ok = sum === a.reportHash
  if (!ok) bad++
  console.log(`${ok ? 'ok  ' : 'FAIL'} ${a.pkgPath} #${a.id} ${ok ? '' : `got ${sum}, chain says ${a.reportHash}`}`)
}
console.log(bad ? `${bad} of ${rows.length} failed` : `all ${rows.length} reports match their on-chain hash`)
process.exit(bad ? 1 : 0)
