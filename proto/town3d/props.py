"""What stands between the buildings: trees, bushes, the fountain, a market stall, a street lamp, a signpost."""
import math
from mathutils import Vector as V
from kit import Kit, OAK, DARK
from buildings import well as draw_well
from buildings import CLAY, FRONT, GOLD, RED, BLUE, GREEN, GREYSTONE, REED, SHAKE, SIDE, band, bed, core, crystal, fence, ridge_x, ridge_y, round_wall, stone, timber, white


def leaves(k, c, r, n, cols, flat=.8):
    """A clump of leaves: small blades all over a ball, lighter on top."""
    c = V(c)
    for _ in range(n):
        d = V((k.r.gauss(0, 1), k.r.gauss(0, 1), k.r.gauss(0, 1))).normalized(); p = c + V((d.x, d.y, d.z * flat)) * r * k.r.uniform(.72, 1.05); s = d.cross(V((k.j(1), k.j(1), 1))).normalized(); t = s.cross(d) + d * k.j(.7); q = r * .11 + .045
        k.mesh("cloth", [p - s * q, p + t * q * 1.2, p + s * q, p - t * q * 1.2], [[0, 1, 2, 3]], [[(0, 0), (1, 0), (1, 1), (0, 1)]], tuple(x * (.55 + .42 * (d.z * .5 + .5)) for x in k.tint(k.r.choice(cols), .16)))
    k.lathe(c - V((0, 0, r * flat * .7)), [(0, 0), (r * .62, r * flat * .35), (r * .66, r * flat * .8), (0, r * flat * 1.4)], "cloth", tuple(x * .4 for x in cols[0]), 9, False)


GREENS = [(.36, .42, .20), (.42, .46, .21), (.29, .36, .19)]; GOLDS = [(.68, .50, .20), (.60, .44, .18), (.74, .57, .25)]; RUST = [(.58, .34, .18), (.50, .28, .16), (.64, .42, .20)]


def leafy(seed, cols, h=2., r=1.35):
    k = Kit(seed); top = V((k.j(.25), k.j(.2), h)); k.beam((0, 0, -.1), top, .34, .34, (.42, .32, .25), .04, taper=.6)
    for i in range(5):
        a = i * 1.257 + k.j(.4); p = top + V((math.cos(a) * r * .62, math.sin(a) * r * .62, .35 + k.r.random() * .5)); k.beam(top - V((0, 0, .4)), p, .15, .15, (.42, .32, .25), .03, taper=.5); leaves(k, p, r * k.r.uniform(.5, .72), 420, cols)
    leaves(k, top + V((0, 0, r * .95)), r * .72, 520, cols); return k


def pine(seed=7, h=5.2):
    k = Kit(seed); k.beam((0, 0, -.1), (0, 0, h * .8), .26, .26, (.40, .30, .24), .02, taper=.4)
    for i in range(7):
        z = .9 + i * (h - 1.1) / 7; r = 1.35 * (1 - i / 7.6)
        for q in range(26):
            a = q * math.tau / 26 + k.j(.12); d = V((math.cos(a), math.sin(a), 0)); p = V((0, 0, z + .75 + k.j(.08))); k.beam(p, p + d * r * k.r.uniform(.8, 1.08) - V((0, 0, .62 + k.j(.1))), .32, .07, k.r.choice([(.20, .28, .19), (.24, .32, .20), (.17, .24, .18)]), 0, mat="cloth", seg=1, taper=.35)
    return k


def bush():
    k = Kit(9)
    for x, y, r in ((0, 0, .5), (.5, .15, .4), (-.4, .2, .38)): leaves(k, (x, y, r * .7), r, 260, GREENS)
    return k


def fountain():
    k = Kit(11); k.wall = GREYSTONE; round_wall(k, 0, 0, 1.7, 0, .6); band(k, 0, 0, 1.68, .66, .34, .16); k.lathe((0, 0, .5), [(1.6, 0), (0, 0)], "glass", (1, 1, 1), 24, False)
    pale = (.78, .74, .68); k.lathe((0, 0, .1), [(.42, 0), (.36, .5), (.24, .7), (.22, 1.3), (.75, 1.6), (.82, 1.72), (.7, 1.7), (0, 1.66)], "stone", pale, 14, False); k.lathe((0, 0, 1.79), [(.7, 0), (0, 0)], "glass", (1, 1, 1), 14, False)
    k.lathe((0, 0, 1.7), [(.16, 0), (.13, .5), (.2, .62), (.1, .7)], "stone", pale, 10, False); crystal(k, 0, 0, 2.3, .8)
    for i in range(10): a = i * math.tau / 10 + .2; d = V((math.cos(a), math.sin(a), 0)); k.beam(d * .8 + V((0, 0, 1.78)), d * 1.05 + V((0, 0, .55)), .07, .04, (.70, .84, .92), 0, mat="cloth", seg=1)
    return k


