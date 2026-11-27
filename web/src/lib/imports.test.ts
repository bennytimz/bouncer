import { describe, expect, it } from 'vitest'
import { parseImports, sourceFiles } from './imports'

describe('dependency edges', () => {
  it('keeps package source files only', () => {
    expect(sourceFiles('README.md\ndoc.gno\ngnomod.toml\nnode.gno\nnode_test.gno\nz_0_filetest.gno\n')).toEqual(['doc.gno', 'node.gno'])
  })

  it('reads grouped, single and aliased imports, skipping stdlib and comments', () => {
    const src = `package x

import (
	"strings"
	"gno.land/p/nt/avl/v0"
	sb "gno.land/p/nt/markdown/sanitize/v0" // why
	// "gno.land/p/old/v0"
)

import "gno.land/p/nt/seqid/v0"
import ufmt "gno.land/p/nt/ufmt/v0"
/* import "gno.land/p/nope/v0" */
`
    expect(parseImports(src)).toEqual(['gno.land/p/nt/avl/v0', 'gno.land/p/nt/markdown/sanitize/v0', 'gno.land/p/nt/seqid/v0', 'gno.land/p/nt/ufmt/v0'])
  })
})
