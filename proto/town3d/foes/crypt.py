"""The Quiet Crypts: stained bone, wax, rust and the things that will not lie still."""
from foekit import *
NAME = "The Quiet Crypts"
BN, BD, BG = "b3a274 matte", "8a7b58 matte", "9b968a matte"


def bone(a, b, r, m=BN): tube(m, [a, b], r, 6); ball(m, a, r * 1.8, 6); ball(m, b, r * 1.8, 6)     # a thin shaft with knobbed ends


def skull(c, r, yaw=0, g="ember"):                                  # a prop: cranium, cheekbones, big dark sockets with a small glow deep in them, teeth
    with at(T(c) @ Ro(yaw, "Z")):
        ball(BN, (0, 0, 0), (r, r * 1.05, r * .95), 10); ball(BD, (0, -.4 * r, -.55 * r), (.6 * r, .5 * r, .3 * r), 8); ball(BD, (0, -.3 * r, -.95 * r), (.5 * r, .45 * r, .17 * r), 7)
        for sx in (-1, 1): ball(BG, (sx * .66 * r, -.45 * r, -.32 * r), (.2 * r, .3 * r, .18 * r), 6); ball("void", (sx * .38 * r, -.94 * r, .08 * r), (.3 * r, .1 * r, .3 * r), 8); ball(g, (sx * .38 * r, -1.0 * r, .08 * r), max(.03, .1 * r), 6)
        ball("void", (0, -.97 * r, -.3 * r), (.1 * r, .06 * r, .16 * r), 6)
        if r >= .08:
            for i in range(6): x = (i - 2.5) * .15 * r; spike(BN, (x, -.78 * r, -.78 * r), (x, -.83 * r, -.98 * r), max(.012, .04 * r), 4); spike(BN, (x, -.62 * r, -1.1 * r), (x, -.66 * r, -.95 * r), max(.012, .04 * r), 4)


@foe("Bier Walker", "relentless")
def coffin(p):                                                      # a coffin carried on four thin bone legs, a skull in its half-open lid and a rusty sword out of it
    y = p(0, windup=.25, slam=-.3, hurt=.2); dz = p(0, idle2=.03, windup=.05, slam=-.08, exposed=-.25); tilt = p(0, windup=-9, slam=12, hurt=-10, exposed=10); st = p(0, idle2=.04, windup=.15, slam=-.2)
    hand = V(p((-.3, -.95, 1.3), windup=(-.3, -.2, 1.9), slam=(-.28, -1.3, 1.2), hurt=(-.3, -.5, 1.4), exposed=(-.28, -.8, .9))); bd = V(p((0, -1, .35), windup=(0, .5, 1), slam=(0, -1, -.05), hurt=(0, -.6, .8), exposed=(0, -.4, -1))).normalized()
    cp = [(-.95, .3), (-.5, .58), (.35, .52), (.95, .26)]
    def cw(yy):
        for (a, u), (b, v) in zip(cp, cp[1:]):
            if yy <= b: return u + (v - u) * (yy - a) / (b - a)
        return cp[-1][1]
    ch = lambda yy: cw(yy) * .6; top = lambda yy: ch(yy) * .87
    for i, (sx, sy) in enumerate(((-1, -.55), (1, -.55), (-1, .55), (1, .55))):
        H = V((sx * .5, sy, 1.15 + dz)); K = V((sx * .95, sy * 1.15, 1.75)); F = V((sx * .8, sy * 1.3 + (-1) ** i * st, 0)); bone(H, K, .03); bone(K, F, .028, BD)
        for a in (-.5, 0, .5): spike(BN, F, F + V((math.sin(a) * .14, -.2, .02)), .022, 4)
    with at(T((0, y, 1.2 + dz)) @ Ro(tilt, "X")):
        loft("darkwood", [((0, yy, 0), cw(yy), ch(yy)) for yy in (-.95, -.5, .35, .95)], 6, sub=0)
        for yy in (-.62, -.05, .45): tube("rust", [(math.cos(k * pi / 3) * cw(yy) * 1.04, yy, math.sin(k * pi / 3) * ch(yy) * 1.04) for k in range(6)], .028, 4, close=True)
        for yy in (-.8, -.3, .15, .6): tube("wood", [(-cw(yy) * .5, yy, top(yy) * 1.01), (cw(yy) * .5, yy, top(yy) * 1.01)], .012, 3)
        tube("brass", [(0, -.45, top(-.45) * 1.03), (0, .3, top(.3) * 1.03)], .03); tube("brass", [(-.14, -.1, top(-.1) * 1.03), (.14, -.1, top(-.1) * 1.03)], .03)
        slab("void", (0, -.8, top(-.8) * 1.0 + .01), (0, 1, 0), (1, 0, 0), [(0, -.17), (.5, -.2), (.5, .2), (0, .17)], .03); slab("darkwood", (.12, -.45, top(-.5) + .06), (0, 1, .2), (1, 0, 0), [(0, -.2), (.5, -.22), (.5, .22), (0, .2)], .03)
        skull((0, -.7, top(-.7) + .05), .11, 0)
        for sx in (-1, 1):
            for yy, L in ((-.5, .8), (.1, .65), (.55, .9)): slab(BG, (sx * cw(yy) * .86, yy, top(yy) * .9), (sx * .5, 0, -1), (0, 1, 0), [(0, -.2), (0, .2), (L, .18), (L * .6, .1), (L, .05), (L * .7, -.04), (L * .95, -.12)], .015)
        S = V((-.18, -.55, top(-.55))); H = hand - V((0, y, 1.2 + dz)); E = bend(S, H, .42, .42, (-1, 0, .5)); bone(S, E, .028); bone(E, H, .025, BD); [tube(BN, [H, H + V((a * .03, -.09, -.05))], .014, 4) for a in (-1, 0, 1)]
        slab("rust", H + bd * .06, bd, V((1, 0, 0)), [(0, -.05), (.5, -.05), (.56, -.034), (.9, -.045), (1.2, -.04), (1.36, 0), (1.2, .04), (.9, .045), (.56, .03), (0, .05)], .025)
        tube("rust", [H + V((-.13, 0, 0)), H + V((.13, 0, 0))], .03); tube("leather", [H - bd * .02, H + bd * .1], .03)


