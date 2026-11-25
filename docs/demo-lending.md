# Demo lending realm (plan)

For §15 step 7: a small lending realm that asks Bouncer before it accepts a
vault, so the demo can show `Check()` rejecting vault/v1 and accepting v2.

## What it is

- Repo: `demo/lending/v1`. Chain: `gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/lending/v1`.
- One write, `Integrate(cur realm, vault string)`. It runs `cur.IsCurrent()`,
  then `bouncer.Check(vault, policy)`. It panics with a readable reason if the
  check fails ("vault/v1 did not pass Bouncer: 75 / B, PROVEN finding"), and
  on success stores the path and emits `Integrated`. Only the admin
  (deployer, from `init(cur realm)`) can call it, so strangers cannot fill
  the list.
- Reads: `Accepted() []string` (a copy), `Render`. Render shows the accepted
  vaults, the policy in words, a `<gno-form exec="Integrate">` for the demo,
  and for each vault in the form's suggestions the live `Score()` and badge
  from the registry.
- No coins and no lending maths. It is a stand-in that shows the integration
  pattern. Saying more would overclaim.

## Policy: `Custom(75)`, not `Standard()` or `Strict()`

Checked on testnet on 2026-11-25 against `bouncer/v1`:

| Expression | Result |
| --- | --- |
| `Check(vault/v1, Strict())` | false |
| `Check(vault/v1, Standard())` | **true** (Standard allows PROVEN High; v1 is 75 with a PROVEN High) |
| `Check(vault/v1, Custom(75))` | false |

- `Standard()` would accept v1, which breaks the demo story.
- `Strict()` requires verified dependencies. From the next registry deploy
  (API 2), v2's dependency `gno.land/p/nt/avl/v0` counts as unverified unless
  it is attested itself, so Strict would reject v2 too.
- `Custom(75)` (no PROVEN finding, score ≥ 75) rejects v1 and accepts v2
  (100, or 98 with one unverified dependency under API 2).

## Order of work

1. Waiting on Benny: `RequestScan` for vault/v2 so it has an attestation.
   `Check` refuses unattested packages, so v2 currently returns false.
2. Build `demo/lending/v1`, with Gno tests for the reject paths (unattested,
   not admin). The accept path needs a registry attestation, which `gno test`
   cannot set up (empty init caller, so no admin to add an attester). Test it
   on gnodev with the registry, both vaults and real `Attest` calls instead,
   and record the result in `docs/verification.md`.
3. Gate it: `bouncer gate demo/lending/v1` must pass (add it to the CI gate
   job), so the integrator itself is clean.
4. Deploy after the final registry deploy (Dec 12), importing that `/vN`.
   A lending realm deployed now against `bouncer/v1` would need a `/v2`
   later anyway. If the demo is recorded before Dec 12, deploy
   `lending/v1` against `bouncer/v1` as a rehearsal, and the final one at
   the next free `/vN`.
5. Add it to `scripts/deploy-testnet.sh`, after the registry.

Estimate: half a day including the gnodev check.
