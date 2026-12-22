"""python3 -I town.py sheet|town|check: puts the renders of town.sh together. sheet: every building at every level; town: the town
young, half grown and full grown, and the plan of its plots; check: no building may leave its plot or touch another, at any level."""
import json, math, os, sys
os.chdir(os.path.dirname(os.path.abspath(__file__))); sys.path.insert(0, "."); sys.dont_write_bytecode = True
import numpy as np
from PIL import Image, ImageDraw, ImageFont
from compose import finish, ground, load, noise, put, px, shrink, smoke
NAMES = ["hall", "weapons", "scouts", "infirmary", "tower"]


def sheet(names, out, scale=2):
    """Rows of buildings, level 1, 3 and 5, on plain grass."""
    rows = [[load(f"t-{n}{l}") for l in (1, 3, 5)] for n in names]; cw = [max(r[i][0].width for r in rows) + 6 for i in range(3)]; rh = [max(s.height for s, *_ in r) + 14 for r in rows]
    bg = np.zeros((sum(rh), sum(cw), 3)) + np.array([128., 118., 56.]); todo = []; y = 0
    for r, h in zip(rows, rh):
        x = 0; y += h
        for (sp, sh, j), w in zip(r, cw): px, py = x + 3 + j["ox"], y - 6 - (j["h"] - j["oy"]); ground(bg, sh, j, px, py, .5, 2.9, .9); todo.append((sp, j, px, py)); x += w
    c = finish(bg)
    for sp, j, x, y in todo: put(c, sp, j, x, y)
    c.convert("RGB").resize((c.width * scale, c.height * scale), Image.NEAREST).save(out)


# --- the town's plan ------------------------------------------------------------------------------------------
W, H, PPM = 960, 540, 18                                            # the picture, and how many of its pixels make a metre
A, E = math.radians(30), math.radians(45)
SPOTS = {"tower": (118, 264), "hall": (478, 208), "scouts": (764, 214), "infirmary": (112, 462), "": (330, 446), "weapons": (742, 456)}      # each building's origin
TITLES = {"tower": "Quiet tower", "hall": "Town hall", "scouts": "Scouts' lodge", "infirmary": "Infirmary", "": "Smithy", "weapons": "Weapon hall"}
SQUARE = (532, 332, 5.6)                                            # middle and radius in metres
STREETS = [(3.0, [(560, 570), (552, 500), (538, 430), (532, 332)]), (2.4, [(532, 332), (490, 280), (449, 226)]), (2.2, [(532, 332), (640, 306), (712, 262), (722, 226)]), (2.2, [(545, 455), (610, 492), (672, 492), (704, 466)])]
PATHS = [(1.7, [(532, 332), (400, 322), (260, 312), (150, 312), (112, 276)]), (1.7, [(548, 480), (440, 504), (320, 500), (270, 482), (290, 456)]), (1.6, [(300, 500), (190, 528), (80, 526), (36, 500), (52, 470)]), (1.5, [(722, 262), (850, 292), (980, 300)])]
PLACED = [("fountain", 532, 332), ("stall", 612, 372), ("stall", 455, 366), ("lamp", 492, 420), ("lamp", 596, 424), ("lamp", 584, 292), ("lamp", 420, 300), ("sign", 590, 512), ("lamp", 650, 470), ("lamp", 236, 304)]
POTS = {"hall1": (-1.5, 2.4, 5.4), "hall3": (-2.2, 2.9, 7.8), "hall5": (-3.2, 3.2, 8.7), "scouts5": (-3.4, 3.2, 8.3), "infirmary3": (.7, 2.6, 6.1), "infirmary5": (.7, 3.0, 8.0), "3": (.42, 2.25, 5.75), "5": (.62, 2.35, 7.95)}
_seen = {}


def piece(n):
    """A render at the town's size: its pixels, its shadow, where its origin is, and the box it fills around that."""
    if n not in _seen:
        j = json.load(open(f"out/t-{n}.json")); k = PPM / j["ppm"]; w, h = round(j["w"] * k), round(j["h"] * k); im = Image.open(f"out/t-{n}.png").convert("RGBA"); sp = px(im, w, h, 40, True, sat=1.1, con=1.12)
        b = shrink(im, w, h)[..., 3] / 255; a = shrink(Image.open(f"out/t-{n}-shadow.png").convert("RGBA"), w, h)[..., 3] / 255; sh = np.where(b > .47, .35, np.clip((a - .28) / .62, 0, 1)); ox, oy = j["ox"] * k, j["oy"] * k; y, x = np.nonzero(b > .47)
        _seen[n] = sp, sh, ox, oy, (x.min() - ox, y.min() - oy, x.max() + 1 - ox, y.max() + 1 - oy)
    return _seen[n]


def box(n, at): x, y = at; b = piece(n)[4]; return (x + b[0], y + b[1], x + b[2], y + b[3])