@foe("Candle King", "hide")
def lich(p):                                                        # a gaunt lich on a gothic throne drowned in dripping wax and candles
    lean = p(0, idle2=2, windup=-10, slam=14, hurt=-12, exposed=20); k = p(0, slam=1)
    hand = V(p((-.5, -.45, 1.0), windup=(-.5, .0, 1.7), slam=(-.45, -.95, 1.0), hurt=(-.5, -.2, 1.1), exposed=(-.5, -.4, .75))); sd = V(p((0, 0, 1), windup=(0, .5, 1), slam=(0, -1, .3), hurt=(0, 0, 1), exposed=(0, -.3, .7))).normalized()
    DKW, WAX, WX2, ROBE = "2c2428 matte", "a89a74 matte", "8e8160 matte", "3a3238 matte"
    def candle(c, h): c = V(c); tube(WAX, [c, c + V((0, 0, h))], .035, 6); ball("fire", c + V((0, 0, h + .04)), (.03, .03, .06), 6); worm(WAX, [c + V((0, 0, h - .02)), c + V((.035, 0, h - .12)), c + V((.04, 0, h - .2))], lambda t: .02, 5, 3)
    slab(DKW, (0, -.35, .08), (1, 0, 0), (0, 1, 0), [(-1.0, -.85), (1.0, -.85), (1.0, .85), (-1.0, .85)], .16); slab(DKW, (0, .0, .24), (1, 0, 0), (0, 1, 0), [(-.8, -.6), (.8, -.6), (.8, .65), (-.8, .65)], .16)
    slab(DKW, (0, .15, .57), (1, 0, 0), (0, 1, 0), [(-.55, -.4), (.55, -.4), (.55, .4), (-.55, .4)], .5)
    slab(DKW, (0, .5, .3), (0, 0, 1), (1, 0, 0), [(0, -.55), (1.1, -.55), (1.3, -.5), (1.5, -.3), (1.72, 0), (1.5, .3), (1.3, .5), (1.1, .55), (0, .55)], .12)
    tube("4a3c40 matte", [(-.4, .43, .9), (-.4, .43, 1.4), (0, .43, 1.85), (.4, .43, 1.4), (.4, .43, .9)], .022, 4); [tube("4a3c40 matte", [(x, .43, .7), (x, .43, 1.75 - abs(x) * 1.2)], .02, 4) for x in (-.2, 0, .2)]
    for sx in (-1, 1): spike(DKW, (sx * .55, .5, 1.3), (sx * .55, .5, 2.05), .06, 5); slab(DKW, (sx * .55, .0, .75), (1, 0, 0), (0, 1, 0), [(-.1, -.4), (.1, -.4), (.1, .4), (-.1, .4)], .1)
    for i in range(14): x = R.uniform(-.55, .55); g = R.gauss(0, .06); worm(WAX if i % 3 else WX2, [(x, .42, R.uniform(1.4, 1.9) - abs(x)), (x + g, .43, 1.1), (x + g, .44, .5 + R.random() * .2)], lambda t: .045 - .02 * t, 7, 3)
    [chunk(WAX if i % 3 else WX2, (R.uniform(-.9, .9), R.uniform(-.8, .3), R.uniform(.12, .5)), (.15, .13, .1), 8, .4) for i in range(26)]
    [worm(WAX, [(x, -.75, .1), (x + .03, -.8, .06), (x + .03, -.85, .0)], lambda t: .04, 6, 3) for x in (-.8, -.4, 0, .5, .9)]
    for x, yy, h in ((-.9, -.65, .35), (-.7, -.5, .18), (-.35, -.75, .28), (.5, -.7, .4), (.8, -.55, .22), (.95, -.3, .3), (-.55, .0, .3), (-.57, .22, .15), (.55, .0, .35), (.55, -.2, .18)): candle((x, yy, .16 if abs(x) > .7 or yy < -.4 else .85 if abs(x) > .5 else .32), h)
    for x, h in ((-.45, .3), (-.25, .25), (0, .3), (.25, .25), (.45, .3)): candle((x, .5, 1.62 - abs(x) * .6 + .0), h) if False else candle((x, .5, 1.5 - abs(x) * .45 + .2), h)
    with at(T((0, .05, .65)) @ Ro(lean, "X")):
        loft(ROBE, [((0, .1, 0), .36, .28), ((0, .05, .3), .28, .22), ((0, -.02, .65), .3, .2)], 12); rag(ROBE, (0, 0, .15), (.38, .36), (0, -.35, -.5), (.55, .55), folds=7, tear=.5, arc=(.5, 1))
        [chunk(WAX, (sx * .33, .0, .66), (.18, .15, .1), 8, .4) for sx in (-1, 1)]; chunk(WX2, (.1, -.2, .2), (.2, .1, .1), 8, .4)
        hd = V((0, -.08, .9)); skull(hd, .14, 0); tube("7a6a3a metal", [hd + V((math.cos(a) * .15, math.sin(a) * .15, .12)) for a in [tau * i / 10 for i in range(10)]], .02, 5, close=True)
        for x, yy, hh in ((-.13, -.08, .2), (0, 0, .3), (.13, -.08, .2), (-.07, .12, .16), (.08, .12, .14)): candle(hd + V((x, yy, .14)), hh)
        S = V((-.36, 0, .62)); H = hand - V((0, .05, .65)); E = bend(S, H, .45, .45, (-1, .2, -.3)); bone(S, E, .028, BD); bone(E, H, .025); [tube(BN, [H, H + V((a * .03, -.1, -.05))], .014, 4) for a in (-1, 0, 1)]
        tube("brass", [H - sd * .35, H + sd * .75], .025); [tube("brass", [H + sd * .75, H + sd * .75 + V((x * .2, 0, .05))], .02) for x in (-1, 1)]
        for x in (-.2, 0, .2): candle(H + sd * .8 + V((x, 0, .05)), .08)
        for i in range(5): ball(WAX, H + sd * (.75 + .2 * i) + V((0, 0, -.05 * i)), max(.012, .05 * k * (1 - i * .15)), 6)


