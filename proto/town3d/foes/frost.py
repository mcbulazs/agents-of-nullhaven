"""The Frozen Reach: what lives and what keeps walking in the white north."""
from foekit import *
NAME = "The Frozen Reach"
M3 = lambda a, ax: Matrix.Rotation(math.radians(a), 3, ax)


@foe("Tuskjarl", "cruel")
def tuskjarl(p):                                                    # a walrus warlord, rune-carved tusks, a horned helm, a harpoon on a rope
    lean = p(0, idle2=1.2, windup=-9, slam=11, hurt=-12, exposed=18); hp = V({"windup": (-.8, .55, 1.45), "slam": (-.8, -.95, 1.2), "hurt": (-.8, .1, 1.1), "exposed": (-.7, -.3, .6)}.get(p.fr, (-.8, -.45, 1.0))); H = "6a5a50 matte"
    with at(Ro(lean, "X")):
        loft(H, [((0, .1, .2), .74, .6), ((0, .06, .75), .8, .66), ((0, 0, 1.25), .66, .52), ((0, -.05, 1.5), .42, .34)], 20, mod=lambda t, v: 1 + .06 * math.sin(t * 6 + v * 4))
        for k in range(6):
            for i in range(11): a = tau * (i + .5 * (k % 2)) / 11; chunk("4e4038 matte" if (i + k) % 3 else "7e6e62 matte", (math.cos(a) * (.76 - .05 * k), .06 + math.sin(a) * (.6 - .04 * k), .3 + .2 * k), (.13, .12, .08), 7, .4)
        for k in range(8): a = k * .8; slab("b0a08c matte", (math.cos(a) * .5, -.45 + .1 * math.sin(a), .5 + .1 * k), (R.uniform(-1, 1) * .3, -.5, .6), (1, 0, 0), [(0, -.01), (.2, -.015), (.3, 0), (.2, .012)], .012)
        for q in (-1, 1): worm("5a4a40 matte", [(q * .38, -.1, .38), (q * .5, -.4, .18), (q * .5, -.7, .05)], lambda t: .24 - .08 * t, 10); [ball("4e4038 matte", (q * .5 + (i - 1) * .1, -.78, .03), (.06, .08, .03), 6) for i in range(3)]
        tube("leather", [(-.7, -.1, .85), (-.1, -.55, .78), (.7, -.1, .85)], .06, 6); ball("brass", (-.1, -.55, .78), .09, 8)
        for q in (-1, 1):
            [chunk("black", (q * (.6 - .08 * k), -.02 - .03 * k, 1.38 + .04 * k), (.24 - .03 * k, .2, .06), 7, .15) for k in range(3)]
        for i in range(16): a = pi * (.15 + .7 * i / 15); ball("iron", (math.cos(a) * .65, -.12 - math.sin(a) * .3, 1.34 + .02 * (i % 2)), .035, 5)
        tufts("furgrey", lambda: (here((R.uniform(-.65, .65), R.uniform(-.45, .1), 1.35 + R.uniform(0, .12))), turn((R.uniform(-1, 1), -.3, .3))), (0, 0, -.4), .24, .022, 40, .5)
        ball(H, (0, -.28, 1.66), (.34, .32, .28), 14); ball("a8966e matte", (0, -.55, 1.5), (.26, .18, .15), 12); [ball("void", (q * .15, -.5, 1.72), (.06, .03, .035), 6) for q in (-1, 1)]; [ball("ice_g", (q * .15, -.525, 1.72), .016, 6) for q in (-1, 1)]
        ball("black", (0, -.3, 1.82), (.31, .3, .17), 12); slab("black", (0, -.52, 1.84), (0, 0, -1), (1, 0, 0), [(0, -.035), (.3, -.045), (.34, 0), (.3, .045), (0, .035)], .035); [spike("bone", (q * .3, -.3, 1.86), (q * .52, -.28, 2.12), .05, 6, (q * .06, 0, -.04)) for q in (-1, 1)]; ball("rust", (0, -.4, 1.99), .035, 5)
        tufts("bone", lambda: (here((R.uniform(-.2, .2), -.7, 1.5 + R.uniform(-.06, .02))), turn((R.uniform(-.7, .7), -1, -.3))), (0, -1, -.3), .16, .009, 18, .2)
        for q in (-1, 1):
            a = V((q * .14, -.65, 1.45)); b = V((q * .22, -.78, .4)); spike("d9cba6 matte", a, b, .07, 8, (0, -.1, 0)); [slab("ice_g", a.lerp(b, .2 + .17 * i) + V((q * .06, -.06, 0)), (q * .3, -.3, .1), (0, 0, 1), [(0, -.015), (.035, -.015), (.035, .015), (0, .015)], .008) for i in range(4)]
        worm(H, [(-.6, 0, 1.3), (-.82, -.05, 1.2), hp], lambda t: .2 - .08 * t, 10); ball(H, hp, (.14, .12, .12), 10); [ball("4e4038 matte", hp + V((-.03 + .045 * i, -.1, .06)), .03, 5) for i in range(4)]
        worm(H, [(.5, 0, 1.3), (.8, -.2, 1.0), (.72, -.5, .78)], lambda t: .18 - .07 * t, 9); ball(H, (.72, -.5, .78), (.13, .11, .11), 10)
        tube("wood", [hp + V((0, 1.1, 0)), hp + V((0, -1.4, 0))], .04, 6); spike("steel", hp + V((0, -1.4, 0)), hp + V((0, -2.0, 0)), .06, 5)
        for s in (-1, 1): slab("steel", hp + V((0, -1.5, 0)), (0, .5, s * .5), (1, 0, 0), [(0, -.015), (.14, -.03), (.24, 0), (.14, .02)], .015)
        tube("grip", [hp + V((0, 1.1, 0)), hp + V((.1, 1.0, -.4)), hp + V((.5, .5, -.8)), V((.7, -.2, .6)), V((.72, -.5, .8))], .018, 4)
        for i in range(5): ball("rust", hp + V((0, -.5 - .1 * i, 0)), .045, 6)


