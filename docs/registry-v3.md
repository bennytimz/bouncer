# Registry bouncer/v3: deploy runbook

`bouncer/v3` (`realms/r/bouncer/v3`) is the final registry for the
submission. `bouncer/v2` stays live and frozen: `realms/r/bouncer/v2` holds
its deployed source (`2dabb23`) so `lending/v1`, which imports it, still
builds and tests. Attestations do not carry over; everything is attested
again on v3.

## What v3 adds over the live v2

- **Registry API 3.** `APIVersion()` = 3; the bot detects it.
- **Disputes with a deposit, settled by a re-scan.** `Dispute` takes exactly
  1 GNOT (`-send 1000000ugnot`, direct call only: `IsUserCall()` guards the
  deposit). `OpenDisputesText` queues a re-scan; the bot settles with
  `SettleDispute` (different report hash: upheld, attestation `Disputed`,
  refund; same hash: rejected, deposit kept) or `ResolveDispute` under newer
  conditions. An open dispute changes no policy. Policy option
  `WithDisputed()` (was `WithOpenDisputes()`).
- **Census on-chain.** `PublishCensus` (attesters) and `LatestCensus()`, plus
  the `:census` page.
- **Wanted posters** (`:wanted`, `:wanted/<rule>`) and guidance for all six
  rules, with `Severity` and `Vulnerable` code in `RuleGuidance`.
- **Gas DoS fixes** from `docs/security-review.md`: per-package indexes for
  requests and disputes, so nobody can make `Check()` or `Attest` costlier
  by filing on other packages.
- **Requests record their attestation.** `Request.Attestation` (appended
  field): the new attestation for "attested", the package's latest one for a
  "closed" request (such as unchanged source). The web tracker links it.
- Page polish: verdict alert on the Passport, Recent Passports only for
  requested packages, "How it works" on the Noticeboard.

Not in v3 (decided 2026-11-28): a "scanning" stage (`ClaimRequests`) needs a
signed transaction before the untrusted scan runs, which the bot's split
(`prepare` has no secrets) does not allow; and dependency parent links are not
stored, because the web app reads import edges from each package's on-chain
source.

## Checked before handing over (2026-11-28)

- `gno test` on `realms/r/bouncer/v3`, `realms/r/bouncer/v2`, `demo/lending/v1`,
  `demo/lending/v2`; `go test ./...` (incl. `TestMatchesRealm` against v3 and
  the self-scan); `bouncer gate realms/r/bouncer/v3 demo/lending/v2`: both
  100 / A.
- Local gnodev (onyx tree) with badge, v3, vault v1/v2, lending/v2:
  `RequestScan` → `Attest` (request records attestation 1); a second request
  closed as unchanged records attestation 1; `PublishCensus` →
  `LatestCensus()`; `Dispute` without a deposit refused ("a dispute needs a
  deposit of exactly 1000000ugnot"), with 1 GNOT accepted and listed by
  `DisputesFor` and `OpenDisputesText`. The web app's parsers are tested on
  that exact output (`web/src/lib/registry.v3.test.ts`), and the Passport's
  dispute form, the census page and the request tracker were rendered
  against it.

## Steps

| # | Who | Step |
| --- | --- | --- |
| 1 | Benny | `bash scripts/deploy-testnet.sh`: deploys `bouncer/v3` (live or parked paths are skipped; `lending/v2` waits until v3 is live). Approver: https://gpas.onyx.testnets.gno.land/?path=gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3 |
| 2 | Benny | Once live: `REGISTRY=gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v3 bash scripts/add-attester.sh g1ed4syrr7g54yks8lv36ayluwt56c4ds6rv59m6` |
| 3 | Claude | Merge the `switch-v3` branch: bot, CLI, gate action, scripts, agent skill and web config default to v3; README and docs links. Redeploy the web app |
| 4 | Claude | Run the bot with **dependencies**: badge, avl, cford32, markdown/sanitize, seqid |
| 5 | Benny | `RequestScan` vault/v2, vault/v1 and `bouncer/v3` (self-scan) on the v3 Noticeboard or the web app; Claude runs the bot after each |
| 6 | Benny | `bash scripts/deploy-testnet.sh` again: deploys `lending/v2` against v3; then `RequestScan` it |
| 7 | Claude, then Benny | Claude: fresh `bouncer census` (new 30-day window), every finding read by hand, `docs/census.md` and the web fallback updated. Benny: `bash scripts/publish-census.sh census.json` (bot key, asks for its password) |
| 8 | Claude, then Benny | Claude checks `Check(vault/v1, Standard())` false and `Check(vault/v2, Strict())` true; Benny (the lending owner) calls `Integrate` on `lending/v2` for v1 (refused) and v2 (accepted) |
