"""The other five buildings, one recipe per level: town hall, weapon hall, scouts' lodge, infirmary, quiet tower.
Front is -y; the camera stands front right, so only the front (-y) and right (+x) sides are ever seen."""
import math
from mathutils import Vector as V
from kit import Kit, OAK, DARK, GREY

CLAY, SHAKE, SLATE, REED = "clay_roof_tiles_03", "roof_slates_02", "roof_slates_03", "reed_roof_04"
GREYSTONE = "castle_wall_slates"; WHITE = (1, .97, .90); BLUE, RED, GREEN, GOLD = (.16, .32, .62), (.52, .13, .11), (.20, .42, .24), (.95, .70, .28)
FRONT, SIDE = ((1, 0, 0), (0, -1, 0)), ((0, 1, 0), (1, 0, 0)); UP = V((0, 0, 1))


# --- walls and roofs ------------------------------------------------------------------------------------------
def core(k, x0, x1, y0, y1, z0, z1): k.block((x0 + .35, y0 + .35, z0), (x1 - .35, y1, z1), "wood", (.12, .09, .07))


def stone(k, x0, x1, y0, y1, z0, z1, front=(), side=()):
    k.stonewall((x0, y0), (x1, y0), z0, z1, (0, -1), list(front)); k.stonewall((x1, y0), (x1, y1), z0, z1, (1, 0), list(side)); core(k, x0, x1, y0, y1, z0, z1)


def timber(k, x0, x1, y0, y1, z0, z1, n=4, m=3):
    for a, b, o, c in (((x0, y0), (x1, y0), (0, -1), n), ((x1, y0), (x1, y1), (1, 0), m)):
        L = (V(b) - V(a)).length; p = [.08 + (L - .16) * i / (c - 1) for i in range(c)]; k.frame(a, b, z0, z1, o, p, [(p[0] + .08, p[1] - .1, 1), (p[-1] - .08, p[-2] + .1, 1)])
    core(k, x0, x1, y0, y1, z0, z1)


def white(k, x0, x1, y0, y1, z1):
    """Whitewashed walls on a low stone foot."""
    stone(k, x0 - .04, x1 + .04, y0 - .04, y1, 0, .45); core(k, x0, x1, y0, y1, 0, z1)
    k.poly([(x0, y0, .4), (x1, y0, .4), (x1, y0, z1), (x0, y0, z1)], "plaster", WHITE); k.poly([(x1, y0, .4), (x1, y1, .4), (x1, y1, z1), (x1, y0, z1)], "plaster", WHITE)


def logs(k, x0, x1, y0, y1, z1, col=(.62, .44, .29)):
    z, i = .13, 0; core(k, x0, x1, y0, y1, 0, z1)
    while z < z1 + .05: e = .28 if i % 2 else .12; f = .4 - e; k.beam((x0 - e, y0, z), (x1 + e, y0, z), .25, .25, col, .012); k.beam((x1, y0 - f, z + .02), (x1, y1, z + .02), .25, .25, col, .012); z += .235; i += 1


def fill(k, a, b, z, top, out, kind, col=OAK):
    """The triangle under a gable, from a to b."""
    L = (V(b) - V(a)).length; f = lambda x: z + (top - z) * (1 - abs(x - L / 2) / (L / 2)); m = (V(a) + V(b)) / 2; o = V((*out, 0)) * .04
    if kind == "boards": k.boardwall(a, b, z, f, out, col, .23); return
    k.poly([(*a, z), (*b, z), (*m, top)], "plaster", WHITE if kind == "white" else (.97, .88, .72))
    if kind == "timber":
        h = z + (top - z) * .45; q = lambda x, zz: V((*V(a).lerp(V(b), x), zz)) + o; k.beam(q(.5, z), q(.5, top - .1), .17, .13, DARK, .02, up=(*out, 0)); k.beam(q(.24, h), q(.76, h), .15, .12, DARK, .02, up=(*out, 0))
        for s in (.22, .78): k.beam(q(s, z), q(.5 + (s - .5) * .15, h), .13, .1, DARK, .02, up=(*out, 0))


def ridge_y(k, x0, x1, y0, y1, z, top, kind="boards", col=OAK, o=.42, sag=.12):
    """A roof with its gable to the front."""
    m = (x0 + x1) / 2; dz = o * (top - z) / (m - x0); fill(k, (x0, y0), (x1, y0), z, top, (0, -1), kind, col)
    P = k.roof((x1 + o, y0 - .4, z - dz + .19), (x1 + o, y1 + .3, z - dz + .19), (m, y0 - .4, top + .17), (m, y1 + .3, top + .17), sag)
    k.roof((x0 - o, y1 + .3, z - dz + .19), (x0 - o, y0 - .4, z - dz + .19), (m, y1 + .3, top + .17), (m, y0 - .4, top + .17), sag); k.ridge(P, DARK, 10)
    for s, x in ((-1, x0), (1, x1)): k.beam((x + s * o, y0 - .42, z - dz + .04), (m - s * .03, y0 - .42, top + .06), .24, .07, DARK, .02, up=(0, -1, 0))


def ridge_x(k, x0, x1, y0, y1, z, top, kind="boards", col=OAK, o=.42, sag=.14):
    """A roof with its gable to the right."""
    m = (y0 + y1) / 2; dz = o * (top - z) / (m - y0); fill(k, (x1, y0), (x1, y1), z, top, (1, 0), kind, col)
    P = k.roof((x0 - .4, y0 - o, z - dz + .19), (x1 + .4, y0 - o, z - dz + .19), (x0 - .4, m, top + .17), (x1 + .4, m, top + .17), sag)
    k.roof((x1 + .4, y1 + o, z - dz + .19), (x0 - .4, y1 + o, z - dz + .19), (x1 + .4, m, top + .17), (x0 - .4, m, top + .17), sag); k.ridge(P, DARK, 11)
    for s, y in ((-1, y0), (1, y1)): k.beam((x1 + .42, y + s * o, z - dz + .04), (x1 + .42, m - s * .03, top + .06), .24, .07, DARK, .02, up=(1, 0, 0))