@foe("Driftwolf", "relentless")
def driftwolf(p):                                                   # a wolf of wind-blown snow around a rib cage of ice
    CUR[0] = T((.1, -.15, 0)) @ Ro(32, "Z") @ Sc(.9)
    fw = p(0, windup=.4, slam=-.55, hurt=.35, exposed=.2); dz = p(0, windup=-.22, slam=.22, exposed=-.3, idle2=.02); jaw = p(8, windup=2, slam=40, hurt=18, exposed=10)
    with at(T((0, fw, dz))):
        tube("ice", [(0, .6, .95), (0, .1, .98), (0, -.4, .95)], .03, 5); ball("ice_g", (0, -.1, .72), (.09, .1, .09), 8)
        for i in range(8):
            y = -.4 + .13 * i; w = .36 - .02 * abs(i - 3); [tube("ice", [(q * .02, y, .96), (q * w * .8, y, .92), (q * w, y, .66), (q * w * .6, y, .42), (q * .15, y, .3)], .024, 5, .6) for q in (-1, 1)]
        for i in range(46): a = R.uniform(0, tau); y = R.uniform(-.5, .75); k = 1 - .3 * abs(y - .1); c = (math.cos(a) * .3 * k + R.uniform(-.05, .05), y, .62 + math.sin(a) * .4 * k * (1 if a < pi else .6)); chunk("snow" if i % 3 else "frostcloth", c, (.09, .12, .08), 7, .45) if not (abs(c[0]) < .2 and -.38 < y < .35 and .45 < c[2] < .88) else None
        for k in range(10): chunk("snow", (R.uniform(-.2, .2), .62 + .12 * k, .95 - .07 * k + R.uniform(-.03, .03)), (.12 - .008 * k, .12, .08), 7, .45)
        worm("snow", [(0, .8, .9), (.15, 1.2, .8), (.4, 1.6, .85), (.9, 1.9, 1.0)], lambda t: .1 * (1 - .8 * t), 8)
    for q in (-1, 1):
        for j, (hy, py) in enumerate(((-.3, -.5), (.5, .6))):
            fr = j == 0; ft = V((q * .27, py + (fw * .8 if fr else fw * .4) + (-.4 if p.fr == "slam" and fr else 0), p(0, windup=.5 if fr else 0, slam=.35 if fr else 0))); hip = V((q * .24, hy + fw, .7 + dz)); kn = hip.lerp(ft, .5) + V((q * .06, .14 if not fr else .05, .12))
            worm("snow", [hip, kn, ft + V((0, 0, .04))], lambda t: .13 - .08 * t, 9, 4, lambda t, v: 1 + .15 * math.sin(t * 17)); [chunk("snow" if i % 2 else "ice", hip.lerp(ft, .15 + .22 * i) + V((R.uniform(-.04, .04), R.uniform(-.04, .04), 0)), (.07, .07, .08), 6, .5) for i in range(3)]
            [spike("ice", ft + V((0, 0, .03)), ft + V((.03 * (a - 1), -.12, -.03)), .016, 4) for a in range(3)]; [spike("snow", ft + V((0, .05 * a, .12)), ft + V((q * .1, .5 + .1 * a, .25 + .1 * a)), .03, 4) for a in (0, 1)]
    with at(T((0, -.8 + fw, .98 + dz)) @ Ro(p(0, windup=-8, slam=10, exposed=24), "X")):
        ball("snow", (0, .0, .02), (.2, .22, .19), 12); worm("snow", [(0, -.1, -.02), (0, -.3, -.04), (0, -.5, -.07)], lambda t: .13 - .08 * t, 9); ball("coal", (0, -.52, -.05), .035, 6)
        with at(T((0, -.1, -.08)) @ Ro(jaw, "X")): worm("frostcloth", [(0, 0, 0), (0, -.2, -.02), (0, -.4, -.02)], lambda t: .08 - .04 * t, 8); [spike("ice", (q * .05, -.12 - .08 * i, .0), (q * .05, -.13 - .08 * i, .09), .014, 4) for q in (-1, 1) for i in range(3)]
        [spike("ice", (q * .05, -.28 - .08 * i, -.07), (q * .05, -.29 - .08 * i, -.15), .014, 4) for q in (-1, 1) for i in range(2)]
        for q in (-1, 1): ball("void", (q * .1, -.22, .08), (.045, .03, .03), 6); ball("ice_g", (q * .1, -.235, .08), .02, 6); slab("ice", (q * .1, .05, .16), (q * .4, 0, 1), (0, 1, 0), [(0, -.09), (.2, -.04), (.3, 0), (.2, .04), (0, .09)], .03)
        tufts("snow", lambda: (here((R.uniform(-.2, .2), R.uniform(0, .2), R.uniform(-.1, .1))), turn((R.uniform(-1, 1), 1, 0))), (0, 1, .1), .28, .02, 12, .4)