@foe("Bone Peacock", "hide")
def peacock(p):                                                     # a rib-cage bird in dark feathers, its fan two rows of long ribs with a glowing skull at each tip
    y = p(0, windup=.2, slam=-.35, hurt=.2); spread = p(1, idle2=1.04, windup=1.2, slam=.7, hurt=.8, exposed=.5); lean = p(0, windup=-14, slam=22, hurt=-16, exposed=26); fan = p(0, windup=-8, slam=38, hurt=-18, exposed=45)
    with at(T((0, y, 0))):
        for sx in (-1, 1): hip = V((sx * .15, .1, .65)); kn = V((sx * .19, -.14, .4)); ft = V((sx * .17, -.16 + (sx < 0) * p(0, slam=-.1), .03)); bone(hip, kn, .025, BD); bone(kn, ft, .022, BD); [spike(BN, ft, ft + V((a * .11, -.2, .0)), .02, 4) for a in (-1, 0, 1)]; spike(BN, ft, ft + V((0, .1, .02)), .02, 4)
        with at(T((0, .1, .7)) @ Ro(lean, "X")):
            for i in range(6):                                      # a cage of ribs
                yy = .26 - .09 * i
                for sx in (-1, 1): tube(BN if i % 2 else BD, [(sx * .03, yy, .34), (sx * .27, yy - .02, .3 - .04 * abs(i - 2)), (sx * .26, yy - .04, .1), (sx * .06, yy - .08, -.02)], .02, 5)
            tube(BD, [(0, .3, .34), (0, -.25, .38)], .025, 5); tube(BN, [(0, -.2, .3), (0, -.34, .1), (0, -.3, -.06)], .03, 6)
            for i in range(26): a = R.uniform(-1, 1); yy = R.uniform(-.1, .38); slab("26222e matte", (a * .26, yy, .37 - .05 * abs(a)), (0, .7, -.6), (1, 0, 0), [(0, -.045), (.14, -.06), (.24, 0), (.14, .06), (0, .045)], .015)
            nk = [V(q) for q in path([(0, -.12, .32), (0, -.28, .5), (0, -.2, .78), (0, -.34, 1.0), (0, -.32, 1.16)], 3)]; tube(BD, nk, .028, 6, .6); [ball(BN, q, .042 - .0008 * i, 6) for i, q in enumerate(nk[::2])]
            hd = V((0, -.36, 1.22)); ball(BN, hd, (.09, .13, .09), 10); spike(BD, hd + V((0, -.1, -.01)), hd + V((0, -.32, -.09)), .045, 6); spike(BN, hd + V((0, -.12, -.04)), hd + V((0, -.26, -.14)), .025, 5)
            for sx in (-1, 1): ball("void", hd + V((sx * .07, -.06, .03)), (.04, .02, .04), 7); ball("teal", hd + V((sx * .075, -.075, .03)), .028, 6)
            [spike(BD, hd + V((0, .04, .08)), hd + V((x, .1, .3)), .015, 4) for x in (-.04, 0, .04)]
            with at(T((0, .22, .2)) @ Ro(fan, "X")):
                for row, (n, L0, yo) in enumerate(((19, 1.2, 0), (12, .78, -.06))):
                    for i in range(n):
                        a = math.radians((i - (n - 1) / 2) * (7.4 if row == 0 else 11.4) * spread); L = L0 + .12 * math.cos(a * 1.5) + .04 * (i % 2); e = V((math.sin(a) * L, yo - .12 * abs(a), math.cos(a) * L)); bone(V((0, yo, 0)), e, .018, BN if i % 2 else BD)
                        skull(e + V((0, -.02, .02)), .055 if row == 0 else .05, 0, "teal")


