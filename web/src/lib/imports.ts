// Import edges for the dependency tree. The registry records which packages
// a package depends on (direct or indirect) but not who imports whom, so the
// tree reads each package's on-chain source (vm/qfile) and takes its imports.
// Deployed packages never change, so a package's edges are fetched once.
import { qfile } from './rpc'

// sourceFiles keeps the .gno files that are part of the package (no tests).
export function sourceFiles(listing: string): string[] {
  return listing
    .split('\n')
    .map((f) => f.trim())
    .filter((f) => f.endsWith('.gno') && !f.endsWith('_test.gno') && !f.endsWith('_filetest.gno'))
}

// parseImports returns the gno.land import paths of one Gno source file.
export function parseImports(src: string): string[] {
  const code = src.replace(/\/\*[\s\S]*?\*\//g, '').replace(/\/\/[^\n]*/g, '')
  const out = new Set<string>()
  const add = (spec: string) => {
    const m = spec.match(/"([^"]+)"/)
    if (m && m[1].startsWith('gno.land/')) out.add(m[1])
  }
  for (const m of code.matchAll(/\bimport\s*\(([\s\S]*?)\)/g)) m[1].split('\n').forEach(add)
  for (const m of code.matchAll(/\bimport\s+(?:[\w.]+\s+)?("[^"]+")/g)) add(m[1])
  return [...out].sort()
}

export async function importsOf(pkgpath: string, signal?: AbortSignal): Promise<string[]> {
  const files = sourceFiles(await qfile(pkgpath, '', signal))
  const srcs = await Promise.all(files.map((f) => qfile(pkgpath, f, signal)))
  return [...new Set(srcs.flatMap(parseImports))].sort()
}

// edgesOf fetches the import edges of every package in paths, a few at a time.
export async function edgesOf(paths: string[], signal?: AbortSignal): Promise<Map<string, string[]>> {
  const edges = new Map<string, string[]>()
  const queue = [...paths]
  const worker = async () => {
    for (let p = queue.shift(); p; p = queue.shift()) edges.set(p, await importsOf(p, signal))
  }
  await Promise.all([worker(), worker(), worker()])
  return edges
}
