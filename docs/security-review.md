# Security review of the registry realm (2026-11-25)

A fresh-eyes review of `realms/r/bouncer/v2` (which ships as `bouncer/v3`
on Dec 12) against the [security guide](https://docs.gno.land/resources/gno-security-guide)'s
§8 checklist. The question was: what can an attacker, as a user or as a
realm calling us, abuse in requests, attestations, disputes, `Check`,
`Badge` and `Render`? Every file was read; tests are in
`realms/r/bouncer/v2/security_test.gno`.

## §8 checklist

| Item | Result |
| --- | --- |
| Logic-data types declared in this realm; `/p/` types only in lowercase vars | ✅ All types (`Attestation`, `Finding`, `Request`, `DisputeRecord`, `Policy`, `Dep`, ...) are ours; `avl.Tree` and `seqid.ID` live in lowercase package vars. |
| Every exported function is a pure read or a crossing function with `cur.IsCurrent()` | ✅ All 11 writes check `cur.IsCurrent()` and take the caller from `cur.Previous()`. Reads return values or fresh copies (`copyAttestation` copies the findings and dependency slices). |
| No exported var or function returns a pointer into state | ✅ No exported vars (constants only); no exported function returns a pointer. |
| Interface parameters gated by a canonical-type assert | ✅ None taken. |
| No caller-supplied callbacks invoked | ✅ None taken; our own `Iterate` callbacks are closures declared here. |
| No pointer treated as proof of authorization | ✅ Authority is the caller's address only (admin, attester allowlist, address-namespace author). |
| Payment guards use `IsUserCall()` | ✅ No payments. |
| No `realm` value stored | ✅ Only `PkgPath()` (in `init`) and addresses. |
| No `test20` import | ✅ |
| Self-scan (`bouncer scan`, all six rules) | ✅ No findings. |

User-written text (dispute notes and resolutions, author replies) goes
through `sanitize.TableCell` / `InlineText`, which escape `<`, `[`, `(`,
`-`, `|` and fold newlines. A note carrying `<gno-form exec="TransferAdmin">`
or a Markdown link renders as plain text (tested). Report URIs, package
paths, rule IDs, file names, function names, versions and hashes are
validated against strict character sets before they are stored. The
`wanted/<rule>` route only echoes rules it knows.

## Findings

### 1. Disputes on any package made `Check()` more expensive everywhere (fixed)

`Check()` looked for open disputes by walking **every dispute ever filed**,
on any package. Anyone can file disputes: one open dispute per address
per package, and addresses are free. `Check()` runs inside integrators'
transactions (the lending realm's `Integrate`), so an attacker could raise
the gas of every integration, and with a few thousand disputes push it
past a transaction's gas limit. The Passport and `DisputesFor` walked the
same list.

Measured with `gno test` (gas of the `Check()` call alone, on a package
nobody disputed):

| | before | after |
| --- | --- | --- |
| no disputes anywhere | 0.70M | 0.70M |
| 300 disputes on another package | **14.8M** | 0.70M |

**Fix:** per-package indexes: disputes by package, an open-dispute count
per package, and an open-dispute set per (package, filer). `Check()` is
one tree lookup. The Passport lists only the newest 10 disputes, with an
"N open of M filed" line, so a package's own page cannot be bloated by
dispute spam either. New read `OpenDisputes(pkgpath)`.
Tests: `TestDisputesOnOtherPackagesDoNotReachCheck`, `TestDisputeBookkeeping`.

### 2. Open requests for any package made every `Attest` more expensive (fixed)

`Attest` closed the package's requests by walking **every open request**.
Anyone can open one request per address. Spam requests made every
attestation, and so the bot's gas spend, grow with them.

| | before | after |
| --- | --- | --- |
| no other open requests | 2.78M | 2.78M |
| 300 open requests for other packages | **34.9M** | 2.84M |

**Fix:** an open-request index per package, kept in step by
`RequestScan`, `CancelRequest`, `CloseRequest` and `Attest`.
Test: `TestAttestClosesOnlyItsOwnRequests`.

### 3. Anyone could make `Strict()` fail for any package (fixed in v3, by design change)

`Strict()` and a bare `Custom(n)` used to require no open disputes, and
filing one was free. So anyone could flip `Check(pkg, Strict())` to false
for any package until an attester resolved it, then file again from a new
address.

**Fix (Benny's decision, 2026-11-25):** an open dispute changes no policy by
itself. It shows on the Passport and queues a re-scan. Filing costs a
refundable 1 GNOT deposit (direct `maketx call` only: `IsUserCall()` +
`OriginSend`, the B05-safe pattern). The bot re-scans under the disputed
attestation's exact conditions and calls `SettleDispute` with the re-scan's
report hash: a different hash upholds it (the attestation is marked
`Disputed`, which `Strict()` refuses, and the deposit is refunded); the same
hash rejects it (deposit kept). Reports are deterministic (checked by
proving three packages twice; infrastructure retries are now left out of
the hashed report). Griefing now costs 1 GNOT per attempt and cannot change
any policy. Forfeited deposits stay in the realm; there is no withdraw.
Tests: `TestDispute`, `TestDisputeBookkeeping`, `TestPrepareAndSubmitDisputes`.

### 4. Request spam costs the bot gas (accepted, bounded)

A request for a package that doesn't exist, or that is unchanged since its
last scan, still costs the bot one `CloseRequest` transaction. The attacker
pays one transaction per request too (no amplification), and the bot
handles at most 5 requests per run (`-limit`), so spend is capped per run.
A batched close in the realm would cut it further; not needed for now.

### Lower-risk notes (no change)

- **History cap.** After 50 attestations of one package, `Attest` refuses
  further ones for it. Only attesters can attest, and the bot skips
  unchanged sources (package source on Gno is immutable), so this needs 50
  rule-set changes. Revisit if it ever gets close.
- **Admin transfer is one step.** A typo in `TransferAdmin` loses the
  admin role. Not attacker-reachable; a propose/accept pair would remove
  the risk.
- **Attesters are trusted.** They choose findings, dependency lists and
  report links; the realm validates the format and computes score, grade
  and verdict itself. Rendering cost per Passport is bounded by the
  attestation limits (64 findings, 200 dependencies, 50 history entries).

## Live `bouncer/v2`

Fixes 1 and 2 ship in `bouncer/v3` (Dec 12). The live `bouncer/v2` keeps
the old linear walks; at hackathon traffic that costs nothing noticeable,
and nobody integrates through `Strict()` on it.
