"""Voice-over with edge-tts, plus word timings for the subtitles.

    python tools/voice.py            # writes build/audio/NN-*.mp3 and .words.json
    python tools/voice.py 01 08      # only the lines whose names start so

The text in vo/ is what the subtitles show; SAY swaps in spellings the voice
reads better (checked by transcribing the clips back with Whisper).
"""
import asyncio, json, pathlib, sys, edge_tts

VOICE, RATE = 'en-US-AvaNeural', '-4%'
SAY = {'GNOT': 'G-not', 'MCP': 'M. C. P.'}
root = pathlib.Path(__file__).resolve().parent.parent
out = root / 'build' / 'audio'
out.mkdir(parents=True, exist_ok=True)


async def one(txt: pathlib.Path):
    text = txt.read_text().strip()
    spoken = text
    for k, v in SAY.items():
        spoken = spoken.replace(k, v)
    words, audio = [], bytearray()
    async for chunk in edge_tts.Communicate(spoken, VOICE, rate=RATE, boundary='WordBoundary').stream():
        if chunk['type'] == 'audio':
            audio += chunk['data']
        elif chunk['type'] == 'WordBoundary':
            words.append({'t': chunk['offset'] / 1e7, 'd': chunk['duration'] / 1e7, 'w': chunk['text']})
    (out / f'{txt.stem}.mp3').write_bytes(audio)
    (out / f'{txt.stem}.words.json').write_text(json.dumps({'text': text, 'words': words}, indent=1))
    print(txt.stem, f'{words[-1]["t"] + words[-1]["d"]:.2f}s', len(words), 'words')


async def main():
    only = sys.argv[1:]
    for f in sorted((root / 'vo').glob('*.txt')):
        if not only or any(f.stem.startswith(o) for o in only):
            await one(f)
    (out / 'VOICE.txt').write_text(f'{VOICE} rate {RATE}\n')

asyncio.run(main())