def plot(n):
    """The room one building needs at its largest: all its levels together."""
    b = [box(f"{n}{l}", SPOTS[n]) for l in (1, 3, 5)]; return tuple(f(q[i] for q in b) for i, f in enumerate((min, min, max, max)))


def apart(a, b, gap=0): return a[2] + gap <= b[0] or b[2] + gap <= a[0] or a[3] + gap <= b[1] or b[3] + gap <= a[1]


def far(line, xx, yy):
    """Distance in metres on the ground from every pixel to a bent line."""
    d = np.full(xx.shape, 1e9); s = math.sin(E); p = [np.array(q, float) for q in line]
    c = p
    for _ in range(2): c = [c[0]] + [q for a, b in zip(c, c[1:]) for q in (a * .75 + b * .25, a * .25 + b * .75)] + [c[-1]]
    for a, b in zip(c, c[1:]):
        ax, ay, bx, by = a[0], a[1] / s, b[0], b[1] / s; vx, vy = bx - ax, by - ay; t = np.clip(((xx - ax) * vx + (yy / s - ay) * vy) / max(1e-6, vx * vx + vy * vy), 0, 1); d = np.minimum(d, np.hypot(xx - ax - t * vx, yy / s - ay - t * vy))
    return d / PPM


def material(name, size, xx, yy):
    """A Poly Haven picture lying on the ground, seen by the town's camera."""
    u, v = xx / PPM, -yy / PPM / math.sin(E); gx, gy = u * math.cos(A) - v * math.sin(A), u * math.sin(A) + v * math.cos(A); im = Image.open(f"tex/ph/{name}-col.jpg").convert("RGB"); n = max(64, round(size * PPM * 1.15)); t = np.asarray(im.resize((n, n), Image.BOX)).astype(float)
    return t[(-gy / size * n).astype(int) % n, (gx / size * n).astype(int) % n]


def lay():
    """The empty ground: grass, paths, streets and the square. Also how much of it is paved or trodden."""
    yy, xx = np.mgrid[0:H, 0:W].astype(float); m = noise(W, H, 90); f = noise(W, H, 14)
    g = material("leafy_grass", 3.1, xx, yy); l = g.mean(-1, keepdims=True); g = l * .55 + g * .45; k = m[..., None]; g = g / g.mean() * ((1 - k) * np.array([88, 94, 42]) + k * np.array([152, 128, 54])); g *= (.84 + .32 * f[..., None])
    d = material("dirt_floor", 2.4, xx, yy); l = d.mean(-1, keepdims=True); d = l * .7 + d * .3; d = d / d.mean() * np.array([142, 116, 84]) * (.88 + .24 * f[..., None])
    c = material("cobblestone_floor_04", 2.6, xx, yy); c = (c.mean(-1, keepdims=True) * .7 + c * .3); c = ((c / c.mean()) ** 1.35) * np.array([138, 130, 120]) * (.9 + .2 * m[..., None])
    path = np.min([far(p, xx, yy) - w / 2 for w, p in PATHS], 0); street = np.min([far(p, xx, yy) - w / 2 for w, p in STREETS] + [np.hypot(xx - SQUARE[0], (yy - SQUARE[1]) / math.sin(E)) / PPM - SQUARE[2]], 0); rough = (f - .5) * 1.3
    a = np.clip((.25 - np.minimum(path, street - .55) + rough) * 2.2, 0, 1)[..., None]; b = np.clip((.05 - street + rough * .35) * 5, 0, 1)[..., None]; edge = np.clip(1 - np.abs(street + .02) * 3.2, 0, 1)[..., None] * .28
    return (g * (1 - a) + d * a) * (1 - b) + c * (1 - edge) * b, np.minimum(path, street)


def shade(bg, n, x, y, yard=True):
    """A building's trodden yard and its shadow on the ground."""
    _, sh, ox, oy, b = piece(n)
    if yard:
        yy, xx = np.mgrid[0:H, 0:W]; e = ((xx - x - (b[0] + b[2]) / 2) / ((b[2] - b[0]) * .56)) ** 2 + ((yy - y + 1.4 * PPM) / (3.1 * PPM)) ** 2; k = np.clip((1.1 - e + (noise(W, H, 16) - .5) * 1.1) * 1.8, 0, 1)[..., None] * .62; l = bg.mean(-1, keepdims=True); bg[:] = bg * (1 - k) + (l * .6 + 52) * np.array([1.26, 1.0, .70]) * k
    X, Y = round(x - ox), round(y - oy); x0, y0, x1, y1 = max(0, X), max(0, Y), min(W, X + sh.shape[1]), min(H, Y + sh.shape[0])
    s = np.zeros((H, W))
    if y1 > y0 and x1 > x0: s[y0:y1, x0:x1] = sh[y0 - Y:y1 - Y, x0 - X:x1 - X]
    return s