@foe("Gravedigger", "cruel")
def digger(p):                                                      # a gaunt ghoul with a lantern on a hooked staff, a spade, and gravestones roped to its back
    y = p(0, windup=.2, slam=-.35, hurt=.25); lean = p(0, windup=-16, slam=26, hurt=-14, exposed=34); sw = p(0, idle2=.04)
    hand = V(p((-.5, -.45, .85), windup=(-.5, .15, 1.9), slam=(-.5, -.7, 1.2), hurt=(-.5, .05, 1.1), exposed=(-.45, -.35, .45))); bd = V(p((0, -.3, -1), windup=(0, .6, .9), slam=(0, -.6, -.8), hurt=(0, 0, -1), exposed=(0, -.5, -1))).normalized()
    SK, CT, RP = "7a6a58 matte", "2e2a2a matte", "9c8a62 matte"
    with at(T((0, y, 0))):
        for sx in (-1, 1): hp = V((sx * .17, .1, .85)); kn = V((sx * .2, -.16, .45)); ft = V((sx * .2, -.1, .04)); tube(SK, [hp, kn, ft], .075, 8, .6); ball(SK, kn, .07, 8); ball(CT, ft + V((0, -.08, .03)), (.09, .16, .05), 8); [spike(BN, ft + V((a * .05, -.2, .03)), ft + V((a * .06, -.3, .0)), .02, 4) for a in (-1, 0, 1)]
        with at(T((0, .1, .85)) @ Ro(lean, "X")):
            loft(CT, [((0, .05, 0), .27, .22), ((0, 0, .3), .3, .24), ((0, -.1, .6), .24, .22)], 12); rag(CT, (0, .05, .5), (.3, .24), (0, .1, -.4), (.42, .32), folds=7, tear=.5, seed=4)
            ball(SK, (0, .2, .52), (.28, .24, .2), 10)
            for i, (x, z, a) in enumerate(((-.12, .42, -9), (.12, .52, 11), (0, .75, 3))):
                with at(T((x, .28, z)) @ Ro(a, "Y")): slab("stone" if i != 1 else "mossy", (0, 0, 0), (0, .15, 1), (1, 0, 0), [(0, -.13), (.45, -.13), (.55, -.08), (.6, 0), (.55, .08), (.45, .13), (0, .13)], .06); tube("darkstone", [(-.05, .03, .3), (.05, .03, .3)], .015, 4)
            for q in (-1, 1): tube(RP, [(q * .1, .3, .78), (q * .3, .06, .72), (q * .1, -.19, .45), (-q * .3, .0, .25), (-q * .1, .3, .35)], .02, 4)
            hd = V((0, -.3, .78)); ball(CT, hd + V((0, .05, .03)), (.18, .2, .2), 10); ball("void", hd + V((0, -.17, -.01)), (.12, .06, .14), 8); [ball("fire", hd + V((x, -.215, .02)), .028, 6) for x in (-.05, .05)]
            [spike(BN, hd + V((x, -.15, -.12)), hd + V((x, -.17, -.2)), .016, 4) for x in (-.05, 0, .05)]
            S = V((-.3, 0, .55)); H = hand - V((0, y, .85)); tube(SK, [S, bend(S, H, .5, .5, (-1, .3, -.4)), H], .055, 8, .5); [spike(BN, H, H + V((a * .04, -.12, -.06)), .018, 4) for a in (-1, 0, 1)]
            S2 = V((.3, 0, .55)); H2 = V((.4, -.5, .15)); tube(SK, [S2, bend(S2, H2, .5, .5, (1, .2, -.4)), H2], .055, 8, .5)
            tube("darkwood", [H - bd * .5, H + bd * 1.05], .028, 6); slab("iron", H + bd * 1.0, bd, V((1, 0, 0)), [(0, -.12), (.3, -.15), (.4, 0), (.3, .15), (0, .12)], .03)
            tube("darkwood", [(.4, -.5, -.85), (.4, -.5, 1.0), (.4, -.7, 1.15), (.4, -.9, 1.05)], .03, 6); tube("iron", [(.4, -.9, 1.05), (.4, -.9, .92)], .015, 4)
            L = V((.4, -.9, .77 + sw)); loft("brass", [(L + V((0, 0, -.14)), .1, .1), (L + V((0, 0, .12)), .07, .07)], 6, sub=0, cap=True); ball("fire", L + V((0, 0, -.01)), (.06, .06, .09), 8); ball("brass", L + V((0, 0, .16)), .05, 6)


