"""The smithy, one recipe per level. The forge shelter is there from the start; the house and its chimney grow beside it."""
from kit import Kit, OAK, DARK, GREY, ROOF, OLDROOF


def shelter(k, old, w=3.3, d=2.8, eave=2.4, top=3.45, x0=.0):
    X = x0 + w; cols = OLDROOF if old else ROOF
    for x in ((x0 + .1, X - .1) if old else (X - .1,)):
        for y in (.05, d): k.beam((x + k.j(.05), y, -.05), (x + k.j(.09), y, eave + .1), .2, .2, OAK, .045)
        k.beam((x, .1, 1.45), (x + (.65 if x < 1 else -.65), .1, eave + .05), .11, .11, OAK, .02)
    k.beam((x0 - .1, .05, eave - .02), (X + .2, .05, eave - .06), .19, .2, OAK, .02); k.beam((x0 - .1, d, eave + .1), (X + .2, d, eave + .1), .19, .2, OAK, .03)
    for x in (x0 + .1, X - .1):
        k.beam((x, .05, eave), (x, d, eave), .16, .18, OAK, .02); k.beam((x, d / 2, eave + .15), (x, d / 2, top - .05), .14, .14, OAK, .02)
    k.boardwall((x0, d), (X, d), 0, eave + .1, (0, -1), GREY if old else OAK)
    k.boardwall((X - .02, d), (X - .02, d * .52), 0, 1.25 if old else 1.2, (1, 0), GREY if old else OAK, ragged=.09)
    lx = x0 - (.35 if old else -.02); o = .3; dz = o * (top - eave) / (d / 2)
    P = k.roof((lx, -o, eave - dz + .12), (X + .4, -o, eave - dz + .12), (lx, d / 2, top + .1), (X + .4, d / 2, top + .1), .24 if old else .13, cols, holes=.02 if old else 0, rag=.09 if old else .05)
    k.roof((X + .4, d + o, eave - dz + .12), (lx, d + o, eave - dz + .12), (X + .4, d / 2, top + .1), (lx, d / 2, top + .1), .24 if old else .13, cols, row=.3, width=.4)
    k.ridge(P, cols[0])
    for s in (-1, 1): k.beam((X + .38, d / 2 + s * (d / 2 + o), eave - dz + .05), (X + .38, d / 2, top + .03), .2, .06, DARK, .02, up=(1, 0, 0))
    for i in range(7): x = x0 + .1 + i * (w - .2) / 6; k.beam((x, -o + .06, eave - dz - .02), (x, .5, eave + .2), .09, .1, OAK, .01)


def yard(k, level):
    k.anvil(.75, -.75, 1.05); k.barrel(3.05, -.45, 1., True)
    if level < 5: k.logs(3.62, 1.2, 4)
    if level >= 3: k.logs(3.62, .9, 5); k.barrel(3.6, -.1, .8)
    # tools on the back wall, and one leaning by the post
    for i, x in enumerate((2.35, 2.6, 2.85)): k.beam((x, 2.72, 1.15), (x + .03, 2.72, 1.75), .04, .04, OAK, 0); k.beam((x - .1, 2.7, 1.75 - i * .02), (x + .13, 2.7, 1.75), .1, .08, (.55, .56, .6), 0, mat="iron")
    k.beam((3.42, -.02, 0), (3.28, .02, 1.25), .045, .045, OAK, .01); k.beam((3.12, .02, 1.25), (3.45, .02, 1.27), .13, .12, (.55, .56, .6), 0, mat="iron")


def level1():
    k = Kit(11, "reed_roof_04"); shelter(k, True); k.forge(1.55, 1.15, 1.35, 1.); yard(k, 1)
    k.beam((-.55, .35, .02), (-.1, .5, 1.3), .25, .04, GREY, .01); k.beam((-.6, .75, .02), (-.1, .8, 1.5), .22, .04, GREY, .01)
    k.warp((.03, 0), .09); return k


W, D = 3.5, 3.5                                                     # the house: x from -W to 0, y from Y0 to D
Y0 = -.35


def house_roof(k, y0, y1, xl, xr, eave, top, o=.42, sag=.14):
    m = (xl + xr) / 2; dz = o * (top - eave) / (m - xl)
    P = k.roof((xr + o, y0 - .4, eave - dz + .1), (xr + o, y1 + .3, eave - dz + .1), (m, y0 - .4, top + .1), (m, y1 + .3, top + .1), sag)
    k.roof((xl - o, y1 + .3, eave - dz + .1), (xl - o, y0 - .4, eave - dz + .1), (m, y1 + .3, top + .1), (m, y0 - .4, top + .1), sag)
    k.ridge(P, ROOF[2], 10)
    for s, x in ((-1, xl), (1, xr)): k.beam((x + s * o, y0 - .4, eave - dz + .04), (m - s * .03, y0 - .4, top + .06), .24, .07, DARK, .02, up=(0, -1, 0))
    k.beam((m, y0 - .5, top - .12), (m, y0 + .3, top - .12), .17, .2, DARK, 0)


