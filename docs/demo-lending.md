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

## Policy: `Standard()`

From registry `bouncer/v2`, no policy accepts a red verdict (any PROVEN
Critical or High), and `Standard()` is score ≥ 75 with no PROVEN Critical or
High. On `bouncer/v1` (the old definition) `Check(vault/v1, Standard())` was
true on testnet, since v1 is exactly 75 with a PROVEN High; that is why the
definition changed.

| Expression (bouncer/v2) | vault/v1 (75, PROVEN High) | vault/v2 (clean, imports avl) |
| --- | --- | --- |
| `Standard()` | false (red) | true (98 while avl is unverified, 100 after) |
| `Strict()` | false | true once avl and the rest of its import tree are attested clean |

The bot's `dependencies` run attests the core packages our realms import
(badge, avl, cford32, markdown/sanitize, seqid at the last count) from real
scans, so Strict accepting v2 rests on those scans, not on names. The
lending realm uses `Standard()`; the demo can also show `Strict()`.

## Order of work

1. `bouncer/v2` live, the bot an attester there, vault/v1 and v2 requested
   on it, and a `dependencies` bot run (see `docs/registry-v2.md`).
2. Build `demo/lending/v1`, with Gno tests for the reject paths (unattested,
   not admin). The accept path needs a registry attestation, which `gno test`
   cannot set up (empty init caller, so no admin to add an attester). Test it
   on gnodev with the registry, both vaults and real `Attest` calls instead,
   and record the result in `docs/verification.md`.
3. Gate it: `bouncer gate demo/lending/v1` must pass (add it to the CI gate
   job), so the integrator itself is clean.
4. Deploy after `bouncer/v2` is live, importing it. If the final registry
   deploy (Dec 12) moves to `/v3`, the lending realm moves with it.
5. Add it to `scripts/deploy-testnet.sh`, after the registry.

Estimate: half a day including the gnodev check.
