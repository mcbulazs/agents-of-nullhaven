"""python3 -I foes_bake.py THEME[:FOE,FOE]...: renders -> strips of six frames (foes/art/THEME-FOE.png, .json beside it: size, feet, title, trait)
and out/foes-THEME.png, a sheet with idle, windup and slam of every enemy next to a person's height. No names: joins all .json into foes/foes.json."""
import json, os, re, sys
os.chdir(os.path.dirname(os.path.abspath(__file__)))
import numpy as np
from PIL import Image, ImageDraw, ImageEnhance, ImageFont, ImageOps
F = ["idle", "idle2", "windup", "slam", "hurt", "exposed"]; W, H, PPM = 300, 274, 72; EDGE = (63, 200, 208); GROUND = 250 - round(.16 * PPM) + 4; os.makedirs("foes/art", exist_ok=True)
def small(p):                                                       # to art pixels, mirrored: the foe faces left
    a = np.asarray(ImageOps.mirror(Image.open(p).convert("RGBA"))).astype(float); O = a.shape[1] // W; a = np.concatenate([a, np.zeros((H * O - a.shape[0], *a.shape[1:]))]) if a.shape[0] < H * O else a; a = a.reshape(H, O, W, O, 4).transpose(0, 2, 1, 3, 4).reshape(H, W, O * O, 4); w = a[..., 3:]; s = w.sum(2); return (a[..., :3] * w).sum(2) / np.maximum(s, 1), s[..., 0] / (O * O) > 118
def bake(n, title, trait):
    fr = {f: small(p) for f in F if os.path.exists(p := f"out/foes/{n}.{f}.png")}; fr = [fr.get(f) or fr["idle"] for f in F]; tone = lambda rgb: ImageEnhance.Contrast(ImageEnhance.Color(Image.fromarray(rgb.clip(0, 255).astype("uint8"))).enhance(1.12)).enhance(1.08); im = [tone(r) for r, _ in fr]
    px = np.concatenate([np.asarray(i)[s] for i, (_, s) in zip(im, fr)]); pal = Image.fromarray(px.reshape(1, -1, 3)).quantize(28, Image.MEDIANCUT, kmeans=3); out = []
    for k, (i, (_, s)) in enumerate(zip(im, fr)):
        q = np.asarray(i.quantize(palette=pal, dither=Image.Dither.NONE).convert("RGB")); o = np.zeros((H, W, 4), "uint8"); o[..., :3] = q; o[..., 3] = 255; e = np.zeros_like(s); e[1:] |= s[:-1]; e[:-1] |= s[1:]; e[:, 1:] |= s[:, :-1]; e[:, :-1] |= s[:, 1:]; e &= ~s
        if F[k] == "hurt": o[s] = (255, 250, 235, 255)               # the game flashes white here
        o[e] = (*EDGE, 255); o[~(s | e)] = 0; out.append(Image.fromarray(o))
    b = [i.getbbox() for i in out]; b = [min(x[0] for x in b), min(x[1] for x in b), max(x[2] for x in b), max(x[3] for x in b)]; cut = [d for d, x in zip(("left", "top", "right", "bottom"), (b[0] <= 0, b[1] <= 0, b[2] >= W, b[3] >= H)) if x]; w, h = b[2] - b[0], b[3] - b[1]; cut and print(f"  {n} is CUT OFF at the {' and '.join(cut)}: make it or its move smaller")
    s = Image.new("RGBA", (w * 6, h)); [s.paste(i.crop(b), (w * k, 0)) for k, i in enumerate(out)]; s.quantize(32, Image.Quantize.FASTOCTREE, dither=Image.Dither.NONE).save(f"foes/art/{n}.png", optimize=True); json.dump({"title": title, "theme": n.split("-")[0], "trait": trait, "w": w, "h": h, "n": 6, "ax": W / 2 - b[0], "ay": GROUND - b[1]}, open(f"foes/art/{n}.json", "w"))
