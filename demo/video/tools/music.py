"""Original ambient music bed for the demo video, synthesised from scratch
(no samples). Dedicated to the public domain (CC0 1.0) by its author.

    python tools/music.py SECONDS    # build/music.wav (48 kHz stereo)
"""
import pathlib, sys, wave
import numpy as np

SR = 48000
dur = float(sys.argv[1])
n = int(dur * SR)
t = np.arange(n) / SR
out = np.zeros((n, 2))


def hz(m):
    return 440 * 2 ** ((m - 69) / 12)


# D minor: Dm9, Bbmaj7, Fadd9, Csus2; 6 s each
chords = [[50, 57, 62, 64, 65], [46, 53, 57, 62, 65], [41, 53, 57, 60, 67], [48, 55, 60, 62, 67]]
CH = 6.0
for k in range(int(dur // CH) + 2):
    c = chords[k % 4]
    t0 = k * CH - 1.5
    i0, i1 = max(int(t0 * SR), 0), min(int((t0 + CH + 3) * SR), n)
    if i0 >= i1:
        continue
    tt = t[i0:i1] - t0
    env = np.minimum(tt / 2.0, 1) * np.clip((CH + 3 - tt) / 2.5, 0, 1)
    for j, m in enumerate(c):
        f = hz(m)
        for side, det in ((0, 0.9985), (1, 1.0015)):
            ph = 2 * np.pi * f * det * tt
            v = np.sin(ph) + 0.18 * np.sin(2 * ph) + 0.06 * np.sin(3 * ph)
            out[i0:i1, side] += v * env * (0.11 if j else 0.16) * (1 + 0.15 * np.sin(2 * np.pi * 0.11 * tt + j))
    # sub bass on the root
    out[i0:i1, :] += (np.sin(2 * np.pi * hz(c[0] - 12) * tt) * env * 0.12)[:, None]

# a soft arpeggio, eighth notes at 72 bpm, through a ping-pong delay
step = 60 / 72 / 2
arp = np.zeros(n)
pattern = [0, 2, 3, 4, 3, 2, 1, 2]
for s in range(int(dur / step)):
    ts = s * step
    c = chords[int(ts // CH) % 4]
    m = c[pattern[s % 8] % len(c)] + 12
    i0 = int(ts * SR)
    L = min(int(1.6 * SR), n - i0)
    tt = np.arange(L) / SR
    v = np.sin(2 * np.pi * hz(m) * tt) * np.exp(-tt * 3.2) * (1 - np.exp(-tt * 300))
    arp[i0:i0 + L] += v * (0.07 if s % 2 else 0.09)
d = int(step * 3 * SR)
out[:, 0] += arp
out[d:, 1] += arp[:-d] * 0.8
out[2 * d:, 0] += arp[:-2 * d] * 0.45

# gentle low-pass (one pole) and fades
a = np.exp(-2 * np.pi * 3500 / SR)
for ch in (0, 1):
    y, prev = out[:, ch], 0.0
    from scipy.signal import lfilter  # noqa: E402
    out[:, ch] = lfilter([1 - a], [1, -a], y)
fade = np.minimum(np.minimum(t / 3.0, 1), np.clip((dur - t) / 4.0, 0, 1))
out *= fade[:, None]
out /= np.abs(out).max() * 1.12
p = pathlib.Path(__file__).resolve().parent.parent / 'build' / 'music.wav'
with wave.open(str(p), 'wb') as w:
    w.setnchannels(2)
    w.setsampwidth(2)
    w.setframerate(SR)
    w.writeframes((out * 32767).astype('<i2').tobytes())
print(p)
