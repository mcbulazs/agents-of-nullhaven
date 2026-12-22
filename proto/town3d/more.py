"""Ten more buildings: tavern, windmill, library, chapel, stables, alchemist, treasury, carpenter, observatory, trading post.
Each is one recipe that takes its level (1, 3 or 5)."""
import math
from mathutils import Vector as V
from kit import Kit, OAK, DARK, GREY
from buildings import *
from buildings import UMBER

PALE = (.80, .74, .66); COPPER = (.36, .62, .52); YELLOW = (.78, .60, .36)


def pick(l, a, b, c): return {1: a, 3: b, 5: c}[l]


def windows(k, xs, y, z, w=.5, h=.75, lit=True, side=False):
    for i, x in enumerate(xs): k.window((y, x, z) if side else (x, y, z), *(SIDE if side else FRONT), w, h, shutters=False, lit=lit if isinstance(lit, bool) else i in lit)


def table(k, x, y):
    k.lathe((x, y, 0), [(.09, 0), (.09, .55), (.42, .56), (.42, .63), (0, .63)], "wood", (.60, .42, .28), 10, False)
    for a in (.4, 2.5, 4.6): k.lathe((x + .68 * math.cos(a), y + .68 * math.sin(a), 0), [(.14, 0), (.14, .32), (0, .32)], "wood", OAK, 7, False)
    k.lathe((x + .1, y, .63), [(.05, 0), (.05, .13), (0, .13)], "gold", GOLD, 6, False)


def crate(k, x, y, s=.5, z=0):
    k.block((x - s / 2, y - s / 2, z), (x + s / 2, y + s / 2, z + s), "wood", (.62, .46, .32))
    for a in (-1, 1): k.beam((x + a * s / 2, y - s / 2 - .01, z), (x + a * s / 2, y - s / 2 - .01, z + s), .07, .05, DARK, 0, seg=1); k.beam((x - s / 2, y - s / 2 - .01, z + s / 2 + a * s / 2.2), (x + s / 2, y - s / 2 - .01, z + s / 2 + a * s / 2.2), .06, .05, DARK, 0, seg=1)


def awning(k, x0, x1, y, z, col, deep=1.):
    """Striped cloth over a shop front, on two posts."""
    n = max(4, round((x1 - x0) / .32)); w = (x1 - x0) / n
    for i in range(n): x = x0 + i * w; k.mesh("cloth", [(x, y - deep, z - .45), (x + w, y - deep, z - .45), (x + w, y, z), (x, y, z), (x, y - deep, z - .68), (x + w, y - deep, z - .68)], [[0, 1, 2, 3], [4, 5, 1, 0]], [[(0, 0), (1, 0), (1, 1), (0, 1)]] * 2, col if i % 2 else (.92, .86, .74))
    for x in (x0 + .06, x1 - .06): k.beam((x, y - deep + .05, 0), (x, y - deep + .05, z - .42), .09, .09, OAK, .01)


def hang(k, x, y, z, col, mark=GOLD):
    """A round sign on an arm over the door."""
    k.beam((x, y, z), (x, y - .85, z + .05), .06, .06, (.2, .18, .18), 0, mat="iron"); c = V((x, y - .6, z - .42)); k.beam(c + UP * .3, c + UP * .45, .03, .03, (.2, .18, .18), 0, mat="iron", seg=1); disc(k, c, .32, (.5, -1, 0), DARK); disc(k, c + V((.02, -.03, 0)), .27, (.5, -1, 0), col); disc(k, c + V((.04, -.06, 0)), .12, (.5, -1, 0), mark, "gold")


def dome(k, x, y, z, r, col=COPPER, h=1., mat="iron"):
    k.lathe((x, y, z), [(r * 1.06, 0), (r * 1.06, .1)] + [(r * math.cos(a), .1 + r * h * math.sin(a)) for a in [i * math.pi / 14 for i in range(8)]], mat, col, 18, False)
    for i in range(9):
        a = i * math.tau / 9; p = [V((x + r * 1.01 * math.cos(t) * math.cos(a), y + r * 1.01 * math.cos(t) * math.sin(a), z + .1 + r * h * 1.01 * math.sin(t))) for t in [q * math.pi / 10 for q in range(6)]]
        for b, c in zip(p, p[1:]): k.beam(b, c, .06, .05, tuple(v * .7 for v in col), 0, mat=mat, seg=1)


def merlons(k, x0, x1, y0, y1, z, col=(.72, .69, .65)):
    k.block((x0 - .12, y0 - .12, z - .2), (x1 + .12, y1 + .1, z), "stone", col)
    for a, b in (((x0, y0), (x1, y0)), ((x1, y0), (x1, y1)), ((x0, y0), (x0, y1)), ((x0, y1), (x1, y1))):
        n = max(2, round((V(b) - V(a)).length / .75))
        for i in range(n + 1): p = V(a).lerp(V(b), i / n); k.block((p.x - .19, p.y - .19, z), (p.x + .19, p.y + .19, z + .42), "stone", k.tint(col))


def haystack(k, x, y, r, h):
    k.lathe((x, y, 0), [(r * .9, 0), (r, h * .3), (r * .75, h * .7), (r * .3, h * .95), (0, h)], "cloth", (.62, .48, .22), 11)
    for _ in range(220): a = k.r.random() * 6.3; t = k.r.random(); q = r * (1 - t ** 2 * .75); p = V((x + math.cos(a) * q, y + math.sin(a) * q, h * t + .05)); k.beam(p, p + V((math.cos(a) * .12, math.sin(a) * .12, -.22)), .05, .03, k.r.choice([(.78, .62, .30), (.66, .52, .24), (.84, .70, .38)]), 0, mat="cloth", seg=1)