@foe("Entombed Sentinel", "hide")
def sentinel(p):                                                    # a knight standing inside one big block of ice: only the sword arm and the legs are free
    fw = p(0, windup=.25, slam=-.4, hurt=.25, exposed=.1); tl = p(0, windup=-9, slam=12, hurt=-8, exposed=14); dz = p(0, idle2=.02, exposed=-.12)
    sw = {"windup": (V((-.9, .45, 1.95)), V((0, .1, 1))), "slam": (V((-.95, -.7, 1.45)), V((0, -1, -.05))), "hurt": (V((-.9, .1, 1.45)), V((0, .3, 1))), "exposed": (V((-.9, -.3, .9)), V((0, -.4, -1)))}.get(p.fr, (V((-.95, -.35, 1.3)), V((0, -.4, 1))))
    for q in (-1, 1):
        hip = V((q * .24, fw * .6, .6)); ft = V((q * .27, -.12 * q + (fw if q < 0 else fw * .3), 0)); kn = hip.lerp(ft, .5) + V((0, -.14, .0))
        worm("iron", [hip, kn, ft + V((0, 0, .12))], lambda t: .12 - .04 * t, 8); chunk("black", kn, (.1, .1, .09), 7, .2); loft("leather", [(ft + V((0, .04, .12)), .07, .07), (ft + V((0, -.02, .05)), .09, .08), (ft + V((0, -.2, .03)), .08, .05)], 8)
    with at(T((0, fw, .45 + dz)) @ Ro(tl, "X")):
        ICE = "9ab8c8 glass"; chunk(ICE, (0, 0, .9), (.62, .5, .95), 6, .04); chunk("86a6b8 glass", (.05, 0, 1.0), (.58, .46, .9), 6, .05)
        for i in range(14): a = R.uniform(0, tau); z = R.uniform(.05, 1.85); chunk("b8d0dc glass" if i % 2 else "6f90a4 glass", (math.cos(a) * .6, math.sin(a) * .46, z), (.08, .08, .07), 5, .3)
        for i in range(12): x = -.5 + .1 * i; spike("b8d0dc glass", (x, -.3 + .1 * math.sin(i * 2), 0), (x + R.uniform(-.03, .03), -.3 + .1 * math.sin(i * 2), -.15 - .22 * R.random() - .1 * (i % 3)), .035, 5)
        [spike("b8d0dc glass", (-.4 + .4 * k, .35, .05), (-.4 + .4 * k, .36, -.35), .04, 5) for k in range(3)]
        D = "27394a glass"; ball(D, (0, -.5, 1.55), (.17, .1, .19), 10); chunk(D, (0, -.5, 1.0), (.3, .08, .42), 6, .05); chunk(D, (0, -.5, .4), (.2, .08, .35), 6, .05); [chunk(D, (q * .34, -.5, 1.25), (.13, .08, .13), 6, .05) for q in (-1, 1)]; [ball("7cf0ea glow", (q * .06, -.605, 1.57), (.026, .012, .02), 6) for q in (-1, 1)]
        slab("1c2836 matte", (0, -.58, 1.5), (0, -1, 0), (1, 0, 0), [(0, -.12), (.02, -.12), (.02, .12), (0, .12)], .012); chunk("black", (-.55, -.2, 1.3), (.12, .1, .12), 6, .2)
    hand, dr = sw; hand = hand + V((0, fw, 0)); dr = dr.normalized(); worm("iron", [V((-.55, fw - .05, 1.5 + dz)), V((-.8, fw - .12, 1.4)).lerp(hand, .4), hand], lambda t: .11 - .04 * t, 9); chunk("black", hand, (.08, .08, .08), 7, .2)
    tube("grip", [hand - dr * .12, hand + dr * .06], .026, 5); slab("steel", hand + dr * .08, dr, V((1, 0, 0)), [(-.02, -.1), (.02, -.12), (.02, .12), (-.02, .1)], .03); slab("steel", hand + dr * .1, dr, V((1, 0, 0)), [(0, -.032), (.5, -.04), (.95, -.03), (1.1, 0), (.95, .03), (.5, .04), (0, .03)], .012)
    for i in range(4): crystal("b8d0dc glass", hand + dr * (.3 + .2 * i), hand + dr * (.3 + .2 * i) + V((-.05, 0, .08)) + perp(dr) * .06, .02, 4)
    ball("rust", hand - dr * .14, .035, 6)


