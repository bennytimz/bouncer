// The rule set: facts about the scanner, not about any realm. The prose for
// each rule (meaning, danger, fix, why) lives on-chain in the registry's
// RuleGuidance; this table only says what the scanner does with each rule.
export interface RuleMeta {
  id: string
  title: string
  severity: 'Critical' | 'High' | 'Medium'
  guide: string // sections of the Gno security guide
  catches: string // one line, for the gallery
  generator: boolean // Bouncer writes and runs an exploit for it
  ground?: string // Training Ground target
}

export const RULE_META: RuleMeta[] = [
  {
    id: 'B01',
    title: 'Getter returns a pointer into state',
    severity: 'High',
    guide: '§5.1, §5.1a',
    catches: 'An exported function hands out a pointer to the realm’s state whose type has a mutating method.',
    generator: true,
    ground: 'b01',
  },
  {
    id: 'B03',
    title: 'Caller-supplied callback runs with the realm’s authority',
    severity: 'Critical',
    guide: '§3C, §5.3',
    catches: 'A realm calls a function the caller passed in and hands it a reference to its own state.',
    generator: true,
  },
  {
    id: 'B04',
    title: 'unsafe.PreviousRealm() in a crossing function',
    severity: 'Medium',
    guide: '§5.8',
    catches: 'A crossing function reads its caller from unsafe.PreviousRealm() instead of cur.Previous().',
    generator: false,
  },
  {
    id: 'B05',
    title: 'IsUser() guards an OriginSend payment',
    severity: 'Critical',
    guide: '§5.5',
    catches: 'A payment check a maketx run script passes without paying the realm.',
    generator: true,
    ground: 'b05',
  },
  {
    id: 'B08',
    title: 'A realm value stored in state',
    severity: 'Medium',
    guide: '§5.7',
    catches: 'A realm value saved into package state, which panics when the transaction finalizes.',
    generator: false,
  },
  {
    id: 'B10',
    title: 'Imports the test20 test token',
    severity: 'Critical',
    guide: '§4',
    catches: 'An import of gno.land/r/tests/vm/test20, whose ledger anyone can mint from.',
    generator: false,
  },
]

export function ruleMeta(id: string): RuleMeta | undefined {
  return RULE_META.find((r) => r.id === id.toUpperCase())
}