def level3():
    k = Kit(23, "roof_slates_02"); H, T = 2.35, 4.15; shelter(k, False)
    k.stonewall((-W, Y0), (0, Y0), 0, H, (0, -1), [(.55, 1.55, 0, 2.0), (2.25, 2.95, 1.0, 1.75)])
    k.stonewall((0, Y0), (0, D), 0, H, (1, 0)); k.stonewall((-W, D), (-W, Y0), 0, H, (-1, 0))
    k.door((-W + 1.05, Y0, 0), (1, 0, 0), (0, -1, 0)); k.window((-W + 2.6, Y0, 1.38), (1, 0, 0), (0, -1, 0), shutters=False)
    k.beam((-W - .1, Y0 - .02, H + .05), (.1, Y0 - .02, H + .05), .2, .22, DARK, .02)
    k.boardwall((-W, Y0), (0, Y0), H + .1, lambda x: H + (T - H) * (1 - abs(x - W / 2) / (W / 2)), (0, -1), OAK, .23)
    k.poly([(0, Y0, H), (0, D, H), (0, D, H + .2), (0, Y0, H + .2)], "wood", (.2, .14, .1))
    house_roof(k, Y0, D, -W, 0, H, T); k.chimney(.42, 2.25, 0, 5.35, 1.15, 1.0, .74, 3.3)
    k.forge(1.65, 1.2, 1.35, 1.0); yard(k, 3)
    k.stone((-W + 1.05, Y0 - .02, .05), (1, 0, 0), (0, -1, 0), 1.3, .16, .4)
    k.warp((.014, 0)); return k


def level5():
    k = Kit(35); H, F, T = 2.4, 4.65, 6.55; J = .3; shelter(k, False)
    k.stonewall((-W, Y0), (0, Y0), 0, H, (0, -1), [(.55, 1.55, 0, 2.0), (2.2, 3.0, .95, 1.8)])
    k.stonewall((0, Y0), (0, D), 0, H, (1, 0)); k.stonewall((-W, D), (-W, Y0), 0, H, (-1, 0))
    k.door((-W + 1.05, Y0, 0), (1, 0, 0), (0, -1, 0), col=(.26, .40, .42)); k.window((-W + 2.6, Y0, 1.38), (1, 0, 0), (0, -1, 0), .7, .8, shutters=False, lit=True)
    y = Y0 - J; xl, xr = -W - .12, .15                              # the upper floor stands out over the lower
    for i in range(8): x = xl + .12 + i * (xr - xl - .24) / 7; k.beam((x, y - .1, H + .05), (x, Y0 + .4, H + .05), .15, .17, DARK, .008)
    L = xr - xl
    k.frame((xl, y), (xr, y), H + .15, F, (0, -1), [.08, L * .33, L * .67, L - .08], [(.12, L * .31, 1), (L - .12, L * .69, 1)], rail=None)
    k.frame((xr, y), (xr, D), H + .15, F, (1, 0), [.08, 1.0, 1.95, 2.9, D - y - .08], [(.15, .95, 1), (D - y - .15, 2.95, 1)])
    k.window(((xl + xr) / 2, y - .1, 3.62), (1, 0, 0), (0, -1, 0), .82, .95, lit=True, shutters=False)
    k.window((xr + .1, y + 1.47, 3.7), (0, 1, 0), (1, 0, 0), .55, .8, shutters=False)
    m = (xl + xr) / 2; g = (T - F) / (m - xl)
    k.poly([(xl, y, F), (xr, y, F), (m, y, T)], "plaster", (.97, .88, .72))
    k.beam((m, y - .03, F), (m, y - .03, T - .1), .17, .13, DARK, .02, up=(0, -1, 0)); k.beam((xl + .75, y - .03, F + .72), (xr - .75, y - .03, F + .72), .15, .12, DARK, .02, up=(0, -1, 0))
    for s in (-1, 1): k.beam((m + s * 1.0, y - .03, F), (m + s * .12, y - .03, F + .72), .13, .1, DARK, .02, up=(0, -1, 0))
    house_roof(k, y, D, xl, xr, F, T); k.chimney(.62, 2.35, 0, 7.55, 1.2, 1.05, .74, 4.6)
    k.forge(1.75, 1.2, 1.35, 1.0); yard(k, 5)
    k.sign((xl - .02, y + .1, 3.3), (-1, 0, 0)); k.lantern(-W + 1.8, Y0 - .16, 1.9)
    k.stone((-W + 1.05, Y0 - .02, .05), (1, 0, 0), (0, -1, 0), 1.3, .16, .45)
    k.warp((.008, 0)); return k


LEVELS = {1: level1, 3: level3, 5: level5}
