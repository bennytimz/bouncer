// The registry's own rule (validPkgPath in the realm), so a bad path is
// caught before anyone signs anything.
export function pathProblem(p: string): string | null {
  if (!p) return null
  if (p.length > 200) return 'At most 200 characters.'
  if (!p.startsWith('gno.land/')) return 'Starts with gno.land/'
  const segs = p.slice('gno.land/'.length).split('/')
  if (segs[0] !== 'r' && segs[0] !== 'p') return 'A realm (gno.land/r/…) or a package (gno.land/p/…).'
  if (segs.length < 3) return 'Needs a namespace and a name, like gno.land/r/<you>/<name>.'
  if (segs.slice(1).some((s) => s === '')) return 'No empty path segments.'
  if (segs.slice(1).some((s) => !/^[a-z0-9_]+$/.test(s))) return 'Lowercase letters, digits and underscores only.'
  return null
}
