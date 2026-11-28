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
   `OriginRealm()` for building explicit `cur` chains. B05 uses `SetRealm` (see below). `MakeRealm` values fail `IsCurrent()`.
4. **Dependency resolution.** With an empty `gnowork.toml` at the repo root, local packages
   resolve from the workspace. `/p/` dependencies not in the workspace (for example `gno.land/p/nt/avl/v0`)
   are **downloaded from mainnet** (`rpc.gno.land`) into `$GNOHOME/pkg/mod`. The `.gno` source
   matched the local checkout. CI needs network access or a cache of `$GNOHOME/pkg/mod`.
5. Both `func init()` and `func init(cur realm)` work in a realm. The B05 fixtures capture `cur.Address()` in `init(cur realm)`.

## B05 spike: go (2026-11-24)

**Result: the MsgRun payment bypass can be proven inside `gno test`. No gnodev fallback is needed.**

Run with `gno test -v ./corpus/b05/...`.

| Test | Target | Result |
|---|---|---|
| `TestB05MsgRunBypass` | vulnerable | A MsgRun-shaped caller with `OriginSend = 1000ugnot` gets 1000 credited without paying, then withdraws 500 of Alice's coins. The vault goes from 500ugnot to 0, the attacker's wallet from 0 to 500, and the ledger still owes Alice 500. |
| `TestB05MsgRunBypassRejected` | safe | The same caller aborts with `must be called by a user`. Render and the vault's balance are unchanged. |
| `TestB05DirectUserDepositAllowed` | safe | A `maketx call`-shaped EOA deposit still works (control). |

### How MsgRun is simulated

```go
runRealm := runtime.NewRealm(attacker, "gno.land/e/"+attacker.String()+"/run")
testing.SetRealm(runRealm)                     // next crossing call sees this as cur.Previous()
testing.SetOriginSend(chain.Coins{...1000...}) // envelope only; nothing is credited to the vault
Deposit(cross(cur))
```

This matches the chain:
- `keeper.go` sets a MsgRun package path to `<domain>/e/<caller>/run`.
- `DerivePkgCryptoAddr` gives that path the **caller's own address**.
- `maketx_run_send.txtar` states that "-send does not affect balance since the ephemeral realm shares the same address as the user".

The two guards disagreeing proves the vault saw a non-empty `/e/.../run` caller: the vulnerable `IsUser()` passes and the safe `IsUserCall()` fails. A plain EOA or a code realm would make them agree.

### Routes that did not work (recorded so we don't retry them)

1. **Filetest with `// PKGPATH: gno.land/e/<addr>/run`.** `gno.IsRealmPath` is false for `/e/` paths, so the runner treats the file as a pure package and calls `main()` without `cur`, and the attacker cannot `cross` into the vault (`missing realm argument`). The package name must also be `run` (the last path element), not `main` as on chain.
2. **`testing.MakeRealm`.** A synthetic realm value does not satisfy `IsCurrent()` (noted in `examples/gno.land/r/sys/params/delegate_test.gno:108`), so a correctly written victim rejects it before the guard under test runs.

### Consequences for the prover

- B01 exploits are **filetests** (attacker realm via `PKGPATH`). B05 exploits are **`_test.gno` files in a copy of the target package** (caller via `testing.SetRealm`). The generator has to support both shapes.
- B05 evidence uses the banker as well as Render: the vault's and the attacker's ugnot before and after.
- Tests pull `gno.land/p/nt/uassert/v0` (plus `ufmt`, `onbloc/diff`) from mainnet. This adds to the CI cache.

## Prover (2026-11-24)

`bouncer prove <dir>` scans the package and then runs generated exploits for each finding:
- **B01:** an attacker-realm filetest.
- **B05:** a `_test.gno` in a copy of the target.