def stall():
    k = Kit(13)
    for x in (-1.1, 1.1):
        for y, h in ((-.7, 1.9), (.7, 2.4)): k.beam((x, y, 0), (x, y, h), .1, .1, OAK, .01)
    n = 9; w = 2.7 / n
    for i in range(n): x = -1.35 + w * i; k.mesh("cloth", [(x, -1.05, 1.72), (x + w, -1.05, 1.72), (x + w, .85, 2.5), (x, .85, 2.5), (x, -1.07, 1.48), (x + w, -1.07, 1.48)], [[0, 1, 2, 3], [4, 5, 1, 0]], [[(0, 0), (1, 0), (1, 1), (0, 1)]] * 2, (.92, .86, .74) if i % 2 else BLUE)
    k.block((-1.2, -.8, .0), (1.2, -.1, .8), "wood", (.52, .38, .28)); k.block((-1.28, -.88, .8), (1.28, -.02, .88), "wood", OAK)
    for i, c in enumerate(((.80, .28, .16), (.88, .68, .20), (.44, .56, .22), (.72, .46, .20))):
        x = -.95 + i * .62; k.block((x - .24, -.75, .88), (x + .24, -.15, 1.0), "wood", (.60, .44, .30))
        for _ in range(9): p = V((x + k.j(.18), -.45 + k.j(.22), 1.0)); k.lathe(p, [(0, 0), (.08, .05), (.07, .12), (0, .15)], "cloth", k.tint(c), 6, False)
    k.barrel(1.75, -.3, .8); return k


def lamp():
    k = Kit(15); k.beam((0, 0, 0), (0, 0, 2.5), .13, .13, DARK, .008); k.beam((-.03, 0, 2.4), (.5, 0, 2.45), .09, .09, DARK, 0); k.beam((0, 0, 2.05), (.34, 0, 2.4), .06, .06, DARK, 0); k.lantern(.42, 0, 2.32); k.lights.append(((.42, -.25, 1.9), (1, .6, .25), 12, .1)); return k


def sign():
    k = Kit(17); k.beam((0, 0, 0), (.04, 0, 2.1), .13, .13, OAK, .01)
    for z, d, c in ((1.85, 1, OAK), (1.5, -1, (.55, .42, .32)), (1.16, 1, (.68, .52, .38))): k.beam((-.25 * d, -.09, z), (.8 * d, -.09, z + .04), .25, .05, c, .005, up=(0, -1, 0), taper=.75)
    return k


def cottage1():
    k = Kit(21, REED); x0, x1, D, H = -1.6, 1.2, 2.3, 1.9; white(k, x0, x1, 0, D, H); ridge_x(k, x0, x1, 0, D, H, 3.4, "white", o=.32, sag=.08); k.door((-.75, -.16, 0), *FRONT, .75, 1.55, col=(.34, .42, .46)); k.window((.4, -.1, 1.15), *FRONT, .5, .5, shutters=False, lit=True); bed(k, .1, 1.3, -.95, -.5); k.warp((.02, 0)); return k


def cottage2():
    k = Kit(22, SHAKE); k.dye = (.86, .78, .74); x0, x1, D, H = -1.5, 1.2, 2.5, 1.9; core(k, x0, x1, 0, D, 0, H); k.boardwall((x0, 0), (x1, 0), 0, H, (0, -1), (.54, .40, .30), .22); k.boardwall((x1, 0), (x1, D), 0, H, (1, 0), (.54, .40, .30), .22); ridge_y(k, x0, x1, 0, D, H, 3.5, "boards", o=.32, sag=.08)
    k.door((-.55, -.16, 0), *FRONT, .75, 1.6); k.window((.5, -.06, 1.2), *FRONT, .45, .5, shutters=False, lit=True); k.barrel(-1.3, -.45, .7); k.logs(1.45, .5, 3); k.warp((.02, 0)); return k


