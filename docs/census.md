# Mainnet census

Bouncer scanned the most active realms on Gno.land mainnet (`gnoland-1`)
with `bouncer census`. **Aggregate numbers only:** this page, the realm's
`:census` page and the commit history name no realm. Per-realm results stay
in a gitignored local file; any real finding goes to the realm's author
privately.

The target was the top 100 realms by activity. Only 55 realms had any
successful call in the 30-day window, so all 55 were scanned.

## Census of the 55 most active realms on gnoland-1

Activity: successful transactions calling the realm, blocks 1139719 to 1876537 (2026-10-28 to 2026-11-28). 55 realms had any call in that window.

| | |
| --- | --- |
| Realms scanned | 55 (0 unavailable) |
| Files scanned | 332 |
| Realms with any finding | 1 |
| Realms with a Critical or High finding | 0 |
| Realms with a PROVEN finding | 0 |
| Mean score | 99.9 |

| Grade | A | B | C | D | F |
| --- | --- | --- | --- | --- | --- |
| Realms | 55 | 0 | 0 | 0 | 0 |

| Verdict | Realms |
| --- | --- |
| 🟢 No known Critical or High issues | 55 |
| 🟠 Review before integration | 0 |
| 🔴 Not recommended for integration | 0 |

| Rule | Realms | Findings | PROVEN |
| --- | --- | --- | --- |
| B01 | 0 | 0 | 0 |
| B03 | 0 | 0 | 0 |
| B04 | 0 | 0 | 0 |
| B05 | 0 | 0 | 0 |
| B08 | 0 | 0 | 0 |
| B10 | 0 | 0 | 0 |
| B11 | 0 | 0 | 0 |
| B13 | 1 | 1 | 0 |
| B14 | 0 | 0 | 0 |

Scanner rule set `e897a8b68d66`.

> Aggregate numbers only: Bouncer does not name realms in the census. Findings go to each realm's author privately. A realm without findings is not proven safe; scores here leave out dependencies.

This is the census published on the registry (`bouncer/v3`, `LatestCensus()`,
published 2026-11-28 by `.github/workflows/census.yml`), run with all nine
rules including B11, B13 and B14. The one finding is a B13 static warning:
a realm's error page writes a URL segment into its Markdown unescaped. It was
checked by hand against the source and is a true match (low impact: an
attacker-crafted link can add text or a link to that page); it goes to the
realm's author privately. The earlier runs with six rules (2026-11-25 and
2026-11-28, 55 realms each) found nothing.

## First run: every finding checked by hand

The first run (2026-11-25, 54 active realms, 342 files) flagged 5 realms
with 8 findings, all orange "review" warnings and none PROVEN. Each finding
was read by hand before anything was published. All 8 were false alarms,
in three shapes. The rules were fixed, each with a regression test
(`TestCensusFalseAlarms` in `internal/rules`, reduced shapes, no realm
code):

| Rule | Findings | Shape | Fix |
| --- | --- | --- | --- |
| B05 | 1 | A helper that **refuses** attached coins: `IsUser() && len(unsafe.OriginSend()) != 0` → panic. Nothing is credited, so a run script has nothing to bypass. | `OriginSend()` read only as `len(...)`, `.IsZero()` or `.IsEmpty()` is not a payment read. |
| B03 | 5 | `Iterate`-style methods with a callback on an internal tree wrapper. The getters hand out clones that drop every tree, or read-only views, so no outside caller can hold a receiver with the realm's state. | A method is flagged only if an exported variable holds its type, or an exported function returns a value of its type taken from a package variable. |
| B03 | 2 | An upgrade registry's `RegisterInitializer`: the callback is wrapped in a closure and called later, behind the registry's own check that the caller lives under the realm's path. | Calls inside a function literal are not counted (listed as a known limit in the rule's doc comment). |

The fixes found nothing new or lost on the 328 packages of Gno's
`examples/` (same 14 findings at the time, all in the VM's test realms). No realm got a
private note: there was no real finding to report.

## How to rerun

```
bouncer census -out census.json -markdown census.md -private census-private/results.json
bouncer census args census.json      # arguments for PublishCensus
bash scripts/publish-census.sh census.json  # attester key; registry bouncer/v3
# or commit it as docs/census-summary.json and run the census workflow (bot key from secrets):
gh workflow run census.yml
```
