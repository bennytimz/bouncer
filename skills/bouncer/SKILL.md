---
name: bouncer
description: Security-check Gno.land realms with Bouncer. Use when writing, reviewing or fixing a Gno realm or package (.gno files, gnomod.toml), before deploying one, or before integrating (importing or calling) someone else's realm. Scans against the Gno security guide, proves serious bugs with a generated attacker realm, and reads on-chain verdicts from the Bouncer registry, with gnomcp if it is installed.
---

# Bouncer: no exploit, no claim

Bouncer checks Gno code against the Gno core team's security guide
(https://docs.gno.land/resources/gno-security-guide). Findings it can exploit
are labelled **PROVEN** and come with the attacker source and the victim's
`Render()` before and after.

## Ground rules (always)

- Use the labels exactly: **PROVEN**, **NOT REPRODUCED**, **STATIC WARNING**.
  NOT REPRODUCED means the generated exploit did not land. It is still a
  warning. Never call it safe, refuted or a false positive.
- Never say a package is safe. A high score means Bouncer found no issues with
  its current rules. It is not a guarantee of safety.
- Do not publish findings about someone else's live mainnet realm (issues,
  posts, commits). Tell the user to report them privately to the author.
- Do not send transactions or spend coins without the user's go-ahead. Writes
  through gnomcp only work on testnet or dev chains.

## 1. Check your own code

Needs Go and, for proofs, the `gno` toolchain on PATH.

```sh
go install github.com/bennytimz/bouncer/cmd/bouncer@latest

bouncer scan -format text ./path/to/realm   # static findings, fast
bouncer prove ./path/to/realm > proof.json  # runs generated exploits (one gno test at a time)
bouncer gate ./path/to/realm                # pass/fail: score >= 75, no PROVEN Critical or High
```

`bouncer gate` uses the registry's `Standard()` policy by default and exits 0
(pass), 1 (fail) or 2 (could not run). Useful flags:
`-policy strict|standard|custom`, `-min-score N`, `-prove=false` (scan only),
`-deps` (dependency trust from the registry), `-format json|markdown`.

When the user asks you to fix findings:

1. Run `bouncer gate` and read each finding's `fix` and, for PROVEN ones, the
   exploit. The exploit shows how an attacker gets in.
2. Change the code (rule table below), keeping its behaviour for honest users.
3. Run `gno test ./...` and `bouncer gate` again. Done means the finding is
   gone, the tests pass and the gate passes. Report anything still listed.

Never silence a rule by renaming things or splitting code so the pattern no
longer matches. Fix the cause.

## 2. Check a realm before integrating it

With gnomcp (https://mcp.gno.dev). The registry realm is
`gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3` on the
Gno testnet (onyx-1, which may need `gno_connect` with
`https://latest.testnets.gno.land`).

- Verdict for a policy: `gno_eval` with `path` = registry and
  `expr` = `Check("<pkgpath>", Standard())` (score ≥ 75, no PROVEN Critical
  or High) or `Strict()` (score ≥ 90, no PROVEN findings, every dependency
  verified, attestation not disputed). No policy accepts a red verdict.
- Score: `expr` = `Score("<pkgpath>")` returns `(score, attested)`.
- The Passport (findings, fixes, exploit evidence, version history):
  `gno_render` with `realm` = registry and `path` = `:realm/<pkgpath>`.
- Not attested yet: the user can request a scan with `RequestScan` from the
  registry's home page in gnoweb. Or scan the source yourself:
  `gno_read` with `full=true` for each file, write them into a directory with
  a `gnomod.toml` (`module = "<pkgpath>"`), then run `bouncer gate`.

From your own realm, check at call time:

```go
import bouncer "gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3"

if !bouncer.Check(pkgpath, bouncer.Standard()) {
	panic("dependency did not pass Bouncer")
}
```

Build policies with the constructors (`Strict()`, `Standard()`,
`Custom(n).WithProvenMedium().WithVerifiedDeps()`): a `bouncer.Policy{...}`
literal in another realm panics.

## Rules and fixes

| Rule | Pattern | Fix |
| --- | --- | --- |
| B01 (High, §5.1) | Exported function returns a pointer into package state (`*avl.Tree`, `*T`, `[]*T`) whose type has an exported mutating method. Any realm can call that method, and the write commits under the victim's authority. | Return copies or plain values. Keep mutators unexported, behind crossing functions that check the caller. |
| B05 (Critical, §5.5) | `IsUser()` guards a payment read from `OriginSend()`. A `maketx run` script passes `IsUser()` while its coins never reach the realm. | `if !cur.Previous().IsUserCall() { panic(...) }` before trusting `OriginSend()`. |
| B03 (Critical, §3C, §5.3) | Realm function calls a caller-supplied `func` and hands it a map, slice, pointer, `any` or `realm`. A top-level function from a `/p/` package runs as the calling realm, so it can write whatever it is handed. | Don't call caller-supplied functions. If you must, type the callback with a type declared in your realm (`/p/` code cannot name it) and pass a copy. |
| B04 (Medium, §5.8) | `unsafe.PreviousRealm()` inside a crossing function. | `if !cur.IsCurrent() { panic(...) }`, then `cur.Previous()`. |
| B08 (Medium, §5.7) | A `realm` value stored in a package variable, field or map. It panics at finalize. | Store `Address()` or `PkgPath()`. |
| B10 (Critical, §4) | Imports `gno.land/r/tests/vm/test20`, a test token anyone can mint. | Use a real token, or your own `grc20` token with a lowercase ledger. |

## Gno security habits

- Public writes are crossing functions: `func F(cur realm, ...)`. Check
  `cur.IsCurrent()`, then take the caller from `cur.Previous().Address()`.
  Never trust a caller-passed address, and never use `unsafe.PreviousRealm()`
  in a crossing function.
- Never store `realm` values. Store `Address()` or `PkgPath()`.
- Getters return values, never pointers into state.
- Declare your logic's data types in your `/r/` realm, not in a shared `/p/`.
- `panic` to abort and roll back.
- Verify Gno APIs against the current source (`github.com/gnolang/gno`,
  `gnovm/stdlibs/`). Interrealm changed a lot in 2026.