def spire(k, x, y, r, z, top, o=.25):
    """A four-sided pointed roof."""
    r += o; c = [(x - r, y - r), (x + r, y - r), (x + r, y + r), (x - r, y + r)]; t = .05; d = [(x - t, y - t), (x + t, y - t), (x + t, y + t), (x - t, y + t)]
    for i in range(4): j = (i + 1) % 4; k.roof((*c[i], z), (*c[j], z), (*d[i], top), (*d[j], top), .02)
    for i in range(4): k.beam((*c[i], z + .06), (*d[i], top + .06), .12, .09, (.40, .36, .36), 0, seg=2)
    finial(k, x, y, top)


def finial(k, x, y, z, s=1.): k.lathe((x, y, z - .1), [(.05 * s, 0), (.04 * s, .3 * s), (.13 * s, .42 * s), (.13 * s, .52 * s), (.03 * s, .64 * s), (0, .95 * s)], "gold", GOLD, 8, False)


def around(x, y, r, deg): a = math.radians(deg); return (x + r * math.cos(a), y + r * math.sin(a)), (-math.sin(a), math.cos(a), 0), (math.cos(a), math.sin(a), 0)


def round_wall(k, x, y, r, z0, z1, holes=(), top=None):
    """holes: (angle, half width, bottom, top); -90 looks at -y, 0 at +x. top: the radius up there, for a wall that narrows."""
    e = r if top is None else top
    A, B = math.radians(-175), math.radians(55); at = lambda u: A + (B - A) * u; L = r * (B - A); d = lambda u: V((math.cos(at(u)), math.sin(at(u)), 0))
    hs = [((math.radians(a) - A) * r - w, (math.radians(a) - A) * r + w, lo - z0, hi - z0) for a, w, lo, hi in holes]
    k.sheet(lambda u, v: V((x, y, z0 + (z1 - z0) * v)) + d(u) * (r + (e - r) * v), d, L, z1 - z0, k.wall, holes=hs); k.lathe((x, y, z0), [(r - .3, 0), (e - .3, z1 - z0), (0, z1 - z0)], "wood", (.12, .09, .07), 20, False)


def band(k, x, y, r, z, w=.2, h=.16, col=(.74, .70, .64), mat="stone", n=22, gap=0):
    """gap: degrees left open around the door at -90."""
    for i in range(n):
        if abs((i + .5) * 360 / n - 270) < gap: continue
        a, b = around(x, y, r, i * 360 / n)[0], around(x, y, r, (i + 1) * 360 / n)[0]; k.beam((*a, z + k.j(.012)), (*b, z + k.j(.012)), w, h, col, .004, mat=mat, seg=1)


def cone(k, x, y, r, z, top, flare=.35):
    """A round pointed roof in rings, a little wider at its foot."""
    n = 4; R = lambda v: r * (1 - v) + flare * (1 - v) ** 4 + .03
    for i in range(n):
        v0, v1 = i / n, (i + 1) / n; slope = math.atan2(R(v0) - R(v1), (top - z) / n); L = math.tau * (R(v0) + R(v1)) / 2; d = lambda u: V((math.cos(u * math.tau) * math.cos(slope), math.sin(u * math.tau) * math.cos(slope), math.sin(slope)))
        k.sheet(lambda u, v, a=v0, b=v1: V((x + R(a + (b - a) * v) * math.cos(u * math.tau), y + R(a + (b - a) * v) * math.sin(u * math.tau), z + (top - z) * (a + (b - a) * v))), d, L, math.hypot((top - z) / n, R(v0) - R(v1)), k.skin, lip=.1 if i == 0 else 0)
    k.lathe((x, y, z), [(max(.01, R(i / 8) - .16), (top - z) * i / 8) for i in range(9)], "wood", (.12, .09, .07), 20, False); finial(k, x, y, top, 1.2)


# --- things ---------------------------------------------------------------------------------------------------
def disc(k, c, r, out, col, mat="cloth", n=14):
    c, o = V(c), V(out).normalized(); s = UP.cross(o).normalized(); t = o.cross(s); k.poly([c + s * r * math.cos(i * math.tau / n) + t * r * math.sin(i * math.tau / n) for i in range(n)], mat, col)


def banner(k, c, right, out, w, h, col, mark=GOLD):
    """Cloth hanging from a rod, c the middle of the rod."""
    c, r, o = V(c), V(right), V(out); k.beam(c - r * (w / 2 + .1), c + r * (w / 2 + .1), .06, .06, DARK, 0, seg=1); n = 6; vs = []
    for i in range(n + 1):
        z = h * i / n; tip = .16 * w if i == n else 0
        for x in (-1, 0, 1): vs.append(c + r * x * w / 2 - UP * (z + (tip if x else -tip)) + o * (.05 + .05 * math.sin(i * 1.3 + x)))
    k.mesh("cloth", vs, [[i * 3 + q, i * 3 + q + 1, i * 3 + q + 4, i * 3 + q + 3] for i in range(n) for q in (0, 1)], [[(0, 0), (1, 0), (1, 1), (0, 1)]] * (n * 2), col); disc(k, c - UP * h * .42 + o * .14, w * .26, out, mark)


def flag(k, x, y, z, h, col):
    k.beam((x, y, z), (x, y, z + h), .07, .07, OAK, .005); n = 6; vs = [(x + .05 + 1.0 * i / n, y - .1 * math.sin(i * 1.2), z + h - .06 - q * (.62 - .3 * i / n) - .04 * i) for i in range(n + 1) for q in (0, 1)]
    k.mesh("cloth", vs, [[i * 2, i * 2 + 2, i * 2 + 3, i * 2 + 1] for i in range(n)], [[(0, 0), (1, 0), (1, 1), (0, 1)]] * n, col)


