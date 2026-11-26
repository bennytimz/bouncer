import { describe, expect, it } from 'vitest'
import { pathProblem } from '../pages/Request'

// Mirrors validPkgPath in realms/r/bouncer/v2/bouncer.gno.
describe('pathProblem', () => {
  it.each([
    'gno.land/r/demo/foo',
    'gno.land/p/nt/avl/v0',
    'gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v1',
    'gno.land/r/a/b_c9',
  ])('accepts %s', (p) => expect(pathProblem(p)).toBeNull())
  it.each([
    'gno.land/r/demo',
    'gno.land/x/demo/foo',
    'example.com/r/a/b',
    'gno.land/r/Demo/foo',
    'gno.land/r/demo//foo',
    'gno.land/r/demo/foo-bar',
    'gno.land/r/a/' + 'x'.repeat(200),
  ])('rejects %s', (p) => expect(pathProblem(p)).not.toBeNull())
})
