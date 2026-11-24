# Verification log

Facts checked against the Gno source and toolchain, so we don't build on memory.
Each entry gives the date, the gno commit and how to reproduce it.

## Toolchain (2026-11-24)

| | |
|---|---|
| Go | 1.27.4 at `~/.local/go` (gno's `go.mod` needs ≥ 1.25.9) |
| gno, gnokey, gnodev | `master.1+f0f9c70` (gnolang/gno, 2026-11-23), built with `make install` |
| WSL | Ubuntu 24.04, x86_64 |

`gno fmt`, `gno lint` and `gno test` pass on a hello-world realm, including a
crossing call (`SetGreeting(cross(cur), ...)`) from a `func TestX(cur realm, t *testing.T)` test.

## B01 spike: go (2026-11-24)

**Result: B01 can be proven inside `gno test`. No gnodev fallback is needed.**

Run with `gno test -v ./corpus/b01/...`.

| Filetest | Target | Result |
|---|---|---|
| `b01_ledger_exploit` | vulnerable | `Balances().Set(attacker, 1000000)` **commits**. Render shows the new row, and the runner reports a storage diff on the victim realm. |
| `b01_owner_exploit` | vulnerable | `GetVault().TransferOwnership(attacker)` **commits**. The owner changes, bypassing the guarded `TransferOwnership(cur, ...)`. |
| `b01_guarded_path` | both | The intended entry point panics `unauthorized` (control). |
| `b01_direct_write` | vulnerable | `*victim.Balances() = ...` panics `cannot directly modify readonly tainted object` (control). |
| `b01_copy_write` | safe | Writing to the returned `[]Entry` copy **also** panics with readonly taint. The victim is unchanged either way. |

### How the attacker realm is simulated

A filetest in `<pkg>/filetests/` with `// PKGPATH: gno.land/r/bouncer/attacker` and
`func main(cur realm)`. Its code runs as a separate realm that imports the victim.
This is the same method the guide's own probes use (`gnovm/tests/files/zrealm_launder_rdata_*.gno`).
Evidence is the victim's `Render()` before and after, pinned by the `// Output:` directive.

### Findings that affect the design

1. **B01 precision.** Readonly taint (guide §2.4) already blocks *direct* writes
   through a returned pointer. The exploit path is **method dispatch** on a type with
   a mutating method (borrow rule #2). The B01 rule should therefore flag a pointer
   return only when the pointed-to type has an exported method that mutates its
   receiver: a known `/p/` mutator such as `avl.Tree`, or an `/r/` type in the
   same package with such a method. A pointer to a type with no mutators should not be flagged.
2. **`TypeCheckError:` is gnovm-internal only** (`gnovm/cmd/gno/test.go:95`). A filetest that
   doesn't compile fails the whole package's `gno test` and `gno lint`. So:
   - the corpus can't hold "this attack doesn't compile" filetests;
   - **the prover must treat a generated exploit that fails type-checking as NOT REPRODUCED**,
     never as safe. It must also run each generated exploit in its own temporary package,
     so a compile failure can't break the other exploits in the same run.
3. **The testing helpers exist but have moved.** They live in `gnovm/tests/stdlibs/testing/context_testing.gno`
   (a test-only stdlib): `SetRealm`, `NewUserRealm`, `NewCodeRealm`, `SetOriginCaller`,
   `SetOriginSend`, `IssueCoins`, plus a new `MakeRealm(addr, pkgPath, prev)` and
   `OriginRealm()` for building explicit `cur` chains. These are needed for B05 (MsgRun bypass); still to verify.
4. **Dependency resolution.** With an empty `gnowork.toml` at the repo root, local packages
   resolve from the workspace. `/p/` dependencies not in the workspace (for example `gno.land/p/nt/avl/v0`)
   are **downloaded from mainnet** (`rpc.gno.land`) into `$GNOHOME/pkg/mod`. The `.gno` source
   matched the local checkout. CI needs network access or a cache of `$GNOHOME/pkg/mod`.
5. `func init()` with no `cur` parameter works in a realm. `init(cur realm)` for capturing the
   admin is not verified yet.

## Week-1 checklist

- [ ] `testing` helpers can simulate an attacker realm (**done for B01, via filetest PKGPATH**) and a MsgRun payment bypass (B05: to do)
- [ ] `vm/qfile` returns a package's full source on testnet
- [ ] gnoweb renders a `data:` SVG inside a Markdown image
- [ ] `<gno-form exec>` works for `RequestScan`
- [ ] `Check()` can be called cross-realm as designed under crossing rules
- [ ] A scheduled GitHub Action run is fast enough
- [ ] The name "Bouncer" isn't taken in awesome-gno or on DoraHacks
