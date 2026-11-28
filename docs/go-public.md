# Going public (Dec 16)

The repo is private until Dec 16, the scanner bot runs only by hand, and the
web app says "report not public yet". On Dec 16 run these steps in order, in
WSL from the repo root (`~/dev/bouncer`). About 15 minutes. Submit on
DoraHacks on Dec 17 (`docs/submission.md`).

Checked 2026-11-28: the reports of all 12 v3 attestations are on the
`reports` branch and their sha256 matches the on-chain hash (through the
GitHub API, since the raw links 404 while the repo is private). The latest,
attestation 12, is Bouncer's own re-scan with all nine rules.

## 1. Make the repo public

```
gh repo edit bennytimz/bouncer --visibility public --accept-visibility-change-consequences
```

Check: https://github.com/bennytimz/bouncer opens in a private browser window
(logged out).

## 2. Turn the scanner bot's schedule back on

Judges' scan requests must be answered automatically during judging. In
`.github/workflows/bot.yml`, uncomment the two lines under
`# Dec 16 (docs/go-public.md step 2)` so they read:

```yaml
on:
  schedule:
    - cron: "*/15 * * * *"
  workflow_dispatch:
```

(`*/30` instead if Actions minutes get tight; public repos get them free.)
Delete the "Manual runs only while the repo is private" comment above `on:`.
Then:

```
git add .github/workflows/bot.yml
git commit -m "ci(bot): run every 15 minutes again"
git push
```

Code scanning: from the next push on, the `gate` job in `ci.yml` also
uploads its SARIF (it skips the upload while the repo is private). Check the
repository's Security tab → Code scanning: a "bouncer" tool with no open
alerts for our own packages.

Check: within 15 minutes a run with event `schedule` appears:
`gh run list --workflow bot.yml -L 3`. With no open requests it ends in a few
seconds; that is normal.

## 3. Show reports as public on the web app

In `web/src/config.ts` set `reportsPublic: true`, then:

```
cd web
npm run build
npx vercel deploy dist --prod --yes --project bouncer-scan
cd ..
git add web/src/config.ts
git commit -m "feat(web): reports are public"
git push
```

Check: https://bouncer-scan.vercel.app/p/gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v1
shows the report link and "hash verified" in the Attestation table.

## 4. Verify every report link and hash, logged out

```
cd web && npx tsx scripts/check-reports.ts; cd ..
```

It fetches each package's latest report from its public
`raw.githubusercontent.com` link (no login) and compares the sha256 with
the attestation. Expected last line: `all 11 reports match their on-chain
hash` (more if new requests were attested since).

## 5. Click through the links logged out

In a private browser window, open each link in the README's "Live on
testnet" section and the Links table in `docs/submission.md`, plus:

- https://github.com/bennytimz/bouncer/actions/runs/46083241979 (the bot run
  that proved vault/v1)
- https://bouncer-scan.vercel.app/about ("Source code" link no longer says
  "goes public with the hackathon submission")

None may 404. gnoweb links are `latest.testnets.gno.land`, which redirects
to `onyx.testnets.gno.land`; both are fine.

## 6. Last: a live request (optional, 5 minutes)

On https://bouncer-scan.vercel.app/request, request a scan of any deployed
package (for example `gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v2`).
The next scheduled bot run closes it as unchanged, and the request page's
tracker shows it. This proves the unattended loop the judges will use.