def cottage3():
    k = Kit(23, CLAY); x0, x1, D, H, F = -1.5, 1.2, 2.6, 1.9, 3.2; stone(k, x0, x1, 0, D, 0, H, [(.4, 1.2, 0, 1.6)]); k.door((-.7, 0, 0), *FRONT, .75, 1.6, col=(.34, .44, .36)); k.window((.55, -.12, 1.15), *FRONT, .45, .5, shutters=False, lit=True); timber(k, x0 - .1, x1 + .1, -.2, D, H + .05, F, 4, 3)
    ridge_y(k, x0 - .1, x1 + .1, -.2, D, F, 4.9, "timber", o=.32, sag=.06); k.window((-.15, -.32, 2.65), *FRONT, .5, .55, shutters=False, lit=True); k.warp((.015, 0)); return k


def garden():
    k = Kit(24); bed(k, -1.2, .1, -.2, .5); bed(k, -1.2, .1, .9, 1.6); bed(k, .5, 1.2, -.2, 1.6); fence(k, (-1.6, 2.0), (1.6, 2.0), (1.6, -.6)); return k


def hay():
    k = Kit(25)
    for x, y, r, h in ((0, 0, .75, 1.35), (1.25, .5, .55, .95)):
        k.lathe((x, y, 0), [(r * .9, 0), (r, h * .3), (r * .75, h * .7), (r * .3, h * .95), (0, h)], "cloth", (.66, .52, .24), 11)
        for _ in range(170): a = k.r.random() * 6.3; t = k.r.random(); q = r * (1 - t ** 2 * .75); p = V((x + math.cos(a) * q, y + math.sin(a) * q, h * t + .05)); k.beam(p, p + V((math.cos(a) * .12, math.sin(a) * .12, -.22)), .05, .03, k.r.choice([(.78, .62, .30), (.66, .52, .24), (.84, .70, .38)]), 0, mat="cloth", seg=1)
    return k


def bridge(slope=0):
    """Its deck runs across the picture; slope: how far it falls to the right, in degrees on the picture."""
    k = Kit(26, wall=GREYSTONE); r, u = math.cos(math.radians(slope)), -math.sin(math.radians(slope)) / math.sin(math.radians(45)); c, q = math.cos(math.radians(30)), .5; d = V((r * c - u * q, r * q + u * c, 0)).normalized(); s = V((-d.y, d.x, 0)); L = 5.8; w = 1.35; up = lambda t: .1 + .5 * math.sin(math.pi * t); n = 24; Z = V((0, 0, 1))
    at = lambda t, q: d * (t - .5) * L + s * q + Z * up(t)
    for i in range(n): t = (i + .5) / n; k.beam(at(t, -w), at(t, w), L / n - .02, .1, (.60, .46, .35), .006, seg=1)
    for q in (-w, w):
        for i in range(8): k.beam(at(i / 8, q) - Z * .14, at((i + 1) / 8, q) - Z * .14, .16, .22, DARK, 0, seg=1); k.beam(at(i / 8, q) + Z * .72, at((i + 1) / 8, q) + Z * .72, .1, .1, OAK, 0, seg=1)
        for i in range(5): t = i / 4; k.beam(at(t, q) - Z * .1, at(t, q) + Z * .85, .13, .13, OAK, .005, seg=1)
        for t in (.02, .98): k.stone(at(t, q) + s * (.0) - Z * .05, *FRONT, .5, .6, .3)
    return k


def well():
    k = Kit(27, CLAY, "medieval_blocks_05"); draw_well(k, 0, 0); return k


PROPS = {"well": well, "tree1": lambda: leafy(1, GOLDS), "tree2": lambda: leafy(2, GREENS, 2.3, 1.5), "tree3": lambda: leafy(3, RUST, 1.8, 1.15), "pine": pine, "bush": bush, "fountain": fountain, "stall": stall, "lamp": lamp, "sign": sign, "cottage1": cottage1, "cottage2": cottage2, "cottage3": cottage3, "garden": garden, "hay": hay, "bridge": bridge, "bridgeD": lambda: bridge(24), "bridgeU": lambda: bridge(-24)}