@foe("Lanternmoth", "hide")
def lanternmoth(p):                                                 # a furred moth with ragged frosted wings, a cold lantern held in its legs
    fl = p(24, idle2=12, windup=58, slam=-8, hurt=44, exposed=-26); fw = p(0, windup=.35, slam=-.7, hurt=.3); tl = p(-4, windup=-14, slam=34, hurt=-20, exposed=22); dz = p(0, idle2=.04, windup=.1, slam=-.25, exposed=-.35)
    with at(T((0, fw, 1.15 + dz)) @ Ro(tl, "X")):
        ball("4a4a52 matte", (0, 0, 0), (.26, .3, .34), 12); ball("4a4a52 matte", (0, -.22, .34), (.17, .16, .15), 12); ball("4a4a52 matte", (0, .24, -.2), (.2, .26, .22), 12)
        tufts("c8c8c4 matte", lambda: (here((R.uniform(-.24, .24), R.uniform(-.28, .3), R.uniform(-.28, .3))), turn((R.uniform(-1, 1), R.uniform(-.5, .3), R.uniform(-.2, .6)))), (0, 0, .2), .13, .014, 70, .8)
        tufts("e6eef6 matte", lambda: (lambda a: (here((math.cos(a) * .2, -.2 + math.sin(a) * .15, .22)), turn((math.cos(a), math.sin(a) * .5 - .3, -.5))))(R.uniform(0, tau)), (0, 0, -.5), .2, .018, 34, .7)
        [(ball("void", (q * .08, -.355, .36), (.04, .025, .04), 6), ball("6aa0a0 glow", (q * .08, -.375, .36), .017, 6)) for q in (-1, 1)]
        for q in (-1, 1):
            worm("a8966e matte", [(q * .05, -.3, .46), (q * .2, -.4, .7), (q * .4, -.36, .95)], lambda t: .022, 6, 3); [spike("cfe0ec matte", (q * (.07 + .1 * i), -.33 - .03 * i, .5 + .08 * i), (q * (.2 + .1 * i), -.36 - .03 * i, .58 + .1 * i), .012, 4) for i in range(4)]
            for k in range(2):
                with at(T((q * .2, .02, .15 - .25 * k)) @ Ro(-q * (fl if k == 0 else fl * .7), "Y")):
                    pg = [(0, -.05), (.4, .0), (.8, .1), (1.1, .12), (1.45, .35), (1.5, .55), (1.62, .7), (1.35, .78), (1.4, 1.05), (1.0, 1.0), (.9, 1.25), (.55, 1.0), (.3, .75), (.1, .4)] if k == 0 else [(0, 0), (.4, -.15), (.75, -.4), (.95, -.62), (.8, -.9), (.62, -.78), (.5, -1.0), (.25, -.7), (.15, -.4)]
                    slab("22262f matte", (0, 0, 0), (q, 0, 0), (0, 0, 1), pg, .02); c = (.25, .3) if k == 0 else (.1, -.1)
                    for i in range(len(pg) - 1):
                        tri = [c, pg[i], pg[i + 1]]; cx = sum(a for a, b in tri) / 3; cy = sum(b for a, b in tri) / 3; (i % 5 == 3) or slab("8aa4b6 glass" if (i + k) % 2 else "5f7a90 glass", (0, 0, 0), (q, 0, 0), (0, 0, 1), [(cx + (a - cx) * .8, cy + (b - cy) * .8) for a, b in tri], .05)
                    for i in range(1, len(pg) - 1, 2): d = V((pg[i][0] - c[0], pg[i][1] - c[1], 0)); L = d.length; [slab("dfeaf2 matte", V((q * (c[0] + d.x * .25), 0, c[1] + d.y * .25)), (q * (d.x * .8 + s * d.y * .15), 0, d.y * .8 - s * d.x * .15 * q * 0), (0, 1, 0), [(0, -.01), (L * .35, -.01), (L * .35, .01), (0, .01)], .01) for s in (0,)]
        for a in range(6): tube("iron", [(math.cos(tau * a / 6) * .13, -.1 + .02 * math.cos(tau * a / 6), -.62), (math.cos(tau * a / 6) * .2, -.1, -.85), (math.cos(tau * a / 6) * .13, -.1, -1.08)], .014, 4)
        tube("iron", [(math.cos(a) * .2, -.1 + .08 * math.sin(a), -.85) for a in [tau * i / 12 for i in range(12)]], .014, 4, close=True); tube("iron", [(0, -.1, -.58), (0, -.1, -.5)], .02, 4); ball("9ad8e8 glow", (0, -.1, -.85), (.1, .1, .13), 10)
        for q in (-1, 1):
            for j in range(3): tube("3a3f52 matte", [(q * .12, -.15 + .12 * j, -.1), (q * (.3 + .05 * j), -.2 + .1 * j, -.4 - .05 * j), (q * (.17 + .02 * j), -.15 + .05 * j, -.7 - .05 * j)] if j < 2 else [(q * .12, .1, -.1), (q * (.3), .1, -.4), (q * .28, .15, -.9)], .022, 4, .6)


