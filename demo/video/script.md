# Demo video

`bouncer-demo.mp4` (not in git; about 2:45, 1920×1080, 60 fps, H.264 + AAC),
with burned-in subtitles and the same subtitles as `bouncer-demo.srt`.
One story: a vault goes from a proven bug to a fix that another realm
accepts. Voice-over throughout (`en-US-AvaNeural`), very low original music
(`MUSIC.md`).

Everything on screen is real and live on onyx-1 with the `bouncer/v3`
registry: the web app and gnoweb pages are captured from the live sites, the
bot scene shows lines from the real GitHub Actions run 46083241979 that
proved `vault/v1` (attestation 9), with the report's attack description
marked as such, and the lending scene shows the real refusal message and the
real accepted transaction (`KNuSqMv…`, height 1462356, `Integrated` event).
No mainnet realm appears; the census is totals only.

## Scenes

| # | Voice-over (`vo/`) | On screen |
| --- | --- | --- |
| 1 | 01 "Every tavern has a bouncer… Not an AI opinion: evidence…" | Title card, then the site's landing page ("Not an AI opinion. Evidence.", the headline) |
| 2 | 02 "Here is a small vault…" | `vault/v1` source on gnoweb: the `ledger` tree, then `Ledger()` |
| 3 | 03 "The author asks Bouncer for a check…" | The site's Request page with the vault path |
| 4 | 04 "The scanner bot picks up the request…" | Bot run log (B01 PROVEN, attestation 9), then the v1 Passport: 75 / B, red verdict |
| 5 | 05 "Every finding explains…" | The finding: meaning, danger, fix, attacker realm, ledger before and after |
| 6 | 06 "The fix ships as version two…" | v2 Passport: 100 / A, green; Versions shows B01 resolved |
| 7 | 07 "Now the part that matters to integrators…" | `lending/v2` on gnoweb; terminal: `Integrate` refuses v1 with the real message, accepts v2 (real tx); the accepted list |
| 8 | 08 "Any realm can make the same call…" | Integrate page: `Check()` in a realm, the live policy builder (v1 false, v2 true), badge, CI gate with the SARIF upload to code scanning, the `bouncer mcp` server card; Bouncer's own Passport 100 / A (attestation 12, all nine rules) |
| 9 | 09 "Want to practise?… Precision is measured…" | Training Grounds, the Methodology's examples result (0 false alarms on 328 packages), the census page (55 realms, 1 finding, 99.9), end card |

## Rebuild

Tools: Python venv with `edge-tts pillow numpy scipy fonttools brotli`
(`faster-whisper` to check pronunciation), ffmpeg, and the web app's
Playwright (`demo/video/node_modules` → `web/node_modules` symlink).

```
cd demo/video
python tools/voice.py                                  # build/audio: voice + word timings (python tools/voice.py 08: one line)
(cd ../../web && npx tsx ../demo/video/tools/capture.mts)  # build/shots: live pages at 2x + element boxes
# build/fonts: TTF copies of the web fonts (fontTools: woff2 -> ttf):
#   plex-400/500/600, jb-400/700, departure
python tools/render.py --plan                          # timeline and subtitle cues
python tools/render.py --still 12.5 48                 # review frames in build/stills
JOBS=1 python tools/render.py                          # build/video.mp4, build/subs.srt (one worker fits in 3 GB)
python tools/music.py 166                              # build/music.wav
python tools/mix.py                                    # bouncer-demo.mp4
cp build/subs.srt bouncer-demo.srt
```

The voice reads `GNOT` as "G-not" and `MCP` as "M. C. P." (`SAY` in `tools/voice.py`); "Gno.land",
"Bouncer" and "seventy-five" were checked by transcribing the clips back with
Whisper. Visual timings follow the voice's word boundaries, so changing a
line in `vo/` re-times its scene.
