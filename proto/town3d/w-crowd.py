# python3 -I w-crowd.py [FIRST]: random adventurers. The session's id decides everything, so the same one always looks the same.
import hashlib, os, random, sys
sys.path.insert(0, os.getcwd())
from compose import *
CLOAK = [(34, 92, 98), (138, 34, 34), (44, 58, 122), (74, 98, 48), (156, 106, 34), (92, 54, 104), (98, 100, 106), (110, 68, 42), (52, 50, 58), (172, 160, 134)]
TUNIC = [(206, 184, 142), (148, 158, 166), (150, 92, 62), (96, 116, 92), (176, 140, 84), (104, 82, 112)]; LEGS = [(98, 70, 50), (66, 66, 74), (120, 104, 76), (58, 74, 66), (84, 50, 46)]; LEATHER = [(118, 76, 46), (76, 52, 40), (146, 100, 58), (88, 82, 78)]
HAIR = [(52, 38, 32), (112, 68, 38), (176, 128, 64), (166, 74, 34), (196, 188, 178), (34, 32, 38), (138, 98, 62)]; SKIN = [(236, 190, 160), (218, 164, 126), (190, 132, 94), (150, 98, 68), (112, 70, 50), (226, 178, 142)]; SHAPES = "abcd"
KEYS = [((1, 0, 0), CLOAK), ((0, 1, 0), TUNIC), ((0, 0, 1), LEGS), ((1, 1, 0), HAIR), ((1, 0, 1), SKIN), ((0, 1, 1), LEATHER)]; BASE = {}
def adventurer_for(session):
    r = random.Random(hashlib.sha256(session.encode()).digest()); n = r.choice(SHAPES)
    if n not in BASE: BASE[n] = [np.asarray(Image.open(f"out/look-{n}{e}.png").convert("RGBA")).astype(float) for e in ("", "-parts")]
    a, m = BASE[n]; a = a.copy(); l = a[..., :3] @ np.array([.3, .59, .11])
    for k, cols in KEYS:
        c = r.choice(cols); w = np.all(np.abs(m[..., :3] / 255 - k) < .3, -1) & (m[..., 3] > 0)
        if w.any(): a[w, :3] = np.clip(np.array(c) * (.25 + .75 * l[w] / np.percentile(l[w], 70))[:, None], 0, 255)
    im = Image.fromarray(a.astype("uint8")); im = im.crop(im.getchannel("A").point(lambda v: 255 if v > 120 else 0).getbbox()); s = r.uniform(.94, 1.03) / 3; return px(im, round(im.width * s), round(im.height * s), 32, True, sat=1.1, con=1.15)
if __name__ == "__main__":
    import time
    W, H = 640, 330; bg = np.asarray(Image.open("../painted/battle2.png").convert("RGB").crop((0, 596, 830, 1024)).resize((W, H), Image.BOX)).astype(float).copy(); t = time.time(); fs = [adventurer_for(f"session-{i}") for i in range(14)]; print("ms each:", round((time.time() - t) / 14 * 1000))
    at_ = [(50 + (i % 7) * 90, 158 + 160 * (i // 7)) for i in range(14)]
    for f, (x, y) in zip(fs, at_): stand(bg, 50, x, y - 3)
    c = finish(bg)
    for f, (x, y) in zip(fs, at_): c.alpha_composite(f, (x - f.width // 2, y - f.height))
    c.convert("RGB").resize((W * 3, H * 3), Image.NEAREST).save("out/w-crowd.png")