@foe("Drift Hag", "cruel")
def drifthag(p):                                                    # a snow hag who drags a sled of icicles by her hair and swings it
    lean = p(22, idle2=24, windup=14, slam=34, hurt=10, exposed=40); S, rot = {"windup": (V((.5, 1.25, 1.55)), -35), "slam": (V((-.7, -1.2, .45)), 80), "hurt": (V((.45, 1.1, .12)), 5), "exposed": (V((.4, 1.5, .1)), 0)}.get(p.fr, (V((.4, 1.45, .12)), 0))
    CUR[0] = T((-.15, -.15, 0)) @ Ro(20, "Z"); hd = Ro(lean, "X") @ V((0, -.02, 1.48)); hand = Ro(lean, "X") @ V((-.52, -.62 + (-.3 if p.fr == "slam" else 0), .85))
    with at(Ro(lean, "X")):
        rag("frostcloth", (0, 0, .03), (.5, .42), (0, 0, 1.3), (.22, .2), 10, .4, .008, .13, 3); loft("cloth_k", [((0, 0, .05), .36, .3), ((0, 0, 1.3), .2, .18)], 14); rag("cloth_grey", (0, 0, .4), (.5, .45), (0, 0, .95), (.4, .36), 7, .5, .008, .1, 8, (0, .7))
        ball("furgrey", (0, .02, 1.3), (.3, .22, .12), 10); tufts("furgrey", lambda: (here((R.uniform(-.28, .28), R.uniform(-.2, .15), 1.32)), turn((R.uniform(-1, 1), R.uniform(-1, 1), .4))), (0, 0, -.2), .18, .02, 26, .6)
        [crystal("ice", (q * .25, 0, 1.35), (q * .32 + R.uniform(-.05, .05), R.uniform(-.1, .1), 1.62 + R.uniform(0, .15)), .035, 5) for q in (-1, 1) for _ in range(3)]
        ball("pale", (0, -.07, 1.5), (.13, .14, .16), 10); spike("pale", (0, -.2, 1.5), (0, -.36, 1.36), .035, 5, (0, 0, -.05)); [ball("void", (q * .06, -.17, 1.54), (.035, .025, .03), 6) for q in (-1, 1)]; [ball("ice_g", (q * .06, -.19, 1.54), .016, 6) for q in (-1, 1)]
        ball("frostcloth", (0, .04, 1.58), (.2, .2, .16), 10); rag("furwhite", (0, .02, 1.5), (.18, .18), (0, .05, 1.0), (.3, .3), 7, .6, .008, .2, 5, (.3, .95))
        worm("pale", [(-.22, 0, 1.25), (-.45, -.22, 1.1), (-.55, -.45, .95), V((-.52, -.62, .85)) + V((0, -.3 if p.fr == "slam" else 0, 0))], lambda t: .06 - .025 * t, 8); [spike("pale", (-.52, -.63, .85), (-.52 + .03 * a, -.82, .8 - .02 * a), .016, 4) for a in (-1, 0, 1)]
        tube("darkwood", [(-.52, -.6, 0), (-.5, -.62, .9), (-.5, -.6, 1.75)], .03, 5); [spike("ice", (-.5, -.6, 1.75), (-.5 + .05 * a, -.65 - .1 * a, 2.2 + .1 * abs(a)), .035, 5) for a in (-1, 0, 1)]; [spike("ice", (-.5, -.6, 1.7), (-.5 + .12 * a, -.6, 1.4), .02, 4) for a in (-1, 1)]
    pts = [hd, hd + V((0, .45, -.1)), (hd + S) * .5 + V((0, 0, .25 + (.5 if p.fr in ("windup", "slam") else 0))), S + V((0, 0, .15))]
    for k in range(4): worm("ghostpale" if k % 2 else "ghostcloth", [q + V((.02 * k, 0, .02 * k)) for q in pts], lambda t: .03 - .012 * t, 6, 6)
    with at(T(S) @ Ro(rot, "X")):
        slab("wood", (0, 0, 0), (0, 1, 0), (1, 0, 0), [(-.7, -.3), (.7, -.3), (.8, .3), (-.7, .3)], .07); [tube("darkwood", [(q * .3, -.95, .2), (q * .3, -.7, -.02), (q * .3, .7, -.02), (q * .3, .82, .1)], .03, 5) for q in (-1, 1)]; [tube("darkwood", [(q * .3, y, -.02), (q * .3, y, .05)], .03, 4) for q in (-1, 1) for y in (-.5, 0, .5)]
        for i in range(15): x = R.uniform(-.28, .28); y = R.uniform(-.6, .6); spike("ice" if i % 3 else "deepice", (x, y, .05), (x + R.uniform(-.06, .06), y + R.uniform(-.1, .1), .35 + R.uniform(0, .55)), .045, 5)
        chunk("cloth_grey", (.1, .3, .2), (.2, .15, .13), 7, .3); [chunk("snow", (R.uniform(-.25, .25), R.uniform(-.55, .55), .08), (.1, .1, .05), 6, .4) for _ in range(5)]