def shield(k, c, out, r, col, rim=(.62, .60, .60)):
    c, o = V(c), V(out); disc(k, c + o * .05, r, out, rim, "iron"); disc(k, c + o * .07, r * .84, out, col); disc(k, c + o * .09, r * .28, out, GOLD, "gold")


def dummy(k, x, y):
    k.beam((x, y, 0), (x + k.j(.05), y, 1.75), .12, .12, OAK, .01); k.beam((x - .55, y, 1.28 + k.j(.05)), (x + .55, y, 1.28), .1, .1, OAK, .01)
    k.lathe((x, y, .68), [(.17, 0), (.27, .2), (.28, .5), (.18, .74)], "cloth", (.78, .62, .34), 10); k.lathe((x, y, 1.46), [(.08, 0), (.17, .1), (.17, .26), (0, .36)], "cloth", (.80, .68, .46), 10); k.lathe((x, y, .98), [(.295, -.04), (.295, .04)], "cloth", (.45, .20, .14), 10, False)


def target(k, x, y, out=(.35, -1, .25)):
    o = V(out).normalized(); c = V((x, y, 1.05))
    for s in (-1, 1): k.beam((x + s * .4, y + .1, 0), (x + s * .08, y + .3, 1.75), .08, .08, OAK, .005)
    k.beam((x, y + .75, 0), (x, y + .12, 1.7), .08, .08, OAK, .005)
    for r, col, d in ((.6, (.80, .66, .38), 0), (.48, (.90, .86, .78), .03), (.33, RED, .05), (.17, (.94, .86, .6), .07)): disc(k, c + o * d, r, o, col, n=18)


def fence(k, *pts):
    for a, b in zip(pts, pts[1:]):
        a, b = V((*a, 0)), V((*b, 0)); n = max(1, round((b - a).length / 1.1))
        for i in range(n + 1): p = a.lerp(b, i / n); k.beam(p, p + UP * (.85 + k.j(.06)), .12, .12, OAK, .01, seg=1)
        for z in (.38, .7): k.beam(a + UP * (z + k.j(.04)), b + UP * (z + k.j(.04)), .09, .06, OAK, .015)


def bed(k, x0, x1, y0, y1):
    """A herb bed: a board frame, dark soil, rows of plants."""
    k.block((x0, y0, 0), (x1, y1, .16), "cloth", (.24, .16, .11))
    for a, b in (((x0, y0), (x1, y0)), ((x1, y0), (x1, y1)), ((x0, y0), (x0, y1)), ((x0, y1), (x1, y1))): k.beam((*a, .12), (*b, .12), .08, .24, OAK, .006, seg=1)
    n = max(1, round((x1 - x0) / .42)); greens = [(.30, .50, .20), (.42, .58, .24), (.24, .42, .26)]
    for i in range(n):
        x = x0 + (i + .5) * (x1 - x0) / n; g = greens[i % 3]; bloom = [(.86, .80, .92), (.92, .80, .30), (.80, .30, .28)][i % 3]; y = y0 + .15
        while y < y1 - .08:
            for _ in range(6): k.beam((x, y, .14), (x + k.j(.17), y + k.j(.14), .3 + k.r.random() * .26), .09, .05, g, 0, mat="cloth", seg=1, taper=.4)
            if k.r.random() < .7: k.beam((x + k.j(.1), y, .42), (x + k.j(.1), y, .56), .09, .09, bloom, 0, mat="cloth", seg=1)
            y += .27


def antlers(k, x, y, z, s=1.):
    c = (.90, .84, .70); k.beam((x, y, z - .14 * s), (x, y - .04, z + .14 * s), .2 * s, .12, DARK, 0)
    for d in (-1, 1):
        p = [V((x + d * a * s, y - .1 - .05 * i, z + b * s)) for i, (a, b) in enumerate(((.05, .1), (.35, .25), (.62, .55), (.68, .95)))]
        for a, b in zip(p, p[1:]): k.beam(a, b, .09 * s, .08, c, 0, mat="cloth", seg=1)
        for a, t in ((p[1], (.02, .42)), (p[2], (-.16, .42)), (p[2], (.25, .22))): k.beam(a, a + V((d * t[0] * s, -.03, t[1] * s)), .075 * s, .06, c, 0, mat="cloth", seg=1, taper=.5)


def lookout(k, x, y, z, w=1.7, roof=True, rag=GREEN):
    """A platform on four legs with a ladder up its front."""
    h = w / 2
    for a in (-1, 1):
        for b in (-1, 1): k.beam((x + a * (h + .22), y + b * (h + .22), 0), (x + a * h, y + b * h, z + (2.05 if roof else 1.)), .18, .18, OAK, .02)
    for q in (z * .12, z * .55):
        k.beam((x - h - .15, y - h - .16, q), (x + h + .1, y - h - .1, q + z * .38), .1, .1, OAK, .015); k.beam((x + h + .16, y - h - .1, q + z * .38), (x + h + .16, y + h + .1, q), .1, .1, OAK, .015)
    n = 8
    for i in range(n): k.beam((x - h - .3 + (w + .6) * (i + .5) / n, y - h - .3, z), (x - h - .3 + (w + .6) * (i + .5) / n, y + h + .3, z), (w + .6) / n - .015, .09, OAK, .006, seg=1)
    for q in (.5, .95): k.beam((x - h - .1, y - h - .08, z + q), (x + h + .1, y - h - .08, z + q), .1, .08, OAK, .01); k.beam((x + h + .08, y - h - .1, z + q), (x + h + .08, y + h + .1, z + q), .1, .08, OAK, .01)
    for s in (-.2, .2): k.beam((x - .35 + s, y - h - 1.0, 0), (x - .35 + s, y - h - .3, z + .55), .08, .08, OAK, .01)
    for i in range(1, int(z / .3) + 1): t = i * .3 / (z + .55); k.beam((x - .57, y - h - 1.0 + .7 * t - .04, i * .3), (x - .13, y - h - 1.0 + .7 * t - .04, i * .3), .07, .06, OAK, 0, seg=1)
    if roof: spire(k, x, y, h, z + 2.0, z + 3.3, .35)