@foe("Shackled Wraith", "relentless")
def wraith(p):                                                      # a ghost bound in heavy chains, its many robes tearing away to mist
    z = p(0, idle2=.05, windup=.12, slam=-.04, hurt=.1, exposed=-.18); y = p(0, windup=.25, slam=-.3, hurt=.3, exposed=.05); lean = p(0, windup=-8, slam=14, hurt=-12, exposed=18)
    e = V(p((-.5, -.2, .4), windup=(-.55, .8, 2.0), slam=(-.45, -1.5, 1.2), hurt=(-.45, .3, .6), exposed=(-.45, -.1, .25))); sag = p(.12, windup=.1, slam=.02, hurt=.2)
    PAL = ("a4b0ae ghost", "8a9898 ghost", "6f8084 ghost", "9aa8a6 ghost")
    def link(c, d, k): c, d = V(c), V(d).normalized(); u = perp(d); w = d.cross(u).normalized(); w2 = u if k % 2 else w; tube("iron", [c + d * math.cos(a) * .07 + w2 * math.sin(a) * .04 for a in [tau * i / 8 for i in range(8)]], .016, 4, close=True)
    def chain(a, b, n):
        a, b = V(a), V(b)
        for i in range(n): link(a.lerp(b, (i + .5) / n), b - a, i)
    def lock(c):                                                    # a big brass padlock, .2 m
        c = V(c); loft("brass", [(c + V((0, 0, -.1)), .1, .05), (c + V((0, 0, .08)), .1, .05)], 8, sub=0); tube("iron", [c + V((-.06, 0, .07)), c + V((-.06, 0, .16)), c + V((0, 0, .2)), c + V((.06, 0, .16)), c + V((.06, 0, .07))], .022, 5); ball("void", c + V((0, -.05, -.03)), (.02, .01, .035), 5)
    with at(T((0, y, z)) @ T((0, 0, .8)) @ Ro(lean, "X") @ T((0, 0, -.8))):
        loft(PAL[2], [((0, 0, .5), .42, .36), ((0, 0, 1.0), .34, .3), ((0, -.04, 1.5), .31, .26), ((0, -.1, 1.8), .2, .2)], 16)
        for i in range(4): rag(PAL[i], (0, 0, 1.6 - .12 * i), (.3 - .01 * i, .26), (0, 0, .4 - .1 * i), (.5 + .07 * i, .45 + .06 * i), folds=8 + i, tear=.5 + .1 * i, seed=i, amp=.16)
        for i in range(16): a = tau * i / 16 + .2; r = .5 + .1 * (i % 3); worm(PAL[i % 3], [(math.cos(a) * r * .8, math.sin(a) * r * .7, .45), (math.cos(a) * r, math.sin(a) * r * .8, .2 - .05 * (i % 4)), (math.cos(a) * (r + .15), math.sin(a) * (r + .1) * .8 + .1, -.1 - .1 * (i % 3))], lambda t: .03 * (1 - .7 * t) + .01, 7, 3)
        ball(PAL[1], (0, -.08, 1.88), (.2, .22, .26), 12); ball("void", (0, -.26, 1.84), (.1, .06, .17), 10); [ball("c8f0e8 glow", (x, -.31, 1.88), .03, 6) for x in (-.05, .05)]; ball("void", (0, -.3, 1.7), (.05, .03, .07), 6)
        chain((-.32, -.3, 1.72), (.32, -.3, 1.0), 9); chain((.32, -.3, 1.72), (-.32, -.3, 1.0), 9); lock((0, -.33, 1.34)); chain((-.3, -.3, 1.0), (.3, -.3, 1.0), 6); lock((.28, -.3, .92))
        for sx in (-1, 1):
            S = V((sx * .26, -.05, 1.6)); H = V((sx * .1, -.4, 1.25)) if sx > 0 else V((-.12, -.4, 1.3)); tube(PAL[1], [S, V((sx * .36, -.25, 1.35)), H], .045, 8, .5); ball("iron", H + V((sx * .04, 0, .02)), .05, 6)
            for j in range(5): tube("b3a274 matte", [H, H + V(((j - 2) * .03, -.1, -.03)), H + V(((j - 2) * .045, -.22, -.1))], .012, 4)
        H0 = V((-.12, -.4, 1.3)); pts = [H0.lerp(e, t) + V((0, 0, -sag * 4 * t * (1 - t) * (e - H0).length)) for t in [i / 12 for i in range(13)]]
        for i in range(12): link((pts[i] + pts[i + 1]) / 2, pts[i + 1] - pts[i], i)
        lock(pts[-1] + V((0, 0, .1))); ball("iron", pts[-1], .07, 8)
        chain((.1, -.4, 1.25), (.22, -.25, .5), 5); ball("brass", (.22, -.25, .42), .08, 7)


