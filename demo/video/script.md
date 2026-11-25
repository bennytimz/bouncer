# Demo video: script and shot list

About 3 minutes. One story: a vault goes from a proven bug to a fix that
another realm accepts. Voice-over throughout (smooth female voice), no
silent stretches. The voice-over for each scene is in `vo/NN-*.txt`, and the
audio, once generated, in `audio/NN-*.mp3` (`make-voice.sh`).

Everything shown is our own code: the demo vault, the lending desk, Bouncer
itself and the Training Grounds. No mainnet realm appears; the census is
totals only.

## What's live on testnet (2026-11-25)

| Package | State on the `bouncer/v2` registry |
| --- | --- |
| `vault/v1` | attestation 7: **75 / 100 · B · 🔴** B01 PROVEN at `vault.gno:69 in Ledger()` |
| `vault/v2` | attestation 6: **100 / 100 · A · 🟢** no findings; Versions row says "B01 resolved" |
| `bouncer/v2` | attestation 8: **100 / 100 · A · 🟢** (self-scan) |
| `Check(vault/v1, Standard())` | `false` |
| `Check(vault/v2, Standard())` | `true` |
| `lending/v1` | deployed, waiting for the approver |
| Training Grounds | deployed, waiting for the approver |
| Census | 55 most active mainnet realms, 343 files, no findings (`docs/census.md`); the `:census` page ships in `bouncer/v3` |

## URLs

gnoweb: `https://latest.testnets.gno.land`. `NS` = `g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj`.

| Short name | URL |
| --- | --- |
| Noticeboard | https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v2 |
| vault/v1 source | https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v1$source&file=vault.gno |
| vault/v1 page | https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v1 |
| v1 Passport | https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v2:realm/gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v1 |
| v2 Passport | https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v2:realm/gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v2 |
| Bouncer's Passport | https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v2:realm/gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v2 |
| Lending desk | https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/lending/v1 |
| Training Grounds | https://latest.testnets.gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/grounds |
| Bot run that proved v1 | https://github.com/bennytimz/bouncer/actions/runs/45716046630 |

## Scenes

| # | Time | On screen | Voice-over (`vo/`) |
| --- | --- | --- | --- |
| 1 | 0:00–0:15 | Noticeboard | 01: "Every tavern has a bouncer…" |
| 2 | 0:15–0:35 | vault/v1 source, `Ledger()` | 02: "Here is a small vault…" |
| 3 | 0:35–0:50 | Scan-request form on the Noticeboard | 03: "The author asks Bouncer for a check…" |
| 4 | 0:50–1:25 | Bot run, then the v1 Passport header | 04: "The scanner bot picks up the request…" |
| 5 | 1:25–1:45 | v1 finding: code, fix, attacker realm, before/after | 05: "Every finding explains…" |
| 6 | 1:45–2:05 | v2 Passport and its Versions table | 06: "The fix ships as version two…" |
| 7 | 2:05–2:30 | Lending desk: v1 refused, v2 accepted | 07: "Now the part that matters to integrators…" |
| 8 | 2:30–2:42 | Badge on the lending desk; Bouncer's own Passport | 08: "One line of code puts a live badge…" |
| 9 | 2:42–3:00 | Training Grounds, then the census numbers | 09: "Want to practise?…" |

## Shot list

Browser at 1280×800 or larger, zoom 110–125% so the code is readable. Light
theme. Close every other tab. Terminal: large font, dark background, prompt
shortened (`PS1='$ '`).

### 1. Noticeboard (0:00–0:15)

- **Open:** Noticeboard URL.
- **Show:** the title and "No exploit, no claim." line, then a slow scroll past
  the totals and Recent Passports to the "Request a scan" form. Stop before
  the form (scene 3 uses it).
- On v2, Recent Passports also lists the five dependency packages; v3 hides
  them.

### 2. The vault's bug (0:15–0:35)

- **Open:** vault/v1 source URL.
- **Show:** scroll to `var ledger = avl.NewTree()` ("a private variable"),
  then to `func Ledger() *avl.Tree { return ledger }` at line 68. Highlight
  the line with the mouse while the voice says "Ledger".
- Optional cut to the vault/v1 page: the depositor table.

### 3. Scan request (0:35–0:50)

- **Open:** Noticeboard, scroll to "Request a scan".
- **Show:** type `gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v1`,
  press the button, approve in Adena.