def bell(k, x, y, z): k.lathe((x, y, z), [(.34, 0), (.30, .08), (.22, .3), (.17, .46), (0, .52)], "gold", (.86, .62, .26), 12, False)


def steps(k, x, y, w=1.4, n=2):
    for i in range(n): k.stone((x, y - .02 - .0, .07 + i * .13), *FRONT, w - i * .2, .15, .3 + .3 * (n - i))


# --- the town hall --------------------------------------------------------------------------------------------
def hall1():
    k = Kit(101, SHAKE); x0, x1, D, H = -2.4, 2.1, 3.4, 2.4; stone(k, x0 - .05, x1 + .05, -.05, D, 0, .5); timber(k, x0, x1, 0, D, .5, H, 5, 3); ridge_x(k, x0, x1, 0, D, H, 4.5, "timber")
    k.door((-.15, -.2, .02), *FRONT); steps(k, -.15, -.25, 1.4, 1); k.window((-1.5, -.1, 1.5), *FRONT, .6, .7, shutters=False, lit=True); k.window((1.2, -.1, 1.5), *FRONT, .6, .7, shutters=False, lit=True); k.window((x1 + .1, 1.1, 1.5), *SIDE, .55, .7, shutters=False)
    k.chimney(-1.5, 2.4, 0, 5.0, .85, .8, .74, 3.); flag(k, 2.75, -.9, 0, 3.4, BLUE); k.barrel(-2.1, -.55, .9); k.barrel(-1.55, -.5, .75); k.warp((.012, 0)); return k


def hall3():
    k = Kit(103, CLAY); x0, x1, D, H, F, T = -3.2, 2.6, 3.9, 2.4, 4.4, 6.7; stone(k, x0, x1, 0, D, 0, H, [(2.3, 3.3, 0, 2.0), (.75, 1.45, 1., 1.8), (4.3, 5.0, 1., 1.8)], [(1.5, 2.2, 1., 1.8)])
    k.door((x0 + 2.8, 0, 0), *FRONT, col=(.24, .34, .50)); steps(k, x0 + 2.8, 0); k.window((x0 + 1.1, 0, 1.4), *FRONT, .62, .75, shutters=False, lit=True); k.window((x0 + 4.65, 0, 1.4), *FRONT, .62, .75, shutters=False, lit=True); k.window((x1, 1.85, 1.4), *SIDE, .62, .75, shutters=False)
    timber(k, x0 - .12, x1 + .12, -.3, D, H + .1, F, 5, 3); ridge_x(k, x0 - .12, x1 + .12, -.3, D, F, T, "timber")
    for i in range(9): x = x0 + .1 + i * (x1 - x0 - .2) / 8; k.beam((x, -.4, H + .05), (x, .4, H + .05), .15, .17, DARK, .008)
    for x in (-2.25, 1.65): k.window((x, -.4, 3.5), *FRONT, .7, .85, shutters=False, lit=True)
    k.window((x1 + .22, 1.8, 3.5), *SIDE, .6, .8, shutters=False, lit=True)
    for x in (-1.25, .65): banner(k, (x, -.5, 4.15), *FRONT, .6, 1.55, BLUE)
    turret(k, -.3, 1.8, T - .5, .62, 1.5, 1.7); k.chimney(-2.2, 2.9, 0, 7.4, .95, .85, .74, 4.6); flag(k, 3.4, -.7, 0, 3.8, BLUE); k.warp((.008, 0)); return k


def turret(k, x, y, z, r, h, up):
    """A little open bell house on a ridge."""
    k.block((x - r, y - r, z - .4), (x + r, y + r, z + .6), "wood", (.40, .28, .20)); bell(k, x, y, z + .85)
    for a in (-1, 1):
        for b in (-1, 1): k.beam((x + a * (r - .08), y + b * (r - .08), z + .5), (x + a * (r - .08), y + b * (r - .08), z + h + .1), .15, .15, DARK, .005)
    for q in (z + .62, z + h): k.beam((x - r - .06, y - r, q), (x + r + .06, y - r, q), .13, .13, DARK, 0); k.beam((x + r, y - r - .06, q), (x + r, y + r + .06, q), .13, .13, DARK, 0)
    spire(k, x, y, r, z + h, z + h + up, .22)


