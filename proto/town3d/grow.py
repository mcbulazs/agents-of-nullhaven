"""python3 -I grow.py: bakes the growing town for grow/index.html: the ground in three layers (grass and river, dirt, cobbles), every
sprite with its shadow, and grow/town.js with the plots, the forest and the small houses, each with the guild level it changes at. With "plan" the ground stays as it is."""
import json, math, os, sys
os.chdir(os.path.dirname(os.path.abspath(__file__))); sys.path.insert(0, "."); sys.dont_write_bytecode = True
from concurrent.futures import ProcessPoolExecutor
import numpy as np
from PIL import Image
import town
from compose import noise, px
from town import PPM, A, E, apart, far, material, piece
W, H, C = 2800, 1800, (1380, 900); S = math.sin(E); R0, STEP = 215, 26                      # at level 1 the town reaches R0 pixels from the square, STEP more with every level
KINDS = ["hall", "smithy", "weapons", "scouts", "infirmary", "tower", "tavern", "trading", "mill", "stables", "carpenter", "chapel", "library", "alchemist", "treasury", "observatory"]
STREETS = [(3.0, [(1330, 1900), (1420, 1690), (1330, 1500), (1405, 1290), (1335, 1100), (1380, 900)]), (2.7, [(1380, 900), (1470, 740), (1395, 580), (1530, 410), (1480, 230)]),
           (2.6, [(1380, 900), (1180, 965), (980, 880), (760, 945), (560, 840), (330, 905), (150, 830)]), (2.6, [(1380, 900), (1590, 850), (1790, 945), (2005, 915), (2170, 915), (2400, 850), (2660, 915)]),
           (2.1, [(980, 880), (870, 710), (945, 530), (790, 360), (570, 330), (380, 430)]), (2.0, [(1395, 580), (1180, 530), (945, 530)]), (2.2, [(1530, 410), (1750, 470), (1960, 395), (2110, 415), (2270, 420), (2500, 350)]), (1.9, [(1750, 470), (1880, 640), (1790, 800), (1790, 945)]),
           (2.1, [(1180, 965), (1050, 1130), (1120, 1310), (940, 1450), (700, 1390), (500, 1500), (290, 1430)]), (1.8, [(760, 945), (640, 1110), (700, 1390)]), (1.8, [(640, 1110), (430, 1170), (240, 1120)]),
           (2.2, [(1405, 1290), (1610, 1330), (1790, 1230), (1900, 1400), (2030, 1495), (2180, 1500), (2400, 1565), (2600, 1490)]), (1.8, [(1330, 1500), (1130, 1570), (940, 1450)]), (1.8, [(2400, 850), (2480, 1040), (2360, 1230), (2440, 1400), (2400, 1565)]), (1.8, [(1790, 945), (1850, 1090), (1790, 1275)]), (1.8, [(2270, 420), (2430, 620), (2400, 850)])]
SQUARES = [(*C, 5.6), (945, 1450, 3.4), (1750, 470, 3.2), (870, 700, 2.6), (2400, 860, 3.2)]                      # a well or a tree stands on the small ones
LANES = [(1.3, [(560, 840), (500, 650), (570, 330)]), (1.3, [(1610, 1330), (1660, 1500), (1420, 1690)]), (1.3, [(1180, 530), (1230, 360), (1160, 200)])]
SIZE = {"S": 172, "M": 190, "L": 232}; FOOT = {"S": (5.8, 4.6), "M": (6.6, 5.), "L": (8.4, 5.4)}                                       # a plot's width in pixels, and its ground in metres
U, B = np.array([math.cos(A), math.sin(A) * S]) * PPM, np.array([math.sin(A), -math.cos(A) * S]) * PPM                             # one metre along each side of a building, on the picture
river = lambda y: 2105 + 68 * np.sin(y / 250)
reach = lambda x, y: math.hypot((x - C[0]) / 1.5, y - C[1]); level = lambda x, y, more=0: max(1, math.ceil((reach(x, y) - R0) / STEP) + 1 + more)