def paste(c, n, x, y): sp, _, ox, oy, _ = piece(n); X, Y = round(x - ox) - 1, round(y - oy) - 1; t = Image.new("RGBA", c.size); t.paste(sp, (X, Y)); c.alpha_composite(t)


def greenery(way):
    """Trees and bushes wherever there is room: never on a street, a plot or another tree; thick at the edges, thin in town."""
    r = np.random.default_rng(12); plots = [plot(n) for n in SPOTS] + [box(n, (x, y)) for n, x, y in PLACED]; out = []
    for i in range(2600):
        x, y = r.uniform(-10, W + 10), r.uniform(20, H + 45); edge = min(x, W - x, y * .8, (H - y) * 1.6 + 30) / 120; big = r.random() < .82
        if r.random() < min(.93, edge * .9): continue
        n = str(r.choice(["tree1", "tree2", "tree3", "pine"], p=[.32, .33, .13, .22])) if big else "bush"; b = box(n, (x, y)); yy, xx = min(H - 1, max(0, round(y))), min(W - 1, max(0, round(x)))
        if way[yy, xx] < (1.2 if big else .7) or not all(apart(b, p, 3) for p in plots): continue
        if any(abs(x - q) < (30 if big and m != "bush" else 17) and abs(y - w) < (20 if big and m != "bush" else 11) for m, q, w in out): continue
        out.append((n, x, y))
    return out


def town(levels, out, plan=False):
    bg, way = lay(); L = [(n + str(levels[n]), *p) for n, p in SPOTS.items() if levels.get(n)]; P = PLACED + greenery(way); s = np.zeros((H, W))
    for n, x, y in L: s = np.maximum(s, shade(bg, n, x, y))
    for n, x, y in P: s = np.maximum(s, shade(bg, n, x, y, False))
    k = (s * .74)[..., None]; bg = bg * (1 - k) + bg * np.array([.36, .30, .40]) * k; warm = np.array([1.10, 1.0, .84]); yy, xx = np.mgrid[0:H, 0:W]; bg *= warm * (1.06 - .22 * (((xx - W / 2) / W) ** 2 + ((yy - H / 2) / H) ** 2) * 2)[..., None]
    c = px(Image.fromarray(bg.clip(0, 255).astype("uint8")), W, H, 56, sat=1.08, con=1.06).convert("RGBA")
    for n, x, y in sorted(L + P, key=lambda q: q[2]):
        paste(c, n, x, y)
        if n in POTS: a, b, z = POTS[n]; c.alpha_composite(smoke(W, H, x + PPM * (a * math.cos(A) + b * math.sin(A)), y - PPM * (z * math.cos(E) + (-a * math.sin(A) + b * math.cos(A)) * math.sin(E)), PPM, 2.4))
    c = c.convert("RGB").resize((W * 2, H * 2), Image.NEAREST)
    if plan:
        c = Image.blend(c, Image.new("RGB", c.size, (24, 18, 14)), .35); d = ImageDraw.Draw(c); f = ImageFont.load_default(26)
        for n in SPOTS: b = [2 * v for v in plot(n)]; d.rectangle(b, outline=(255, 214, 110), width=3); d.text((b[0] + 8, b[1] + 6), TITLES[n], fill=(255, 236, 190), font=f, stroke_width=3, stroke_fill=(24, 18, 14))
    c.save(out)


def check():
    names, bad = list(SPOTS), []
    for n in names:
        b = plot(n); print(f"{TITLES[n]:14} plot {round(b[2] - b[0])} x {round(b[3] - b[1])} at {round(b[0])},{round(b[1])}")
        if b[0] < 0 or b[1] < 0 or b[2] > W or b[3] > H: bad.append(f"{TITLES[n]} leaves the picture")
    for i, a in enumerate(names):
        for b in names[i + 1:]:
            if not apart(plot(a), plot(b)): bad.append(f"{TITLES[a]} touches {TITLES[b]}")
        for n, x, y in PLACED:
            if not apart(plot(a), box(n, (x, y))): bad.append(f"{TITLES[a]} touches the {n} at {x},{y}")
    print("\n".join(bad) or "every building fits its plot at levels 1, 3 and 5, and no plot touches another"); return bad


STAGES = {"young": dict.fromkeys(SPOTS, 1), "half": {"hall": 3, "": 3, "weapons": 1, "scouts": 3, "infirmary": 1, "tower": 3}, "grown": dict.fromkeys(SPOTS, 5)}
if __name__ == "__main__":
    if sys.argv[1] == "sheet":
        for n in NAMES: sheet([n], f"out/sheet-{n}.png")
    elif sys.argv[1] == "check": sys.exit(bool(check()))
    else:
        for n in sys.argv[2:] or [*STAGES, "plan"]: town(STAGES.get(n, STAGES["grown"]), f"out/town-{n}.png", n == "plan")