def hall5():
    k = Kit(105, SLATE); k.dye = (.72, .86, 1.12); x0, x1, D, H, F, T = -4.4, 1.8, 4.3, 2.6, 4.9, 7.5
    stone(k, x0, x1, 0, D, 0, H, [(2.55, 3.65, 0, 2.15), (.75, 1.5, 1., 1.95), (4.6, 5.35, 1., 1.95)]); k.door((x0 + 3.1, 0, 0), *FRONT, 1.1, 2.1, col=(.24, .34, .52)); steps(k, x0 + 3.1, 0, 1.9, 3)
    for x in (1.12, 4.97): k.window((x0 + x, 0, 1.47), *FRONT, .68, .9, shutters=False, lit=True)
    timber(k, x0 - .12, x1, -.3, D, H + .1, F, 6, 3); ridge_x(k, x0 - .12, x1, -.3, D, F, T, "timber")
    for i in range(10): x = x0 + .1 + i * (x1 - x0 - .2) / 9; k.beam((x, -.4, H + .05), (x, .4, H + .05), .15, .17, DARK, .008)
    a, b = x0 + 2.0, x0 + 4.2; timber(k, a, b, -.95, .4, H + .15, F + .1, 3, 2); ridge_y(k, a, b, -.95, 1.6, F + .1, 6.8, "timber", o=.3, sag=.03)      # the bay over the door
    for x in (a + .1, b - .1): k.beam((x, -.9, 0), (x, -.9, H + .2), .2, .2, DARK, .01)
    k.window(((a + b) / 2, -1.07, 3.8), *FRONT, .95, 1.05, shutters=False, lit=True)
    for x in (x0 + 1.0, x0 + 5.2): k.window((x, -.4, 3.85), *FRONT, .7, .9, shutters=False, lit=True)
    X, Y, r = 2.9, 1.2, 1.15; stone(k, X - r, X + r, Y - r - .35, Y + r - .35, 0, 7.0, [(.8, 1.5, 3.6, 4.6)], [(.8, 1.5, 1.2, 2.1), (.8, 1.5, 4.9, 5.8)]); y = Y - .35      # the bell tower
    k.window((X, y - r, 4.1), *FRONT, .55, .9, shutters=False, lit=True); k.window((X + r, y, 1.65), *SIDE, .55, .8, shutters=False); k.window((X + r, y, 5.35), *SIDE, .55, .8, shutters=False, lit=True)
    k.block((X - r - .12, y - r - .12, 6.95), (X + r + .12, y + r + .12, 7.2), "stone", (.78, .72, .64)); bell(k, X, y, 7.75)
    for s in (-1, 1):
        for t in (-1, 1): k.beam((X + s * (r - .12), y + t * (r - .12), 7.1), (X + s * (r - .12), y + t * (r - .12), 8.75), .26, .26, (.80, .74, .66), .005, mat="stone")
    for q in (7.65, 8.7): k.beam((X - r - .1, y - r + .1, q), (X + r + .1, y - r + .1, q), .15, .15, DARK, 0); k.beam((X + r - .1, y - r - .1, q), (X + r - .1, y + r + .1, q), .15, .15, DARK, 0)
    spire(k, X, y, r, 8.75, 12.0, .3); banner(k, (X, y - r - .12, 6.6), *FRONT, .9, 1.9, BLUE); banner(k, (X + r + .12, y, 4.6), *SIDE, .8, 1.7, BLUE)
    for x in (x0 + .35, x0 + 1.72): banner(k, (x, -.48, 4.65), *FRONT, .42, 1.4, BLUE)
    k.chimney(-3.2, 3.2, 0, 8.3, 1., .9, .74, 5.2); k.lantern(x0 + 2.4, -.2, 2.0); k.warp((.005, 0)); return k


# --- the weapon hall ------------------------------------------------------------------------------------------
UMBER = (.46, .32, .24)


def weapons1():
    k = Kit(201, SHAKE, GREYSTONE); k.dye = (.72, .62, .60); x0, x1, D, H = -2.6, 1.2, 3.2, 2.2; core(k, x0, x1, 0, D, 0, H); k.boardwall((x0, 0), (x1, 0), 0, H, (0, -1), UMBER, .24); k.boardwall((x1, 0), (x1, D), 0, H, (1, 0), UMBER, .24)
    ridge_y(k, x0, x1, 0, D, H, 4.1, "boards", UMBER); k.door((-.7, -.2, 0), *FRONT, 1.1, 1.9, col=(.40, .24, .16)); shield(k, (-.7, -.14, 2.85), (0, -1, 0), .42, RED); dummy(k, 2.4, -.7); fence(k, (1.6, .7), (3.6, .7), (3.6, -1.6)); k.barrel(-2.2, -.5, .85); k.warp((.02, 0)); return k


def weapons3():
    k = Kit(203, SHAKE, GREYSTONE); k.dye = (.66, .54, .52); x0, x1, D, H, F = -3.6, 1.0, 4.0, 1.5, 3.2; stone(k, x0, x1, 0, D, 0, H, [(1.7, 2.9, 0, H + .1)]); core(k, x0, x1, 0, D, H, F)
    for a, b, o in (((x0, 0), (x0 + 1.7, 0), (0, -1)), ((x0 + 2.9, 0), (x1, 0), (0, -1)), ((x1, 0), (x1, D), (1, 0))): k.boardwall(a, b, H, F, o, UMBER, .24)
    k.boardwall((x0 + 1.7, 0), (x0 + 2.9, 0), 2.1, F, (0, -1), UMBER, .24); k.beam((x0 - .1, -.05, H), (x0 + 1.7, -.05, H), .18, .2, DARK, .01); k.beam((x0 + 2.9, -.05, H), (x1 + .1, -.05, H), .18, .2, DARK, .01); k.beam((x1 + .05, -.1, H), (x1 + .05, D, H), .18, .2, DARK, .01); k.beam((x0 - .1, -.05, F), (x1 + .1, -.05, F), .2, .2, DARK, .02)
    ridge_y(k, x0, x1, 0, D, F, 5.7, "boards", UMBER); k.door((x0 + 2.3, -.08, 0), *FRONT, 1.15, 2.05, col=(.42, .22, .16)); steps(k, x0 + 2.3, -.05, 1.6, 1)
    for x, z, r, c in ((-1.3, 4.35, .5, RED), (-2.2, 3.75, .33, BLUE), (-.4, 3.75, .33, GREEN)): shield(k, (x, -.12, z), (0, -1, 0), r, c)
    for x in (x0 + .85, x1 - .85): banner(k, (x, -.18, 2.95), *FRONT, .6, 1.3, RED)
    k.window((x1 + .05, 2.0, 2.4), *SIDE, .7, .6, shutters=False, lit=True); fence(k, (1.5, 2.6), (4.9, 2.6), (4.9, -1.3)); dummy(k, 2.3, .4); dummy(k, 2.7, -1.2); target(k, 4.0, 1.4); k.barrel(-3.3, -.5, .9); k.warp((.01, 0)); return k