def grid(k=2): yy, xx = np.mgrid[0:H // k, 0:W // k]; return xx * float(k), yy * float(k)
def big(a, k=2): return np.asarray(Image.fromarray(a.astype("float32")).resize((W, H), Image.BICUBIC))


def roads():
    xx, yy = grid(); street = np.min([far(p, xx, yy) - w / 2 for w, p in STREETS] + [np.hypot(xx - x, (yy - y) / S) / PPM - r for x, y, r in SQUARES], 0); lane = np.min([far(p, xx, yy) - w / 2 for w, p in LANES], 0); water = np.abs(xx - river(yy)) / PPM - 1.55
    return big(street), big(lane), big(water)


def layer(kind, paths=()):
    street, lane, water = roads(); xx, yy = grid(); lane = np.minimum(lane, big(np.min([far(p, xx, yy) - .42 for p in paths], 0))) if paths and kind == "dirt" else lane; yy, xx = np.mgrid[0:H, 0:W].astype(float); town.rng = np.random.default_rng(4); m, f = noise(W, H, 130), noise(W, H, 14); rough = (f - .5) * 1.3; alpha = None
    if kind == "grass":
        g = material("leafy_grass", 3.1, xx, yy); l = g.mean(-1, keepdims=True); g = l * .55 + g * .45; k = m[..., None]; a = g / g.mean() * ((1 - k) * np.array([88, 94, 42]) + k * np.array([152, 128, 54])) * (.84 + .32 * f[..., None])
        d = material("dirt_floor", 2.4, xx, yy); d = d / d.mean() * np.array([120, 98, 66]); b = np.clip((.55 - water + rough * .6) * 2.4, 0, 1)[..., None]; a = a * (1 - b) + d * b
        n = noise(W // 2, H // 8, 9); n = np.asarray(Image.fromarray(n.astype("float32")).resize((H, W)[::-1], Image.BICUBIC)); flow = np.asarray(Image.fromarray(noise(W // 8, H // 2, 10).astype("float32")).resize((W, H), Image.BICUBIC)); deep = np.clip(-water / 1.3, 0, 1)
        w = np.array([70, 112, 112]) * (1.12 - .42 * deep[..., None]) * (.86 + .3 * flow[..., None]) + (np.clip(flow * n * 5 - 2.1, 0, 1)[..., None] * 70); b = np.clip((.02 - water + rough * .12) * 9, 0, 1)[..., None]; a = a * (1 - b) + w * b
    elif kind == "dirt": l = material("dirt_floor", 2.4, xx, yy); g = l.mean(-1, keepdims=True); a = g * .7 + l * .3; a = a / a.mean() * np.array([132, 113, 90]) * (.88 + .24 * f[..., None]); alpha = (.3 - np.minimum(lane, street - .5) + rough > 0) & (water > .1)
    else: l = material("cobblestone_floor_04", 2.6, xx, yy); a = l.mean(-1, keepdims=True) * .7 + l * .3; a = (a / a.mean()) ** 1.35 * np.array([138, 130, 120]) * (.9 + .2 * m[..., None]); a *= (1 - np.clip(1 - np.abs(street + .02) * 3.2, 0, 1) * .28)[..., None]; alpha = (.05 - street + rough * .35 > 0) & (water > .1)
    a = a * np.array([1.10, 1.0, .84]) * 1.02; im = px(Image.fromarray(a.clip(0, 255).astype("uint8")), W, H, 48, sat=1.08, con=1.06)
    if alpha is not None: im.putalpha(Image.fromarray((alpha * 255).astype("uint8")))
    im.save(f"grow/art/{kind}.webp", lossless=True, method=3)
    if kind == "dirt":                                              # the trodden yard under a building, one per plot size
        for n, w in SIZE.items():
            h = 84; y, x = np.mgrid[0:h, 0:w]; e = ((x - w / 2) / (w * .5)) ** 2 + ((y - h / 2) / (h * .5)) ** 2; q = im.crop((300, 200, 300 + w, 200 + h)).convert("RGB"); q.putalpha(Image.fromarray(((1 - e + (noise(w, h, 14) - .55) * .9 > 0) * 255).astype("uint8"))); q.save(f"grow/art/yard{n}.png")


def sprites():
    names = [n + l + b for n in KINDS for l in "135" for b in ("", "b")] + ["tree1", "tree2", "tree3", "pine", "bush", "fountain", "well", "stall", "lamp", "sign", "hay", "bridge", "bridgeD", "bridgeU", "garden", "gardenb"] + [f"cottage{i}{b}" for i in (1, 2, 3) for b in ("", "b")]; out = {}
    for f in names:
        n = f.replace("smithy", ""); sp, sh, ox, oy, b = piece(n); box = sp.getbbox(); sp.crop(box).save(f"grow/art/{f}.png", optimize=True); a = (sh * .74 * 255).astype("uint8"); im = np.zeros((*sh.shape, 4), "uint8"); im[..., :3] = (92, 77, 102); im[..., 3] = a // 12 * 12; im = Image.fromarray(im); sb = im.getchannel("A").getbbox(); im.crop(sb).save(f"grow/art/{f}-shadow.png", optimize=True)
        out[f] = {"at": [round(ox) + 1 - box[0], round(oy) + 1 - box[1]], "shade": [round(ox) - sb[0], round(oy) - sb[1]], "box": [round(v) for v in b]}
    return out


def ground_of(p):
    """The four corners of a plot's ground: the front edge first. Side "a" has its door to the lower left, "b" to the lower right."""
    m, n = FOOT[p["size"]]; m, n = (m, n) if p["side"] == "a" else (n, m); o = np.array([p["x"], p["y"] - 6.]) - U * m / 2 - B * n / 2; h = abs(U[1]) * m / 2 + abs(B[1]) * n / 2; o[1] -= h; return [o, o + U * m, o + U * m + B * n, o + B * n]


def find_plots(street, lane, water):
    """Looks for room along the streets: every door has a street before it, at most a few steps down a footpath; no street under a
    building or hidden behind it, dry ground, nothing too close. The best places near the square come first."""
    way = np.minimum(street, lane); at = lambda f, q: f[np.clip(np.round(q[..., 1]).astype(int), 0, H - 1), np.clip(np.round(q[..., 0]).astype(int), 0, W - 1)]; r = np.random.default_rng(7); found = []; grid01 = [(u, v) for u in (0, .25, .5, .75, 1) for v in (0, .33, .66, 1)]
    for s in SIZE:
        for side in "ab":
            n = 14000; x, y = r.uniform(140, W - 140, n), r.uniform(240, H - 50, n); c = np.array(ground_of({"size": s, "side": side, "x": 0, "y": 0})); xy = np.stack([x, y], -1); step = -B if side == "a" else U; door = (c[0] + c[1]) / 2 if side == "a" else (c[1] + c[2]) / 2
            walk = np.stack([at(way, xy + door + step * t) for t in np.arange(.3, 5.2, .3)], -1); hit = (walk < 0).argmax(-1); ok = (walk < 0).any(-1)
            for u, v in grid01: q = xy + c[0] + (c[1] - c[0]) * u + (c[3] - c[0]) * v; ok &= (at(way, q) > .25) & (at(water, q) > .9)
            for d in (-.36, 0, .36):
                for e in (105, 135): ok &= at(way, xy + (d * SIZE[s], -e)) > .1
            for k in np.nonzero(ok)[0]: a = xy[k] + door; far_ = .3 + .3 * hit[k]; found.append((reach(x[k], y[k]) + r.uniform(0, 60) + 14 * far_ - {"S": 0, "M": 30, "L": 55}[s], {"size": s, "side": side, "x": round(x[k]), "y": round(y[k]), "path": [[round(float(v)) for v in a - step * .4], [round(float(v)) for v in a + step * (far_ + .5)]]}))
    found.sort(key=lambda q: q[0]); out = []; box = lambda p: (p["x"] - SIZE[p["size"]] / 2, p["y"] - 150, p["x"] + SIZE[p["size"]] / 2, p["y"]); inside = lambda q, b: b[0] < q[0] < b[2] and b[1] + 40 < q[1] < b[3]
    hall = min((p for _, p in found if p["size"] == "M" and p["side"] == "a" and p["y"] < C[1] - 40), key=lambda p: reach(p["x"], p["y"])); hall["hall"] = True; hall["level"] = 1; out.append(hall)
    for _, p in found:
        if len(out) < 60 and all(apart(box(p), box(q), 5) and not any(inside(v, box(q)) for v in p["path"]) and not any(inside(v, box(p)) for v in q["path"]) for q in out): p["level"] = min(30, level(p["x"], p["y"])); out.append(p)
    return out


def plan(sp):
    street, lane, water = roads(); way = np.minimum(street, lane); at = lambda f, x, y: f[min(H - 1, max(0, round(y))), min(W - 1, max(0, round(x)))]; need = {}
    for n in KINDS:
        need[n] = {}; w = 0
        for side in ("", "b"): b = [sp[n + l + side]["box"] for l in "135"]; b = [f(q[i] for q in b) for i, f in enumerate((min, min, max, max))]; need[n]["b" if side else "a"] = b; w = max(w, b[2] - b[0])
        need[n]["size"] = next((s for s in "SML" if w <= SIZE[s]), None); assert need[n]["size"], (n, w)
    plots = find_plots(street, lane, water); zones = [(p["x"] - SIZE[p["size"]] / 2, p["y"] - 215, p["x"] + SIZE[p["size"]] / 2, p["y"]) for p in plots]; r = np.random.default_rng(5); box = lambda n, x, y: tuple(v + (x, y)[i % 2] for i, v in enumerate(sp[n]["box"]))
    fixed = [("fountain", *C, 8), ("stall", C[0] + 84, C[1] + 44, 10), ("stall", C[0] - 72, C[1] + 48, 13), ("sign", 1300, 1130, 2), ("well", 945, 1452, level(945, 1452, 1)), ("well", 1750, 472, level(1750, 472, 1)), ("tree1", 870, 702, level(870, 702)), ("tree2", 2400, 864, level(2400, 864))]
    for w, p in STREETS:                                            # a bridge wherever a street meets the river
        for (x0, y0), (x1, y1) in zip(p, p[1:]):
            t = np.linspace(0, 1, 200); x, y = x0 + (x1 - x0) * t, y0 + (y1 - y0) * t; d = x - river(y)
            if d[0] * d[-1] < 0: k = int(np.abs(d).argmin()); a = math.degrees(math.atan2(y1 - y0, x1 - x0)); fixed.append(("bridge" if abs(a) < 12 else "bridgeD" if a > 0 else "bridgeU", round(x[k]), round(y[k]) + 4, level(x[k], y[k])))
    lamps = []
    for w, p in STREETS:
        for (x0, y0), (x1, y1) in zip(p, p[1:]):
            n = math.hypot(x1 - x0, y1 - y0); q = ((x0 + x1) / 2 - (y1 - y0) / n * (w / 2 + .5) * PPM, (y0 + y1) / 2 + (x1 - x0) / n * (w / 2 + .5) * PPM * S)
            if at(street, *q) > .1 and at(water, *q) > 1: lamps.append(("lamp", round(q[0]), round(q[1]), level(*q, 4)))
    low = [(a, d - 128, c, d) for a, b, c, d in zones]; small = []; loose = {"hay": 0, "garden": 0}; taken = low + [box(n, x, y) for n, x, y, _ in fixed]      # a cottage may stand behind a plot, half hidden once a tall house is built there
    lamps = [q for q in lamps if all(apart(box(*q[:3]), t) for t in taken)]; fixed += lamps
    for i in range(40000):
        n = str(r.choice(["cottage1", "cottage2", "cottage3"] if i < 32000 else ["garden", "garden", "hay"])); kind = n; n += "b" if n != "hay" and r.random() < .5 else ""; x, y = r.uniform(120, W - 120), r.uniform(150, H - 40); b = box(n, x, y)
        if at(way, x, y) > (7 if i < 26000 else 11) or loose.get(kind, 0) >= 16 or not all(apart(b, t, 4) for t in taken): continue
        g = way[int(b[1] + (b[3] - b[1]) * .3):int(b[3]) + 4:4, int(b[0]):int(b[2]):4]; q = water[int(b[1]):int(b[3]) + 4:6, int(b[0]) - 6:int(b[2]) + 6:6]
        if g.size == 0 or g.min() < .15 or q.min() < .5: continue
        if kind in loose: loose[kind] += 1
        small.append((n, round(x), round(y), level(x, y, 1 + int(r.integers(0, 6))))); taken.append(b)
    trees, cell = [], {}; hard = [(z, p["level"]) for z, p in zip(zones, plots)] + [(box(n, x, y), l) for n, x, y, l in small + fixed]
    for i in range(34000):
        x, y = r.uniform(-20, W + 20), r.uniform(10, H + 60); isbig = r.random() < .84; n = str(r.choice(["tree1", "tree2", "tree3", "pine"], p=[.29, .34, .12, .25])) if isbig else "bush"
        if at(water, x, y) < .7: continue
        gx, gy = int(x // 40), int(y // 40); near = [t for a in (-1, 0, 1) for b in (-1, 0, 1) for t in cell.get((gx + a, gy + b), ())]
        if any(abs(x - u) < (29 if isbig and m != "bush" else 17) and abs(y - v) < (20 if isbig and m != "bush" else 11) for m, u, v in near): continue
        b = box(n, x, y); cut = [l for z, l in hard if not apart(b, z)]
        if at(way, x, y) < (1.2 if isbig else .7) or at(way, x, (b[1] + b[3]) / 2) < .3: cut.append(level(x, y))
        if r.random() < .72: cut.append(level(x, y, 1 + int(r.integers(0, 3))))
        cell.setdefault((gx, gy), []).append((n, x, y)); trees.append((n, round(x), round(y), min(cut, default=99)))
    return {"w": W, "h": H, "c": C, "r0": R0, "step": STEP, "sprites": sp, "need": need, "size": SIZE, "ground": [[[round(float(v)) for v in q] for q in ground_of(p)] for p in plots], "plots": plots, "things": [*fixed, *small], "trees": trees}


if __name__ == "__main__":
    sp = sprites(); d = plan(sp); paths = [p["path"] for p in d["plots"]]
    if sys.argv[1:] != ["plan"]:
        with ProcessPoolExecutor(3) as ex: [j.result() for j in [ex.submit(layer, k, paths) for k in ("grass", "dirt", "cobble")]]
    open("grow/town.js", "w").write("window.TOWN = " + json.dumps(d, separators=(",", ":")) + ";\n")
    import base64
    pics = {f: f"data:image/{f.split('.')[-1]};base64," + base64.b64encode(open("grow/art/" + f, "rb").read()).decode() for f in sorted(os.listdir("grow/art"))}; open("grow/art.js", "w").write("window.ART = " + json.dumps(pics, indent=0) + ";\n")      # one file for the page
    from collections import Counter
    print(len(d["plots"]), "plots", Counter(p["size"] + p["side"] for p in d["plots"]), {n: q["size"] for n, q in d["need"].items()}, "|", Counter(t[0] for t in d["things"]), "|", len(d["trees"]), "trees"); print("plots open by level", [sum(p["level"] <= l for p in d["plots"]) for l in range(1, 31)])
