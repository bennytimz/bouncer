# DoraHacks submission

Project name: **Bouncer**. Not "Gno"-prefixed, and nothing here implies an
official Gno.land connection.

Before submitting (Dec 17): upload `demo/video/bouncer-demo.mp4` to YouTube
(title "Bouncer: no exploit, no claim", subtitles from
`demo/video/bouncer-demo.srt`) and put its link in the table below; run
`docs/go-public.md` first so the repository and report links resolve. Every
other link below is live and was checked on 2026-11-28.

## Tagline (under 80 characters)

> Bouncer: no exploit, no claim. Exploit-proven security verdicts for Gno.land.

## Short description (about 280 characters)

> Not an AI opinion. Evidence. Bouncer scans Gno.land realms against the
> security guide, proves serious bugs by running a generated attacker realm,
> and records deterministic verdicts on-chain. Realms call `Check()` to
> refuse what fails: live, a lending desk refused a proven-buggy vault.

## Long description

### The problem

On Gno.land, realms call each other directly, and the security guide lists
bug classes that only make sense in this model: a getter that leaks a pointer
into state, a payment guard a `maketx run` script can bypass, a callback that
runs with the realm's authority. A scanner that only warns produces noise
people learn to ignore, and a model's opinion can't be checked or repeated.
And a realm that integrates another realm has no on-chain way to ask "is
this safe enough for me?".

### Not an AI opinion. Evidence.

- **Deterministic and exploit-proven.** Same source and rules, same report,
  byte for byte. Serious findings come with an attacker realm that ran
  against the exact source and changed its state: PROVEN, or it stays a
  warning.
- **Measured precision.** All 328 packages of the Gno repo's `examples/`:
  21 findings, every one checked by hand, 0 false alarms (the false alarms
  found while building the rules were fixed, each with a regression test).
  Every mainnet census warning was checked by hand too.
- **Enforced on chain.** Other realms call `Check()` and refuse what fails.
  On the testnet a lending desk refused `vault/v1` and accepted the fixed
  `vault/v2`, live.
- **Responsible disclosure.** Mainnet results are published as aggregates
  only; findings go to authors privately.

### What Bouncer does

One journey, live on the onyx-1 testnet:

1. **Request.** The author asks for a scan from the web app (Adena) or the
   gnoweb Noticeboard form.
2. **Scan.** The scanner bot (a GitHub Action) fetches the source from the
   chain and checks it against nine rules taken from the Gno security and
   contract review guides.
3. **Prove.** For bugs with a generator (B01 leaked pointers, B03
   untrusted callbacks, B05 bypassable payment guards), Bouncer writes an
   attacker realm and runs it against the exact source. If the victim's
   state changes without authority, the finding is **PROVEN**, with the
   attacker code and the before/after as evidence. If the exploit doesn't
   land, it stays a warning: never "safe".
4. **Passport.** A page per package, in the web app and in gnoweb: score, grade and verdict
   (public, deterministic formula), each finding with its meaning, danger,
   fix and why the fix works, the proof, dependency trust, and every `/vN`
   side by side.
5. **Attest.** The realm stores the attestation and computes the score
   itself; attesters cannot submit one. A fixed `/v2` is scanned again and
   the history shows the bug resolved.
6. **Verify.** Any realm calls
   `bouncer.Check(pkgpath, bouncer.Standard())` and refuses packages that
   fail. Any PROVEN Critical or High fails every policy.

In the demo, the vault's v1 leaks its ledger through a getter. Bouncer proves
it (an honest user deposits, the attacker copies the balance to itself):
**75 / 100, grade B, red**. The grade looks fine, but the bug is proven.
The fixed v2 scores **100, grade A, green**, and a lending desk realm
refuses v1 and accepts v2 through `Check()`. Bouncer's own registry passes
its own scan with **100, grade A**.

### Also

- **Web app:** https://bouncer-scan.vercel.app reads everything live from
  the registry: an explorer of every Passport, scan requests with a live
  tracker, Wanted posters for each bug class, a policy builder that runs
  `Check()` live, a badge maker, the Training Grounds and the census. It
  holds no data of its own; gnoweb shows the same Passports without it.
- **Live badge:** `Badge(pkgpath)` returns an inline SVG for any realm's
  page.
- **Dependency trust:** the bot walks the on-chain import tree; each
  dependency shows as Verified, At risk or Unverified, live.
- **Disputes:** anyone can dispute an attestation (refundable deposit); the
  bot re-scans under the exact same conditions and settles it by the report
  hash, since reports are deterministic.
- **Training Grounds:** deliberately vulnerable realms to break, with a
  `Claim()` that only works after a real exploit, and a hunters board.
- **CI and agents:** `bouncer gate` as a GitHub Action that also uploads
  SARIF to GitHub code scanning; `bouncer mcp`, an MCP server with scan,
  prove, check and rules tools; and an agent skill. Authors can mark an
  intended finding with `//bouncer:ignore <rule> <reason>`: it shows on the
  Passport as "suppressed by author", is still scored, and is never counted
  as resolved.
- **Checked against real code:** all 328 packages of Gno's `examples/`, and
  a census of the 55 most active realms on mainnet (332 files, mean score
  99.9, one warning), published on-chain as totals only. No realm is named.

### What we promise, and what we don't

Every finding labelled PROVEN includes an exploit that reproduces the
reported behaviour under the tested conditions. A high score means Bouncer
found no issues with its current rules. It is not a guarantee of safety.

### Built with

Go (scanner, prover, bot, CLI), Gno (registry realm, badge package, demo and
practice realms), `gno test` for the proofs, gnoweb pages rendered by the
realm, a Preact web app on Vercel reading the chain directly, GitHub Actions
for the bot. Free tools only.

### Links

| | |
| --- | --- |
| Demo video | https://youtu.be/kSfiDm8AZrk |
| Web app | https://bouncer-scan.vercel.app |
| Repository | https://github.com/bennytimz/bouncer |
| Noticeboard | https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3 |
| Proven bug (vault v1) | https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3:realm/gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v1 |
| The fix (vault v2) | https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3:realm/gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v2 |
| Lending desk (`Check()`) | https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/lending/v2 |
| Training Grounds | https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/grounds |

