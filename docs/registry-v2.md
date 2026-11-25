# Registry bouncer/v2: deploy runbook

`bouncer/v2` carries both design fixes:
- **No policy accepts a red verdict.** `Standard()` is now score ≥ 75 with no
  PROVEN Critical or High finding.
- **Dependency trust.** API 2 computes it live, and the bot attests core
  packages from real scans.

It also has the 3-field `LatestHashes` and the hunters link. `bouncer/v1`
stays live but frozen. Attestations do not carry over, so everything is
attested again on v2.

| # | Who | Step |
| --- | --- | --- |
| 1 | Benny | `bash scripts/deploy-testnet.sh` (only `bouncer/v2` is new; live or parked paths are skipped). Wait for the approver: https://gpas.onyx.testnets.gno.land/?path=gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v2 |
| 2 | Benny | `bash scripts/add-attester.sh g1ed4syrr7g54yks8lv36ayluwt56c4ds6rv59m6` (defaults to `bouncer/v2`) |
| 3 | Claude | Switch `REGISTRY` and `DEPENDENCY_ROOTS` in `bot.yml`, the CLI's `defaultRegistry` and the action's default `registry` to `bouncer/v2`; push |
| 4 | Claude | Run the bot by hand with **dependencies** checked: attests badge, avl, cford32, markdown/sanitize, seqid (skips unchanged ones) |
| 5 | Benny | `RequestScan` vault/v2 on the v2 Noticeboard; Claude runs the bot; then the same for vault/v1, then for `bouncer/v2` itself (self-scan, §4 item 7) |
| 6 | Benny | `bash scripts/deploy-testnet.sh` again once `bouncer/v2` is live: deploys `lending/v1` (skipped until then) |
| 7 | Claude | Check on chain: `Check(vault/v1, Standard())` false, `Check(vault/v2, Strict())` true, v2 Passport dependencies all 🟢; then the owner key calls `Integrate` on `lending/v1` for v1 (refused) and v2 (accepted) |

The bot is funded with 100 testnet GNOT; each Attest or AddDetail costs a
1 GNOT gas fee at most (`-gas-fee 1000000ugnot`).
