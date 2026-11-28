"""Mix the voice-over (placed per build/timeline.json) over the music bed and
mux with build/video.mp4 into bouncer-demo.mp4.

    python tools/mix.py
"""
import json, pathlib, subprocess, sys
HERE = pathlib.Path(__file__).resolve().parent.parent
B = HERE / 'build'
tl = json.loads((B / 'timeline.json').read_text())
inputs, chains = [], []
for i, (name, at) in enumerate(tl['voice']):
    inputs += ['-i', str(B / 'audio' / f'{name}.mp3')]
    ms = int(round(at * 1000))
    chains.append(f'[{i}:a]aresample=48000,aformat=channel_layouts=stereo,adelay={ms}|{ms}[v{i}]')
k = len(tl['voice'])
inputs += ['-i', str(B / 'music.wav')]
f = ';'.join(chains)
f += ';' + ''.join(f'[v{i}]' for i in range(k)) + f'amix=inputs={k}:normalize=0,apad,atrim=0:{tl["total"]:.3f},loudnorm=I=-16:TP=-1.5:LRA=7,apad,atrim=0:{tl["total"]:.3f}[vo]'
f += ';[vo]asplit[vo1][vo2]'
# music: very low (about 26 dB under the voice), ducked further while she speaks
f += f';[{k}:a]volume=-29dB,atrim=0:{tl["total"]:.3f}[mu]'
f += ';[mu][vo2]sidechaincompress=threshold=0.02:ratio=6:attack=80:release=600[duck]'
f += f';[vo1][duck]amix=inputs=2:normalize=0,alimiter=limit=0.89,apad,atrim=0:{tl["total"]:.3f}[out]'
subprocess.run(['ffmpeg', '-v', 'error', '-y', *inputs, '-filter_complex', f, '-map', '[out]', '-c:a', 'pcm_s16le', '-ar', '48000', str(B / 'mix.wav')], check=True)
if '--audio-only' in sys.argv:
    sys.exit(0)
out = HERE / 'bouncer-demo.mp4'
subprocess.run(['ffmpeg', '-v', 'error', '-y', '-i', str(B / 'video.mp4'), '-i', str(B / 'mix.wav'), '-map', '0:v', '-map', '1:a', '-c:v', 'copy',
                '-c:a', 'aac', '-b:a', '192k', '-movflags', '+faststart', '-shortest', str(out)], check=True)
print(out)