def weapons5():
    k = Kit(205, CLAY, GREYSTONE); k.dye = (.62, .50, .52); x0, x1, D, H, T = -4.4, 1.0, 4.8, 3.6, 6.9; stone(k, x0, x1, 0, D, 0, H, [(2.0, 3.4, 0, 2.5)], [(1.0, 1.7, 1.7, 2.7), (3.0, 3.7, 1.7, 2.7)])
    k.door((x0 + 2.7, 0, 0), *FRONT, 1.35, 2.4, col=(.44, .20, .15)); steps(k, x0 + 2.7, 0, 2.1, 2); timber(k, x0 - .1, x1 + .1, -.25, D, H + .1, H + 1.3, 6, 4); ridge_y(k, x0 - .1, x1 + .1, -.25, D, H + 1.3, T + .9, "timber")
    for y in (1.35, 3.35): k.window((x1, y, 2.2), *SIDE, .62, .9, shutters=False, lit=True)
    for x in (x0 + .05, x0 + 1.55, x1 - 1.5, x1 - .05): k.block((x - .24, -.5, 0), (x + .24, .1, 1.9), "stone", (.66, .64, .62)); k.beam((x, -.5, 1.9), (x, .05, 2.8), .48, .2, (.70, .68, .66), 0, mat="stone", seg=1)
    for y in (.3, 2.35, 4.4): k.block((x1 - .1, y - .24, 0), (x1 + .5, y + .24, 1.9), "stone", (.66, .64, .62)); k.beam((x1 + .5, y, 1.9), (x1 - .05, y, 2.8), .48, .2, (.70, .68, .66), 0, mat="stone", seg=1)
    for x in (x0 + .8, x1 - .8): banner(k, (x, -.2, 3.4), *FRONT, .75, 1.9, RED)
    m = (x0 + x1) / 2; shield(k, (m, -.42, 5.85), (0, -1, 0), .62, RED)
    for x, c in ((-1.75, BLUE), (-.95, GREEN), (.95, GREEN), (1.75, BLUE)): shield(k, (m + x, -.42, 4.25), (0, -1, 0), .36, c)
    fence(k, (1.8, 3.2), (6.0, 3.2), (6.0, -1.5)); dummy(k, 2.7, .9); dummy(k, 3.1, -.9); dummy(k, 4.3, -.3); target(k, 4.0, 2.2); target(k, 5.2, 1.6); flag(k, 1.6, -1.2, 0, 4.2, RED); k.lantern(m - .95, -.2, 2.3); k.lantern(m + .95, -.2, 2.3); k.warp((.005, 0)); return k


# --- the scouts' lodge ----------------------------------------------------------------------------------------
def scouts1():
    k = Kit(301, REED); k.dye = (.80, .92, .70); x0, x1, D, H = -2.2, 1.2, 3.0, 2.0; logs(k, x0, x1, 0, D, H); ridge_y(k, x0, x1, 0, D, H, 3.9, "boards"); k.door((-.5, -.24, 0), *FRONT, .9, 1.75, col=(.36, .42, .26)); antlers(k, -.5, -.42, 2.12, .7)
    k.logs(1.6, .8, 4); flag(k, 2.4, -.6, 0, 3.0, GREEN); k.barrel(-1.9, -.6, .8); k.warp((.02, 0)); return k


def scouts3():
    k = Kit(303, SHAKE); k.dye = (.74, .92, .66); x0, x1, D, H = -3.4, .8, 3.7, 2.5; logs(k, x0, x1, 0, D, H); ridge_y(k, x0, x1, 0, D, H, 4.9, "boards"); m = (x0 + x1) / 2
    k.door((m, -.26, 0), *FRONT, 1., 1.95, col=(.34, .42, .26)); steps(k, m, -.2, 1.5, 1); antlers(k, m, -.45, 2.45, .95); k.window((x0 + .8, -.2, 1.45), *FRONT, .55, .65, lit=True, shutters=False); k.window((x1 - .8, -.2, 1.45), *FRONT, .55, .65, lit=True, shutters=False); k.window((x1 + .2, 1.7, 1.45), *SIDE, .6, .65, shutters=False)
    lookout(k, 2.9, 1.3, 3.4); flag(k, 2.05, 2.2, 5.3, 1.9, GREEN); k.logs(1.2, 2.2, 5); k.barrel(-3.1, -.65, .9); target(k, 4.4, -.9); k.warp((.01, 0)); return k


def scouts5():
    k = Kit(305, SHAKE); k.dye = (.62, .86, .58); x0, x1, D, H, F = -4.3, .9, 4.4, 2.5, 4.3; stone(k, x0 - .1, x1 + .1, -.1, D, 0, .6); logs(k, x0, x1, 0, D, F); ridge_y(k, x0, x1, 0, D, F, 7.1, "boards"); m = (x0 + x1) / 2
    k.door((m, -.3, 0), *FRONT, 1.15, 2.1, col=(.30, .42, .26)); steps(k, m, -.2, 1.8, 2); antlers(k, m, -.35, 3.0, 1.2)
    for x in (x0 + .9, x1 - .9): k.window((x, -.2, 1.55), *FRONT, .65, .75, lit=True, shutters=False); k.window((x, -.2, 3.4), *FRONT, .6, .7, lit=True, shutters=False)
    for y in (1.2, 3.1): k.window((x1 + .2, y, 3.4), *SIDE, .6, .7, shutters=False, lit=y < 2); k.window((x1 + .2, y, 1.5), *SIDE, .6, .7, shutters=False)
    lookout(k, 3.4, 1.6, 5.2, 1.9); flag(k, 2.45, 2.6, 7.2, 2.2, GREEN); k.beam((x1, 2.3, 3.0), (2.4, 2.3, 5.1), .9, .08, OAK, .01, seg=6)
    k.chimney(-3.4, 3.2, 0, 7.9, 1., .9, .74, 5.); k.logs(1.4, 2.6, 5); target(k, 5.1, -.7); fence(k, (2.0, 3.6), (5.9, 3.6), (5.9, 0)); k.barrel(-4., -.7, .95); k.barrel(-3.4, -.75, .8); k.lantern(m + .85, -.4, 2.0); k.warp((.006, 0)); return k


