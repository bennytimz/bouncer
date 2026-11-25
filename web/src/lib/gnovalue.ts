// Parser for vm/qeval output. Gno prints each returned value as
// `(value type)`: structs as struct{v,v,...} (fields in declaration order),
// slices as slice[v,v,...], strings Go-quoted, multiple results on separate
// lines. We map structs by field position (see registry.ts), so the field
// order of the registry's types is part of the API.

export type GnoValue = string | number | boolean | null | GnoValue[]

export interface Typed {
  value: GnoValue
  type: string
}

export class GnoParseError extends Error {}

class Parser {
  i = 0
  s: string
  constructor(s: string) {
    this.s = s
  }

  fail(msg: string): never {
    throw new GnoParseError(`${msg} at ${this.i}: ${JSON.stringify(this.s.slice(this.i, this.i + 40))}`)
  }

  peek(): string {
    return this.s[this.i] ?? ''
  }

  eat(lit: string) {
    if (!this.s.startsWith(lit, this.i)) this.fail(`expected ${JSON.stringify(lit)}`)
    this.i += lit.length
  }

  skipSpace() {
    while (/\s/.test(this.peek())) this.i++
  }

  // (value type)
  typed(): Typed {
    this.eat('(')
    const value = this.value()
    this.eat(' ')
    const type = this.type()
    this.eat(')')
    return { value, type }
  }

  list(close: string): GnoValue[] {
    const out: GnoValue[] = []
    if (this.peek() === close) {
      this.i++
      return out
    }
    for (;;) {
      out.push(this.typed().value)
      if (this.peek() === ',') {
        this.i++
        continue
      }
      this.eat(close)
      return out
    }
  }

  value(): GnoValue {
    const s = this.s
    if (s.startsWith('struct{', this.i)) {
      this.i += 7
      return this.list('}')
    }
    if (s.startsWith('slice[', this.i)) {
      this.i += 6
      return this.list(']')
    }
    if (s.startsWith('array[', this.i)) {
      this.i += 6
      return this.list(']')
    }
    const c = this.peek()
    // Zero values may print with no value at all: `( string)`.
    if (c === ' ') return null
    if (c === '"') return this.string()
    if (c === '&') {
      this.i++
      return this.typed().value
    }
    // A bare token: number, bool, nil.
    const m = /^[^\s(),\]}]+/.exec(s.slice(this.i))
    if (!m) this.fail('expected a value')
    this.i += m[0].length
    const tok = m[0]
    if (tok === 'true') return true
    if (tok === 'false') return false
    if (tok === 'nil') return null
    const n = Number(tok)
    if (!Number.isNaN(n)) return n
    return tok
  }

  // A Go double-quoted string literal.
  string(): string {
    this.eat('"')
    let out = ''
    for (;;) {
      const c = this.s[this.i++]
      if (c === undefined) this.fail('unterminated string')
      if (c === '"') return out
      if (c !== '\\') {
        out += c
        continue
      }
      const e = this.s[this.i++]
      switch (e) {
        case 'n': out += '\n'; break
        case 't': out += '\t'; break
        case 'r': out += '\r'; break
        case '"': out += '"'; break
        case '\\': out += '\\'; break
        case "'": out += "'"; break
        case 'a': out += '\x07'; break
        case 'b': out += '\b'; break
        case 'f': out += '\f'; break
        case 'v': out += '\v'; break
        case 'x': {
          // \xHH is a raw byte: collect a run of them and decode as UTF-8.
          const bytes: number[] = [parseInt(this.s.slice(this.i, this.i + 2), 16)]
          this.i += 2
          while (this.s.startsWith('\\x', this.i)) {
            bytes.push(parseInt(this.s.slice(this.i + 2, this.i + 4), 16))
            this.i += 4
          }
          out += new TextDecoder().decode(new Uint8Array(bytes))
          break
        }
        case 'u':
          out += String.fromCodePoint(parseInt(this.s.slice(this.i, this.i + 4), 16))
          this.i += 4
          break
        case 'U':
          out += String.fromCodePoint(parseInt(this.s.slice(this.i, this.i + 8), 16))
          this.i += 8
          break
        default:
          this.fail(`unknown escape \\${e}`)
      }
    }
  }

  // The type runs to the ')' that closes this value; types may hold
  // balanced parentheses (func types).
  type(): string {
    const start = this.i
    let depth = 0
    for (;;) {
      const c = this.peek()
      if (c === '') this.fail('unterminated type')
      if (c === '(') depth++
      if (c === ')') {
        if (depth === 0) break
        depth--
      }
      this.i++
    }
    return this.s.slice(start, this.i)
  }
}

// parseResults parses the whole qeval response: one typed value per result.
export function parseResults(out: string): Typed[] {
  const p = new Parser(out.trim())
  const res: Typed[] = []
  for (;;) {
    p.skipSpace()
    if (p.peek() === '') return res
    res.push(p.typed())
  }
}

// Small helpers for mapping positional structs.
export const str = (v: GnoValue): string => (typeof v === 'string' ? v : v == null ? '' : String(v))
export const num = (v: GnoValue): number => (typeof v === 'number' ? v : Number(v ?? 0))
export const bool = (v: GnoValue): boolean => v === true
export const arr = (v: GnoValue): GnoValue[] => (Array.isArray(v) ? v : [])
