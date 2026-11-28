# CLAUDE.md — Bouncer

> **Bouncer: no exploit, no claim.**
> A security scanner for Gno.land realms. It checks code against the Gno core team's security guide, proves serious bugs with a working attacker realm, and records the verdict on-chain so other realms can check it before they integrate.

This is our entry for the **Gnome Tavern hackathon** (Gno.land, on DoraHacks). The goal is **1st place**.

- **Submission deadline:** Dec 18, 2026, 02:00 WAT (01:00 UTC). **We submit on Dec 17.**
- **Full spec (source of truth for features):** https://claude.ai/artifact/YNvh19qt8JqyVCjHjoRxJo
- **Owner:** Benny (GitHub: `Bennytimz`)

---

## Status (keep this current; last updated 2026-11-28, final, after the contrast pass)

### Done (all on `main`)
- **Scanner** (`bouncer scan`): loader, B01 and B05, corpus check against `expected.json`, self-scan test.
- **Prover** (`bouncer prove`): B01 and B05 generators from findings, one temp dir per attempt, §7 labels, evidence in the JSON report. **Honest-user setup phase** seeds state through the target's own crossing functions before the attack (§7). All 8 corpus and demo findings PROVEN, 6 with a setup.
- **Corpus:** b01 and b05, each with `vulnerable/`, `safe/`, `unseen/`.
- **Registry realm** (`realms/r/bouncer/v3` in the repo: the final code, ready to deploy, runbook `docs/registry-v3.md`; `realms/r/bouncer/v2` is the live v2's deployed source at `2dabb23`, kept so `lending/v1` builds): requests, attestations (realm computes score, grade, verdict), disputes, replies, attesters, `Check()` (Strict/Standard/Custom), Noticeboard, **Passport** (meaning, danger, snippet, fix + example, why it works, PROVEN exploit + before/after, versions table), **`Badge()`**, bot reads (`OpenRequestsText`, `LatestHashes`), `AddDetail`.
- **Badge package** (`realms/p/bouncer/badge/v0`): pure SVG builder.
- **Scanner bot** (`bouncer bot prepare|submit|once`, `.github/workflows/bot.yml`, every 30 min + manual): tested end to end on gnodev. Reports go to the `reports` branch (not IPFS).
- **Demo vault** (`demo/vault/v1` with the `Ledger()` leak, `v2` fixed).
- **CI** (`ci.yml`) pinned to the onyx release (v1.8.0-rc.1, `fc79041f4`).
- **Flaky prover case (load only):** reproduced 1 in 16 with 16 concurrent proves: `gno test` reported a cached dependency (`gno.land/p/nt/avl/v0`) as `[setup failed]`. The prover now classes that (and `[test system panic]`) as an infrastructure error, retries the attempt once, and records it in `proof.infra_retries`. Attempts run one at a time by default; `bouncer prove -parallel N` (max 4). **Never run more than 4 `gno test` processes at once** (24 got the WSL session OOM-killed).
- **Training Grounds** (`realms/r/bouncer/grounds`, `/b01`, `/b05`): B01 leaky ledger and B05 trusting tip jar, each with a private shadow record (what was really paid / really arrived) so `Claim()` from the breaking address only works after a real exploit; the `grounds` page shows status and the hunters board. The registry links to it (`:hunters`, Noticeboard) but never imports it (a deliberately vulnerable dependency must not count against Bouncer). Verified with real `maketx run` / `call` transactions on a local onyx gnodev (`docs/verification.md`); both PROVEN by `bouncer prove`; CI checks each keeps exactly its one bug. **Live on testnet** (checked 2026-11-27: b01, b05, grounds at heights 1389777/82/87); `Broken`/`Hunters`/`Board` parsing tested on real output from a broken-and-claimed gnodev run.
- **B03 rule + generator** (§3C, §5.3): flags an exported realm function that calls a callback parameter whose signature names no realm-declared type and hands it a reference (map, slice, pointer, `any`, `realm`, ...). The generator writes an extra `/p/` package (`gno.land/p/bouncer/hook`) whose top-level `Hook` matches the signature and writes through what it is handed; a `/p/` function runs as the calling realm, while a closure or another realm's function hits readonly taint (spike filetests in `corpus/b03/vulnerable`). Corpus `vulnerable`, `safe`, `unseen` all PROVEN. Methods are not attacked yet.
- **CI gate** (`bouncer gate`, `internal/gate`, `.github/actions/bouncer`): scan + prove + the §8 formula (`internal/score`, checked against the realm's own `ScoreFor` by `TestMatchesRealm`) + a policy; exit 0 pass / 1 fail / 2 error; Markdown job summary with the evidence diff and exploit; `-deps` asks the registry's `DepStatus` (API 2). The `gate` job in `ci.yml` runs the action on our own packages (must pass) and on vault/v1 (must fail).
- **Agent skill** (`skills/bouncer/SKILL.md`): label rules, `bouncer scan|prove|gate`, fix loop, integration checks through gnomcp (`gno_eval` `Check(...)`/`Score(...)`, `gno_render` `:realm/<pkgpath>`, `gno_read full=true` + local gate); the `Check`/`Score` expressions were verified on testnet via `vm/qeval`. gnomcp has no built-in onyx profile (`gno_connect` with the gnoweb URL).
- **B04, B08, B10** (static, STATIC WARNING): B04 `unsafe.PreviousRealm()` call in a function whose first param is `realm` (the `unsafe` import alone is not flagged: `OriginSend` lives there); B08 a realm value (realm param, local from one, `.Previous()`, `unsafe.PreviousRealm/CurrentRealm()`) assigned into package-var-rooted state, appended / in a composite literal, or passed to Set/Put/Append/Push/Insert/Store on a package var; B10 the exact `gno.land/r/tests/vm/test20` import. Corpus vulnerable + safe + spike each (B08 spike: Visit panics "cannot persist realm value"; B10 spike: mint via test20's exported ledger, using a workspace stand-in for test20 because it is not on any chain `gno test` fetches from). Guidance + Wanted posters for all six rules.
- **Examples scan** (`docs/verification.md`): 328 packages of the onyx `examples/`; 3 false alarms fixed (B01 caller-gated getter, B03 realm-only callback not given its own `cur`, B08 realm as an authentication argument); the 14 remaining findings are all in `r/tests/vm/*` test realms, true matches.
- **Security review** (`docs/security-review.md`, `security_test.gno`): §8 checklist clean. Fixed two gas DoS paths (anyone could make `Check()` and `Attest` cost more by filing disputes / opening requests on other packages; now per-package indexes, Passport lists the newest 10 disputes). Open decision: anyone can make `Strict()` fail with a free dispute. Fixes ship in `bouncer/v3`.
- **Wanted posters** (`:wanted`, `:wanted/<rule>` in `realms/r/bouncer/v2`, after the v2 submission: ships in `bouncer/v3`): the bug as code, meaning, danger, fix + example, why it works, guide link, Training Ground link, and the packages whose latest scan has the finding (PROVEN first, at most 20 listed, 500 Passports read). Passport findings and the Noticeboard link to them. `:hunters` stays a link to the grounds' board (the registry never imports the grounds).
- **README**: what it does, live testnet links (registry `bouncer/v2`; resolve once it is live), the journey, labels, rules, formula, policies, CLI / Action / Gno / agent usage, and the corpus results table, which `TestCorpusProven` generates from its prover run (CI fails if stale; `-update-readme` rewrites it).
- **Lending demo realm** (`demo/lending/v1`): owner-only `Integrate(vault)` behind `bouncer.Check(vault, bouncer.Standard())`, refusal names the live score and verdict; Render re-checks accepted vaults. Refusal paths in `gno test`; the full accept/refuse flow and `Strict()` flipping once avl is attested verified on gnodev (`docs/verification.md`). Gated in CI. Deploys after `bouncer/v2` is live (`deploy-testnet.sh` skips it until then).
- **Core packages attested from real scans:** `bouncer bot prepare -deps-of <roots>` (bot workflow input `dependencies`) walks the roots' on-chain import trees and attests every dependency like a request (roots excluded, unchanged ones skipped). Dry run on testnet: badge/v0, avl, cford32, markdown/sanitize, seqid, all clean. Most rules target realms, so for a `/p/` package "Verified" mostly means no B01 finding.
- **Dependency trust** (registry API 2, in `bouncer/v2`): the bot walks the on-chain import tree and sends `d,`/`i,` entries; the realm computes Verified / At risk / Unverified live from its own attestations, so scores, badges and `Check()` follow later attestations; the Passport lists the tree as a table (spec asks for an inline SVG: not yet). The bot detects `APIVersion()`; on `bouncer/v1` it still sends 0/0/0.

- **Web app** (`web/`, live at https://bouncer-scan.vercel.app, Vercel project `bouncer-scan`, deployed as prebuilt `dist/` only: `cd web && npm run build && npx vercel deploy dist --prod --yes --project bouncer-scan`). Vite + Preact (React API via `preact/compat`) + wouter + Tailwind v4 + react-query; reads the live registry over the onyx RPC + indexer; `src/config.ts` holds registry/RPC/network (switch to v3 = change `registry` and `disputeOption: 'WithDisputed'`). `npm run build` first runs `scripts/snapshot.ts` (registry snapshot + README corpus table into `src/snapshot/`, gitignored). Details in `web/README.md`.
  - **M0 done**, **M1 done** (Landing with live stats, hero Passport cards and the vault story; Explorer; Passport). Lighthouse mobile median 94 on Landing and Passport, desktop 100/99, CLS 0, a11y 100 (`web/scripts/lighthouse.sh`, median of 3; this machine is noisy).
  - **M2 done**: Request (path check + on-chain existence, Adena `RequestScan`, gnokey/gnoweb fallbacks, queue, live tracker `/request/:id`), Wanted gallery + posters, Integrate (live policy builder, badge maker, CI, agents).
  - **M3 done and deployed** (2026-11-28): Methodology, Training Grounds, Census (live `LatestCensus` from v3, else the published numbers in `config.census`; realm-size chart with coarse buckets, no names), About (not-affiliated note, on-chain links), interactive dependency tree on the Passport (edges read from each package's on-chain source via `vm/qfile`, `src/lib/imports.ts`; falls back to direct/indirect groups), link previews (`scripts/og.ts` after `vite build`: per-route HTML with its own tags plus a 1200×630 card per route, Passports with score/grade/verdict from the snapshot; served by `cleanUrls` in `public/vercel.json`, SPA rewrite goes to `/`). Passport dispute form (1 GNOT deposit via Adena or gnokey) and request tracker attestation link appear on API 3.
  - Tests: `npm test` (vitest, 26) and `npx playwright test` (52 e2e, desktop + mobile, fail on any console error; Adena is stubbed, nothing is signed).
  - **Then:** v3 deploy (Benny; code ready 2026-11-28) → merge branch `switch-v3` (bot, CLI, action, scripts, skill, web config, README/submission links to v3 + lending/v2; rebase it on main first) → re-attest per `docs/registry-v3.md` → fresh census + publish → M4 polish → demo video (Claude owns it; `demo/video/`; the script still names v2/lending/v1 and says what to swap).

### Testnet (onyx-1) package states at 22:56 UTC (2026-11-24)
All passed the approver and are live (checked with `vm/qrender` / `vm/qeval`). Status page: https://gpas.onyx.testnets.gno.land/?path=<pkgpath>.

| Package | State |
|---|---|
| `gno.land/p/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/badge/v0` | **live** (passed 16:42Z) |
| `gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v1` | **live** (passed 16:43Z); bot is an attester; 1 Passport (`vault/v1`) |
| `gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v0` | **live**; older test deploy (no Passport details, badge or bot reads); do not use |
| `gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v1` | **live** (passed 16:59Z) |
| `gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v2` | **live** (passed 16:59Z) |

Training Grounds (`bouncer/grounds`, `/b01`, `/b05`) and `lending/v1`: **live** (checked 2026-11-27; lending/v1 at 1412295, imports bouncer/v2; not used further: lending/v2 against v3 replaces it).
Registry deploy: **`bouncer/v2`** (policies + dependency trust, code at `2dabb23`): **live** (checked 2026-11-25 ~22:30 UTC: `APIVersion()` = 2, admin = Benny, no requests). **Bot is an attester on v2** (2026-11-25); the bot, CLI and gate action now default to `bouncer/v2`. Dependency pass done (Actions run 45714517178): badge/v0, avl, cford32, markdown/sanitize, seqid attested as 1 to 5, all 100 / A. Training Grounds still not rendering (not live) at that check. **Not resubmitted**: the full flow is tested on it as-is. Wanted posters, B04/B08/B10 guidance and everything newer ship in the final registry deploy, **`bouncer/v3` on Dec 12**. v2 accepts B04/B08/B10 findings (rule IDs are checked by form only; `docs/registry-v2.md`).

### Bot
- Address: `g1ed4syrr7g54yks8lv36ayluwt56c4ds6rv59m6` (key `bouncer-bot`, Benny's keybase), 100 GNOT on testnet.

### First live bot run (2026-11-24, Actions run 45508173768)
- `RequestScan` for `vault/v1` through the Noticeboard `<gno-form>` + Adena: worked (tx `79025fcf…`, request 1).
- Bot on Actions (workflow_dispatch, 2m08s): B01 `vault.gno:69` PROVEN (setup: honest Deposit), attestation 1, request closed, report pushed to `reports` (hash matches).
- Passport on testnet gnoweb: 75 / B / red, details, before/after columns. `Badge()` comes through gnoweb as `<img src="data:image/svg+xml;base64,…">` (checked in HTML, not yet by eye in a browser).

### Decisions
- B01 flags only pointers whose type has an exported mutator (readonly taint blocks direct writes).
- A generated exploit that does not compile or does not land is NOT REPRODUCED, never "safe".
- B01 evidence may come from `Render()` or a fresh call to the same public getter.
- The realm recomputes score, grade and verdict; attesters cannot submit a score.
- Other realms build policies with `Custom(n).With...()`; a `bouncer.Policy{}` literal in a foreign realm panics.
- `testing.SetRealm` is called inline in tests, never in helpers.
- Passport details go in with `AddDetail` after `Attest`, set once per finding, by the same attester, 32 KB cap per attestation.
- A rule that disappears is "resolved" only if it was PROVEN; a vanished warning is "no longer detected".
- Versions are grouped by `/vN`; badge color follows the verdict, not the grade.
- Reports on the GitHub `reports` branch, not IPFS; links resolve once the repo is public.
- Prover setup candidates are chosen by structure, never by name; setup never replaces the no-setup attempt.
- Proofs stay on stock `gno test`, which runs every package `init` with an empty caller (`gnovm/pkg/test/imports.go:213`), so a deployer recorded in `init` shows as an empty address. The Passport shows evidence as a diff (changed lines + their table header, `...` for left-out lines); the report keeps the raw output plus `test_environment` explaining this. No gnovm patch; gnodev setup proofs only after Dec 12, if there is time.
- B03 flags a callback only if it is handed a non-scalar (something to write through or act with); `func()` or `func(string) bool` callbacks are not flagged, though the guide is stricter. Interface parameters are not flagged (storage-dependent).
- **No policy accepts a red verdict** (from `bouncer/v2`): any PROVEN Critical or High fails every policy, with no option to allow it. `Standard()` = score ≥ 75 and no PROVEN Critical or High; `Strict()` = score ≥ 90, no PROVEN findings, every dependency verified, no open disputes; `Custom(n)` + `WithProvenMedium/WithVerifiedDeps/WithOpenDisputes`. One `allows()` in the realm; the Go copy (`internal/score`) is checked against it by `TestMatchesRealm` for every policy. The gate and the lending realm use `Standard()`.
- **Disputes (from `bouncer/v3`, decided 2026-11-25):** filing costs a refundable 1 GNOT deposit (direct `maketx call -send 1000000ugnot`). An open dispute changes no policy; it shows on the Passport and queues a re-scan (`OpenDisputesText`, registry API 3). The bot settles (`SettleDispute`) only under the disputed attestation's exact source / rule set / scanner version / toolchain: different report hash = upheld (attestation `Disputed`, refund; `Strict()` and bare `Custom` refuse it, `Standard()` allows it), same hash = rejected (deposit kept). Under newer conditions the bot attests afresh and `ResolveDispute`s (refund, nothing marked). Policy option renamed `WithDisputed()` / `AllowDisputed`. Infra retries are left out of the hashed report so re-scans are byte-identical.
- Concurrent gno processes contend for the module-cache lock ("modcache already locked" → `[setup failed]` on a cached dep); treat it as infra and retry after a pause (`docs/verification.md`).
- Attestations record scanner version `0.1.0+prove.<fingerprint>`. The bot closes a request as Unchanged only when source hash, rule-set hash and that version all match (`LatestHashes` gives all three from the next registry deploy; `bouncer/v1` gives two, so it always re-attests).

### Known gaps
- Dependency trust and the new policies need `bouncer/v2` deployed (runbook: `docs/registry-v2.md`); `bouncer/v1` still gets 0/0/0 and has the old Standard (accepts vault/v1).
- Week-1 checks still open: scheduled Action speed, name availability.
- The repo is private, so report links and Actions minutes are limited until it goes public.

### Next steps
**Benny (`bouncer/v2` is live, bot is an attester):** vault/v2 (attestation 6: 100 / A / green) and vault/v1 (attestation 7: 75 / B / red, B01 PROVEN; `Check(v1, Standard())` false, v2 true; Versions shows "B01 resolved") done 2026-11-25.; `bouncer/v2` self-scan (attestation 8: 100 / A / green). All 3 requests done. **Next: deploy `bouncer/v3`** (`bash scripts/deploy-testnet.sh`; runbook `docs/registry-v3.md`; lending/v2 follows once v3 is live).

**Claude's queue (from 2026-11-25):**
1. ✅ v2 rule-ID check: the live v2 (code at `2dabb23`) accepts B04/B08/B10 findings; no bot filter needed (`docs/registry-v2.md`).
2. ✅ README line on the 328-package examples scan.
3. ✅ Security review (`docs/security-review.md`, `d0fc610`). Dispute griefing fixed by the dispute redesign (below).
4. ✅ Mainnet census (`bouncer census`, `PublishCensus` + `:census` in v3, `scripts/publish-census.sh`). First run flagged 8 findings in 5 realms; **all 8 checked by hand: false alarms**, so no author notes. Rules fixed (`0abed03`): B05 ignores `OriginSend()` read only as `len(...)`/`.IsZero()`/`.IsEmpty()` (coin refusal); B03 flags a method only if an exported var holds its type or an exported func returns it from a package var, and ignores callback calls inside function literals. Examples scan unchanged (14). Rerun: 55 active realms, 343 files, **no findings**, mean 100.0. Fresh run 2026-11-28 (blocks 1136685-1873361): 55 realms, 332 files, no findings; summary `census-private/census-2026-11-28.json` **published on v3** at block 1462523 (tx `xJGS7ZxT…`); `:census` and the site's census page read it live (checked 2026-11-28). `docs/census.md` (aggregate + the three false-alarm shapes, no names) and a README line. Per-realm results stay in `census-private/` (gitignored). Publish on-chain with `publish-census.sh` after v3 is live.
5. ✅ Page polish (v3): Recent Passports lists only packages attested for a request (dependency-only attestations like avl/v0 keep a Passport but stay off the list); Passport opens with a verdict alert (red: what was PROVEN, "do not integrate", link to a newer clean `/vN`; green: "fixed since vN: B01 was PROVEN there and is gone here"); attacker source folded in a collapsed alert; Noticeboard "How it works" line; Wanted posters show bug and fix side by side, danger and fix in alerts. Checked through gnoweb's own Markdown renderer (onyx source): alerts, folding and columns all render.
6. ✅ Web app M0-M3 (see Done), deployed.
7. ✅ v3 registry code (`realms/r/bouncer/v3`, `5a54a2e`): API 3, deposit disputes, census, Wanted, gas fixes, requests record their attestation. Checked on gnodev (`docs/registry-v3.md`). Not in v3: ClaimRequests (needs a signed tx before the untrusted scan), stored dep parents (web reads edges from source).
8. After the v3 deploy: steps 3-8 of `docs/registry-v3.md`; the census needs a fresh run (`census.json`, the old summary, is not on disk; only `census-private/results.json`, which has no window times); then M4 polish and the demo video.

**v3 is live (2026-11-28, block 1461758), bot is an attester, `switch-v3` merged** (bot, CLI, action, scripts, skill, web on v3; bot schedule off until `docs/go-public.md` step 2). Dependencies pass done (Actions run 46081759667): badge, avl, cford32, sanitize, seqid 100 / A; grounds/b01 75 / B red and grounds/b05 60 / C red (true: vulnerable on purpose; labelled in the web app). `lending/v2` live. Site redeployed on v3. Requests on v3 (2026-11-28): 1 vault/v2 → attestation 8, 100 / A / green, `Strict()` true; 2 vault/v1 → 9, 75 / B / red, B01 PROVEN, `Standard()` false, v2 Passport shows "B01 resolved"; 3 bouncer/v3 self-scan → 10, 100 / A, `Strict()` true. All 52 e2e pass on v3; site redeployed with their link previews. 4 lending/v2 → attestation 11, 100 / A, `Strict()` true; `Integrate` (Benny): vault/v1 refused ("75 / B, 🔴 not recommended", simulation only), vault/v2 accepted and listed. Census published. **Runbook `docs/registry-v3.md` is complete.**

**Final stretch (Benny, 2026-11-28: work autonomously to the end, commit + push after each step):** (1) M4 polish: every page at desktop + phone, Lighthouse 90+ on landing and Passport (mobile + desktop), no console errors, all e2e green, screenshots reviewed, redeploy. (2) Demo video `demo/video/bouncer-demo.mp4`: 2:30-3:00, 1080p60, natural female neural voice (check "Gno.land", "Bouncer", "seventy-five"), constant motion, very low CC0/original music (licence noted), burned-in subtitles + .srt; live v3 site, real bot run, real attestations, the real lending refusal as an animated terminal scene, then vault/v2 accepted; review frame by frame. (3) Submission: finalise `docs/submission.md` (YouTube link placeholder only), README pass for v3, `docs/go-public.md` complete, final Status. Final answer to Benny: site link, video path (+ `\\wsl$` path), his remaining steps (upload video, go-public checklist, DoraHacks submit). Progress: see the lines below.
- M4 done (2026-11-28, `404f958`): every page reviewed at 1440 and 412 px; phone fixes (short Passport title, Explore filter grid and wrapping paths, stacked policy table, Wanted paths); first render lighter (snapshot paints first and the live refresh runs when idle, landing sections below the fold mount in idle tasks, Intl-free formatting). 52 e2e + 28 unit green, a11y/best-practices/SEO 100. Lighthouse performance on this WSL box swings 25-99 between runs of the same URL (even /about), so it is not a usable signal here; PageSpeed Insights (Google's servers) had no keyless quota left on 2026-11-28: re-measure there (pagespeed.web.dev) when convenient.
- Demo video done (final cut 2026-11-28: 2:45, 1080p60, re-rendered after the contrast pass, checked frame by frame, no silent stretch, −15 LUFS): `demo/video/bouncer-demo.mp4` (gitignored, Benny uploads it) + `bouncer-demo.srt`; tools in `demo/video/tools` (voice, capture, render, music, mix), how-to in `demo/video/script.md`, music licence `MUSIC.md`.
- Submission prep done: `docs/submission.md` final (YouTube link placeholder `YOUTUBE_LINK_HERE` only), `docs/go-public.md` is a standalone Dec 16 checklist with commands (`web/scripts/check-reports.ts` checks report hashes; all 11 matched via the GitHub API on 2026-11-28), bot schedule pre-written (commented) in `bot.yml`.
- **Contrast pass (2026-11-28, Benny's last brief):** "Not an AI opinion. Evidence." everywhere (landing hero + proof points, README intro, `docs/submission.md`, video). Never name or criticise the other Gnome Tavern scanners.
  - **Rules B11, B13, B14** (static, Medium): B11 `Render` writes package state (spike filetest: another realm's three `Render` calls leave the victim's counter at 3); B13 `Render` writes text from its path unescaped (contract review guide §10; taint per declared variable via object resolution); B14 an exported crossing function walks a whole avl tree that an ungated crossing function grows (review §11). Corpus vulnerable/safe/unseen each.
  - **Examples rescan:** 21 findings in 14 packages, all true, 0 false alarms; 4 false alarms fixed on the way (`TestExamplesFalseAlarmsRenderRules`; `docs/verification.md`). One true B13 is in a realm also live on mainnet: not named anywhere; it is the census's one finding. **Benny: tell its authors privately if you want to** (details in `census-private/`, gitignored).
  - **Census rerun** with nine rules: 55 realms, 332 files, 1 B13 warning (hand-checked, real, low impact), mean 99.9. Republished on v3 by `.github/workflows/census.yml` (bot key from secrets; summary committed as `docs/census-summary.json`, aggregate only).
  - **Suppressions** `//bouncer:ignore <RULE> <reason>` (line or line above; reason required): still scored and shown, never resolved; gate/CLI print "suppressed by author"; SARIF `suppressions`; the web Passport reads it from the snippet.
  - **SARIF 2.1.0:** `bouncer scan -format sarif`, `bouncer gate -sarif file`; the action uploads to code scanning (`upload-sarif`, default true, `continue-on-error`); `ci.yml` uploads only once the repo is public. Validated against the official schema.
  - **`bouncer mcp`:** stdio MCP server (2025-06-18), tools scan, prove, check (live `Check()` + `Score()` via qeval, pkgpath validated), rules. Skill and README mention it.
  - **Bouncer re-attested** with all nine rules: request 5 (`.github/workflows/request.yml`, bot key) → attestation 12, 100 / A.
  - Site redeployed: nine rules, posters for B11/B13/B14 (guidance held in `web/src/lib/rules.ts` since v3 predates them), Passport says how many rules each attestation ran (`rulesIn`), suppression mark, SARIF/MCP on Integrate. 31 unit + 54 e2e green.
- **Remaining, Benny only:** upload the video (YouTube) and put the link in `docs/submission.md`; Dec 16: `docs/go-public.md`; Dec 17: submit on DoraHacks with `docs/submission.md`. The repo stays private and the bot manual until Dec 16.

---

## 1. How to work in this repo (read first)

1. **Verify Gno APIs against source; don't rely on memory.** Gno changed a lot in 2026 (interrealm v2, `cur realm`, `chain/runtime/unsafe`). Before using any stdlib function, check it in `github.com/gnolang/gno` (`gnovm/stdlibs/`, `examples/gno.land/`) or the docs. If gnomcp is installed, use `gno_read` / `gno_eval` against testnet. If something in this file disagrees with the current Gno source, the source wins. Fix this file and tell Benny.
2. **Write tests first, using the corpus.** Every rule starts as a vulnerable fixture plus a safe fixture plus the expected output (section 6). Only then write the rule.
3. **Small, working steps.** Keep `main` green. Run `go test ./...` and `gno test ./...` before every commit.
4. **Never cut the must-haves to add extras** (section 4). Technical quality is 40% of the score.
5. **Ask Benny before** any mainnet transaction, any spend of real GNOT, or publishing anything about a specific mainnet realm's findings.

### Environment

- Benny uses **Claude Code on Windows / PowerShell**, with **WSL Ubuntu** available.
- Run the **Gno toolchain (`gno`, `gnokey`, `gnodev`) in WSL**. Install from source per https://docs.gno.land/builders/install. Do git/GitHub operations from whichever side the repo is cloned on, and keep identity consistent (below).
- The Go CLI must work on Windows and Linux. **Normalize paths with `filepath.ToSlash` before comparing or matching.** A Windows scan that silently reports zero findings because of backslashes is a known failure mode here. If a scan looks suspiciously clean, spot-check the raw files.
- **Free tools only.** No paid APIs, no paid hosting. The scanner bot runs on GitHub Actions (free for public repos).
- **CI needs network or a cache for Gno deps.** `gno test` downloads `/p/` dependencies that aren't in the workspace (e.g. `gno.land/p/nt/avl/v0`) from mainnet into `$GNOHOME/pkg/mod` (default `~/.config/gno/pkg/mod`). Cache that directory in GitHub Actions with `actions/cache`.

### Git rules

- Commit as **Bennytimz** (primary account). Set `user.name` / `user.email` repo-locally.
- **No Claude attribution anywhere.** No "Generated with Claude Code", no `Co-Authored-By: Claude` trailers in commits or PRs. Make sure `~/.claude/settings.json` has `"includeCoAuthoredBy": false`.
- **Never commit keys, mnemonics or `.env` files.** The bot key lives only in GitHub Actions secrets. Add `.gitignore` entries up front.
- Conventional commits (`feat(scan): add B01 rule`, `test(corpus): b05 fixtures`).

---

## 2. Hackathon requirements (must all be true at submission)

- [ ] Live deployment on the Gno.land **testnet** (Onyx, `onyx-1`), with deployment links
- [ ] Public GitHub repo
- [ ] Real Gno component (our realms and packages)
- [x] README: what it does and how to use it (links go live with `bouncer/v2` and `lending/v1`)
- [ ] **Demo video with a voice-over.** Smooth female voice. Never silent.
- [ ] Short project description for DoraHacks
- [ ] **No "Gno" prefix** in the project name or branding, and nothing implying an official Gno.land connection. "Bouncer" is fine.

Judging: technical quality 40%, user appeal 20%, creativity 20%, docs and demo 20%.

---

## 3. The product: one journey

Everything serves this flow, and the demo shows it end to end with one vault realm:

1. **Request:** an author calls `RequestScan(pkgpath)` from a gnoweb form.
2. **Scan:** the scanner bot runs `bouncer scan` on the package source.
3. **Prove:** `bouncer prove` writes an attacker realm and runs it.
4. **Fix:** the Passport page explains each finding and its fix.
5. **Attest:** the fixed `/v2` is scanned again. Its history shows what changed.
6. **Verify:** other realms call `Check(pkgpath, policy)` and refuse packages that fail.

---

## 4. Scope

### Must have (never cut)
1. **Scanner + test corpus** (`bouncer scan`)
2. **Exploit prover** (`bouncer prove`), with generators for **B01 and B05**
3. **Registry realm**: scan requests, attestations, disputes, plus the **scanner bot**
4. **Security Passport** pages in gnoweb (findings, fixes, version history)
5. **Score, grade and verdict** (public, deterministic formula)
6. **Live badge**: `Badge(pkgpath)` returning a `data:` SVG image
7. **Self-scan**: Bouncer's own realm is scanned and attested by Bouncer

### Should have
- `Check()` integration policies (Strict, Standard, Custom)
- Dependency trust (Verified / At risk / Unverified; direct vs indirect)
- Training Grounds (vulnerable fixtures deployed as live practice targets, plus `Claim()`)
- CI gate (`bouncer gate` + GitHub Action) and agent skill for gnomcp users
- Mainnet census of the top 100 realms (**aggregate numbers only**)
- B03 generator, then B09

### Later (do not build now)
Bounties with commit-reveal, realm leaderboard, hosted AI assistant, generators for B02/B06/B12.

### Cut order if time runs short
1. Census → 2. Training Grounds beyond B01/B05 → 3. Agent skill (keep CI gate) → 4. Custom policies (keep Strict/Standard) → 5. B03 generator.

---

## 5. Repo layout

```
bouncer/
├── CLAUDE.md
├── README.md
├── cmd/bouncer/            # Go CLI entry: scan, prove, gate, census, attest
├── internal/
│   ├── parse/              # load .gno files with go/parser, build package model
│   ├── rules/              # one file per rule: b01.go, b05.go, ...
│   ├── score/              # scoring formula, grade, verdict
│   ├── prove/              # exploit generators + runner (gno test / gnodev)
│   │   └── gen/            # b01.go, b05.go templates
│   ├── report/             # JSON + Markdown report, report hash
│   ├── deps/               # import graph walk
│   └── chain/              # qfile fetch, attest tx via gnokey
├── corpus/                 # test corpus, one folder per rule
│   └── b01/
│       ├── vulnerable/     # .gno fixture + gnomod.toml + hand-written spike tests
│       ├── safe/           # the fix; scanner must report nothing for this rule
│       ├── unseen/         # extra vulnerable realm written after the generator
│       └── expected.json   # expected scanner output for every fixture dir
├── realms/                 # on-chain code (deploy these)
│   ├── r/bouncer/v2/       # registry + Passport + Tavern UI + Check() + Badge()
│   ├── p/bouncer/badge/v0/ # pure SVG badge builder
│   └── r/bouncer/grounds/  # b01/, b05/ Training Grounds targets
├── demo/vault/             # demo story: v1 (vulnerable) and v2 (fixed)
├── .github/
│   ├── workflows/ci.yml    # go test, gno test, corpus check, self-scan
│   ├── workflows/bot.yml   # scheduled scanner bot
│   └── actions/bouncer/    # reusable gate action
└── skills/bouncer/SKILL.md # agent skill for Claude Code / Gemini / Codex + gnomcp
```

On-chain paths use Benny's address namespace: `gno.land/r/<address>/bouncer/v1` and `gno.land/p/<address>/bouncer/badge/v0`. Package names must match the last path element: lowercase letters, digits and underscores, at least 2 characters.

---

## 6. Rules

Each rule cites the section of the Gno security guide (https://docs.gno.land/resources/gno-security-guide) it enforces. Rule output must be **deterministic**: same source plus same rule set gives the same report, byte for byte. Sort findings by file, line, then rule.

| Rule | Catches | Guide | Severity | Generator |
|---|---|---|---|---|
| B01 | Exported func returns a pointer into package state (`*avl.Tree`, `*T`, `[]*T`, struct with exported `/p/` pointer) **whose type has an exported mutating method** (known `/p/` mutators such as `avl.Tree`, or a same-package type whose method writes its receiver). Readonly taint already blocks direct writes, so pointers to types without mutators are not flagged. | §5.1, §5.1a | High | **Must** |
| B05 | `IsUser()` used to guard an `OriginSend` payment (MsgRun bypass); correct is `cur.Previous().IsUserCall()` | §5.5 | Critical | **Must** |
| B03 | Caller-supplied func invoked under the realm's own authority, handed a reference, with a signature that names no realm-declared type (so a `/p/` top-level func can supply it) | §3C, §5.3 | Critical | **Done** |
| B09 | External `Teller` used without `IsCanonicalTeller` | §5.4 | High | Should |
| B02 | Exported `/p/` pointer field reachable via a returned struct | §5.1b | High | Later |
| B12 | `/p/` type with `Iterate`/`Apply` callbacks in exported state | §3B, §5.2 | High | Later |
| B06 | Caller-passed `realm` value used without `IsCurrent()` | §9, §5.6 | High | Later |
| B04 | `unsafe.PreviousRealm()` inside a crossing function | §5.8 | Medium | — (done, static) |
| B08 | A `realm` value stored in state (panics at finalize) | §5.7 | Medium | — (done, static) |
| B10 | Imports `gno.land/r/tests/vm/test20` | §4 | Critical | — (done, static) |

**Corpus rule:** no rule merges without `corpus/<rule>/vulnerable`, `corpus/<rule>/safe` and `expected.json`, and CI must check that the scanner matches `expected.json` exactly. Rules with a generator also need an `unseen/` vulnerable realm, written after the generator, and `go test ./internal/prove` must label every finding in every non-safe fixture PROVEN. Generators must never copy the hand-written spike tests. The README shows a corpus results table generated by CI.

Static analysis is syntax-level (no full type checker). Keep rules precise. When unsure, **don't flag**: a missed warning hurts less than noise. Each rule file has a doc comment explaining the guide section, the pattern and known limits.

---

## 7. Prover

`bouncer prove` takes a finding from a rule with a generator, writes an attacker realm plus a Gno test, and runs it against the target source.

Labels (use these exact words everywhere):

- **PROVEN:** the attacker realm changed the victim's state without authority. Evidence = the victim's `Render()` output (or a public getter) before and after, plus the attacker source, saved in the report.
- **NOT REPRODUCED:** the generated exploit didn't land. The finding stays visible as a warning. **Never** describe it as safe or refuted.
- **STATIC WARNING:** the pattern matched, but there's no generator for this rule yet.

**The only promise we make:** *"Every finding labelled PROVEN includes an exploit that reproduces the reported behaviour under the tested conditions."* Never claim "zero false positives" for the scanner overall, and never claim a high score means a realm is safe.

Implementation notes:

- First choice: run in `gno test`. **Verified for B01 (see `docs/verification.md`):** the attacker realm is a filetest with `// PKGPATH: gno.land/r/bouncer/attacker` and `func main(cur realm)`, importing the victim, with before/after `Render()` pinned in `// Output:`. The testing helpers (`testing.SetRealm`, `NewCodeRealm`, `NewUserRealm`, `SetOriginSend`, `MakeRealm`, ...) live in `gnovm/tests/stdlibs/testing/`. Fallback: a local `gnodev` chain with real transactions via gnokey.
- In `_test.gno`, `testing.SetRealm` applies to the **frame that calls it**: call it inline right before the crossing call, never inside a helper.
- `// TypeCheckError:` does **not** work in package filetests (gnovm-internal only). A generated exploit that doesn't compile is **NOT REPRODUCED**. Run each exploit in its own temporary package so one compile error can't fail the others.
- B01 note: readonly taint blocks *direct* writes through a leaked pointer. The exploit is a call to a *mutating method* on it. Only flag pointer returns whose type has a mutator.
- **Setup phase (honest user).** Before the "before" snapshot, an attempt may seed state through one of the target's own exported crossing functions, called from a user realm (`gno.land/r/bouncer/honest_user`'s address). Candidates are chosen by structure only: first param `cur realm`, other params basic types; payable ones (reading `OriginSend`) first, and those really pay (coins sent and issued to the realm). At most 2 setups per attack, each followed by the same attack without setup, so setup never loses a proof. The setup is recorded in `proof.setup`, in the attack line, and in the attacker source. After a setup, the avl attack copies the honest user's entry to the attacker realm's own address.
- Cross-realm panics abort the whole transaction, and `recover()` in another realm can't catch them. So a proof is a clean pass/fail.
- B05's proof is a MsgRun-style ephemeral caller that triggers the guarded function without the coins reaching the realm. **Verified:** a `_test.gno` in a copy of the target package uses `testing.SetRealm(runtime.NewRealm(addr, "gno.land/e/"+addr+"/run"))` plus `testing.SetOriginSend(...)`, then calls the guarded function with `cross(cur)`. A filetest can't do this (`/e/` paths run without `cur`), and `testing.MakeRealm` fails `IsCurrent()`.

---

## 8. Scoring (public, deterministic)

Start at 100 and deduct; the floor is 0.

| Finding | Points off |
|---|---|
| PROVEN Critical | 40 |
| PROVEN High | 25 |
| Critical warning (static or not reproduced) | 15 |
| High warning | 10 |
| Medium warning | 5 |
| Direct dependency at risk | 10 |
| Indirect dependency at risk | 5 |
| Unverified dependency | 2 each, max 10 |

**Grades:** A ≥ 90, B ≥ 75, C ≥ 60, D ≥ 40, F < 40.

**Verdicts:**
- 🔴 **Not recommended for integration**: any PROVEN Critical or High
- 🟠 **Review before integration**: any Critical or High warning
- 🟢 **No known Critical or High issues**: otherwise

Every Passport shows: *"A high score means Bouncer found no issues with its current rules. It is not a guarantee of safety."*

---

## 9. On-chain: `r/<address>/bouncer/v1`

One realm holds all state and every write: registry, Passport, Tavern UI, `Check()`, `Badge()`. Keeping it in one realm on purpose means fewer cross-realm calls and less attack surface. **Bouncer must pass its own scan.**

### Attestation fields
package path · source hash · scanner version · rule-set hash · Gno toolchain version · score · grade · verdict · finding counts by label and severity · report hash · report link (`https://raw.githubusercontent.com/<owner>/bouncer/reports/<report hash>.json`) · attester address · block time.

### API sketch (adjust to the current crossing rules; verify in source)

```go
// Writes: crossing functions. Check cur.IsCurrent(), take the caller from cur.Previous().
func RequestScan(cur realm, pkgpath string)            // one open request per address
func Attest(cur realm, pkgpath string, /* fields */)  // attester allowlist only
func Dispute(cur realm, pkgpath string, reportHash string, note string)
func Reply(cur realm, pkgpath string, note string, successor string) // author only
func AddAttester(cur realm, addr address)             // admin only
func AddDetail(cur realm, pkgpath string, id uint64, index int, snippet, attack, exploit, before, after string) // the attestation's attester, once per finding

// Reads: pure, non-crossing, return values (never pointers into state), no callbacks.
func Score(pkgpath string) (int, bool)
func Check(pkgpath string, policy Policy) bool        // Strict, Standard, Custom
func Badge(pkgpath string) string                     // Markdown image with a data: SVG
func Versions(pkgpath string) []string                 // every attested /vN of the same package
func RuleGuidance(rule string) (Guidance, bool)        // fix guidance, written once per rule
func Render(path string) string
```

- **Admin** = the deployer, captured in `init(cur realm)` via `cur.Previous().Address()` (verified on gnodev; under `gno test` that address is empty, so tests set `admin` directly).
- **Other realms cannot build our types with literals** (`bouncer.Policy{...}` in another realm panics: "cannot allocate ... in realm"). Every exported type another realm passes in needs a constructor in our realm, such as `Custom(min).WithProvenOther()`.
- **Module paths:** deployables live in Benny's namespace: `gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v2` (registry, from `realms/r/bouncer/v2`; `v1` is the earlier live registry, frozen; `v0` an older test deploy; the final registry deploy is Dec 12, at the next free `/vN`) and `gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v1`, `/v2` (demo). Corpus fixtures keep local `gno.land/r/bouncer/corpus/...` paths; they are never deployed as-is.
- **Author check:** for `gno.land/r/<address>/...` paths, the author is that address, because only it can deploy there. Only claim author verification for address namespaces.
- **Storage:** `avl.Tree` keyed by package path; `seqid` for request IDs; a second tree per author. Use `avl` over `map` for anything that grows.
- **Events:** `chain.Emit` on every state change (`ScanRequested`, `Attested`, `Disputed`, `Replied`). The bot reads these via the indexer.

### Render routes (gnoweb is the whole UI)
| Path | Page |
|---|---|
| `/` | Noticeboard: totals, recent Passports, scan-request form |
| `:realm/<pkgpath>` | Passport: score, verdict, findings + fixes, history, dependency tree |
| `:wanted/<rule>` | Wanted poster: the bug class, vulnerable code, fix, guide section, Training Ground link |
| `:hunters` | Who broke which Training Ground |
| `:census` | Mainnet aggregate numbers |

Use `<gno-columns>` for layout and `<gno-form exec="...">` for writes. Images: only inline `data:` SVGs or allowlisted hosts. Sanitize anything user-supplied that goes into Markdown.

---

## 10. Gno security rules for OUR code (non-negotiable)

These come from the security guide and Effective Gno. CI self-scan enforces most of them.

- Public entry points are crossing functions: `func F(cur realm, ...)`. Call another realm's crossing function with `F(cross(cur), ...)`.
- In crossing functions, check `cur.IsCurrent()`, then get the caller from `cur.Previous().Address()`. **Never** use `unsafe.PreviousRealm()` in crossing functions. **Never** trust a caller-passed address as identity.
- **Never store `realm` values** in state. Store `Address()` or `PkgPath()` strings.
- **Getters return copies or plain values**, never pointers into state (`*avl.Tree`, `*T`, structs with exported pointer fields).
- **Never invoke caller-supplied functions or interfaces** while holding our authority.
- Declare all logic-data types in our `/r/` realm, not in a shared `/p/`.
- Payment guards use `cur.Previous().IsUserCall()` with `OriginSend`, never `IsUser()`.
- `panic` to abort and roll back. Use returned errors only where the caller decides.
- Keep sensitive state in lowercase package variables.
- Never import `gno.land/r/tests/vm/test20`.

---

## 11. Scanner bot

- `.github/workflows/bot.yml` runs on a schedule (GitHub's minimum is ~5 minutes) plus `workflow_dispatch` for the demo.
- Flow: `bouncer bot prepare` reads open requests (`OpenRequestsText`) → fetches source (`vm/qfile` over the RPC's `abci_query`) → `scan` + `prove` → writes plans and the full report; the workflow pushes the report to the `reports` branch, named by its sha256; `bouncer bot submit` calls `Attest`, `AddDetail` and `CloseRequest`. Untrusted code runs only in `prepare`, which gets no secrets.
- **Reports live on the GitHub `reports` branch, not IPFS** (free, no account; decided 2026-11-24). Links resolve once the repo is public. The realm also accepts `ipfs://` URIs, but we do not use them.
- Bot key: **testnet-only funds**, kept in GitHub Actions secrets, and never logged.
- Bot address (testnet): `g1ed4syrr7g54yks8lv36ayluwt56c4ds6rv59m6` (key `bouncer-bot`, created by Benny). Allowed to attest with `scripts/add-attester.sh` once the registry is live.
- For recording the demo, the bot can run locally (`bouncer bot --once`).

---

## 12. Networks and tools

| | |
|---|---|
| Testnet | Onyx, chain ID `onyx-1`, RPC `https://rpc.onyx.testnets.gno.land:443` (alias `https://rpc.latest.testnets.gno.land:443`), faucet https://faucet.gno.land |
| gnoweb (testnet) | https://latest.testnets.gno.land |
| Testnet release | v1.8.0-rc.1 (`fc79041f4`); CI pins it. Deploys are **inert** until the approver enables them; check https://gpas.onyx.testnets.gno.land before assuming anything failed. No `-send` on `addpkg`; `maketx run` is allowlisted. |
| Mainnet | `gnoland-1`, RPC `https://rpc.gno.land:443`. **No deployment until after prizes; ask Benny first.** |
| Docs | https://docs.gno.land, with the Interrealm v2 spec, Security guide, Effective Gno and query APIs (`vm/qeval`, `vm/qfile`, `vm/qrender`, `vm/qpkg_json`, `vm/qobject_json`) |
| gnomcp | https://mcp.gno.dev (MCP for AI agents: read, eval, deploy to testnet) |
| Examples | `github.com/gnolang/gno/examples/gno.land/` (grc20, avl, seqid, mdform) |

Daily commands (in WSL, from a package directory):
```
gno fmt -w . && gno lint . && gno test ./...
go test ./...
bouncer scan ./realms/r/bouncer/v2   # self-scan, must be grade A
```

---

## 13. First tasks (in order)

**Week 1 spike, go/no-go by Nov 27:** prove B01 inside a Gno test.
1. Set up the toolchain in WSL; confirm `gno test` runs on a hello-world realm.
2. Write `corpus/b01/vulnerable`: a small vault realm whose getter returns `*avl.Tree` (or `*Vault` with a mutating method).
3. Write an attacker realm and test that mutates the vault's state through that pointer. Confirm with `Render()` before and after.
4. Write `corpus/b01/safe` (the getter returns values) and confirm the same attack fails.
5. **If step 3 can't work in `gno test`**, switch the prover to a local `gnodev` chain with gnokey transactions, and tell Benny.

**Also verify in week 1** (record results in `docs/verification.md`):
- [ ] `testing` helpers can simulate an attacker realm and a MsgRun payment bypass
- [ ] `vm/qfile` returns a package's full source on testnet
- [ ] gnoweb renders a `data:` SVG inside a Markdown image
- [ ] `<gno-form exec>` works for `RequestScan`
- [ ] `Check()` can be called cross-realm as designed under crossing rules
- [ ] A scheduled GitHub Action run is fast enough
- [ ] The name "Bouncer" isn't taken in awesome-gno or on DoraHacks

### Timeline
| Dates | Work |
|---|---|
| Nov 24–27 | Spike: B01 exploit in a test (**go/no-go Nov 27**) |
| Nov 25–Dec 2 | Scanner rules + corpus |
| Nov 28–Dec 5 | Prover: B01, B05, then B03 |
| Dec 1–7 | Registry, scan requests, bot |
| Dec 6–11 | Passport, score, badge, history |
| Dec 10–13 | `Check()`, dependency trust, Training Grounds |
| Dec 12–14 | CI gate, agent skill, census, self-scan |
| Dec 14–16 | README + voiced demo |
| **Dec 17** | **Submit on DoraHacks** |

---

## 14. Responsible disclosure

- The mainnet census publishes **aggregate numbers only**.
- Findings on any specific live mainnet realm go to its author privately. Never put them in the repo, the realm, the demo or social posts.
- The demo uses only our own vault (`demo/vault`) and corpus fixtures.

---

## 15. Demo video (about 3 minutes)

One story: a vault goes from bug to fix. **Voice-over throughout, smooth female voice. No silent stretches.**

1. Tavern noticeboard
2. Vault v1 with a leaking getter (`Ledger()`)
3. Scan request from a gnoweb form
4. Bot runs; the attacker realm proves the leak; Passport shows **75 / B / red** ("the grade looks fine, but the bug is proven")
5. Finding with its fix, attacker realm and before/after
6. v2 scanned: no findings, **100 / A / green**; Versions shows B01 resolved
7. The lending desk's `Check(vault, Standard())` refuses v1 and accepts v2
8. Badge (on the lending desk: the vault realms render none); Bouncer's own Passport, **100 / A**
9. Training Grounds and the census line (55 most active mainnet realms, every warning checked by hand, totals only)

The script, voice-over lines (`demo/video/vo/`), shot list with URLs and the v3 recording notes are in `demo/video/script.md`; `demo/video/make-voice.sh` generates the audio with edge-tts. The spec doc's older script is superseded. DoraHacks text: `docs/submission.md`.