# --- the infirmary --------------------------------------------------------------------------------------------
CROSS = (.96, .94, .88)


def infirmary1():
    k = Kit(401, REED); x0, x1, D, H = -2.4, 1.4, 3.0, 2.2; white(k, x0, x1, 0, D, H); ridge_x(k, x0, x1, 0, D, H, 4.1, "white"); k.door((-.9, -.16, 0), *FRONT, .95, 1.85, col=(.50, .17, .13)); k.window((.45, -.1, 1.35), *FRONT, .65, .7, sh=GREEN); k.window((x1 + .1, 1.5, 1.35), *SIDE, .55, .65, shutters=False, lit=True)
    bed(k, .1, 2.0, -1.55, -.75); k.barrel(-1.95, -.5, .85, True); k.warp((.015, 0)); return k


def infirmary3():
    k = Kit(403, CLAY); k.dye = (1.05, .95, .9); x0, x1, D, H = -3.4, 1.8, 3.6, 2.7; white(k, x0, x1, 0, D, H); ridge_x(k, x0, x1, 0, D, H, 5.0, "white"); a, b = -2.7, -.5; white(k, a, b, -1., .4, H); ridge_y(k, a, b, -1., 1.6, H, 4.3, "white", o=.3, sag=.04)
    m = (a + b) / 2; k.door((m, -1.17, 0), *FRONT, 1., 1.95, col=(.50, .17, .13)); steps(k, m, -1.05, 1.5, 1); disc(k, (m, -1.06, 3.3), .3, (0, -1, 0), GREEN); disc(k, (m, -1.08, 3.3), .15, (0, -1, 0), CROSS)
    for x in (.05, 1.15): k.window((x, -.1, 1.6), *FRONT, .5, .8, shutters=False, lit=True)
    for y in (1., 2.6): k.window((x1 + .1, y, 1.6), *SIDE, .5, .8, shutters=False)
    bed(k, .1, 2.6, -1.6, -.75); bed(k, 2.5, 3.4, .2, 2.4); k.chimney(.7, 2.6, 0, 5.7, .85, .8, .74, 3.4); banner(k, (-3.05, -.12, 2.4), *FRONT, .45, 1.2, GREEN, CROSS); k.barrel(-3., -.75, .85, True); k.warp((.008, 0)); return k


def well(k, x, y):
    round_wall(k, x, y, .62, 0, .75); band(k, x, y, .6, .8, .24, .14, n=12); k.lathe((x, y, .5), [(.5, 0), (0, 0)], "glass", (1, 1, 1), 12, False)
    for s in (-1, 1): k.beam((x + s * .72, y, 0), (x + s * .72, y, 2.0), .13, .13, OAK, .01)
    k.beam((x - .75, y, 1.65), (x + .75, y, 1.65), .12, .12, OAK, 0); k.beam((x, y, 1.6), (x, y, 1.0), .03, .03, GREY, 0); k.lathe((x, y, .82), [(.12, 0), (.16, .26)], "wood", OAK, 8); spire(k, x, y, .62, 1.95, 2.85, .3)


def infirmary5():
    k = Kit(405, CLAY); k.dye = (1.08, .95, .88); x0, x1, D, H = -4.6, 1.6, 4.0, 4.5; white(k, x0, x1, 0, D, H); ridge_x(k, x0, x1, 0, D, H, 6.9, "white"); a, b = -4.2, -1.6; white(k, a, b, -1.3, .4, H + .1); ridge_y(k, a, b, -1.3, 1.9, H + .1, 6.4, "white", o=.32, sag=.04)
    m = (a + b) / 2; k.door((m, -1.47, 0), *FRONT, 1.1, 2.1, col=(.50, .17, .13)); steps(k, m, -1.35, 1.8, 2); k.window((m, -1.42, 3.5), *FRONT, .8, .95, shutters=False, lit=True); disc(k, (m, -1.36, 5.2), .4, (0, -1, 0), GREEN); disc(k, (m, -1.38, 5.2), .2, (0, -1, 0), CROSS)
    for x in (-.9, .1, 1.1): k.window((x, -.1, 3.5), *FRONT, .55, .85, shutters=False, lit=x != .1); k.window((x, -.1, 1.55), *FRONT, .55, .8, shutters=False, lit=True)
    for y in (1.1, 2.9): k.window((x1 + .1, y, 3.5), *SIDE, .55, .85, shutters=False, lit=y > 2); k.window((x1 + .1, y, 1.55), *SIDE, .55, .8, shutters=False)
    k.roof((-1.45, -1.25, 2.35), (1.8, -1.25, 2.35), (-1.45, 0, 2.85), (1.8, 0, 2.85), .03)                       # a walk along the front
    for x in (-1.2, -.2, .8, 1.7): k.beam((x, -1.12, 0), (x, -1.12, 2.4), .15, .15, DARK, .01)
    k.beam((-1.4, -1.12, 2.35), (1.85, -1.12, 2.35), .16, .16, DARK, .01); turret(k, -1.3, 2.0, 6.7, .5, 1.3, 1.4); k.chimney(.7, 3.0, 0, 7.6, .9, .85, .74, 5.)
    bed(k, 2.2, 3.1, .3, 3.0); bed(k, 3.5, 4.4, .3, 3.0); bed(k, .3, 2.6, -2.7, -1.9); well(k, 3.9, -1.2); banner(k, (b + .1, -.6, 4.0), *SIDE, .6, 1.5, GREEN, CROSS); k.lantern(m + .85, -1.5, 2.1); k.warp((.005, 0)); return k


# --- the quiet tower ------------------------------------------------------------------------------------------
INDIGO = (.62, .66, 1.45)