Each attempt runs in its own temporary workspace: `gnowork.toml`, the target's production files, and one generated file. Filetests run with `--update-golden-tests`, so a completed run exits 0 and a panic is written to the file as `// Error:`. Evidence is read from stdout between marker lines carrying a nonce derived from a hash of the target source. A target cannot forge the markers from its own `Render()` output.

| Label | When |
|---|---|
| PROVEN | B01: the mutator call returned, and `Render()` or a fresh getter reading changed. B05: additionally, the realm's own coin balance did not rise by the amount claimed via `OriginSend`. |
| NOT REPRODUCED | No attempt could be generated, the exploit did not compile, it aborted, nothing observable changed, or the payment actually arrived. The reason is stored. |
| STATIC WARNING | The rule has no generator. |

### Unseen realms

`corpus/b01/unseen` (token registry) and `corpus/b05/unseen` (ticket sale) were written after the generators. Their first run used unchanged generators:

| Finding | First run | Now |
|---|---|---|
| B01 `Listed() []*Token` | PROVEN (`Mint` via the slice) | PROVEN |
| B01 `BySymbol(symbol) *Token` | PROVEN (key `"GNOT"` taken from the source) | PROVEN |
| B01 `NextListingID() *seqid.ID` | **NOT REPRODUCED**: `Next()` ran, but `Render()` does not show the counter | PROVEN via getter evidence (counter 1 → 2, re-read through a fresh `NextListingID()` call) |
| B05 `BuyTicket(cur, eventID)` | PROVEN on attempt 1 (amount from `ticketPrice`, event ID `"gnome-con"` from the source) | PROVEN |

The one change made after the first run is generic. For known `/p/` types, the generator reads the leaked object through the public getter before the attack and through a fresh getter call after it (CLAUDE.md §7: "Render() output (or a public getter)").

## Registry realm (2026-11-24)

`realms/r/bouncer/v0` is checked three ways:
- `gno test` (10 tests and 4 filetests);
- the self-scan (`TestSelfScan`: no findings);
- end to end on a local **gnodev** node with real `gnokey` transactions.

| Question | Result |
|---|---|
| What does `init(cur realm)` see as `cur.Previous()` on a chain? | **The deployer.** On gnodev, `Admin()` returned the deploy key `g1jg8m…qf5` (test1), which is also the first attester. Under `gno test` the deploying user has an **empty** address, so `init` only takes a valid one, and tests set `admin` directly. |
| Request, attest, events | `RequestScan` emits `ScanRequested` (7.5M gas). `Attest` closes the request, emits `ScanRequestFinished` and `Attested`, and computes 50 / D / not-recommended from two PROVEN High findings (13.9M gas). |
| `Check()` from another realm | **Works, with one constraint.** A `lending` realm deployed with `addpkg` gets `Check(Strict())` false for the B01 vulnerable vault and true for the safe one. **A foreign realm cannot write a `bouncer.Policy{...}` literal**: `cannot allocate gno.land/r/bouncer/v0.Policy in realm ...` (guide §7.3). Custom policies use `Custom(min).With...()`. Pinned by `z_policy_literal_filetest.gno`. |
| `<gno-form exec>` in gnoweb | Renders as `<form class="gno-form" ... data-controller="form-exec">` with the `pkgpath` input. Submitting needs a browser wallet, so it was not exercised headless. |
| Render cost | Passport ≈ 4.7M gas, Noticeboard ≈ 1M. The query limit is `DefaultQueryMaxGas` = 3,000,000,000. |
| IPFS links | gnoweb rewrites ipfs.io links to `ipfs.filebase.io`, so the Passport links there directly. |

### Test gotchas

- **`testing.SetRealm` applies to the frame that calls it.** Called from a helper, it is lost when the helper returns, and the next crossing call runs as the default caller. Call it inline right before the crossing call.
- Use `uassert.AbortsWithMessage(t, cur, msg, func() { F(cross(cur), ...) })`. A `func(cur realm) { F(cur, ...) }` closure calls `F` without crossing, and its panic escapes.

## Testnet deploy (onyx-1, 2026-11-24)