@foe("Ossuary Bull", "gate")
def bull(p):                                                        # a huge bull made of hundreds of bones and skulls over a dark core
    y = p(.1, windup=.3, slam=-.2, hurt=.35, exposed=.15); hd = p(0, idle2=2, windup=-14, slam=34, hurt=-18, exposed=30); dz = p(0, idle2=.03, windup=.05, slam=-.05, exposed=-.3)
    cen = lambda s: V((0, -.9 + 2.1 * s, 1.55 + .3 * math.sin(pi * min(1, s * 1.6)) * (1 - s) - .25 * s ** 2)); wd = lambda s: .08 + .67 * math.sin(pi * (.06 + .88 * s) ** .8) ** .8; ht = lambda s: .09 + .72 * math.sin(pi * (.05 + .9 * s) ** .8) ** .8
    sur = lambda s, a, k=1: cen(min(.99, max(.01, s))) + V((math.cos(a) * wd(min(.99, max(.01, s))) * k, 0, math.sin(a) * ht(min(.99, max(.01, s))) * k))
    with at(T((0, y, dz))):
        grid("241c1a matte", lambda u, v: sur(v, u * tau), 20, 18, True)
        for row, k in enumerate((1.06, 1.12)):
            for i in range(12):
                s = .14 + .062 * i + .03 * row
                for lo, hi in ((.5, 1.28), (-.28, .5)): tube((BN, BD, BG)[(i + row) % 3], [sur(s, pi * (lo + (hi - lo) * j / 8), k) for j in range(9)], .036 - .008 * row, 5)
        for i in range(80): s = R.uniform(.05, .95); a = R.uniform(.4, 1.3) * pi if i % 4 else R.uniform(-.3, .5) * pi; bone(sur(s, a, 1.09), sur(s + R.uniform(.05, .14), a + R.uniform(-.4, .4), 1.09), .022, (BN, BD, BG)[i % 3])
        for i in range(18): s = R.uniform(.1, .88); side = i < 12; a = pi * R.uniform(.72, 1.2) if side else pi * R.uniform(.4, .6); skull(sur(s, a, 1.07), .1 + .01 * (i % 3), -90 if side else 0)
        tube(BD, [sur(s / 20, pi * .5, 1.1) for s in range(1, 20)], .05, 6)
        for sx in (-1, 1):
            for yy, th in ((-.62, .05), (.62, .045)):
                H = V((sx * .45, yy, 1.35)); K = V((sx * .5, yy + (-.12 if yy < 0 else .18), .7 + p(0, windup=.1 if yy < 0 and sx < 0 else 0))); F = V((sx * .5, yy - (.05 if yy < 0 else 0) + p(0, slam=-.1 if sx < 0 and yy < 0 else 0), .0))
                for j in range(4): o = V((math.cos(j * pi / 2) * .075, math.sin(j * pi / 2) * .075, 0)); bone(H + o, K + o * 1.3, th, (BN, BD, BG, BN)[j]); bone(K + o * 1.3, F + o * .8, th * .9, (BD, BN, BN, BG)[j])
                for q in (.2, .5, .8): tube(BG, [H.lerp(K, q) + V((math.cos(a) * .12, math.sin(a) * .12, 0)) for a in [tau * i / 8 for i in range(8)]], .015, 4, close=True)
                ball(BD, K, .14, 8); ball(BN, F + V((0, -.04, .06)), (.12, .16, .07), 8)
        with at(T((0, -1.0, 1.75)) @ Ro(hd, "X")):
            loft(BN, [((0, -.1, -.05), .34, .3), ((0, -.5, -.18), .3, .24), ((0, -.95, -.4), .2, .17), ((0, -1.18, -.52), .19, .13)], 10); loft(BD, [((0, -.5, -.42), .17, .08), ((0, -.9, -.6), .14, .07)], 8)
            for sx in (-1, 1):
                ball(BG, (sx * .3, -.55, -.25), (.1, .2, .1), 6); ball("void", (sx * .2, -.5, -.06), (.09, .07, .09), 8); ball("ember", (sx * .2, -.56, -.06), .035, 6); tube(BD, [(sx * .1, -.5, .06), (sx * .26, -.52, .05)], .03, 5)
                H = [V(q) for q in path([(sx * .3, -.05, .05), (sx * .62, -.1, .12), (sx * .95, -.3, .5), (sx * .7, -.5, .95)], 4)]; tube(BN, H, .09, 8, .15); [ball("241c1a matte", H[i], (.03, .03, .012), 5) for i in (4, 8, 12)]
            for i in range(10): x = -.14 + .031 * i; spike(BN, (x, -1.1, -.52), (x, -1.12, -.66), .02, 4)
            tube(BD, [(0, 0, .3), (0, .1, .1)], .05, 6)
        tube(BD, [sur(.95, pi * .5, 1.0), sur(1.0, pi * .5, 1.0) + V((0, .4, -.1)), V((0, 1.65, .5))], .03, 6, .5); bone(V((0, 1.5, .5)), V((0, 1.65, .5)), .03)
