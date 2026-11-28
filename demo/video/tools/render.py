"""Render the demo video frame by frame.

    python tools/render.py                 # build/video.mp4 (no audio), build/subs.srt
    python tools/render.py --still 12.5 40 # build/stills/*.png for review

Inputs: build/shots (tools/capture.mts), build/audio (tools/voice.py),
build/fonts (TTF copies of the site's fonts). Every on-screen fact comes from
the live site, gnoweb, the real bot run log or the real transactions.
"""
import json, math, os, pathlib, re, subprocess, sys
from functools import lru_cache

import numpy as np
from PIL import Image, ImageDraw, ImageFont

HERE = pathlib.Path(__file__).resolve().parent.parent
B = HERE / 'build'
SH, AU, FO = B / 'shots', B / 'audio', B / 'fonts'
W, H, FPS = 1920, 1080, 60
XF = 0.4  # crossfade seconds

BG = (14, 13, 11)
FG = (237, 231, 217)
MUTED = (163, 156, 139)
FAINT = (120, 113, 98)
BRASS = (217, 178, 98)
BRASS3 = (236, 210, 154)
RED = (255, 93, 93)
GREEN = (70, 209, 143)
INK900 = (23, 21, 15)
INK800 = (34, 31, 23)
INK700 = (47, 42, 32)

WX, WY, WW, WH = 96, 30, 1728, 916  # browser window
BAR = 46
CX0, CY0, CW, CH = WX, WY + BAR, WW, WH - BAR  # page area 1728 x 870
SUB_Y = 1012

NS = 'g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj'
SITE = 'bouncer-scan.vercel.app'
GW = 'onyx.testnets.gno.land'


@lru_cache(None)
def font(name, size):
    return ImageFont.truetype(str(FO / f'{name}.ttf'), size)


def ease(x):  # easeInOutCubic
    x = min(max(x, 0.0), 1.0)
    return 4 * x * x * x if x < 0.5 else 1 - (-2 * x + 2) ** 3 / 2


def ease_out(x):
    x = min(max(x, 0.0), 1.0)
    return 1 - (1 - x) ** 3


def fade(t, t0, t1, fin=0.35, fout=0.3):
    if t < t0 or t > t1 + fout:
        return 0.0
    a = ease_out((t - t0) / fin) if fin else 1.0
    if t > t1:
        a *= 1 - ease((t - t1) / fout)
    return a


# ---------------------------------------------------------------- voice

def norm(s):
    return re.sub(r'[^a-z0-9]', '', s.lower())


class Voice:
    def __init__(self, name):
        d = json.loads((AU / f'{name}.words.json').read_text())
        self.name, self.text, self.words = name, d['text'], d['words']
        self.dur = self.words[-1]['t'] + self.words[-1]['d']

    def at(self, word, n=0):
        """Start time of the n-th spoken word matching word."""
        k = norm(word)
        hits = [w['t'] for w in self.words if norm(w['w']) == k]
        if len(hits) <= n:
            raise KeyError(f'{self.name}: {word!r} #{n}')
        return hits[n]

    def cues(self, offset):
        """Subtitle cues from the display text, timed by the spoken words."""
        toks = self.text.split()
        spoken = [w for w in self.words if norm(w['w'])]
        times, j = [], 0
        for tok in toks:  # align display tokens to spoken words
            k, acc, t0, t1 = norm(tok), '', None, None
            while j < len(spoken) and len(acc) < len(k):
                w = spoken[j]
                t0 = w['t'] if t0 is None else t0
                t1 = w['t'] + w['d']
                acc += norm(w['w'])
                j += 1
            if acc != k:
                raise ValueError(f'{self.name}: cannot align {tok!r} (got {acc!r})')
            times.append((t0, t1))
        # sentences, then split long ones at the most natural point near the middle
        sents, cur = [], []
        for i, tok in enumerate(toks):
            cur.append(i)
            if tok[-1] in '.?!:' or i == len(toks) - 1:
                sents.append(cur)
                cur = []
        JOIN = {'and', 'but', 'so', 'then', 'or', 'inside', 'before', 'to'}

        def split(ix):
            text = ' '.join(toks[c] for c in ix)
            if len(text) <= 56:
                return [ix]
            best, score = None, 1e9
            for k in range(2, len(ix) - 1):
                left = ' '.join(toks[c] for c in ix[:k])
                sc = abs(len(left) - len(text) / 2)
                if toks[ix[k - 1]][-1] == ',':
                    sc -= 18
                elif toks[ix[k]].lower() in JOIN:
                    sc -= 10
                if sc < score:
                    best, score = k, sc
            return split(ix[:best]) + split(ix[best:])
        cues = []
        for sent in sents:
            for ix in split(sent):
                cues.append([times[ix[0]][0] + offset, times[ix[-1]][1] + offset, ' '.join(toks[c] for c in ix)])
        for a, b in zip(cues, cues[1:]):  # hold each cue until the next one
            a[1] = min(max(a[1] + 0.35, a[1]), b[0])
        cues[-1][1] += 0.5
        return cues


# ---------------------------------------------------------------- chrome