Onyx runs **v1.8.0-rc.1** (commit `fc79041f4`, see `misc/deployments/onyx.gno.land/UPGRADES.md`). CI now pins that commit; the corpus, realms, demo and prover tests all pass on it.

| Check | Result |
|---|---|
| Submission policy | `vm:p:code_submission_policy` = `inert`. `addpkg` parks the package; the approver oracle (gpao) type-checks it off-chain and sends `MsgEnablePackage`. `qpkgmeta_json` shows `"status":"inert"`, `pending:true`, reason "waiting for a package approver to enable it" until then, **and the same reason after a refusal**. |
| Why a package is parked | The status board at https://gpas.onyx.testnets.gno.land (`/?path=<pkgpath>`) gives the verdict. Our registry: "passed, enabling at 03:07:39Z", one hour after the 02:07:39Z verdict. The vaults sat in a shared "in review queue" behind other builders' packages. Nothing in our code was wrong. |
| Deposit cap | Not the cause. Measured on a local node: registry 75,474 bytes = 7.55 GNOT, vault v1 1.04 GNOT, v2 1.06 GNOT, under the 20 / 5 / 5 GNOT caps. The deposit is taken at enable, against the cap stored at submit; a failed enable leaves the package parked. |
| Payable deploy | Refused under `inert` (`-send` with `addpkg`). The demo vault is funded with `Deposit` after it goes live. |
| `maketx run` | `vm:p:run_submitters` allowlists one address, so MsgRun (and the live B05 attack) is not available to us on testnet. The B05 proof runs in `gno test`. |
| CLA | Enforcement disabled on onyx (`r/sys/cla`); our key reads `HasValidSignature` = true anyway. |
| Costs | Three deploys cost 9 GNOT including gas (91 of 100 left before enable). |

Recovery (gnomcp's guidance): if a package stays parked, check the gpas board first. Redeploy to the same path with the same key only after a `rejected` verdict, once the cause is fixed (lint against the chain's release, fund the deposit).

## Prover setup phase (2026-11-24)

An attempt may first seed state as an honest user through the target's own crossing functions (CLAUDE.md §7). Checked in a filetest: `testing.SetRealm(testing.NewUserRealm(addr))` before `victim.F(cross(cur))` inside `main(cur realm)`, then `testing.SetRealm(testing.NewCodeRealm(attacker))` hands control back; `cur` stays the attacker realm. `IssueCoins` to the target plus `SetOriginSend` make a payable call land for real.

| Fixture | Finding | Setup that ran | Result |
|---|---|---|---|
| demo/vault/v1 | B01 `Ledger` | honest `Deposit()`, paying 1000000ugnot | PROVEN, attempt 1: the attacker realm credits itself the honest 1000000 (vault holds 1000000, owes 2000000) |
| corpus/b01/vulnerable | B01 `Balances`, `GetVault` | honest `Deposit(int64(1000000))` | PROVEN, attempt 1 |
| corpus/b05/vulnerable | B05 `Deposit` | honest `Deposit()`, paying 1000000ugnot | PROVEN, attempt 1 |
| corpus/b05/unseen | B05 `BuyTicket` | honest `BuyTicket("gnome-con")`, paying 2500000ugnot | PROVEN, attempt 1 |
| corpus/b01/unseen | B01 x3 | none succeeded (its crossing functions are not open to a plain user) | PROVEN on the no-setup fallback, attempt 3 |

Also fixed: integer literals passed to `strconv` calls (bases, bit sizes) are no longer amount candidates; the demo setup first picked `10` from `FormatInt(amount, 10)`.

## Scanner bot (gnodev, 2026-11-24)

`bouncer bot once` against a local gnodev node, signing with the dev key (admin and attester there), with real `RequestScan` transactions:

| Case | Result |
|---|---|
| Request for `vault/v1` | Source fetched over `vm/qfile` (HTTP `abci_query`), scanned, B01 **PROVEN**, `Attest` (attestation 1) and `AddDetail` sent; the request closed; the workflow's "any open requests?" check flips from yes to no. |
| Request for `vault/v2` | Attested clean (attestation 2); the v1 and v2 Passports show the Versions table with "B01 resolved". |
| Repeat request for `vault/v1` | Closed with "Unchanged since its latest attestation: same source, same rules." (`LatestHashes` matches source hash + rule-set hash). |
| Exploit on the Passport | Marker lines removed and labelled as such; the full report keeps the exact source. |

Design: `prepare` (fetch, scan, prove: runs untrusted code, no secrets) and `submit` (gnokey signing) are separate stages and separate workflow steps. The fetched package gets a fresh `gnomod.toml`; the chain's is never used. Reports are published by hash on the repo's `reports` branch (free, no account); the realm accepts `https://` report URIs, and `ipfs://` stays supported if we add a pinning service.

Not yet run on GitHub Actions or testnet: the registry with these functions is not deployed yet.

## Flaky prover test (2026-11-24, found 2026-11-25)

One unexplained `go test ./internal/prove` failure was seen once on the onyx toolchain (output lost); 120 concurrent runs did not reproduce it. On 2026-11-25 16 concurrent `bouncer prove demo/vault/v1` runs reproduced it once: the first attempt failed with `FAIL ./…/pkg/mod/gno.land/p/nt/avl/v0 [setup failed]`, that is, `gno test` could not load a cached dependency under load (the cache files were not rewritten). Fix: the prover treats `[setup failed]` outside `./target`, and `[test system panic]`, as an infrastructure error, runs the attempt once more, and records it in `proof.infra_retries`. Attempts run one at a time unless `-parallel` (max 4) is given. Never run more than 4 `gno test` processes at once on the dev machine: 24 got the session OOM-killed.

**Likely cause, found 2026-11-25:** a `go test ./...` run (prover, bot and score tests side by side) failed the same way, and this time gno printed `<dir>/pkg/mod/gno.land/p/nt/seqid/v0: modcache already locked` before the `[setup failed]` lines. Concurrent gno processes contend for the module cache lock in `$GNOHOME/pkg/mod`, and the loser reports the cached package as a setup failure. The prover's infra reason now names the lock when gno prints it, and the retry waits 2 s first; the score parity test retries on the same message.

## Training Grounds on a real chain (2026-11-25, gnodev on the onyx tree)

`gnodev local -root ~/src/gno-onyx` with `realms/r/bouncer/grounds{,/b01,/b05}`, transactions signed by gnodev's premined `test1` key in a scratch keybase:

| Step | Transaction | Result |
| --- | --- | --- |
| B05 exploit | `maketx run -send 1000ugnot` script calling `b05.Tip(cross(cur))` | credited 1000; the jar holds 0 ugnot (MsgRun: the package address is the caller, so the coins never leave); invariant 🔴 Broken |
| B05 claim | `maketx call Claim` | OK; on the board |
| B01 honest deposit | `maketx call Deposit -send 500ugnot` | OK |
| B01 claim before exploit | `maketx call Claim` | aborts: "not broken for your address: the ledger credits you 500 ugnot and you paid 500" |
| B01 exploit | `maketx run` script: `b01.Ledger().Set(string(cur.Address()), int64(1000000))` | credited 1000000 |
| B01 claim | `maketx call Claim` | OK; the grounds page lists both claims by block |

Both grounds are also scanned (one finding each: B01, B05) and PROVEN by `bouncer prove`.

**Testnet (2026-11-27).** All three grounds passed the approver and are live
on onyx-1: `vm/qpkgmeta_json` gives `"status":"live"` at heights 1389777
(b01), 1389782 (b05) and 1389787 (grounds), so dependencies went in before
the parent. The approver page's empty "On chain" column was stale. `Broken()`,
`Hunters()` and `Board()` answer through `vm/qeval`, and the web app's parsers
are tested on real output from a broken-and-claimed gnodev run
(`web/src/lib/grounds.test.ts`).