# --- the ten --------------------------------------------------------------------------------------------------
def tavern(l):
    k = Kit(600 + l, pick(l, REED, CLAY, CLAY)); k.dye = pick(l, (1, 1, 1), (1.05, .92, .78), (1.08, .88, .70)); AMBER = (.86, .56, .18)
    x0, x1, D, H = pick(l, (-2.2, 1.6, 3.2, 2.2), (-3.0, 1.4, 3.8, 2.3), (-4.0, 1.6, 4.2, 2.5)); m = (x0 + x1) / 2
    if l == 1: stone(k, x0 - .04, x1 + .04, -.04, D, 0, .5); timber(k, x0, x1, 0, D, .5, H, 4, 3); ridge_y(k, x0, x1, 0, D, H, 4.3, "timber"); k.door((m, -.2, 0), *FRONT, .95, 1.8, col=(.52, .30, .16)); windows(k, (x0 + .8, x1 - .8), -.1, 1.4, .55, .6)
    else:
        F, T = pick(l, 0, 4.2, 4.6), pick(l, 0, 6.4, 7.2); stone(k, x0, x1, 0, D, 0, H, [(m - x0 - .55, m - x0 + .55, 0, 2.0)]); k.door((m, 0, 0), *FRONT, 1.05, 1.95, col=(.52, .30, .16)); steps(k, m, 0, 1.6, 1); windows(k, (x0 + .85, x1 - .85), 0 - .13, 1.45, .7, .75); windows(k, (1.1, 2.7), x1 + .13, 1.45, .6, .7, side=True)
        timber(k, x0 - .1, x1 + .1, -.3, D, H + .05, F, 5, 3); ridge_y(k, x0 - .1, x1 + .1, -.3, D, F, T, "timber"); windows(k, (x0 + .8, m, x1 - .8), -.4, H + .95, .6, .75); windows(k, (.9, 2.6), x1 + .2, H + .95, .55, .7, side=True); k.window((m, -.42, F + .85), *FRONT, .55, .6, shutters=False, lit=True)
    if l == 5:                                                      # a lower wing with a covered porch
        a, b = x1, x1 + 3.2; stone(k, a, b, .6, D, 0, 2.4); ridge_x(k, a + .2, b, .6, D, 2.4, 4.4, "timber"); windows(k, (a + 1., a + 2.2), .47, 1.4, .6, .7); k.roof((a + .1, -.7, 2.0), (b + .2, -.7, 2.0), (a + .1, .6, 2.5), (b + .2, .6, 2.5), .02)
        for x in (a + .3, a + 1.7, b): k.beam((x, -.6, 0), (x, -.6, 2.05), .13, .13, DARK, .01)
        table(k, a + 1., -.1); table(k, b - .4, -1.6); table(k, a + .9, -2.1)
    if l == 3: table(k, 2.3, -.2); table(k, 2.6, 1.5)
    if l == 1: table(k, 2.4, .1)
    hang(k, m + .85, -.1 if l == 1 else -.4, 2.3 if l == 1 else H + .35, AMBER); k.barrel(x0 + .3, -.75, .9); k.barrel(x0 + .85, -.8, .75); k.lantern(m - .8, -.3, 1.95); k.chimney(x0 + .9, D - .8, 0, pick(l, 4.9, 7.0, 7.9), .9, .8, .74, pick(l, 2.8, 4.8, 5.2)); k.warp((pick(l, .018, .01, .007), 0)); return k


def sails(k, x, y, z, r, turn=20):
    k.beam((x, y + .5, z), (x, y - .25, z), .24, .24, DARK, 0)
    for i in range(4):
        a = math.radians(turn + i * 90); d = V((math.cos(a), 0, math.sin(a))); s = V((-math.sin(a), 0, math.cos(a))); c = V((x, y - .2, z)); k.beam(c, c + d * r, .12, .09, OAK, .005, up=(0, -1, 0))
        p = [c + d * r * .22 + s * .08, c + d * r * .97 + s * .08, c + d * r * .97 + s * r * .24, c + d * r * .22 + s * r * .24]; k.mesh("cloth", [q + V((0, -.03, 0)) for q in p], [[0, 1, 2, 3]], [[(0, 0), (1, 0), (1, 1), (0, 1)]], (.90, .84, .70)); k.beam(p[3], p[2], .06, .05, OAK, 0, up=(0, -1, 0), seg=1)
        for q in range(5): t = .22 + .75 * q / 4; k.beam(c + d * r * t + V((0, -.06, 0)), c + d * r * t + s * r * .24 + V((0, -.06, 0)), .05, .03, OAK, 0, up=(0, -1, 0), seg=1)