@foe("Barrow Mammoth", "gate")
def mammoth(p):                                                     # a shaggy mammoth carrying a ruined watchtower strapped on with ropes, torn banners
    CUR[0] = T((-.2, .2, 0)) @ Ro(30, "Z") @ Sc(.72)
    pitch = p(0, windup=-6, slam=8, hurt=-5, exposed=8); fw = p(0, windup=.3, slam=-.55, hurt=.35, exposed=.1); hs = V({"windup": (0, .25, .5), "slam": (0, -.45, -.4), "hurt": (0, .3, .0), "exposed": (0, 0, -.5)}.get(p.fr, (0, 0, .03 if p.fr == "idle2" else 0))); wind = p(0, idle2=.25, windup=.6, slam=-.5, hurt=.4)
    FUR, FD = "4e3a30 matte", "3a2c28 matte"
    for q in (-1, 1):
        for y in (.8, -.45):
            top = V((q * .48, y + fw * .5, 1.0)); ft = V((q * .48, y + (-.35 if p.fr == "slam" and y < 0 else 0) + (.25 if p.fr == "windup" and y < 0 else 0), 0))
            loft(FUR, [(top, .3, .3), (top.lerp(ft, .5), .23, .23), (ft + V((0, 0, .15)), .2, .2)], 10); [spike(FD, top.lerp(ft, R.uniform(.05, .5)) + V((math.cos(a) * .24, math.sin(a) * .24, 0)), top.lerp(ft, R.uniform(.7, .98)) + V((math.cos(a) * .27, math.sin(a) * .27, 0)), .03, 4) for a in [tau * i / 11 for i in range(11)]]
            [spike("oldbone", ft + V((.09 * (i - 1) * 1.4, -.17, .08)), ft + V((.09 * (i - 1) * 1.4, -.26, .02)), .035, 5) for i in range(3)]
    with at(T((0, fw, 0)) @ Ro(pitch, "X")):
        loft(FUR, [((0, 1.35, .95), .5, .5), ((0, .7, 1.1), .68, .66), ((0, -.1, 1.4), .76, .84), ((0, -.6, 1.3), .66, .78), ((0, -.95, 1.0), .5, .6)], 18, mod=lambda t, v: 1 + .05 * math.sin(t * 8 + v * 5))
        ball(FUR, (0, -.2, 2.05), (.5, .5, .32), 12)
        tufts(FD, lambda: (lambda y, a: (here((math.sin(a) * (.62 + .18 * (1 - abs(y - .0)) * .6), y, 1.1 + .5 * (1 - abs(y + .1) * .35) + math.cos(a) * (.55 + .2 * (1 - abs(y + .1))))), turn((math.sin(a), 0, -.5))))(R.uniform(-.9, 1.3), R.uniform(0, tau) if R.random() < .6 else R.uniform(0, 2.4)), (0, 0, -1), .5, .032, 200, .4)
        tufts("2e2220 matte", lambda: (lambda y, a: (here((math.sin(a) * .7, y, 1.2 + math.cos(a) * .6)), turn((math.sin(a), 0, -.5))))(R.uniform(-.8, 1.2), R.uniform(0, 2.5)), (0, 0, -1), .6, .035, 60, .3)
        [chunk("snow", (R.uniform(-.35, .35), -.7 + .2 * i + R.uniform(-.05, .05), 2.2 - .12 * abs(i - 1.5) + R.uniform(-.1, 0)), (.16, .16, .05), 6, .4) for i in range(9)]
        for q in (-1, 1): tube("grip", [(q * .75, 1.0 - .3, 1.0), (q * .6, .4, 1.9), (0, .35, 2.15)], .035, 5); tube("grip", [(q * .7, .5, .6), (q * .78, .5, 1.3), (q * .5, .45, 1.95)], .03, 5)
        with at(T((0, .3, 2.15)) @ Ro(8, "Y")):
            for k in range(4):
                r = .46 - .02 * k
                for i in range(12): a = tau * (i + .5 * (k % 2)) / 12; chunk("stone" if (i * 5 + k) % 4 else "darkstone", (math.cos(a) * r, math.sin(a) * r, .1 + .16 * k), (.15, .15, .1), 7, .15)
            for i in range(12): a = tau * i / 12; (i in (2, 3, 8)) or chunk("stone", (math.cos(a) * .42, math.sin(a) * .42, .8 + .06 * (i % 2)), (.1, .1, .12), 6, .2)
            slab("darkwood", (-.46, -.1, .3), (0, 0, 1), (0, 1, 0), [(0, -.1), (.3, -.1), (.3, .1), (0, .1)], .05); ball("ember", (-.47, .1, .4), (.03, .05, .09), 8)
            tube("grip", [(-.46, -.3, .1), (-.2, -.46, .7), (.3, -.4, .7), (.46, -.2, .1)], .03, 5); [chunk("snow", (R.uniform(-.35, .35), R.uniform(-.35, .35), .9), (.1, .1, .05), 6, .5) for _ in range(5)]
            for (x, y), h in (((-.4, -.25), 1.3), ((.3, .3), 1.1)):
                tube("darkwood", [(x, y, .6), (x, y, .6 + h)], .03, 5); T0 = V((x, y, .6 + h - .06)); slab("6a2a26 matte", T0, (-.9 + wind * .3 if x < 0 else .9 - wind * .3, .3 * wind, -.35 - .1 * wind), (0, 0, 1), [(0, -.02), (.3, -.04), (.55, -.05), (.7, -.16), (.8, -.1), (.95, -.24), (1.05, -.12), (1.0, -.3), (.8, -.38), (.6, -.3), (.45, -.34), (.2, -.22), (0, -.2)], .012)
            slab("5a2420 matte", (x, y, .6 + h - .06), (0, 0, -1), (1, 0, 0), [(0, -.04), (.2, -.04), (.45, -.02), (.7, -.07), (.9, -.03), (.75, .2), (.55, .3), (.62, .42), (.3, .3), (.1, .36), (0, .3)], .012)
        for q in (-1, 1): worm(FUR, [(q * .52, -.7, 1.7), (q * .68, -1.0, 1.4)], lambda t: .08, 6)
    with at(T(hs + V((0, fw, 0)))):
        loft(FUR, [((0, -.7, 1.55), .5, .5), ((0, -1.05, 1.3), .45, .5), ((0, -1.4, 1.05), .32, .36)], 14); chunk(FUR, (0, -.95, 1.95), (.38, .32, .26), 8, .2); [ball("void", (q * .3, -1.3, 1.2), (.05, .03, .04), 6) for q in (-1, 1)]; [ball("ember", (q * .32, -1.33, 1.2), .02, 6) for q in (-1, 1)]
        for q in (-1, 1): slab(FD, (q * .45, -.95, 1.5), (q * .6, .1, -.4), (0, 1, 0), [(0, -.12), (.2, -.18), (.35, -.1), (.3, .1), (.1, .14)], .03)
        tufts(FD, lambda: (here((R.uniform(-.4, .4), R.uniform(-1.2, -.7), R.uniform(1.3, 2.0))), V((0, 0, 1))), (0, 0, -.5), .3, .03, 40, .8)
        worm("5a4a40 matte", [(0, -1.5, 1.1), (0, -1.8, .75), (0, -1.75, .35), (0, -2.05, .2)], lambda t: .17 - .09 * t, 10, 4, lambda t, v: 1 + .1 * math.sin(v * 45))
        for q in (-1, 1): spike("d9cba6 matte", V((q * .3, -1.4, .9)), V((q * .8, -2.3, 1.3)), .08, 8, (0, 0, -.45))