## Week-1 checklist

- [x] `testing` helpers can simulate an attacker realm (B01: filetest `PKGPATH`) and a MsgRun payment bypass (B05: `SetRealm` + `runtime.NewRealm` + `SetOriginSend`)
- [x] `vm/qfile` returns a package's full source on testnet: `-data <pkgpath>` lists files, `-data <pkgpath>/<file>` returns the file (checked on `p/nt/avl/v0`, identical to the mainnet copy)
- [~] gnoweb renders a `data:` SVG inside a Markdown image: gnoweb's image policy (`AllowSvgDataImage`, onyx release) rejects every `data:` URI except `image/svg+xml`; on gnodev the Passport's badge comes out as `<img src="data:image/svg+xml;base64,...">`. Still to confirm on testnet once the registry is live.
- [~] `<gno-form exec>` works for `RequestScan`: renders as an exec form in gnoweb (gnodev); submitting through a wallet is not yet tested
- [x] `Check()` can be called cross-realm under crossing rules (gnodev, `lending` realm). Policies come from constructors, not literals.
- [ ] A scheduled GitHub Action run is fast enough
- [ ] The name "Bouncer" isn't taken in awesome-gno or on DoraHacks

## Lending realm and policies on a real chain (2026-11-25, gnodev on the onyx tree)

`gnodev local -root ~/src/gno-onyx` with the badge, `bouncer/v2`, `vault/v1`, `vault/v2` and `lending/v1`. Deployer and signer: gnodev's `test1` key, which becomes the registry admin (first attester) and the lending owner.

| Step | Result |
| --- | --- |
| `Attest` vault/v1 (`B01,high,PROVEN`, dep avl) and vault/v2 (clean, dep avl) | OK |
| `Check(v1, Standard())` / `Check(v2, Standard())` / `Check(v2, Strict())` | false / true / false (avl unverified) |
| `lending.Integrate(vault/v1)` | refused: "did not pass Bouncer's Standard policy: 73 / C, 🔴 not recommended for integration" (73 = 75 − 2 for the unverified avl) |
| `lending.Integrate(vault/v2)` | OK; `Accepted()` lists it |
| `Attest` `gno.land/p/nt/avl/v0` (clean) | OK; `Check(v2, Strict())` now **true**, v2 scores 100 |
| `lending` Render on gnoweb | accepted table with live status, badge as `<img src="data:image/svg+xml;base64,…">`, Integrate form |

## Scan of the gno repo's examples (2026-11-25)

`bouncer scan` on every package in `examples/` of the onyx release (`fc79041f4`, what onyx-1 runs): **328 packages** (every directory with a `gnomod.toml`, `quarantined/` included), all rules (B01, B03, B04, B05, B08, B10), scan only. Every finding was checked by hand against the source.

**First pass: 17 findings in 9 packages. Three were false alarms, all fixed, each with a regression test (`TestExamplesFalseAlarms`):**