def mill(l):
    k = Kit(610 + l, SHAKE, "medieval_blocks_05"); k.dye = (.92, .74, .62)
    if l == 1:                                                      # a post mill: a board house on a trestle
        for a in (-1, 1):
            for b in (-1, 1): k.beam((a * 1.1, 1.3 + b * 1.1, 0), (a * .35, 1.3 + b * .35, 1.7), .2, .2, DARK, .01)
        k.beam((0, 1.3, 0), (0, 1.3, 1.9), .35, .35, DARK, 0); core(k, -1.1, 1.1, .1, 2.6, 1.6, 3.7)
        k.boardwall((-1.1, .1), (1.1, .1), 1.6, 3.7, (0, -1), YELLOW, .22); k.boardwall((1.1, .1), (1.1, 2.6), 1.6, 3.7, (1, 0), YELLOW, .22); ridge_y(k, -1.1, 1.1, .1, 2.6, 3.7, 5.1, "boards", YELLOW, .3, .04); sails(k, 0, -.45, 3.7, 2.7)
        for s in (-.2, .2): k.beam((1.6 + s, .5, 0), (1.05 + s * .3, .9, 1.7), .08, .08, OAK, 0)
        crate(k, -1.9, .1, .5); k.warp((.01, 0)); return k
    r, h = pick(l, 0, 1.75, 2.1), pick(l, 0, 5.2, 7.6); y = 1.9; round_wall(k, 0, y, r + .35, 0, h, [(-90, .5, 0, 2.0)], r - .4)
    (px, py), t, o = around(0, y, r + .36, -90); k.door((px, py, 0), t, o, .95, 1.9, col=(.40, .26, .18)); R = r - .4; at = lambda z: r + .35 - .75 * z / h
    for d, z in ((-40, h * .42), (-120, h * .5), (-30, h * .72)): (wx, wy), t, o = around(0, y, at(z) + .2, d); k.window((wx, wy, z), t, o, .45, .65, shutters=False, lit=True)
    band(k, 0, y, R + .1, h); cone(k, 0, y, R + .3, h + .05, h + 2.2, .15); sails(k, 0, y - R - .75, h + .35, pick(l, 0, 3.4, 4.3), 28)
    if l == 5:                                                      # a walk around it, and a granary beside
        z = 2.7; n = 20
        for i in range(n): (ax, ay), _, o = around(0, y, at(z), i * 18); (bx, by), _, _ = around(0, y, at(z) + .95, i * 18); (cx, cy), _, _ = around(0, y, at(z) + .95, i * 18 + 18); k.beam((ax, ay, z), (bx, by, z), .78, .09, OAK, 0, seg=1); k.beam((bx, by, z), (bx, by, z + .8), .08, .08, OAK, 0, seg=1); k.beam((bx, by, z + .75), (cx, cy, z + .75), .08, .06, OAK, 0, seg=1); k.beam((ax, ay, z - .8), (bx, by, z), .1, .1, DARK, 0, seg=1)
        a, b = 2.5, 5.0; core(k, a, b, .8, 3.4, 0, 2.2); stone(k, a, b, .8, 3.4, 0, .6); k.boardwall((a, .8), (b, .8), .6, 2.2, (0, -1), YELLOW, .22); k.boardwall((b, .8), (b, 3.4), .6, 2.2, (1, 0), YELLOW, .22); ridge_y(k, a, b, .8, 3.4, 2.2, 4.0, "boards", YELLOW); k.door(((a + b) / 2, .62, 0), *FRONT, 1., 1.75)
    for i in range(pick(l, 0, 3, 5)): k.lathe((1.9 + (i % 3) * .5, -.7 - (i // 3) * .45 + .2 * (i % 2), 0), [(.2, 0), (.26, .2), (.2, .42), (.07, .5), (.1, .58)], "cloth", (.80, .72, .54), 8, False)
    k.warp((.004, 0), .05); return k


def arched(k, xs, y, z, w=.5, h=1.3, side=False):
    windows(k, xs, y, z, w, h, side=side)
    for x in xs: c = (y + .02, x, z + h / 2 + .16) if side else (x, y - .02, z + h / 2 + .16); k.stone(c, *(SIDE if side else FRONT), w + .42, .26, .1, [PALE])


def library(l):
    k = Kit(620 + l, SLATE, "medieval_blocks_05"); k.dye = (.62, 1.06, .92); x0, x1, D, H, T = pick(l, (-2.3, 1.5, 3.2, 2.5, 4.4), (-3.4, 1.4, 3.8, 3.4, 5.9), (-4.6, 1.4, 4.4, 4.8, 7.8)); m = pick(l, -.4, -1.0, -1.6)
    stone(k, x0, x1, 0, D, 0, H, [(m - x0 - .55, m - x0 + .55, 0, 2.0)]); ridge_x(k, x0, x1, 0, D, H, T, "timber"); k.door((m, 0, 0), *FRONT, 1.05, 1.95, col=(.20, .40, .38)); steps(k, m, 0, 1.8, pick(l, 1, 2, 3))
    xs = pick(l, (-1.6, .7), (-2.7, .45), (-3.9, -2.9, -.3, .7)); arched(k, xs, -.13, pick(l, 1.5, 1.9, 1.7), .5, pick(l, .9, 1.5, 1.4)); arched(k, pick(l, (1.6,), (1.2, 2.6), (1.2, 3.)), x1 + .13, pick(l, 1.5, 1.9, 1.7), .5, pick(l, .9, 1.5, 1.4), True)
    if l == 5: arched(k, (-3.9, -2.9, -.3, .7), -.13, 3.7, .5, 1.1); arched(k, (1.2, 3.), x1 + .13, 3.7, .5, 1.1, True); k.beam((x0, -.1, 2.75), (x1, -.1, 2.75), .2, .2, PALE, 0, mat="stone"); disc(k, (m, -.12, 3.75), .62, (0, -1, 0), PALE, "stone"); disc(k, (m, -.16, 3.75), .48, (0, -1, 0), (1, 1, 1), "lit")
    if l >= 3:                                                      # the reading tower
        X, y, r, h = pick(l, 0, 2.5, 2.8), 1.5, pick(l, 0, 1.15, 1.45), pick(l, 0, 4.6, 7.2); round_wall(k, X, y, r, 0, h); band(k, X, y, r + .05, h, .26, .2)
        for z in pick(l, 0, (1.6, 3.4), (1.6, 3.7, 5.9)):
            for d in (-120, -75, -25): (wx, wy), t, o = around(X, y, r + .2, d); k.window((wx, wy, z), t, o, .4, 1., shutters=False, lit=True)
        cone(k, X, y, r + .25, h + .05, h + pick(l, 0, 2.6, 3.6)) if l == 3 else (dome(k, X, y, h + .1, r + .12, h=.95), finial(k, X, y, h + 1.75, 1.2))
    banner(k, (m - 1.0, -.15, pick(l, 2.2, 3.1, 2.55)), *FRONT, .4, pick(l, .8, 1.3, 1.3), (.18, .44, .42)); k.warp((.005, 0)); return k


def chapel(l):
    k = Kit(630 + l, SLATE, "medieval_blocks_05"); k.dye = (.82, .74, .80); x0, x1, D, H, T = pick(l, (-1.6, 1.4, 3.6, 2.4, 4.9), (-2.0, 1.6, 4.8, 3.2, 6.4), (-2.5, 1.9, 5.8, 4.2, 8.0)); m = (x0 + x1) / 2
    def rose(y, z, r): disc(k, (m, y, z), r * 1.25, (0, -1, 0), PALE, "stone"); disc(k, (m, y - .03, z), r, (0, -1, 0), (1, 1, 1), "lit", 12); [k.beam((m - math.cos(a) * r, y - .06, z - math.sin(a) * r), (m + math.cos(a) * r, y - .06, z + math.sin(a) * r), .06, .03, DARK, 0, up=(0, -1, 0), seg=1) for a in (0, 1.05, 2.1)]
    white(k, x0, x1, 0, D, H) if l == 1 else stone(k, x0, x1, 0, D, 0, H); ridge_y(k, x0, x1, 0, D, H, T, "white", o=.36, sag=.04); arched(k, pick(l, (1.1, 2.5), (1.1, 2.4, 3.7), (1.2, 2.6, 4.0, 5.2)), x1 + .13, pick(l, 1.4, 1.9, 2.4), .42, pick(l, .9, 1.4, 2.0), True)
    if l == 1: k.door((m, -.18, 0), *FRONT, .95, 1.8, col=(.46, .24, .16)); rose(-.08, 3.2, .4); turret(k, m, .7, T - .4, .42, 1.1, 1.8)
    else:
        r, z = pick(l, 0, .95, 1.2), pick(l, 0, 6.4, 8.8); y = -.55; stone(k, m - r, m + r, y - r, y + r, 0, z, [(r - .5, r + .5, 0, 2.0)]); k.door((m, y - r, 0), *FRONT, 1., 1.95, col=(.46, .24, .16)); steps(k, m, y - r, 1.8, 2); rose(y - r - .1, pick(l, 0, 3.3, 3.8), pick(l, 0, .42, .58)); arched(k, (m,), y - r - .13, z - 1.4, .5, 1.1); arched(k, (y,), m + r + .13, z - 1.4, .5, 1.1, True)
        k.block((m - r - .12, y - r - .12, z), (m + r + .12, y + r + .12, z + .2), "stone", PALE); spire(k, m, y, r, z + .2, z + pick(l, 0, 4.2, 6.2), .2)
    if l == 5:
        for y in (.4, 1.9, 3.3, 4.6): k.block((x1, y - .2, 0), (x1 + .55, y + .2, 2.2), "stone", (.74, .69, .62)); k.beam((x1 + .55, y, 2.2), (x1, y, 3.3), .4, .2, PALE, 0, mat="stone", seg=1)
    for i, (x, y) in enumerate(((2.6, -.4), (3.2, .6), (2.7, 1.6), (3.4, 2.4))[:pick(l, 2, 3, 4)]): x += pick(l, 0, .3, .7); k.stone((x, y, .3), *FRONT, .42, .6, .16); k.lathe((x + .3, y - .25, 0), [(.09, 0), (.12, .16), (0, .18)], "cloth", (.86, .60, .30), 6, False)
    k.warp((.004, 0)); return k


def stables(l):
    k = Kit(640 + l, pick(l, REED, REED, SHAKE)); k.dye = pick(l, (1, 1, 1), (1, .95, .85), (.95, .72, .58)); n = pick(l, 2, 3, 4); w = 1.55; x0, D, H = -n * w / 2 - .4, 2.6, 2.1; x1 = x0 + n * w; col = (.62, .42, .28)
    k.boardwall((x0, D), (x1, D), 0, H, (0, -1), col, .24); k.boardwall((x1, 0), (x1, D), 0, H, (1, 0), col, .24); k.beam((x0, 0, H), (x1, 0, H), .2, .2, DARK, .01); k.block((x0 + .1, 1.2, 0), (x1 - .2, D, H), "wood", (.13, .09, .07))
    for i in range(n + 1): k.beam((x0 + i * w, 0, 0), (x0 + i * w, 0, H), .18, .18, DARK, .01)
    for i in range(n):                                              # half doors, hay behind them
        for q in range(4): k.beam((x0 + i * w + .25 + q * .35, -.05, .05), (x0 + i * w + .25 + q * .35, -.05, 1.05 if i != 1 else .45), .33, .05, (.70, .50, .34), .005, seg=1)
        k.block((x0 + i * w + .2, .3, 0), (x0 + (i + 1) * w - .2, 1.1, .7), "cloth", (.70, .56, .28))
    ridge_x(k, x0, x1, 0, D, H, pick(l, 3.7, 3.9, 4.0), "boards", col)
    if l >= 3: fence(k, (x1 + .6, 1.8), (x1 + 3.2, 1.8), (x1 + 3.2, -1.8)); haystack(k, x1 + 1.6, .4, .75, 1.3)
    if l == 5: a, b = x0 - 2.6, x0; stone(k, a, b, -.6, D, 0, 2.3); timber(k, a, b, -.7, D, 2.3, 3.7, 3, 3); ridge_y(k, a, b, -.7, D, 3.7, 5.8, "timber"); k.door(((a + b) / 2, -.6, 0), *FRONT, 1.25, 2.1, col=(.50, .28, .18)); windows(k, ((a + b) / 2,), -.8, 3.05, .7, .7); disc(k, ((a + b) / 2, -.82, 4.6), .34, (0, -1, 0), GOLD)
    k.lathe((x0 + .7, -1.3, 0), [(.34, 0), (.36, .4), (.3, .4), (.3, .3), (0, .3)], "wood", OAK, 10); k.barrel(x1 - .5, -.6, .8, True); k.warp((pick(l, .02, .012, .006), 0)); return k


def alchemist(l):
    k = Kit(650 + l, pick(l, SHAKE, CLAY, CLAY)); k.dye = pick(l, (.78, .62, .82), (.62, .48, .78), (.56, .44, .80)); PLUM = (.42, .26, .52); x0, x1, D, H, F, T = pick(l, (-1.9, 1.3, 2.9, 2.2, 2.2, 4.4), (-2.3, 1.3, 3.2, 2.2, 3.9, 6.5), (-2.8, 1.4, 3.6, 2.4, 5.6, 8.6)); m = (x0 + x1) / 2
    stone(k, x0, x1, 0, D, 0, H, [(.4, 1.4, 0, 1.9)]); k.door((x0 + .9, 0, 0), *FRONT, .9, 1.85, col=PLUM); glass = lambda x, y, z, w=.7, h=.75, side=False: (k.window((y, x, z) if side else (x, y, z), *(SIDE if side else FRONT), w, h, shutters=False), k.poly([(y - .03, x - w / 2, z - h / 2), (y - .03, x + w / 2, z - h / 2), (y - .03, x + w / 2, z + h / 2), (y - .03, x - w / 2, z + h / 2)] if side else [(x - w / 2, y + .03, z - h / 2), (x + w / 2, y + .03, z - h / 2), (x + w / 2, y + .03, z + h / 2), (x - w / 2, y + .03, z + h / 2)], "brew", (1, 1, 1)))
    glass(x1 - .8, -.13, 1.4); glass(1.6, x1 + .13, 1.4, side=True); z = H; o = 0
    while z < F - .1: o += .22; timber(k, x0 - o, x1 + o * .6, -o, D, z + .05, min(F, z + 1.7), 4, 3); glass(m - .1, -o - .1, z + .95); glass(1.6, x1 + o * .6 + .1, z + .95, .55, .7, True); z += 1.62
    ridge_y(k, x0 - o, x1 + o * .6, -o, D, F, T, "timber", sag=.2); 
    if l > 1: glass(m, -o - .12, F + .8, .5, .55)
    k.chimney(x1 - .2, D - .7, 0, T + .5, .7, .7, .74, F); k.lathe((2.3, .2, 0), [(.42, 0), (.5, .5), (.42, .9), (.2, 1.15), (.12, 1.6), (0, 1.65)], "gold", (.80, .46, .24), 12, False)      # the still and its pipe
    for a, b in (((2.3, .2, 1.55), (2.75, .1, 1.45)), ((2.75, .1, 1.45), (3.0, 0, .75))): k.beam(a, b, .1, .1, (.80, .46, .24), 0, mat="gold", seg=1)
    k.lathe((3.05, 0, 0), [(.2, 0), (.27, .3), (.1, .6), (.1, .72)], "brew", (1, 1, 1), 9, False); k.lights.append(((3.05, -.4, .6), (.3, 1, .35), 14, .2)); hang(k, x0 + 1.75, -.1 - o, 2.2, PLUM, (.5, .85, .5)); k.barrel(x0 + .1, -.6, .75); bed(k, .1, 1.7, -1.5, -.8)
    if l == 5:                                                      # a glass house at its side
        a, b = x1 + 1.8, x1 + 4.6; y0, y1 = .9, 3.2; stone(k, a, b, y0, y1, 0, .6); k.block((a + .2, y0 + .2, .5), (b - .2, y1, .9), "cloth", (.26, .44, .20)); [k.beam((x, y, .8), (x + k.j(.2), y, 1.5), .35, .25, (.30, .52, .22), 0, mat="cloth", seg=1, taper=.3) for x in (a + .6, a + 1.4, a + 2.2) for y in (1.4, 2.2)]
        for p, q in (((a, y0, .6), (a, y0, 1.9)), ((b, y0, .6), (b, y0, 1.9)), ((b, y1, .6), (b, y1, 1.9)), ((a, y0, 1.9), (b, y0, 1.9)), ((b, y0, 1.9), (b, y1, 1.9)), ((a, 2.05, 2.9), (b, 2.05, 2.9)), ((b, y0, 1.9), (b, 2.05, 2.9)), ((b, y1, 1.9), (b, 2.05, 2.9)), ((a, y0, 1.9), (a, 2.05, 2.9))): k.beam(p, q, .12, .12, (.84, .86, .82), 0, seg=1)
        for i in range(1, 6): x = a + (b - a) * i / 6; k.beam((x, y0, .6), (x, y0, 1.9), .06, .06, (.84, .86, .82), 0, seg=1); k.beam((x, y0, 1.9), (x, 2.05, 2.9), .06, .06, (.84, .86, .82), 0, seg=1)
    k.warp((pick(l, .035, .022, .012), 0), .1); return k


def treasury(l):
    k = Kit(660 + l, SLATE, "medieval_blocks_05"); x0, x1, D, H = pick(l, (-1.7, 1.3, 2.9, 2.7), (-2.4, 1.6, 3.9, 4.0), (-3.2, 2.2, 5.0, 4.6)); m = (x0 + x1) / 2; IRON = (.36, .38, .44); w = pick(l, .95, 1.15, 1.4); h = pick(l, 1.85, 2.1, 2.5)
    stone(k, x0, x1, 0, D, 0, H, [(m - x0 - w / 2 - .05, m - x0 + w / 2 + .05, 0, h)]); merlons(k, x0, x1, 0, D, H + .2); k.block((x0 + .2, .2, H), (x1 - .2, D - .1, H + .12), "stone", (.52, .49, .46)); k.door((m, 0, 0), *FRONT, w, h, col=IRON); steps(k, m, 0, w + .9, pick(l, 1, 2, 3))
    for x in (m - w / 2 - .3, m + w / 2 + .3): k.block((x - .18, -.32, 0), (x + .18, .05, h + .15), "stone", PALE); k.lathe((x, -.14, h + .15), [(.17, 0), (.17, .12), (.22, .2), (.1, .36), (0, .4)], "gold", GOLD, 9, False)
    k.block((m - w / 2 - .55, -.36, h + .02), (m + w / 2 + .55, .05, h + .3), "stone", PALE); disc(k, (m, -.4, h + .85), pick(l, .3, .38, .48), (0, -1, 0), GOLD, "gold"); disc(k, (m, -.43, h + .85), pick(l, .2, .26, .33), (0, -1, 0), (.70, .48, .16), "gold"); z = pick(l, 1.8, 2.6, 3.0)
    windows(k, pick(l, (), (x0 + .7, x1 - .7), (x0 + .8, x1 - .8)), -.13, z, .4, .7); windows(k, pick(l, (1.6,), (1.2, 2.8), (1.3, 2.7, 4.0)), x1 + .13, z, .4, .7, side=True)
    if l == 3: r = 1.05; stone(k, m - r, m + r, 1.0, 1.0 + 2 * r, H, H + 1.5); windows(k, (m,), .87, H + .85, .5, .6); spire(k, m, 1.0 + r, r, H + 1.5, H + 3.7, .25)
    if l == 5:
        for x, y in ((x0, 0), (x1, 0), (x1, D), (x0, D)): round_wall(k, x, y, .85, 0, H + 1.5); band(k, x, y, .92, H + 1.45, .28, .24, n=14); cone(k, x, y, 1.05, H + 1.55, H + 3.6, .15); [k.window((*around(x, y, 1.05, d)[0], H + .7), *around(x, y, 1.05, d)[1:], .3, .6, shutters=False, lit=True) for d in (-100, -20)]
        round_wall(k, m, D / 2, 1.5, H, H + 1.2); band(k, m, D / 2, 1.55, H + 1.2, .26, .2); dome(k, m, D / 2, H + 1.25, 1.5, (.92, .66, .26), .9, "gold"); finial(k, m, D / 2, H + 2.7, 1.3)
    for i in range(pick(l, 1, 2, 3)): x = x1 + 1.0 + i * .62; k.block((x - .25, -.75, 0), (x + .25, -.4, .3), "wood", (.50, .32, .20)); k.beam((x - .25, -.57, .32), (x + .25, -.57, .32), .36, .12, GOLD, 0, mat="gold", seg=1)
    k.warp((.003, 0), .05); return k


def planks(k, x, y, n=4, l=2.):
    for i in range(n):
        for q in range(3): k.beam((x + q * .27, y, .1 + i * .13), (x + q * .27, y + l, .1 + i * .13), .24, .08, k.r.choice([(.84, .64, .40), (.78, .58, .36), (.88, .70, .46)]), .003, seg=1)


def carpenter(l):
    k = Kit(670 + l, SHAKE); k.dye = (1.05, .84, .62); w, D, H = pick(l, 3.0, 3.6, 4.2), 3.0, 2.5; x0, x1 = -w / 2, w / 2                      # an open work hall
    for x in (x0, 0, x1):
        for y in (0, D): k.beam((x, y, 0), (x, y, H + .1), .2, .2, OAK, .02)
        if x: k.beam((x, .05, 1.6), (x * .6, .05, H), .12, .12, OAK, .01)
    k.beam((x0 - .2, 0, H), (x1 + .2, 0, H), .2, .22, OAK, .01); k.beam((x1, 0, H), (x1, D, H), .2, .2, OAK, .01); k.boardwall((x0, D), (x1, D), 0, H, (0, -1), YELLOW, .24); ridge_x(k, x0, x1, 0, D, H, 4.3, "boards", YELLOW)
    k.beam((x0 + .5, .9, .8), (x1 - .5, .9, .8), .7, .12, OAK, .004); [k.beam((x, .9 + b, 0), (x, .9 + b, .78), .11, .11, OAK, 0, seg=1) for x in (x0 + .7, x1 - .7) for b in (-.25, .25)]; k.beam((x0 + .4, .9, 1.0), (x1 + .5, .85, 1.0), .34, .3, (.80, .60, .38), .006)
    if l == 1: k.logs(x1 + .5, .4, 4, 1.7); planks(k, x0 - .2, -2.2, 3, 1.6)
    if l >= 3:
        a, b = x0 - 3.0, x0 - .1; core(k, a, b, -.3, D, 0, 2.6); stone(k, a, b, -.3, D, 0, .7); k.boardwall((a, -.3), (b, -.3), .7, 2.6, (0, -1), YELLOW, .23); k.boardwall((b, -.3), (b, D), .7, 2.6, (1, 0), YELLOW, .23)
        if l == 5: timber(k, a - .1, b + .1, -.5, D, 2.65, 4.3, 4, 3); windows(k, ((a + b) / 2 - .7, (a + b) / 2 + .7), -.6, 3.5, .6, .7)
        ridge_y(k, a, b, -.3 if l == 3 else -.5, D, pick(l, 0, 2.6, 4.3), pick(l, 0, 4.9, 6.7), "boards" if l == 3 else "timber", YELLOW); k.door(((a + b) / 2 - .5, -.46, 0), *FRONT, 1., 1.9, col=(.62, .40, .22)); windows(k, ((a + b) / 2 + .75,), -.42, 1.55, .6, .65); k.logs(x1 + .5, .2, 5, 2.); planks(k, x0 + .4, -2.6, 5, 1.9)
    if l == 5:                                                      # a crane with a log on its rope
        x, y = x1 + 2.6, -.6; k.beam((x, y, 0), (x, y, 4.6), .26, .26, OAK, .005); k.beam((x + .5, y + .2, 3.7), (x - 1.9, y - .4, 5.2), .2, .2, OAK, .005); k.beam((x, y, 3.0), (x - 1., y - .2, 4.6), .13, .13, OAK, 0); k.beam((x - 1.8, y - .38, 5.1), (x - 1.8, y - .38, 2.3), .04, .04, GREY, 0, seg=1); k.beam((x - 2.8, y - .5, 2.15), (x - .8, y - .25, 2.2), .3, .3, (.70, .52, .36), .006); [k.beam((x, y, .15), (x + d[0], y + d[1], .1), .2, .2, OAK, 0) for d in ((1, 0), (-1, 0), (0, 1), (0, -1))]; planks(k, x1 + .4, -3.0, 4, 1.7)
    for _ in range(26): p = V((k.r.uniform(x0, x1 + 1), k.r.uniform(-1.2, 1.2), .02)); k.beam(p, p + V((k.j(.14), k.j(.14), .03)), .09, .03, (.90, .74, .48), 0, seg=1)
    k.warp((.012, 0)); return k


def telescope(k, x, y, z, s=1.):
    """A brass spyglass on a stand, looking up at the sky."""
    c = V((x, y, z)); d = V((.35, -.62, .70)).normalized(); s2 = lambda a, b, r, col: tube(k, c + d * a * s, c + d * b * s, r * s, col); [k.beam(c, c + V((a * .35 * s, b * .35 * s, -.9 * s)), .07 * s, .07 * s, DARK, 0, seg=1) for a, b in ((-1, -.6), (1, -.6), (0, 1))]
    s2(-.9, -.1, .11, (.70, .48, .20)); s2(-.2, .7, .16, GOLD); s2(.6, 1.3, .21, (.90, .66, .28)); disc(k, c + d * 1.31 * s, .19 * s, d, (.45, .75, .95), "glass", 10)


def tube(k, a, b, r, col, n=10):
    d = (b - a).normalized(); s = d.cross(UP).normalized(); t = s.cross(d); vs = [p + (s * math.cos(i * math.tau / n) + t * math.sin(i * math.tau / n)) * r for p in (a, b) for i in range(n)]
    k.mesh("gold", vs, [[i, (i + 1) % n, n + (i + 1) % n, n + i] for i in range(n)] + [list(range(n)), list(range(n, 2 * n))], [[(0, 0), (1, 0), (1, 1), (0, 1)]] * n + [[(0, 0)] * n] * 2, col)


def observatory(l):
    k = Kit(680 + l, SLATE, GREYSTONE); k.dye = (.60, .74, 1.05); NIGHT = (.20, .26, .46); y = 2.0
    if l == 1: r, h = 1.5, 2.6; round_wall(k, 0, y, r, 0, h, [(-90, .5, 0, 1.95)]); (px, py), t, o = around(0, y, r + .08, -90); k.door((px, py, 0), t, o, .9, 1.85, col=NIGHT); band(k, 0, y, r + .08, h, .34, .2); k.lathe((0, y, h - .05), [(r, 0), (0, .02)], "wood", OAK, 18); telescope(k, .1, y - .1, h + 1.0, 1.25)
    else:
        r, h = pick(l, 0, 1.7, 2.2), pick(l, 0, 4.6, 6.6); round_wall(k, 0, y, r + .2, 0, 1.0, [(-90, .55, 0, 1.)]); round_wall(k, 0, y, r, .9, h, [(-90, .55, .9, 2.1)]); (px, py), t, o = around(0, y, r + .14, -90); k.door((px, py, 0), t, o, 1., 2.0, col=NIGHT); band(k, 0, y, r + .06, h * .55); band(k, 0, y, r + .12, h, .34, .26); dome(k, 0, y, h + .1, r + .12, (.34, .46, .66) if l == 3 else COPPER, .95)
        for z in pick(l, 0, (3.4,), (3.0, 5.2)):
            for d in (-125, -60, -15): (wx, wy), t, o = around(0, y, r + .19, d); k.window((wx, wy, z), t, o, .42, .9, shutters=False, lit=True)
        q = V((.35, -.62, 0)).normalized(); c = V((0, y, h + .1)); R = r + .17                      # the open slit, and the glass looking out of it
        for t0, t1 in ((.25, .55), (.55, .85), (.85, 1.15)): k.beam(c + q * R * math.cos(t0) + UP * R * .95 * math.sin(t0), c + q * R * math.cos(t1) + UP * R * .95 * math.sin(t1), .75 * r / 1.7, .08, (.08, .08, .12), 0, up=q + UP, mat="cloth", seg=1)
        telescope(k, q.x * r * .45, y + q.y * r * .45, h + r * .55, 1.25 * r / 1.5)
    if l == 5: a, b = 2.3, 5.0; stone(k, a, b, 1.0, 3.8, 0, 2.7); ridge_x(k, a, b, 1.0, 3.8, 2.7, 4.7, "timber"); windows(k, (a + .8, b - .7), .87, 1.5, .5, .8); windows(k, (2.4,), b + .13, 1.5, .5, .8, side=True)
    x = pick(l, 2.3, 2.6, 2.9); k.lathe((x, -.6, 0), [(.3, 0), (.24, .5), (.3, .6), (0, .6)], "stone", PALE, 10, False)                       # a ringed globe
    c = V((x, -.6, 1.05)); k.lathe(c - UP * .2, [(0, 0), (.17, .08), (.2, .2), (.17, .32), (0, .4)], "gold", GOLD, 10, False)
    for tilt in (.3, 1.3):
        n = 14; e = V((1, 0, 0)); f = V((0, math.cos(tilt), math.sin(tilt)))
        for i in range(n): a, b = i * math.tau / n, (i + 1) * math.tau / n; k.beam(c + (e * math.cos(a) + f * math.sin(a)) * .42, c + (e * math.cos(b) + f * math.sin(b)) * .42, .05, .05, (.80, .58, .24), 0, mat="gold", seg=1)
    k.warp((.004, 0), .05); return k


def trading(l):
    k = Kit(690 + l, pick(l, SHAKE, CLAY, CLAY)); k.dye = pick(l, (1.0, .82, .66), (.98, .84, .74), (.92, .78, .72)); TEAL, ROSE, SUN = (.16, .50, .52), (.70, .22, .20), (.86, .60, .18); x0, x1, D, H, F, T = pick(l, (-2.2, 1.6, 2.9, 2.4, 2.4, 4.3), (-3.2, 1.8, 3.6, 2.6, 4.2, 6.4), (-4.4, 2.2, 4.2, 2.8, 5.8, 8.2)); m = (x0 + x1) / 2
    if l == 1: core(k, x0, x1, 0, D, 0, H); k.boardwall((x0, 0), (x1, 0), 0, H, (0, -1), OAK, .23); k.boardwall((x1, 0), (x1, D), 0, H, (1, 0), OAK, .23)
    else: stone(k, x0, x1, 0, D, 0, H, [(m - x0 - .65, m - x0 + .65, 0, 2.1)])
    z = H
    while z < F - .1: timber(k, x0 - .1, x1 + .1, -.2, D, z + .05, z + 1.6, pick(l, 0, 5, 6), 4); windows(k, [x0 + .9 + i * (x1 - x0 - 1.8) / pick(l, 1, 2, 3) for i in range(pick(l, 1, 3, 4))], -.3, z + .9, .6, .75); windows(k, (1.2, 2.8), x1 + .2, z + .9, .55, .7, side=True); z += 1.52
    ridge_x(k, x0 - (.1 if l > 1 else 0), x1 + (.1 if l > 1 else 0), -.2 if l > 1 else 0, D, F, T, "timber" if l > 1 else "boards"); k.door((m, -.1 if l == 1 else 0, 0), *FRONT, 1.15, 2.0, col=(.24, .44, .46))
    awning(k, x0 + .1, m - .8, -.1, 2.35, TEAL); 
    if l > 1: awning(k, m + .8, x1 - .1, -.1, 2.35, ROSE)
    for i, (x, y, s) in enumerate(((x0 + .5, -.65, .5), (x0 + 1.1, -.6, .42), (x1 - .5, -.6, .55), (x1 + .7, .2, .6), (x1 + .75, 1.0, .5), (x1 + 1.35, .5, .45))[:pick(l, 3, 5, 6)]): crate(k, x, y, s); [k.lathe((x + k.j(s * .3), y + k.j(s * .3), s), [(0, 0), (.08, .05), (.06, .12), (0, .15)], "cloth", c, 6, False) for c in (ROSE, SUN, (.4, .55, .2)) for _ in range(2)]
    if l >= 3:                                                      # a loaded cart
        x, y = x1 + 2.1, -1.2; k.block((x - .9, y - .45, .5), (x + .9, y + .45, .62), "wood", OAK); [k.beam((x - .9, y + b * .45, .8), (x + .9, y + b * .45, .8), .07, .35, OAK, 0, seg=1) for b in (-1, 1)]; k.beam((x - .9, y, .55), (x - 2.0, y, .15), .1, .1, OAK, 0); crate(k, x + .4, y, .55, .62); crate(k, x - .3, y, .45, .62)
        for b in (-1, 1): c = V((x + .1, y + b * .52, .42)); [k.beam(c, c + V((math.cos(a), 0, math.sin(a))) * .4, .05, .05, DARK, 0, seg=1) for a in [i * math.pi / 3 for i in range(6)]]; [k.beam(c + V((math.cos(a), 0, math.sin(a))) * .42, c + V((math.cos(a + .45), 0, math.sin(a + .45))) * .42, .08, .08, DARK, 0, seg=1) for a in [i * math.tau / 14 for i in range(14)]]
    if l == 5: a, b = m - 1.1, m + 1.1; timber(k, a, b, -1.0, .3, H + .05, F, 3, 2); ridge_y(k, a, b, -1.0, 1.5, F, T - .4, "timber", o=.3, sag=.03); windows(k, (m,), -1.1, H + .95, .9, .8); windows(k, (m,), -1.1, H + 2.35, .9, .8); [k.beam((x, -.95, 0), (x, -.95, H + .1), .2, .2, DARK, 0) for x in (a + .1, b - .1)]
    for x, c in ((x0 + .1, SUN), (x1 - .1, TEAL))[:pick(l, 1, 2, 2)]: k.beam((x, -.3, F - 1.0), (x, -1.5, F - .1), .07, .07, OAK, 0); k.mesh("cloth", [(x, -1.5, F - .1), (x + .12, -1.55, F - 1.1), (x, -.95, F - .55)], [[0, 1, 2]], [[(0, 0), (1, 0), (0, 1)]], c)
    k.warp((pick(l, .014, .008, .005), 0)); return k


KINDS = [tavern, mill, library, chapel, stables, alchemist, treasury, carpenter, observatory, trading]
LEVELS = {f"{f.__name__}{l}": (lambda f=f, l=l: f(l)) for f in KINDS for l in (1, 3, 5)}
