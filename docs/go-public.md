# Going public (Dec 16)

Benny flips the repo to public on Dec 16; we submit on Dec 17. Until then the
repo is private, the bot runs only by hand, and the web app says "report not
public yet". Do these in order on Dec 16.

| # | Who | Step | Check |
| --- | --- | --- | --- |
| 1 | Benny | Make `github.com/bennytimz/bouncer` public (Settings → General → Danger Zone). | The repo page opens logged out. |
| 2 | Claude | **Turn the scanner bot's schedule back on**: in `.github/workflows/bot.yml`, restore `on.schedule` with `cron: "*/15 * * * *"` (every 15 min; `*/30` if Actions minutes get tight) next to `workflow_dispatch`, and drop the "manual runs only" comment. Judges' scan requests must be answered automatically during judging. | The next scheduled run shows in Actions within the interval and serves a test `RequestScan`. |
| 3 | Claude | Set `reportsPublic: true` in `web/src/config.ts`, rebuild and redeploy the web app. | A Passport says "hash verified" for its report. |
| 4 | Claude | Open every report link on the v3 Passports (`reports` branch, `raw.githubusercontent.com`). | Each resolves and its sha256 matches the attestation. |
| 5 | Claude | Check README, `docs/submission.md` and the site for links that assumed a private repo (Actions runs, source, reports). | No 404 logged out. |