| Finding | Why it was wrong | Fix |
| --- | --- | --- |
| B01 `r/gov/dao/impl/v0` `GetInstance` (impl.gno:69) | The getter authenticates its caller: `rlm.IsCurrent()`, then panics unless `rlm.PkgPath()` is the loader realm. It hands the `*GovDAO` to one trusted realm on purpose. | B01 skips getters that check a realm parameter with `IsCurrent()` and panic unless its `PkgPath()`/`Address()` (or `Previous()`'s) matches. Both checks are required. |
| B03 `r/tests/vm` `ExecRlm` (tests.gno:119) | Non-crossing; the callback's only reference parameter is a `realm`, and the realm handed over is the one its caller passed in, not this realm's capability. | A callback whose only reference is a `realm` is flagged only when the call passes the function's own crossing `cur`. |
| B08 `quarantined/r/n2p5/loci` `Set` (loci.gno:25) | `store.Set(0, cur, b)` passes `cur` as an authentication argument; the realm value is not stored. | For Set-like methods, only the last argument (the stored value) counts. |

**Second pass: 14 findings in 7 packages, all true matches, all in `r/tests/vm/*`.** That folder's README says these realms are "only useful for file realm tests"; they use the patterns on purpose:

| Rule | Where | Notes |
| --- | --- | --- |
| B04 ×13 | `r/tests/vm` (tests.gno:37, :104), `crossrealm` (:154, :189, :190), `crossrealm_b` (`fooer.Foo`, :19), `crossrealm_e` (`TransferOwnership` :30, `TransferToken` :37), `curchain_b` (:43), `subhost` (:44, :45), `subtests` (:13, :25) | `unsafe.PreviousRealm()` inside functions taking `cur realm`. In `crossrealm_e` it decides authority (owner check, token transfer), which is what §5.8 warns about; elsewhere it prints or returns the realm for tests. |
| B03 ×1 | `r/tests/vm` `ExecSwitchRlm` (tests.gno:130) | Passes this realm's own `cur` to a caller-supplied callback: a `/p/` function handed it runs with, and holds, the realm's authority (§3C). |

No finding in any package outside the VM test realms. This measures false alarms only: there is no ground truth for what the examples *should* contain, so it says nothing about missed bugs.

## Scan of the examples with B11, B13 and B14 (2026-11-28)

Same 328 packages (onyx `fc79041f4`), all nine rules. Every new finding was
checked by hand against the source.

**First pass: 11 new findings. Four were false alarms, all fixed, each
reduced to its shape in `TestExamplesFalseAlarmsRenderRules`:**

| Finding | Why it was wrong | Fix |
| --- | --- | --- |
| B13 `archive/keystore` `Render` | A closure parameter `key` in one switch case was taken for the tainted path segment `key := args[2]` of another case: taint followed names, not variables. | B13 re-parses the file with Go's object resolution and tracks taint per declared variable. |
| B13 `docs/registry` `Render` | The segment only reaches the page through `sanitize.InlineText(name)`, but `name` appearing anywhere in a return made it an "output variable". | Output variables are only those returned directly or in a `+` chain (or `b` in `b.String()`). |
| B13 `demo/math_eval` `Render` | The path is echoed only after `evalint32.Parse(p)` succeeded, with `if err != nil { return }`: digits and operators, no Markdown. | A value passed to a call whose error Render checks is treated as validated. |
| B14 `sys/validators/v0` `AssertGenesisValopersConsistent` | The tree it walks is grown only by `NotifyValoperChanged`, which authenticates its caller in a helper (`assertValopersCaller(0, cur)`). | Growth in a function that hands its realm to a same-package helper is not counted. |

**Second pass: 7 new findings in 7 packages, all true matches.** With the
14 earlier ones: **21 findings in 14 packages, 0 false alarms.**

| Rule | Where | Notes |
| --- | --- | --- |
| B13 | `docs/hello` (hello.gno:10) | `"# Hello, " + path`: the very shape the review guide's §10 marks WRONG. |
| B13 | `tests/vm/deep/very/deep` (render.gno:8) | `"hi " + path`, a VM test realm. |
| B13 | `archive/echo` (echo.gno:12) | Returns the path as is, on purpose ("test forbidden characters, for pentesting"). |
| B13 | `archive/boards`, `archive/groups` (render.gno) | "does not exist: " + the URL segment. Archived (quarantined) realms. |
| B13 | one more realm, also deployed on mainnet | Its error page echoes a URL segment unescaped. Low impact. Not named here, as it is live on mainnet (it is the census's one finding); it goes to its authors privately. |
| B11 | `miko/calculator` (calculator.gno:216) | `Render` assigns the package variable `displayVal`; a quarantined realm. |

As before, this measures false alarms only: there is no ground truth for
what the examples should contain, so it says nothing about missed bugs.