@lru_cache(None)
def backdrop():
    y, x = np.mgrid[0:H, 0:W].astype(np.float32)
    g = np.exp(-(((x - W * 0.5) / (W * 0.55)) ** 2 + ((y - H * 0.35) / (H * 0.6)) ** 2))
    base = np.array(BG, np.float32)
    glow = np.array((40, 33, 18), np.float32)
    arr = base + g[..., None] * (glow - base) * 0.9
    im = Image.fromarray(arr.clip(0, 255).astype(np.uint8))
    # window shadow
    sh = np.zeros((H, W), np.float32)
    for i in range(28, 0, -1):
        a = 0.022 * (1 - i / 28)
        sh[max(WY - i + 18, 0):WY + WH + i + 18, WX - i:WX + WW + i] += a
    arr = np.asarray(im).astype(np.float32) * (1 - np.clip(sh, 0, 0.6)[..., None])
    return Image.fromarray(arr.astype(np.uint8))


@lru_cache(None)
def chrome(url, light=False, title=None):
    """The window frame with its title bar; the page area is left transparent."""
    im = Image.new('RGBA', (WW, WH), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    d.rounded_rectangle((0, 0, WW - 1, WH - 1), 14, fill=INK900 + (255,), outline=INK700 + (255,), width=2)
    d.rectangle((2, BAR, WW - 3, WH - 3), fill=(0, 0, 0, 0))
    d.line((2, BAR - 1, WW - 3, BAR - 1), fill=INK700 + (255,), width=1)
    for i, c in enumerate(((255, 95, 87), (254, 188, 46), (40, 200, 64))):
        d.ellipse((20 + i * 24, 16, 34 + i * 24, 30), fill=c + (255,))
    if title is None:
        pill = (130, 8, WW - 130, BAR - 9)
        d.rounded_rectangle(pill, 9, fill=INK800 + (255,))
        f = font('plex-400', 19)
        tw = f.getlength(url)
        x = (WW - tw) / 2
        # small padlock drawn by hand
        lx, ly = x - 26, 15
        d.rounded_rectangle((lx, ly + 7, lx + 13, ly + 17), 2, fill=MUTED + (255,))
        d.arc((lx + 2, ly, lx + 11, ly + 12), 180, 360, fill=MUTED + (255,), width=2)
        d.text((x, 12), url, font=f, fill=FG + (255,))
    else:
        f = font('jb-400', 18)
        tw = f.getlength(title)
        d.text(((WW - tw) / 2, 13), title, font=f, fill=MUTED + (255,))
    # round the page area's bottom corners
    return im


def frame_with(content, url=None, title=None, light=False):
    fr = backdrop().copy()
    fr.paste(content, (CX0 + 2, CY0), None)
    ch = chrome(url, light, title)
    fr.paste(ch, (WX, WY), ch)
    return fr


# ---------------------------------------------------------------- pages

@lru_cache(None)
def shot(name):
    return Image.open(SH / f'{name}.png').convert('RGB')


@lru_cache(None)
def grids():
    y, x = np.mgrid[0:CH, 0:CW - 4].astype(np.float32)
    return x, y


class Cam:
    """Keyframes (t, cx, cy, cw) in CSS px; eased between, drifting after."""

    def __init__(self, keys, drift=0.012):
        self.keys, self.drift = keys, drift

    def at(self, t):
        k = self.keys
        if t <= k[0][0]:
            t0, cx, cy, cw = k[0]
            return cx, cy, cw * (1 + self.drift * (t0 - t))  # a slow push-in before the first move
        for a, b in zip(k, k[1:]):
            if t <= b[0]:
                u = ease((t - a[0]) / (b[0] - a[0]))
                return tuple(a[i] + (b[i] - a[i]) * u for i in (1, 2, 3))
        t0, cx, cy, cw = k[-1]
        return cx, cy, cw * (1 - self.drift * (t - t0))


class Page:
    def __init__(self, name, url, cam, hl=(), dim=0.55):
        self.name, self.url, self.cam, self.hl, self.dim = name, url, cam, hl, dim

    def render(self, t):
        img = shot(self.name)
        iw, ih = img.size[0] / 2, img.size[1] / 2
        cx, cy, cw = self.cam.at(t)
        cw = min(cw, iw)
        aw, ah = CW - 4, CH
        ch = cw * ah / aw
        x0 = min(max(cx - cw / 2, 0), iw - cw)
        y0 = min(max(cy - ch / 2, 0), max(ih - ch, 0))
        out = img.resize((aw, ah), Image.BICUBIC, box=(x0 * 2, y0 * 2, (x0 + cw) * 2, (y0 + ch) * 2), reducing_gap=2.0)
        sc = aw / cw
        boxes = []
        for h in self.hl:
            a = fade(t, h['t0'], h['t1'])
            if a <= 0.001:
                continue
            bx, by, bw, bh = h['box']
            p = 10
            boxes.append((a, ((bx - x0) * sc - p, (by - y0) * sc - p, (bx + bw - x0) * sc + p, (by + bh - y0) * sc + p), h.get('color', BRASS)))
        if boxes:
            X, Y = grids()
            m = np.ones((ah, aw), np.float32)
            for a, (l, tp, r, b), _ in boxes:
                dx = np.maximum(np.maximum(l - X, X - r), 0)
                dy = np.maximum(np.maximum(tp - Y, Y - b), 0)
                dist = np.minimum(np.sqrt(dx * dx + dy * dy) / 26.0, 1.0)
                m = np.minimum(m, 1 - a * (1 - dist))
            amax = max(a for a, _, _ in boxes)
            k = 1 - self.dim * amax * m
            arr = np.asarray(out).astype(np.float32) * k[..., None]
            out = Image.fromarray(arr.astype(np.uint8))
            ov = Image.new('RGBA', out.size, (0, 0, 0, 0))
            d = ImageDraw.Draw(ov)
            for a, (l, tp, r, b), col in boxes:
                d.rounded_rectangle((l - 3, tp - 3, r + 3, b + 3), 14, outline=col + (int(70 * a),), width=6)
                d.rounded_rectangle((l, tp, r, b), 11, outline=col + (int(255 * a),), width=3)
            out.paste(ov, (0, 0), ov)
        return frame_with(out, self.url)


# ---------------------------------------------------------------- terminal

TERM_BG = (16, 15, 12)


@lru_cache(None)
def emoji(size):
    f = ImageFont.truetype('/usr/share/fonts/truetype/noto/NotoColorEmoji.ttf', 109)
    im = Image.new('RGBA', (136, 128), (0, 0, 0, 0))
    ImageDraw.Draw(im).text((0, 0), '🔴', font=f, embedded_color=True)
    im = im.crop(im.getbbox())
    return im.resize((size, size), Image.LANCZOS)


class Term:
    """A terminal window. lines: dicts with t, spans [(text, colour)], and
    optionally type=True (typed at cps), spin=(t_done, final_spans)."""

    FS, LH, PADX, PADY = 28, 43, 40, 30

    def __init__(self, title, lines, zoom=(1.0, 1.035), dur=10.0, boxes=()):
        self.title, self.lines, self.zoom, self.dur, self.boxes = title, lines, zoom, dur, boxes

    def render(self, t):
        im = Image.new('RGB', (CW - 4, CH), TERM_BG)
        d = ImageDraw.Draw(im)
        f = font('jb-400', self.FS)
        fb = font('jb-700', self.FS)
        cwid = f.getlength('M')
        y = self.PADY
        cursor = None
        for ln in self.lines:
            if t < ln['t']:
                break
            spans = ln['spans']
            if ln.get('spin') and t < ln['spin'][0]:
                frames = '|/-\\'
                spans = spans + [(' ' + frames[int(t * 12) % len(frames)], BRASS)]
            elif ln.get('spin'):
                spans = spans + ln['spin'][1]
            total = sum(len(s[0]) for s in spans)
            shown = total
            if ln.get('type'):
                shown = int((t - ln['t']) * ln.get('cps', 48))
                if shown < total:
                    cursor = 'typing'
            x = self.PADX
            left = shown
            for text, col, *rest in spans:
                if left <= 0:
                    break
                part = text[:left]
                left -= len(text)
                if part == '🔴':
                    e = emoji(self.FS)
                    im.paste(e, (int(x), y + 6), e)
                    x += cwid * 2
                    continue
                if rest and rest[0] == 'badge':
                    w = cwid * len(part)
                    d.rounded_rectangle((x - 4, y + 2, x + w + 4, y + self.LH - 4), 5, outline=col, width=2)
                d.text((x, y + 3), part, font=fb if rest and rest[0] in ('bold', 'badge') else f, fill=col)
                x += cwid * len(part)
            last_x, last_y = x, y
            y += self.LH
        if cursor is None and int(t * 2) % 2 == 0:
            d.rectangle((last_x + 2, last_y + 6, last_x + cwid, last_y + self.LH - 4), fill=BRASS)
        elif cursor:
            d.rectangle((last_x + 2, last_y + 6, last_x + cwid, last_y + self.LH - 4), fill=BRASS)
        for bx in self.boxes:
            a = fade(t, bx['t0'], bx['t1'])
            if a > 0:
                r0, r1 = bx['rows']
                c0, c1 = bx['cols']
                box = (self.PADX + c0 * cwid - 10, self.PADY + r0 * self.LH - 2, self.PADX + c1 * cwid + 10, self.PADY + (r1 + 1) * self.LH + 2)
                ov = Image.new('RGBA', im.size, (0, 0, 0, 0))
                ImageDraw.Draw(ov).rounded_rectangle(box, 10, outline=bx.get('color', BRASS) + (int(255 * a),), width=3)
                im.paste(ov, (0, 0), ov)
        z = self.zoom[0] + (self.zoom[1] - self.zoom[0]) * min(t / self.dur, 1)
        if z != 1:
            w, h = im.size
            cw, ch = w / z, h / z
            im = im.resize((w, h), Image.BICUBIC, box=(0, 0, cw, ch))
        return frame_with(im, title=self.title)


# ---------------------------------------------------------------- cards

LOGO = [(5, 1, 6, 1, '#d9b262'), (4, 2, 8, 1, '#d9b262'), (5, 3, 6, 1, '#ede7d9'), (5, 4, 1, 1, '#ede7d9'), (6, 4, 1, 1, '#0e0d0b'),
        (7, 4, 2, 1, '#ede7d9'), (9, 4, 1, 1, '#0e0d0b'), (10, 4, 1, 1, '#ede7d9'), (5, 5, 6, 1, '#ede7d9'), (6, 6, 4, 1, '#ede7d9'),
        (3, 7, 10, 1, '#403a2d'), (2, 8, 12, 1, '#403a2d'), (2, 9, 2, 1, '#403a2d'), (4, 9, 8, 1, '#d9b262'), (12, 9, 2, 1, '#403a2d'),
        (2, 10, 2, 1, '#403a2d'), (4, 10, 8, 1, '#d9b262'), (12, 10, 2, 1, '#403a2d'), (2, 11, 12, 1, '#403a2d'), (3, 12, 10, 1, '#403a2d'),
        (3, 13, 3, 1, '#403a2d'), (10, 13, 3, 1, '#403a2d'), (3, 14, 3, 1, '#403a2d'), (10, 14, 3, 1, '#403a2d'), (3, 15, 3, 1, '#6b6353'),
        (10, 15, 3, 1, '#6b6353')]


@lru_cache(None)
def logo(px):
    im = Image.new('RGBA', (16 * px, 16 * px), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    for x, y, w, h, c in LOGO:
        d.rectangle((x * px, y * px, (x + w) * px - 1, (y + h) * px - 1), fill=c)
    return im


def text_layer(txt, fnt, col, spacing=0):
    w = int(fnt.getlength(txt) + spacing * len(txt)) + 8
    asc, desc = fnt.getmetrics()
    im = Image.new('RGBA', (w, asc + desc + 8), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    x = 0
    for ch in txt:
        d.text((x, 2), ch, font=fnt, fill=col)
        x += fnt.getlength(ch) + spacing
    return im


def put(fr, layer, cx, y, a=1.0, dy=0.0):
    if a <= 0:
        return
    if a < 1:
        layer = layer.copy()
        layer.putalpha(Image.eval(layer.getchannel('A'), lambda v: int(v * a)))
    fr.paste(layer, (int(cx - layer.width / 2), int(y + dy)), layer)


class Card:
    def __init__(self, kind, dur):
        self.kind, self.dur = kind, dur

    def render(self, t):
        fr = backdrop().copy()
        lg = logo(13)
        a = ease_out(t / 0.7)
        s = 0.86 + 0.14 * a
        l2 = lg.resize((int(lg.width * s), int(lg.height * s)), Image.NEAREST)
        put(fr, l2, W / 2, 210 + (lg.height - l2.height) / 2, a)
        name = 'BOUNCER'
        n = int(min(max((t - 0.35) / 0.07, 0), len(name)))
        if n:
            put(fr, text_layer(name[:n], font('departure', 118), FG, 22), W / 2 - (len(name) - n) * 0, 450)
        put(fr, text_layer('No exploit, no claim.', font('plex-600', 58), BRASS3), W / 2, 610, ease_out((t - 1.0) / 0.6), 18 * (1 - ease_out((t - 1.0) / 0.6)))
        if self.kind == 'title':
            put(fr, text_layer('Security checks for Gno.land realms, proven with working exploits, recorded on-chain.', font('plex-400', 31), MUTED),
                W / 2, 712, ease_out((t - 1.5) / 0.6), 14 * (1 - ease_out((t - 1.5) / 0.6)))
        else:
            rows = [(f'{SITE}', font('jb-400', 32), FG), ('github.com/bennytimz/bouncer', font('jb-400', 32), FG),
                    (f'Registry on onyx-1: gno.land/r/{NS[:6]}…{NS[-4:]}/bouncer/v3', font('jb-400', 26), MUTED),
                    ('Built for the Gnome Tavern hackathon. Not affiliated with Gno.land.', font('plex-400', 24), FAINT)]
            for i, (txt, fnt, col) in enumerate(rows):
                tt = t - 1.4 - i * 0.25
                put(fr, text_layer(txt, fnt, col), W / 2, 712 + i * 50 + (14 if i == 3 else 0), ease_out(tt / 0.5), 12 * (1 - ease_out(tt / 0.5)))
        # a slow push-in keeps the card moving
        z = 1 + 0.035 * min(t / max(self.dur, 1), 1)
        cw, ch = W / z, H / z
        return fr.resize((W, H), Image.BICUBIC, box=((W - cw) / 2, (H - ch) / 2 - 20 * (z - 1) * 10, (W + cw) / 2, (H + ch) / 2 - 20 * (z - 1) * 10))


# ---------------------------------------------------------------- the story

def P(path):
    return f'gno.land/r/{NS}/{path}'


def site(path):
    return f'{SITE}{path}'


def gw(path):
    return f'{GW}/r/{NS}/{path}'


def hl(t0, t1, box, **k):
    return dict(t0=t0, t1=t1, box=box, **k)


def build():
    """Returns (segments, voice placements, cues, total). Each segment:
    (start, end, shot, local offset)."""
    v = {n: Voice(n) for n in ['01-noticeboard', '02-vault', '03-request', '04-proof', '05-finding', '06-fixed', '07-check', '08-badge', '09-grounds-census']}
    segs, place, cues = [], [], []
    T = 0.0

    def scene(name, lead, tail, parts):
        nonlocal T
        vo = v[name]
        start = T
        dur = lead + vo.dur + tail
        place.append((name, start + lead))
        cues.extend(vo.cues(start + lead))
        for i, (t0, sh) in enumerate(parts):
            t1 = parts[i + 1][0] if i + 1 < len(parts) else dur
            segs.append((start + t0, start + t1, sh, t0))
        T = start + dur
        return vo

    # 1. Title, then the site's landing page
    vo = v['01-noticeboard']
    L = 1.3
    s1 = L + vo.at('this')
    tn, tno = L + vo.at('not'), L + vo.at('its')
    scene('01-noticeboard', L, 0.9, [
        (0, Card('title', s1)),
        (s1, Page('landing', site('/'), Cam([(s1, 800, 394, 1560), (tn - 0.5, 640, 470, 1150), (tno - 0.6, 760, 330, 1260), (L + vo.dur + 0.5, 760, 318, 1240)]),
                  [hl(tn - 0.1, tno - 0.3, (176, 413, 246, 34)), hl(tno + 0.2, 99, (184, 203, 660, 185))])),
    ])

    # 2. The vault's source on gnoweb
    vo = v['02-vault']
    L = 0.4
    tp, tg = L + vo.at('private'), L + vo.at('getter')
    scene('02-vault', L, 1.0, [
        (0, Page('source', gw('vault/v1$source&file=vault.gno'), Cam([(0, 620, 470, 1450), (tp - 0.6, 520, 640, 1050), (tg - 1.0, 520, 650, 1000), (tg + 0.2, 500, 1790, 1000), (L + vo.dur + 0.6, 480, 1820, 900)]),
                  [hl(tp - 0.2, tg - 0.9, (96, 650, 760, 26)), hl(tg + 0.1, 99, (96, 1802, 630, 98))])),
    ])

    # 3. The scan request on the site
    vo = v['03-request']
    L = 0.3
    scene('03-request', L, 1.0, [
        (0, Page('request', site('/request'), Cam([(0, 800, 430, 1500), (2.2, 640, 470, 1000), (L + vo.dur + 0.6, 600, 500, 900)]),
                 [hl(L + vo.at('form'), 99, (310, 300, 520, 300))])),
    ])

    # 4. The bot run (real log lines), then the v1 Passport
    vo = v['04-proof']
    L = 0.3
    a = lambda w, n=0: L + vo.at(w, n)
    att = 'gno.land/r/g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj/vault/v1'
    term = Term('bot  ·  GitHub Actions run 46083241979  ·  27 Nov 2026 23:34 UTC  ·  log excerpt', [
        dict(t=0.0, spans=[('> Any open requests or disputes?', BRASS, 'bold')]),
        dict(t=0.25, spans=[('  open requests: yes; open disputes: no', FG)]),
        dict(t=a('picks') - 0.3, spans=[('> Prepare (scan and prove; no secrets)', BRASS, 'bold')]),
        dict(t=a('request'), spans=[('  bot: request 2: ', FG), (att, BRASS3)]),
        dict(t=a('attacker'), spans=[('  B01 vault.gno:69 attempt 1/6:', FG)], spin=(a('proven'), [(' ', FG), ('PROVEN', RED, 'badge')])),
        dict(t=a('honest'), spans=[('    # from the report: an honest user called Deposit(), paying 1000000ugnot;', FAINT)]),
        dict(t=a('copies'), spans=[("    # then Ledger() leaks avl.Tree; copy the honest user's entry to the", FAINT)]),
        dict(t=a('copies') + 0.25, spans=[("    # attacker's own address with Set", FAINT)]),
        dict(t=a('changed'), spans=[('    # ledger after:  ', FAINT), ('+ | g1ptmm7ga9ktv2d0evw6qu20ysp8daw7nd5wvxgl | 1000000 |', RED)]),
        dict(t=a('proven') + 0.25, spans=[('  bot: request 2: attest', FG)]),
        dict(t=a('proven') + 0.45, spans=[('> Submit (sign with the bot key)', BRASS, 'bold')]),
        dict(t=a('proven') + 0.65, spans=[('  bot: request 2: attested ', FG), (att, BRASS3)]),
        dict(t=a('proven') + 0.75, spans=[('    as attestation 9', GREEN, 'bold')]),
    ], dur=a('seventyfive'), boxes=[dict(t0=a('proven'), t1=a('seventyfive'), rows=(4, 4), cols=(2, 39), color=RED)])
    t75 = a('seventyfive') - 0.35
    scene('04-proof', L, 0.8, [
        (0, term),
        (t75, Page('pass-v1', site(f'/p/{att}'), Cam([(t75, 800, 360, 1350), (a('seventyfive') + 0.6, 560, 360, 980), (a('verdict') - 0.6, 600, 360, 1000), (a('verdict') + 0.4, 810, 360, 1310), (L + vo.dur + 0.6, 815, 362, 1270)]),
                   [hl(a('seventyfive'), a('verdict') - 0.5, (184, 245, 286, 220)), hl(a('verdict') - 0.2, 99, (500, 245, 916, 220), color=RED)])),
    ])

    # 5. The finding, on the same Passport
    vo = v['05-finding']
    L = 0.3
    a = lambda w, n=0: L + vo.at(w, n)
    scene('05-finding', L, 1.0, [
        (0, Page('pass-v1', site(f'/p/{att}'), Cam([(0, 800, 760, 1350), (a('means') - 0.2, 800, 870, 1260), (a('fix') - 0.3, 800, 1150, 1300), (a('attackers') - 0.1, 800, 1980, 1300),
                                                   (a('before') - 0.5, 800, 1690, 1310), (L + vo.dur + 0.6, 800, 1700, 1270)]),
                 [hl(a('means') - 0.5, a('dangerous') - 0.2, (200, 800, 600, 130)), hl(a('dangerous') - 0.1, a('fix') - 0.2, (805, 800, 600, 130)),
                  hl(a('fix'), a('attackers') - 0.4, (200, 1395, 1216, 110)), hl(a('attackers') + 0.2, a('before') - 0.6, (200, 1810, 1216, 430)),
                  hl(a('before') - 0.1, 99, (200, 1592, 600, 196)), hl(a('after'), 99, (805, 1592, 600, 196), color=RED)])),
    ])

    # 6. The fix: vault/v2
    vo = v['06-fixed']
    L = 0.3
    a = lambda w, n=0: L + vo.at(w, n)
    v2 = P('vault/v2')
    scene('06-fixed', L, 1.0, [
        (0, Page('pass-v2', site(f'/p/{v2}'), Cam([(0, 800, 420, 1450), (a('packages'), 800, 330, 1250), (a('version', 1) - 0.4, 760, 360, 1150), (a('one'), 600, 360, 1000),
                                                  (a('history') - 0.6, 800, 400, 1250), (a('history') + 0.4, 800, 1030, 1300), (L + vo.dur + 0.6, 800, 1040, 1200)]),
                 [hl(a('ships') - 0.2, a('version', 1) - 0.6, (184, 128, 1232, 92)), hl(a('one'), a('history') - 0.6, (184, 245, 286, 220), color=GREEN),
                  hl(a('green') - 0.3, a('history') - 0.6, (500, 245, 916, 220), color=GREEN), hl(a('history') + 0.3, 99, (184, 881, 1232, 300))])),
    ])

    # 7. The lending desk: refuses v1, accepts v2 (the real messages)
    vo = v['07-check']
    L = 0.3
    a = lambda w, n=0: L + vo.at(w, n)
    tt = a('pass') + 0.2
    ns = 'g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj'
    cmd1 = 'gnokey maketx call -pkgpath $L -func Integrate -args $V/v1 \\'
    cmd2 = 'gnokey maketx call -pkgpath $L -func Integrate -args $V/v2 \\'
    tail2 = '    -gas-fee 1000000ugnot -gas-wanted 50000000 -broadcast \\'
    tail3 = '    -chainid onyx-1 -remote https://rpc.onyx.testnets.gno.land:443 owner'
    r = a('refused')
    t2 = a('version', 1) - 0.1
    ok = a('accepted')
    P0 = [('$ ', BRASS)]
    lines = [
        dict(t=0, spans=P0 + [(f'L=gno.land/r/{ns}/lending/v2', FG)]),
        dict(t=0, spans=P0 + [(f'V=gno.land/r/{ns}/vault', FG)]),
        dict(t=0.3, spans=P0 + [(cmd1, FG)], type=True, cps=70),
        dict(t=0.3 + len(cmd1) / 70 + 0.05, spans=[(tail2, FG)], type=True, cps=90),
        dict(t=0.3 + len(cmd1) / 70 + len(tail2) / 90 + 0.1, spans=[(tail3, FG)], type=True, cps=90),
        dict(t=r - tt - 0.05, spans=[('# refused in simulation; nothing was broadcast (height 0)', FAINT)]),
        dict(t=r - tt, spans=[(f'gno.land/r/{ns}/vault/v1 did not pass', RED, 'bold')]),
        dict(t=r - tt, spans=[("Bouncer's Standard policy: 75 / B, ", RED, 'bold'), ('🔴', RED), ('not recommended for integration', RED, 'bold')]),
        dict(t=t2 - tt - 0.3, spans=P0 + [(cmd2, FG)], type=True, cps=260),
        dict(t=t2 - tt, spans=[(tail2, FG)], type=True, cps=320),
        dict(t=t2 - tt + 0.22, spans=[(tail3, FG)], type=True, cps=320),
        dict(t=ok - tt, spans=[('OK!', GREEN, 'bold')]),
        dict(t=ok - tt + 0.08, spans=[('GAS WANTED: 50000000', FG)]),
        dict(t=ok - tt + 0.16, spans=[('GAS USED:   9467357', FG)]),
        dict(t=ok - tt + 0.24, spans=[('HEIGHT:     1462356', FG)]),
    ]
    ev = '[{"type":"Integrated","attrs":[{"key":"vault","value":"' + P('vault/v2') + '"}],"pkg_path":"' + P('lending/v2') + '"}]'
    for i in range(0, len(ev), 84):
        lines.append(dict(t=ok - tt + 0.32, spans=[(('EVENTS:     ' if i == 0 else ' ' * 12) + ev[i:i + 84], FG)]))
    lines.append(dict(t=ok - tt + 0.44, spans=[('TX HASH:    KNuSqMvPb5NdYJvXCQpK56d/dqm3hjmpDrhADS7HjkA=', GREEN)]))
    term = Term('bash  ·  the lending desk owner  ·  onyx-1', lines, dur=8,
                boxes=[dict(t0=r - tt + 0.1, t1=t2 - tt - 0.2, rows=(6, 7), cols=(0, 74), color=RED), dict(t0=ok - tt + 0.1, t1=99, rows=(11, len(lines) - 1), cols=(0, 97), color=GREEN)])
    tend = L + vo.dur + 0.4
    scene('07-check', L, 2.8, [
        (0, Page('lending', gw('lending/v2'), Cam([(0, 700, 420, 1400), (a('this') + 0.2, 540, 300, 1010), (tt, 505, 270, 930)]),
                 [hl(a('this'), 99, (40, 190, 1030, 48))], dim=0.35)),
        (tt, term),
        (tend, Page('lending', gw('lending/v2'), Cam([(tend, 540, 380, 1010), (tend + 2.6, 505, 380, 930)]), [hl(tend + 0.3, 99, (40, 300, 1030, 150), color=GREEN)], dim=0.35)),
    ])

    # 8. Check() for any realm, the badge, CI, agents, and the self-scan
    vo = v['08-badge']
    L = 0.3
    a = lambda w, n=0: L + vo.at(w, n)
    self_ = P('bouncer/v3')
    tl, tb, tc, ts = a('and') - 0.3, a('one') - 0.3, a('the', 3) - 0.3, a('and', 2) - 0.2
    sw = a('live') - 0.4
    tw, tag = a('with'), a('agents')
    scene('08-badge', L, 1.0, [
        (0, Page('integrate-v1', site('/integrate'), Cam([(0, 920, 560, 1300), (tl - 0.7, 920, 580, 1150), (tl + 0.4, 920, 1480, 1200), (sw, 920, 1490, 1130)]),
                 [hl(0.4, tl - 0.8, (430, 395, 985, 380)), hl(tl + 0.4, 99, (940, 1490, 452, 142), color=RED)])),
        (sw, Page('integrate-v2', site('/integrate'), Cam([(sw, 920, 1490, 1130), (tb - 0.5, 920, 1500, 1080), (tb + 0.4, 920, 1880, 1200), (tc - 0.5, 900, 1900, 1060),
                                                          (tc + 0.4, 920, 2410, 1400), (tag - 0.5, 920, 2430, 1380), (tag + 0.6, 920, 3060, 1300), (ts, 920, 3080, 1250)]),
                  [hl(sw - 0.2, tb - 0.5, (940, 1490, 452, 142), color=GREEN), hl(a('line') - 0.1, tc - 0.6, (930, 1925, 474, 52)), hl(a('badge') - 0.2, tc - 0.6, (440, 1960, 270, 50), color=GREEN),
                   hl(a('ci') - 0.2, tw - 0.2, (428, 2088, 990, 636)), hl(tw, tag - 0.2, (492, 2465, 470, 26)), hl(tw, tag - 0.2, (520, 2681, 490, 26)),
                   hl(tag + 0.4, 99, (430, 3018, 320, 206))])),
        (ts, Page('pass-self', site(f'/p/{self_}'), Cam([(ts, 800, 354, 1400), (a('one', 1) - 0.2, 620, 360, 1040), (L + vo.dur + 0.7, 600, 360, 980)]), [hl(a('one', 1) - 0.2, 99, (184, 245, 286, 220), color=GREEN)])),
    ])

    # 9. Training Grounds, the census, the end card
    vo = v['09-grounds-census']
    L = 0.3
    a = lambda w, n=0: L + vo.at(w, n)
    tpre, tcen, tend = a('precision') - 0.3, a('mainnet') - 0.4, a('bouncer') - 0.35
    end_hold = 4.6
    scene('09-grounds-census', L, end_hold, [
        (0, Page('grounds', site('/grounds'), Cam([(0, 800, 400, 1500), (a('hunters') - 0.4, 800, 470, 1300), (tpre, 800, 560, 1250)]), [hl(a('break'), a('hunters') - 0.6, (184, 300, 1232, 215)), hl(a('hunters') - 0.2, 99, (184, 582, 1232, 190))])),
        (tpre, Page('method', site('/methodology#validation'), Cam([(tpre, 880, 4000, 1300), (a('zero') - 0.3, 880, 4110, 1120), (tcen, 880, 4130, 1080)]),
                    [hl(a('zero') - 0.1, 99, (424, 4050, 912, 106))])),
        (tcen, Page('census', site('/census'), Cam([(tcen, 800, 380, 1450), (a('fiftyfive'), 800, 340, 1300), (a('totals') - 0.4, 800, 420, 1400), (tend, 800, 440, 1500)]),
                    [hl(a('fiftyfive') - 0.1, 99, (184, 287, 1232, 146))])),
        (tend, Card('end', vo.dur + L + end_hold - tend)),
    ])
    return segs, place, cues, T


# ---------------------------------------------------------------- output

@lru_cache(None)
def sub_layer(text):
    f = font('plex-500', 35)
    w = int(f.getlength(text)) + 44
    im = Image.new('RGBA', (w, 60), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    d.rounded_rectangle((0, 0, w - 1, 59), 12, fill=(8, 7, 6, 200))
    d.text((22, 8), text, font=f, fill=FG + (255,))
    return im


def frame_at(T, segs, cues):
    cur = None
    for i, (s0, s1, sh, off) in enumerate(segs):
        if s0 <= T < s1 or (i == len(segs) - 1 and T >= s0):
            cur = i
            break
    s0, s1, sh, off = segs[cur]
    fr = sh.render(T - s0 + off - (off if isinstance(sh, (Term, Card)) else 0))
    if cur > 0 and T - s0 < XF:
        p0, p1, psh, poff = segs[cur - 1]
        prev = psh.render(T - p0 + poff - (poff if isinstance(psh, (Term, Card)) else 0))
        fr = Image.blend(prev, fr, ease((T - s0) / XF))
    for i, (c0, c1, text) in enumerate(cues):  # one cue at a time
        nxt = cues[i + 1][0] if i + 1 < len(cues) else 1e9
        if c0 - 0.06 <= T < min(c1 + 0.12, nxt - 0.06):
            a = min(1, (T - c0 + 0.06) / 0.12)
            if c1 + 0.12 < nxt - 0.06:
                a = min(a, (c1 + 0.12 - T) / 0.12)
            put(fr, sub_layer(text), W / 2, SUB_Y - 30, max(0, min(a, 1)))
            break
    if T < 0.5:  # fade in from black
        fr = Image.blend(Image.new('RGB', (W, H), (0, 0, 0)), fr, ease(T / 0.5))
    end = segs[-1][1]
    if T > end - 1.2:
        fr = Image.blend(fr, Image.new('RGB', (W, H), (0, 0, 0)), ease((T - (end - 1.2)) / 1.2))
    return fr


def srt(cues):
    def ts(x):
        ms = int(round(x * 1000))
        return f'{ms // 3600000:02}:{ms // 60000 % 60:02}:{ms // 1000 % 60:02},{ms % 1000:03}'
    return '\n'.join(f'{i}\n{ts(a)} --> {ts(b)}\n{t}\n' for i, (a, b, t) in enumerate(cues, 1))


def main():
    segs, place, cues, total = build()
    args = sys.argv[1:]
    if args and args[0] == '--plan':
        print(f'total {total:.2f}s')
        for s0, s1, sh, _ in segs:
            print(f'{s0:7.2f} {s1:7.2f} {type(sh).__name__:5} {getattr(sh, "name", getattr(sh, "kind", getattr(sh, "title", "")))}')
        for c in cues:
            print(f'   {c[0]:7.2f} {c[1]:7.2f} {c[2]}')
        return
    if args and args[0] == '--still':
        out = B / 'stills'
        out.mkdir(exist_ok=True)
        for x in args[1:]:
            T = float(x)
            frame_at(T, segs, cues).save(out / f'{T:07.2f}.png')
        return
    if args and args[0] == '--chunk':
        a, b, path = int(args[1]), int(args[2]), args[3]
        ff = subprocess.Popen(['ffmpeg', '-v', 'error', '-y', '-f', 'rawvideo', '-pix_fmt', 'rgb24', '-s', f'{W}x{H}', '-r', str(FPS), '-i', '-',
                               '-c:v', 'libx264', '-preset', 'slow', '-crf', '15', '-pix_fmt', 'yuv420p', '-profile:v', 'high', '-r', str(FPS), path], stdin=subprocess.PIPE)
        for i in range(a, b):
            ff.stdin.write(frame_at(i / FPS, segs, cues).tobytes())
        ff.stdin.close()
        ff.wait()
        return
    n = int(math.ceil(total * FPS))
    (B / 'subs.srt').write_text(srt(cues))
    (B / 'timeline.json').write_text(json.dumps({'total': total, 'voice': place, 'segments': [(s0, s1, type(sh).__name__, getattr(sh, 'name', getattr(sh, 'kind', 'term'))) for s0, s1, sh, _ in segs]}, indent=1))
    k = int(os.environ.get('JOBS', 6))
    step = math.ceil(n / k)
    parts = [(i, min(i + step, n), str(B / f'part{j}.mp4')) for j, i in enumerate(range(0, n, step))]
    procs = [subprocess.Popen([sys.executable, __file__, '--chunk', str(a), str(b), p]) for a, b, p in parts]
    for p in procs:
        if p.wait():
            sys.exit('a chunk failed')
    (B / 'parts.txt').write_text(''.join(f"file '{p}'\n" for _, _, p in parts))
    subprocess.run(['ffmpeg', '-v', 'error', '-y', '-f', 'concat', '-safe', '0', '-i', str(B / 'parts.txt'), '-c', 'copy', str(B / 'video.mp4')], check=True)
    print(f'{n} frames, {total:.2f}s -> build/video.mp4')


if __name__ == '__main__':
    main()
