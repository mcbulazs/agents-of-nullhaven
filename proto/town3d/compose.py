# python3 -I compose.py: turns the renders into pixel art with the adventurers' own pixel step and puts them on the painting.
import json, math, os, sys
import numpy as np
from PIL import Image, ImageEnhance, ImageDraw, ImageFont
INK = (28, 16, 14); src = open("../painted/bake_game.py").read(); exec(src[src.index("def shrink"):src.index("def save")])      # shrink() and px(), unchanged
rng = np.random.default_rng(4)


def noise(w, h, cell, oct=3):
    o = np.zeros((h, w))
    for i in range(oct):
        c = max(1, cell / 2 ** i); g = rng.random((int(h / c) + 3, int(w / c) + 3)).astype("float32"); o += np.asarray(Image.fromarray(g).resize((int(g.shape[1] * c), int(g.shape[0] * c)), Image.BICUBIC))[:h, :w] / 2 ** i
    return (o - o.min()) / (o.max() - o.min())


def load(n, cols=40):
    j = json.load(open(f"out/{n}.json")); im = Image.open(f"out/{n}.png").convert("RGBA"); sp = px(im, j["w"], j["h"], cols, True, sat=1.1, con=1.12)
    a = shrink(Image.open(f"out/{n}-shadow.png"), j["w"], j["h"])[..., 3] / 255; b = shrink(im, j["w"], j["h"])[..., 3] / 255
    a = a * np.clip((a.shape[1] - np.arange(a.shape[1])) / (1.2 * j["ppm"]), 0, 1)
    return sp, np.where(b > .47, .7, np.clip((a - .28) / .62, 0, 1)), j


def ground(bg, sh, j, x, y, dirt=1., deep=1.75, up=-.1):
    """The building's shadow and its trodden yard, laid into the painting before that is turned into pixels."""
    H, W = bg.shape[:2]; X, Y = round(x - j["ox"]), round(y - j["oy"]); m = j["ppm"]; yy, xx = np.mgrid[0:H, 0:W]
    e = ((xx - x - .7 * m) / (4.1 * m)) ** 2 + ((yy - y + up * m) / (deep * m)) ** 2; k = np.clip((1.15 - e + (noise(W, H, m * .8) - .5) * 1.1) * 1.8, 0, 1)[..., None] * .8 * dirt
    l = bg.mean(-1, keepdims=True); l = l.mean() * .45 + l * .55; bg[:] = bg * (1 - k) + np.clip((l * .92 + (noise(W, H, 5)[..., None] - .5) * 34) * np.array([1.36, 1.03, .70]), 0, 255) * k
    s = np.zeros((H, W)); x0, y0 = max(0, X), max(0, Y); x1, y1 = min(W, X + sh.shape[1]), min(H, Y + sh.shape[0]); s[y0:y1, x0:x1] = sh[y0 - Y:y1 - Y, x0 - X:x1 - X]
    s = np.clip(s * 1.05, 0, .8)[..., None]; bg[:] = bg * (1 - s) + bg * np.array([.34, .28, .36]) * s


def smoke(W, H, x, y, m, h=4.):
    """Thin smoke in four steps of see-through."""
    a = np.zeros((H, W)); n = noise(W, H, m * .45, 4); yy, xx = np.mgrid[0:H, 0:W]
    for i in range(60):
        t = i / 59; cx = x + m * (.15 * math.sin(t * 7) + 1.7 * t ** 1.5); cy = y - t * h * m; r = m * (.1 + .42 * t); a += np.exp(-(((xx - cx) / r) ** 2 + ((yy - cy) / r) ** 2)) * (1 - t) ** .8 * .5
    a = np.clip(a * (n * 3.4 - 1.25), 0, .57); a = np.round(a / .19) * .19; o = np.zeros((H, W, 4), "uint8"); o[..., :3] = np.where((a > .5)[..., None], (226, 218, 206), (206, 202, 200)); o[..., 3] = a * 255; return Image.fromarray(o)


def calm(a):                                                        # the orange field, brought to the approved orchard's gold
    f = np.clip((a[..., :1] - a[..., 2:]) / 150, 0, 1); l = a.mean(-1, keepdims=True); g = (l + (a - l) * .80) * np.array([.97, 1.10, 1.0]); return a * (1 - f) + g * f


def painting(W, H, top, wide=1.0, left=0., src="bg"):
    im = Image.open(f"tex/{src}.png").convert("RGB"); w = im.width * wide; h = w * H / W; return (calm if src == "bg" else np.copy)(np.asarray(im.crop((round(left * im.width), round(top * im.width), round(left * im.width + w), round(top * im.width + h))).resize((W, H), Image.BOX)).astype(float))