def slit(k, x, y, r, deg, z, w=.42, h=.8, glow=True):
    (px, py), t, o = around(x, y, r + .19, deg); k.window((px, py, z), t, o, w, h, shutters=False, lit=glow); k.beam(V((px, py, z + h / 2 + .06)) - V(t) * .3 + V(o) * .05, V((px, py, z + h / 2 + .06)) + V(t) * .3 + V(o) * .05, .14, .16, (.76, .72, .68), 0, up=o, mat="stone", seg=1)


def crystal(k, x, y, z, s=1.):
    k.lathe((x, y, z), [(0, 0), (.22 * s, .42 * s), (.18 * s, .7 * s), (0, 1.15 * s)], "arcane", (1, 1, 1), 6, False); k.lights.append(((x, y - .3, z + .5 * s), (.25, .5, 1), 25 * s, .2))


def tower1():
    k = Kit(501, SHAKE, GREYSTONE); k.dye = (.70, .74, 1.05); r = 1.5; round_wall(k, 0, 1.6, r, 0, 3.7, [(-90, .5, 0, 2.)]); (x, y), t, o = around(0, 1.6, r + .06, -90); k.door((x, y, 0), t, o, .9, 1.85, col=(.28, .28, .50)); steps(k, 0, .1, 1.4, 1); band(k, 0, 1.6, r + .04, 3.65)
    slit(k, 0, 1.6, r, -45, 2.6); slit(k, 0, 1.6, r, -115, 2.75); cone(k, 0, 1.6, r + .25, 3.7, 6.3); crystal(k, 1.9, -.6, .35, .6); k.stone((1.9, -.45, .15), *FRONT, .5, .32, .4); k.barrel(-1.7, .2, .8); k.warp((.02, 0)); return k


def tower3():
    k = Kit(503, SLATE, GREYSTONE); k.dye = INDIGO; r = 1.65; y = 1.8; round_wall(k, 0, y, r + .15, 0, 1.0, [(-90, .52, 0, 1.0)]); round_wall(k, 0, y, r, .9, 6.6, [(-90, .52, .9, 2.05)]); (px, py), t, o = around(0, y, r + .1, -90); k.door((px, py, 0), t, o, .95, 1.95, col=(.26, .26, .52)); steps(k, 0, .05, 1.6, 2)
    band(k, 0, y, r + .06, 3.6); band(k, 0, y, r + .1, 6.55, .28, .22); slit(k, 0, y, r, -90, 4.7, .5, .95); slit(k, 0, y, r, -38, 2.7); slit(k, 0, y, r, -30, 5.3, .5, .95); slit(k, 0, y, r, -140, 5.4, .45, .9); cone(k, 0, y, r + .3, 6.7, 11.0)
    a, b = 1.2, 3.4; stone(k, a, b, 1.2, 3.4, 0, 2.0); k.window((2.5, 1.2, 1.2), *FRONT, .5, .6, shutters=False, lit=True); ridge_x(k, a, b, 1.2, 3.4, 2.0, 3.5, "timber", o=.3, sag=.05)
    banner(k, (0, y - r - .16, 3.45), *FRONT, .55, 1.05, (.34, .26, .62)); crystal(k, 2.6, -.5, .5, .8); k.stone((2.6, -.3, .2), *FRONT, .6, .42, .45); k.warp((.008, 0)); return k


def tower5():
    k = Kit(505, SLATE, GREYSTONE); k.dye = INDIGO; r, y = 1.75, 2.0; round_wall(k, 0, y, r + .3, 0, 1.3, [(-90, .56, 0, 1.3)]); band(k, 0, y, r + .3, 1.32, .3, .16, gap=24); round_wall(k, 0, y, r, 1.2, 8.0, [(-90, .56, 1.2, 2.2)]); (px, py), t, o = around(0, y, r + .24, -90); k.door((px, py, 0), t, o, 1.05, 2.1, col=(.26, .24, .54)); steps(k, 0, -.1, 2.0, 3)
    band(k, 0, y, r + .06, 4.6)
    for i in range(18): (ax, ay), _, o2 = around(0, y, r, i * 20); k.beam((ax, ay, 7.5), (ax + o2[0] * .45, ay + o2[1] * .45, 8.15), .2, .22, (.70, .67, .64), 0, mat="stone", seg=1)      # the top floor stands out on corbels
    R = r + .45; round_wall(k, 0, y, R, 8.1, 10.2); band(k, 0, y, R + .04, 8.15, .26, .2); band(k, 0, y, R + .06, 10.2, .3, .22)
    for d in (-150, -115, -80, -45, -10, 25): slit(k, 0, y, R, d, 9.2, .55, 1.15)
    slit(k, 0, y, r, -90, 5.9, .5, 1.); slit(k, 0, y, r, -35, 3.6, .45, .85); slit(k, 0, y, r, -40, 6.3, .45, .85); slit(k, 0, y, r, -140, 3.4, .45, .85); cone(k, 0, y, R + .3, 10.3, 16.0, .5)
    X, Y, q = 2.35, 1.6, .95; round_wall(k, X, Y, q, 0, 5.2); band(k, X, Y, q + .05, 5.2, .22, .18); slit(k, X, Y, q, -70, 4.2); slit(k, X, Y, q, -20, 2.4); slit(k, X, Y, q, -85, 1.6, .4, .7); cone(k, X, Y, q + .22, 5.3, 8.6, .3)      # a side turret
    for s in (-1, 1): crystal(k, s * 1.5 - (.2 if s < 0 else -.4), -1.0, .55, .85); k.stone((s * 1.5 - (.2 if s < 0 else -.4), -.75, .22), *FRONT, .62, .46, .5)
    banner(k, (0, y - r - .16, 4.4), *FRONT, .75, 1.6, (.34, .26, .62)); k.warp((.003, 0), .06); return k


LEVELS = {n: f for n, f in globals().items() if n[-1] in "135" and callable(f)}