FT = "/usr/share/fonts/TTF/DejaVuSans.ttf"; font = lambda s: ImageFont.truetype(FT, s) if os.path.exists(FT) else ImageFont.load_default(s)
for a in sys.argv[1:]:
    t, _, some = a.partition(":"); src = open(f"foes/{t}.py").read(); L = re.findall(r'@foe\("([^"]+)", "(\w+)"\)\s*def (\w+)', src); name = re.search(r'NAME = "([^"]+)"', src)[1]
    for title, trait, f in L: (not some or f in some.split(",")) and os.path.exists(f"out/foes/{t}-{f}.idle.png") and bake(f"{t}-{f}", title, trait)
    L = [x for x in L if os.path.exists(f"foes/art/{t}-{x[2]}.json")]; CW, CH = 225, 246; c = Image.new("RGB", (CW * 6, 26 + CH * ((len(L) + 1) // 2)), (112, 116, 92)); g = ImageDraw.Draw(c); g.text((8, 4), name, font=font(15), fill=(250, 240, 210))
    for i, (title, trait, f) in enumerate(L):
        m = json.load(open(f"foes/art/{t}-{f}.json")); s = Image.open(f"foes/art/{t}-{f}.png").convert("RGBA"); x, y = CW * 3 * (i % 2), 26 + CH * (i // 2); g.rectangle((x, y + 222, x + CW * 3 - 4, y + CH - 3), fill=(88, 90, 70)); g.rectangle((x + 2, y + 224 - 132, x + 4, y + 224), fill=(230, 210, 150))   # the bar: a person, 1.83 m
        for k, fr in enumerate((0, 2, 3)): im = s.crop((m["w"] * fr, 0, m["w"] * (fr + 1), m["h"])); c.paste(im, (int(x + CW * (k + .5) - m["ax"]), int(y + 224 - m["ay"])), im)
        g.text((x + 10, y + 234), f"{title}  ({trait})   idle, windup, slam", font=font(11), fill=(250, 240, 210), anchor="lm")
    c.save(f"out/foes-{t}.png"); print(f"sheet: out/foes-{t}.png")
if len(sys.argv) == 1:
    al = {f[:-5]: json.load(open("foes/art/" + f)) for f in sorted(os.listdir("foes/art")) if f.endswith(".json")}; json.dump({"_frames": {"foe": F}, **al}, open("foes/foes.json", "w"), indent=1); print(len(al), "enemies,", sum(os.path.getsize("foes/art/" + f) for f in os.listdir("foes/art") if f.endswith(".png")) // 1024, "KB")
    T = {}; [T.setdefault(m["theme"], []).append((k, m)) for k, m in al.items()]; CW, CH = 235, 254; names = {t: re.search(r'NAME = "([^"]+)"', open(f"foes/{t}.py").read())[1] for t in T}; o = sorted(T, key=names.get)
    for part in (0, 1):                                             # out/foes-all-1.png and -2: everyone, standing
        c = Image.new("RGB", (CW * 6, CH * 8), (112, 116, 92)); g = ImageDraw.Draw(c)
        for j, t in enumerate(o[part * 8:part * 8 + 8]):
            y = j * CH; g.rectangle((0, y + 222, CW * 6, y + CH - 4), fill=(88, 90, 70)); g.text((6, y + 4), names[t], font=font(12), fill=(255, 230, 150))
            for i, (k, m) in enumerate(sorted(T[t], key=lambda x: x[1]["trait"] == "gate")): s = Image.open(f"foes/art/{k}.png").convert("RGBA").crop((0, 0, m["w"], m["h"])); c.paste(s, (int(i * CW + (CW - s.width) / 2), int(y + 224 - m["ay"])), s); g.text((i * CW + CW / 2, y + 236), m["title"], font=font(12), fill=(250, 240, 210), anchor="mm")
        c.save(f"out/foes-all-{part + 1}.png")
