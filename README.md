# Bouncer

**No exploit, no claim.**

Bouncer is a security scanner for Gno.land realms. It checks code against
the Gno core team's
[security guide](https://docs.gno.land/resources/gno-security-guide), proves
serious bugs with a working attacker realm, and records the verdict on chain.

**Not an AI opinion. Evidence.**

- **Deterministic, exploit-proven verdicts.** The same source and rule set
  give the same report, byte for byte. For the serious rules, Bouncer writes
  an attacker realm and runs it against the target: a finding labelled
  PROVEN ships with the exploit and the victim's state before and after. No
  model guesses, no pattern warning dressed up as a verdict.
- **Measured precision.** Every finding in all 328 packages of the Gno
  repo's `examples/` was checked by hand: 21 findings, all true matches,
  0 false alarms. Every warning from the mainnet census was checked by hand
  too. The false alarms found while building the rules were fixed, each
  with a regression test ([docs/verification.md](docs/verification.md)).
- **Enforced on chain.** Other realms call `Check(pkgpath, policy)` before
  they integrate. On the testnet, the lending desk refused `vault/v1` (bug
  PROVEN, 75 / B) and accepted the fixed `vault/v2`, live.
- **Responsible disclosure.** Mainnet results are published as aggregates
  only. Findings on a live realm go to its author privately.

> A high score means Bouncer found no issues with its current rules. It is not a guarantee of safety.

Bouncer is an independent project. It is not affiliated with or endorsed by
the Gno.land team.

## Live on the Gno testnet (onyx-1)

| What | Where |
| --- | --- |
| **Web app**: Passports, Explorer, the vault story | **https://bouncer-scan.vercel.app** |
| Demo video (2:45, voice-over, subtitles) | [Watch on YouTube](https://youtu.be/kSfiDm8AZrk); scenes and how it was made: [`demo/video/script.md`](demo/video/script.md) |
| Registry: Noticeboard, Passports, `Check()`, `Badge()` | [`r/…/bouncer/v3`](https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3) |
| Demo vault with a proven bug (v1) | [Passport](https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3:realm/gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v1) · [realm](https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v1) |
| The fixed vault (v2) | [Passport](https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3:realm/gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v2) · [realm](https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v2) |
| Lending desk that calls `Check()` | [`r/…/lending/v2`](https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/lending/v2) |
| Training Grounds: break deliberately vulnerable realms, then `Claim()` | [`r/…/bouncer/grounds`](https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/grounds) |
| Badge SVG package | [`p/…/bouncer/badge/v0`](https://latest.testnets.gno.land/p/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/badge/v0) |
| Scanner bot (attester) | `g1ed4syrr7g54yks8lv36ayluwt56c4ds6rv59m6`; [runs](https://github.com/bennytimz/bouncer/actions/workflows/bot.yml), full reports on the [`reports`](https://github.com/bennytimz/bouncer/tree/reports) branch |

`…` is `g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj`. The testnet parks new
deploys until its approver enables them, so a new path can take a while to go
live.

## How it works

One journey, shown in the demo with a small vault:

1. **Request.** The vault's author submits the scan-request form on the
   Noticeboard (`RequestScan`).
2. **Scan.** The scanner bot, a GitHub Action, fetches the source from the
   chain and runs `bouncer scan`.
3. **Prove.** `bouncer prove` writes an attacker realm for each finding and
   runs it under `gno test`. vault/v1's getter leaks its ledger: the
   generated exploit copies an honest user's balance to the attacker's
   address. The finding is **PROVEN**, with the exploit source and the
   vault's `Render()` before and after.
4. **Attest.** The bot records the result on chain. The registry computes the
   score, grade and verdict itself, so an attester cannot submit a score. The
   full JSON report is linked by hash.
5. **Fix.** The Passport explains each finding, why it is dangerous and how to
   fix it. vault/v2 returns a copy instead. Its scan is clean, and its version
   history shows "B01 resolved".
6. **Verify.** Other realms call `bouncer.Check(pkgpath, bouncer.Standard())`
   before they integrate. The lending desk refuses v1 and accepts v2.

### Labels: the only promise we make

Every finding labelled **PROVEN** includes an exploit that reproduces the
reported behaviour under the tested conditions.

| Label | Meaning |
| --- | --- |
| **PROVEN** | The generated attacker changed the victim's state without authority. Evidence: the exploit source and `Render()` before and after. |
| **NOT REPRODUCED** | The generated exploit did not land. The finding stays a warning. This is never "safe". |
| **STATIC WARNING** | The pattern matched, but the rule has no exploit generator yet. |

### Rules

| Rule | Catches | Guide | Severity | Prover |
| --- | --- | --- | --- | --- |
| B01 | An exported function returns a pointer into package state whose type has an exported mutator (`*avl.Tree`, `*T`). Any realm can call the mutator, and the write commits under the victim's authority. | §5.1 | High | ✅ |
| B03 | A realm calls a caller-supplied function and hands it a map, slice or pointer. A top-level function from a `/p/` package runs as the calling realm, so it can write what it is handed. | §3C, §5.3 | Critical | ✅ |
| B05 | `IsUser()` guards a payment read from `OriginSend()`. A `maketx run` script passes `IsUser()`, but its coins never reach the realm. | §5.5 | Critical | ✅ |
| B04 | A crossing function reads its caller from `unsafe.PreviousRealm()`, skipping the frame check that `cur.Previous()` gets. | §5.8 | Medium | static |
| B08 | A `realm` value is stored in state. It can't be persisted, so the function always panics. | §5.7 | Medium | static |
| B10 | Imports `gno.land/r/tests/vm/test20`, whose ledger anyone can mint from. | §4 | Critical | static |
| B11 | `Render` writes package state. Page views run it as a query and throw the write away, while any realm can call it in a transaction and have the write saved with no authority check. | Render is a read | Medium | static |
| B13 | `Render` puts text from its URL path into the Markdown raw, so a crafted link adds headings, links or images to the realm's own page. | [review §10](https://docs.gno.land/resources/gno-ai-contract-review) | Medium | static |
| B14 | A crossing function walks every entry of an avl tree that any caller can grow, so enough entries push it past the gas limit for good. | [review §11](https://docs.gno.land/resources/gno-ai-contract-review) | Medium | static |

"review" is the Gno contract review guide; "§" sections are the security
guide.

Rules work on syntax and stay narrow on purpose. When a rule is unsure, it
does not flag. Each rule's doc comment (`internal/rules/bNN.go`) lists its
known limits.

**Suppressions.** An author who decides a finding is intended can say so on
the line, or the line above: `//bouncer:ignore B13 <reason>`. The finding
is never hidden and never counts as resolved: it stays in the report, the
score and the Passport, marked "suppressed by author" with the reason (the
Passport's code snippet carries the comment). SARIF output marks it as
suppressed, so GitHub code scanning files it away.

### Score, grade, verdict

The formula is public and deterministic. Start at 100 and deduct:

| Finding | Points off |
| --- | --- |
| PROVEN Critical / PROVEN High | 40 / 25 |
| Critical / High / Medium warning | 15 / 10 / 5 |
| Direct / indirect dependency at risk | 10 / 5 |
| Unverified dependency | 2 each, at most 10 |

Grades: A ≥ 90, B ≥ 75, C ≥ 60, D ≥ 40, F below.

Verdicts:
- 🔴 **Not recommended**: any PROVEN Critical or High finding.
- 🟠 **Review**: any Critical or High warning.
- 🟢 **No known Critical or High issues**: otherwise.

vault/v1 shows why the verdict matters more than the grade: it scores
**75 / B**, and the verdict is **red**, because the bug is proven.

Dependency trust is computed live. A dependency counts as **Verified** only if
its own latest attestation is clear. Nothing is trusted by name: the bot
scans and attests the core packages (`p/nt/avl/v0` and others) like any
other package.

## Use it

### Check a package before you integrate it (Gno)

```go
import bouncer "gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3"

func Integrate(cur realm, vault string) {
	// ...
	if !bouncer.Check(vault, bouncer.Standard()) {
		panic("vault did not pass Bouncer")
	}
}
```

| Policy | Passes when |
| --- | --- |
| `Standard()` | score ≥ 75 and no PROVEN Critical or High finding |
| `Strict()` | score ≥ 90, no PROVEN finding, every dependency verified, attestation not disputed |
| `Custom(n)` | score ≥ n, no PROVEN finding, not disputed; loosen it with `.WithProvenMedium()` or `.WithDisputed()`, tighten it with `.WithVerifiedDeps()` |

No policy accepts a red verdict. Build policies with these constructors: a
`bouncer.Policy{...}` literal in another realm panics.

**Disputes** (from `bouncer/v3`). Anyone can challenge an attestation with a
1 GNOT deposit (`gnokey maketx call -func Dispute -send 1000000ugnot ...`).
An open dispute changes no score or policy: it shows on the Passport and
queues a re-scan. The bot re-scans under the disputed attestation's exact
conditions (source, rule set, scanner version, toolchain); reports are
deterministic, so:
- a **different** report hash upholds the dispute: the attestation is marked
  disputed (`Strict()` and a bare `Custom(n)` refuse it) and the deposit is
  refunded;
- the **same** hash rejects it: the deposit stays with the registry.

If the scanner has changed since, the bot attests afresh and closes the
dispute with a refund instead.

Other reads:
- `Score(pkgpath)`
- `Latest(pkgpath)`
- `History(pkgpath)`
- `Versions(pkgpath)`
- `Badge(pkgpath)`: a live `data:` SVG badge for your realm's `Render`

### Request a scan

Open the [Noticeboard](https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3)
and submit the scan-request form with a wallet (Adena). The bot serves
requests every 30 minutes. The result appears at
`…/bouncer/v3:realm/<pkgpath>`.

### Scan your own code (CLI)

You need Go, and the `gno` toolchain for proofs.

```sh
go install github.com/bennytimz/bouncer/cmd/bouncer@latest

bouncer scan -format text ./my/realm   # static findings
bouncer prove ./my/realm > proof.json  # run generated exploits
bouncer gate ./my/realm                # pass or fail against a policy; exit 0 / 1 / 2
bouncer scan -format sarif ./my/realm  # SARIF 2.1.0, for GitHub code scanning
```

`bouncer gate` flags:

| Flag | Effect |
| --- | --- |
| `-policy strict\|standard\|custom` | which policy to apply |
| `-min-score N` | override the minimum score |
| `-prove=false` | scan only, no exploits |
| `-deps` | check dependency trust against the registry |
| `-format json\|markdown` | output format |
| `-summary $GITHUB_STEP_SUMMARY` | also write the Markdown summary to a file |
| `-sarif file` | also write the findings, with their labels, as SARIF 2.1.0 |

### Gate pull requests (GitHub Action)

```yaml
- uses: actions/checkout@v5
- uses: bennytimz/bouncer/.github/actions/bouncer@main
  with:
    paths: |
      realms/r/myapp
      realms/p/mylib
    policy: standard   # or strict, custom
```

The action builds the pinned gno toolchain (cached), then scans and proves
each package. It fails the job if a package does not pass. The job summary
shows each finding with its fix, and for PROVEN ones the exploit and the
before/after evidence. This repo gates its own realms with it, and checks
that the vulnerable demo vault is stopped (`.github/workflows/ci.yml`).

The action also uploads the findings as SARIF to GitHub code scanning, so
they appear on the lines in pull requests and in the Security tab (give the
job `permissions: security-events: write`; code scanning is free on public
repos). Set `upload-sarif: "false"` to skip it; the `sarif` output is the
file's path either way.

### With an AI agent

`bouncer mcp` is a Model Context Protocol server on stdio. Add it to any
MCP client, for Claude Code: `claude mcp add bouncer -- bouncer mcp`. Its
tools: `scan` and `prove` (a local package directory), `check` (a deployed
package and a policy, asked of the live registry) and `rules`. The agent
gets the same deterministic findings and PROVEN exploits as the CLI.

[`skills/bouncer/SKILL.md`](skills/bouncer/SKILL.md) is an agent skill for
Claude Code, Gemini or Codex. It covers the scan, fix and re-check loop, and
checking a realm before integrating it through
[gnomcp](https://mcp.gno.dev) (`gno_eval` on `Check(...)`, `gno_render` on
a Passport).

## Corpus results

Each rule has a vulnerable fixture, a safe fixture (the fix) and an `unseen`
vulnerable fixture, written after the generator to check it was not fitted
to the first one. CI runs the scanner and the prover on all of them. The
table below is generated by that run (`go test ./internal/prove -run
TestCorpusProven`); CI fails if it does not match the code.

<!-- corpus:start -->
| Fixture | Rule | Finding | Result |
| --- | --- | --- | --- |
| `corpus/b01/safe` | B01 | — | no findings |
| `corpus/b01/unseen` | B01 | `registry.gno:85` | PROVEN |
| `corpus/b01/unseen` | B01 | `registry.gno:90` | PROVEN |
| `corpus/b01/unseen` | B01 | `registry.gno:95` | PROVEN |
| `corpus/b01/vulnerable` | B01 | `vault.gno:64` | PROVEN (after an honest-user setup) |
| `corpus/b01/vulnerable` | B01 | `vault.gno:69` | PROVEN (after an honest-user setup) |
| `corpus/b03/safe` | B03 | — | no findings |
| `corpus/b03/unseen` | B03 | `poll.gno:39` | PROVEN |
| `corpus/b03/vulnerable` | B03 | `scores.gno:32` | PROVEN (after an honest-user setup) |
| `corpus/b04/safe` | B04 | — | no findings |
| `corpus/b04/vulnerable` | B04 | `guestbook.gno:15` | STATIC WARNING (no generator) |
| `corpus/b05/safe` | B05 | — | no findings |
| `corpus/b05/unseen` | B05 | `tickets.gno:35` | PROVEN (after an honest-user setup) |
| `corpus/b05/vulnerable` | B05 | `vault.gno:35` | PROVEN (after an honest-user setup) |
| `corpus/b08/safe` | B08 | — | no findings |
| `corpus/b08/vulnerable` | B08 | `guestbook.gno:19` | STATIC WARNING (no generator) |
| `corpus/b10/safe` | B10 | — | no findings |
| `corpus/b10/vulnerable` | B10 | `vip.gno:6` | STATIC WARNING (no generator) |
| `corpus/b11/safe` | B11 | — | no findings |
| `corpus/b11/unseen` | B11 | `recent.gno:17` | STATIC WARNING (no generator) |
| `corpus/b11/vulnerable` | B11 | `counter.gno:19` | STATIC WARNING (no generator) |
| `corpus/b13/safe` | B13 | — | no findings |
| `corpus/b13/unseen` | B13 | `profiles.gno:25` | STATIC WARNING (no generator) |
| `corpus/b13/vulnerable` | B13 | `greeter.gno:8` | STATIC WARNING (no generator) |
| `corpus/b14/safe` | B14 | — | no findings |
| `corpus/b14/unseen` | B14 | `raffle.gno:30` | STATIC WARNING (no generator) |
| `corpus/b14/vulnerable` | B14 | `club.gno:30` | STATIC WARNING (no generator) |
<!-- corpus:end -->

The generators never reuse the hand-written spike tests in the corpus. The
scanner's output must also match `corpus/<rule>/expected.json` byte for byte.

Scanned all 328 packages in the Gno repo's `examples/` (onyx release) with
all nine rules: 21 findings in 14 packages, every one checked by hand and a
true match, 0 false alarms. Most are in the VM's deliberately vulnerable
test realms and in archived or tutorial realms that echo the URL into their
page (the docs' own "Hello, path" example among them). The seven false
alarms found on the way were fixed, each with a regression test:
[docs/verification.md](docs/verification.md).

Mainnet census (2026-11-28): the 55 most active realms on `gnoland-1` over
30 days, 332 files: 1 finding (a B13 warning) in 1 realm, mean score 99.9,
published on chain (`:census`). Every warning was checked by hand; the first
runs' false alarms were fixed in the rules. Aggregate numbers only, in
[docs/census.md](docs/census.md); no realm is named.

## Repository

| Path | What |
| --- | --- |
| `cmd/bouncer` | CLI: `scan`, `prove`, `gate`, `bot` |
| `internal/rules` | One file per rule, with the guide section and known limits |
| `internal/prove` | Exploit generators (`gen/`) and the runner: one temporary workspace per attempt, retried once on toolchain errors |
| `internal/score`, `internal/gate` | The formula and policies (checked against the realm's own code in CI), and the gate |
| `internal/bot`, `internal/chain` | The scanner bot: read requests, fetch source (`vm/qfile`), attest with `gnokey` |
| `realms/r/bouncer/v3` | The registry realm: requests, attestations, disputes, Passports, `Check()`, `Badge()` |
| `realms/r/bouncer/grounds` | Training Grounds: B01 and B05 targets you can break and `Claim()` |
| `realms/p/bouncer/badge/v0` | Pure SVG badge builder |
| `demo/vault`, `demo/lending` | The demo story |
| `corpus/` | Fixtures and expected output per rule |
| `docs/verification.md` | What was verified, on which toolchain, and how |

Bouncer's own registry is scanned in CI (self-scan) and must stay clean.

## Responsible disclosure

Bouncer publishes findings only for our own demo realms and corpus fixtures.
If you find an issue in someone else's live realm, report it to its author
privately. Don't post it.

## License

Apache 2.0. See [LICENSE](LICENSE).