- vault/v1 is already attested, so a new request for it is closed as
  "unchanged" by the next bot run. That is fine for the video: the scene
  shows the form and the transaction, and scene 4 shows the run that
  proved it. Don't film the request being closed.

### 4. The proof (0:50–1:25)

- **Open:** the bot run (Actions run 45716046630), expand the
  "Prepare (scan and prove; no secrets)" step, scroll to the
  `request 2 … attest` and `attested … as attestation 7` lines.
  The repo must be public before the video is published, or this page
  shows 404 to viewers (fine to film while private).
- **Alternative (terminal, more visual):** `bouncer prove ./demo/vault/v1`
  in WSL, showing the B01 finding turn PROVEN. Run it once before filming
  so the module cache is warm (about 20 s).
- **Then open:** v1 Passport. Hold on the header
  `75 / 100 · Grade B · 🔴 Not recommended for integration` while the voice
  says "grade B… verdict is red".

### 5. The finding (1:25–1:45)

- **Stay on:** v1 Passport. Scroll through finding 1: "What it means",
  "Why it is dangerous", the vulnerable code, "Fix" with the `Balances()`
  example, "Proof", the attacker realm, and stop on the before/after columns
  where the attacker's address appears with 1000000.

### 6. The fix (1:45–2:05)

- **Open:** v2 Passport. Hold on `100 / 100 · Grade A · 🟢`.
- **Scroll to:** "Versions": v2 100 / A / green, "B01 resolved"; v1 75 / B /
  red.

### 7. Check() (2:05–2:30)

Needs `lending/v1` live.

- **Open:** Lending desk URL. Show the "Integrate" form and the sentence
  that it only accepts vaults passing `Standard()`.
- **Refuse:** enter the vault/v1 path, submit, Adena. The transaction fails
  with `… did not pass Bouncer's Standard policy: 75 / B, …`. If Adena hides
  the message, film the same call in the terminal instead:

  ```
  gnokey maketx call -pkgpath gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/lending/v1 \
    -func Integrate -args gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v1 \
    -gas-fee 1000000ugnot -gas-wanted 20000000 \
    -remote https://rpc.onyx.testnets.gno.land:443 -chainid onyx-1 -broadcast <your key>
  ```

- **Accept:** the same with vault/v2; it succeeds. Reload the lending desk:
  v2 is listed as accepted.
- **Fallback, before lending is live:** in the terminal, the two reads

  ```
  R=gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/bouncer/v2
  V=gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault
  gnokey query vm/qeval -remote https://rpc.onyx.testnets.gno.land:443 -data "$R.Check(\"$V/v1\", Standard())"   # false
  gnokey query vm/qeval -remote https://rpc.onyx.testnets.gno.land:443 -data "$R.Check(\"$V/v2\", Standard())"   # true
  ```

### 8. Badge and self-scan (2:30–2:42)

- **Show:** the badge next to vault/v2 in the lending desk's accepted list
  (the vault realms themselves don't render a badge; their code can't be
  changed). Optionally the "Badge" section of the v2 Passport with the
  one-line `bouncer.Badge(...)` snippet.
- **Open:** Bouncer's Passport. Hold on `100 / 100 · Grade A · 🟢`.

### 9. Training Grounds and census (2:42–3:00)

- **Open:** Training Grounds URL (needs the approver; if it's not live,
  show `realms/r/bouncer/grounds/b01` source in the editor instead).
  Show the targets and the hunters board.
- **Census:** the `:census` page once `bouncer/v3` is live; until then, the
  numbers table in `docs/census.md` on GitHub.
- **End card:** "Bouncer · No exploit, no claim" with the repo URL.

## Recording on v3 (after Dec 12)

The polished pages (verdict box, folded attacker source, Wanted posters,
`:census`) ship in `bouncer/v3`. To film them, after the v3 deploy:

1. The bot attests to v3 (switch `REGISTRY`), and vault/v1, vault/v2 and
   `bouncer/v3` are requested and attested again.
2. `lending/v1` imports `bouncer/v2` forever, so scene 7 would check
   against the older registry. Deploy `lending/v2` importing `bouncer/v3`
   for a consistent story.
3. In every URL above, replace `bouncer/v2` with `bouncer/v3` and
   `lending/v1` with `lending/v2`.

If time is short, film on v2 as above: every number in the voice-over
holds on both.