def finish(bg): return px(Image.fromarray(bg.clip(0, 255).astype("uint8")), bg.shape[1], bg.shape[0], 48, sat=1.1, con=1.08)


def adventurer(n, h, cols=28):
    im = Image.open(f"../painted/{n}.png").convert("RGBA"); a = np.asarray(im).copy(); y = np.arange(a.shape[0])[:, None] / a.shape[0]; rgb = a[..., :3].astype(int)
    if n == "ros-cut": a[(y > .9) & (rgb[..., 0] > 125)] = 0
    im = Image.fromarray(a); im = im.crop(im.getchannel("A").point(lambda v: 255 if v > 120 else 0).getbbox()); return px(im, round(im.width * h / im.height), h, cols, True)


def stand(bg, W0, x, y, s=1.):                                     # a figure's own shadow, falling to the right like the houses'
    H, W = bg.shape[:2]; yy, xx = np.mgrid[0:H, 0:W]; d = (xx - x - W0 * .3) / (W0 * .75 * s); e = (yy - y + (xx - x) * .1) / (W0 * .11 * s); k = np.clip(1.6 - d ** 2 - e ** 2, 0, 1)[..., None] * .62; bg[:] = bg * (1 - k) + bg * np.array([.34, .28, .36]) * k


def put(c, sp, j, x, y): c.alpha_composite(sp, (max(0, round(x - j["ox"]) - 1), max(0, round(y - j["oy"]) - 1)))


def above(pre, out):                                                # three levels from high above, as the town map would show them
    W, H = 640, 360
    A, E = math.radians(30), math.radians(45); see = lambda x, y, z: (x * math.cos(A) + y * math.sin(A), z * math.cos(E) + (-x * math.sin(A) + y * math.cos(A)) * math.sin(E))
    bg = painting(W, H, .2, src="ground") if os.path.exists("tex/ground.png") else painting(W, H, .585, .73, .0, src="../../painted/battle2")   # stand-in: the orchard's meadow
    S = [(pre + "1", 34, 262, None), (pre + "3", 262, 262, (.42, 2.25, 5.75)), (pre + "5", 480, 262, (.62, 2.35, 7.95))]; L = [(load(n), x, y, p) for n, x, y, p in S]
    for (sp, sh, j), x, y, p in L: ground(bg, sh, j, x, y, .85, 2.9, .9)
    c = finish(bg)
    for (sp, sh, j), x, y, p in L:
        put(c, sp, j, x, y)
        if p: m = j["ppm"]; q = see(*p); c.alpha_composite(smoke(W, H, x + q[0] * m, y - q[1] * m, m, 2.6))
    c.convert("RGB").resize((W * 3, H * 3), Image.NEAREST).save(out)


if __name__ == "__main__":
    # 1. three levels side by side
    W, H = 640, 360; bg = painting(W, H, .27); S = [("l1", 34, 292), ("l3", 262, 292), ("l5", 480, 292)]; L = [(load(n), x, y) for n, x, y in S]
    for (sp, sh, j), x, y in L: ground(bg, sh, j, x, y)
    c = finish(bg)
    for (sp, sh, j), x, y in L: put(c, sp, j, x, y)
    pots = json.load(open("pots.json"))
    for ((sp, sh, j), x, y), (n, *_ ) in zip(L, S):
        if n in pots: m = j["ppm"]; c.alpha_composite(smoke(W, H, x + pots[n][0] * m, y - pots[n][1] * m, m))
    c.convert("RGB").resize((W * 3, H * 3), Image.NEAREST).save("out/levels.png")
    above("t", "out/town-view.png")
    # 2. an adventurer beside the smithy: at true size next to level 5, and at the battle's size in front of level 3
    if len(sys.argv) > 1:
        for name, r, ppm, (x, y), n, h, (fx, fy) in (("adventurer", "true", 36, (330, 298), "l5", 66, (286, 326)), ("adventurer-front", "close", 41, (330, 272), "l3", 126, (98, 346))):
            bg = painting(W, H, .28, .9, .05); sp, sh, j = load(r); ground(bg, sh, j, x, y); b = adventurer("brida-cut", h); stand(bg, b.width * .8, fx, fy - 2)
            c = finish(bg); put(c, sp, j, x, y); c.alpha_composite(smoke(W, H, x + pots[n][0] * ppm, y - pots[n][1] * ppm, ppm)); c.alpha_composite(b, (fx - b.width // 2, fy - b.height)); c.convert("RGB").resize((W * 3, H * 3), Image.NEAREST).save(f"out/{name}.png")
