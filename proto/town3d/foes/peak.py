"""The Storm Peaks: thunder, prayer flags and high cold wind."""
from foekit import *
NAME = "The Storm Peaks"


@foe("Thunderhorn Drummer", "relentless")
def drummer(p):                                                     # a ram-man with drums strapped all round him
    lean = p(0, windup=-12, slam=15, hurt=-14, exposed=20); y = p(0, windup=.2, slam=-.3, hurt=.2, exposed=-.05)
    for q in (-1, 1):                                               # goat legs, hocks bent back, split hooves
        hip = V((q * .16, y * .6, .88)); ft = V((q * .19, -.12 * (q < 0) + y * .5, .02)); hock = bend(hip, ft, .5, .46, V((0, 1, .0)))
        worm("furdark", [hip, hock, ft + V((0, -.02, .12)), ft], lambda t: .15 - .08 * t, 10); spike("darkstone", ft + V((-.06, -.14, .08)), ft + V((-.02, -.2, 0)), .045, 5); spike("darkstone", ft + V((.06, -.14, .08)), ft + V((.02, -.2, 0)), .045, 5)
        tufts("furbrown", lambda: (hip.lerp(hock, R.random()) + V((R.uniform(-.1, .1), R.uniform(-.1, .1), 0)), V((q, 0, 0))), (0, 0, -1), .12, .02, 14, .4)
    with at(T((0, y, .88)) @ Ro(lean, "X") @ T((0, 0, -.88))):
        loft("furbrown", [((0, 0, .8), .22, .18), ((0, 0, 1.1), .3, .22), ((0, 0, 1.45), .38, .24), ((0, 0, 1.58), .22, .17)], 16); loft("leather", [((0, 0, .84), .23, .19), ((0, 0, .9), .23, .19)], 14, sub=0)
        tufts("furbrown", lambda: (V((R.uniform(-.3, .3), R.uniform(-.2, -.1), R.uniform(1.2, 1.5))), V((0, -1, 0))), (0, -1, -.3), .14, .02, 26, .3)
        d1 = V((0, -.4, 1.02)); loft("darkwood", [(d1 + V((0, .13, 0)), .34, .34), (d1 - V((0, .13, 0)), .34, .34)], 22, sub=0); ball("cloth_w", d1 + V((0, -.135, 0)), (.31, .03, .31), 18)
        for k in range(10): a = tau * k / 10; tube("rust", [d1 + V((math.cos(a) * .3, -.13, math.sin(a) * .3)), d1 + V((math.cos(a + .3) * .3, .13, math.sin(a + .3) * .3))], .012, 4)
        for q in (-1, 1): ball("rust", d1 + V((0, -.13, 0)), (.35, .02, .35), 20) if q < 0 else None
        d2 = V((-.5, -.05, .86)); loft("darkwood", [(d2 + V((.12, 0, 0)), .2, .2), (d2 - V((.12, 0, 0)), .2, .2)], 18, (0, 1, 0), sub=0); ball("cloth_w", d2 + V((-.125, 0, 0)), (.03, .19, .19), 14); ball("brass", d2 + V((-.14, 0, 0)), (.01, .04, .04), 8)
        d3 = V((.5, .0, 1.05)); loft("darkwood", [(d3 + V((.1, 0, 0)), .16, .16), (d3 - V((.1, 0, 0)), .16, .16)], 16, (0, 1, 0), sub=0); tube("leather", [V((0, 0, 1.58)), V((-.3, -.2, 1.05)), V((-.34, -.3, .86))], .03); tube("leather", [V((0, 0, 1.58)), V((.3, -.1, 1.1)), V((.4, 0, 1.05))], .03)
        for q in (-1, 1):
            s = V((q * .38, 0, 1.46)); h = V((q * p(.22, windup=.3, slam=.16, exposed=.3), p(-.5, windup=-.1, slam=-.66, hurt=-.2), p(1.5, windup=2.05, slam=1.37, hurt=1.6, exposed=1.1)))
            worm("furbrown", [s, bend(s, h, .42, .44, V((q, .3, -.3))), h], lambda t: .13 - .06 * t, 10); ball("furdark", h, .07, 8); tube("wood", [h + V((0, .12, -.04)), h + V((0, -.36, .1))], .02, 6); ball("violet", h + V((0, -.38, .1)), .05, 8); ball("white", h + V((0, -.38, .1)), .03, 6)
        hd = V((0, -.1, 1.82)); worm("furbrown", [(0, 0, 1.55), (0, -.04, 1.68), hd], lambda t: .15, 10)
        with at(T(hd) @ Ro(p(0, slam=14, windup=-10, exposed=28, hurt=-18), "X")):
            ball("furtan", (0, -.04, .02), (.14, .2, .15), 14); worm("furtan", [(0, -.1, .0), (0, -.24, -.03), (0, -.34, -.08)], lambda t: .1 - .04 * t, 10); ball("void", (0, -.4, -.08), (.035, .03, .03), 6)
            for q in (-1, 1):
                ball("yellow", (q * .1, -.17, .06), .032, 8); slab("furtan", (q * .13, .02, .08), (q, 0, -.2), (0, 1, 0), [(0, -.04), (.2, .02), (.1, .09), (0, .06)], .02)
                pts = []
                for i in range(15): t = i / 14; th = math.radians(100 - 300 * t); r = .27 * (1 - .5 * t); pts.append((q * (.14 + .12 * math.sin(pi * t)), .04 + r * math.cos(th), .1 + r * math.sin(th) - .05))
                worm("oldbone", pts, lambda t: .058 * (1 - .75 * t) + .008, 8)
                for i in range(1, 8): ball("bone", V(pts[min(len(pts) - 1, i * 2)]) * 1, .03 * (1 - i / 10) + .012, 5) if i % 2 else None


@foe("Prayer-Flag Wyrm", "hide")
def kite(p):                                                        # a kite-dragon of bone, paper and lightning
    hy = p(-.35, windup=.55, slam=-.95, hurt=.3, exposed=.2); hz = p(1.7, windup=1.95, slam=1.3, hurt=1.4, exposed=.55, idle2=1.74)
    head = V((0, hy, hz)); spine = [V((.1, .95, .05)), V((.35, .6, .1)), V((.25, .1, .25)), V((0, .2, .65)), V((-.1, .25 + hy * .3, 1.05)), V((0, hy * .6 + .1, hz * .75)), head + V((0, .12, -.1))]
    pts = path(spine, 5)
    for i, c in enumerate(pts): t = i / len(pts); ball("bone", c, .13 - .06 * t * 0 + .03 * math.sin(pi * t) - .03 * (1 - t > .8) - .03 * t, 8)
    for i in range(0, len(pts) - 2, 2):                              # ribs and spine ridge
        c = pts[i]; d = (pts[i + 1] - pts[i]).normalized(); x = V((1, 0, 0))
        for q in (-1, 1): tube("oldbone", [c + V((q * .06, 0, .0)), c + V((q * .2, 0, -.04)), c + V((q * .24, 0, -.2))], .014, 5)
        spike("bone", c + V((0, 0, .1)), c + V((0, .02, .26)), .02, 4)
    with at(T(head) @ Ro(p(0, slam=22, windup=-14, exposed=30, hurt=-20), "X")):
        ball("bone", (0, -.05, 0), (.15, .24, .13), 12); worm("bone", [(0, -.2, -.02), (0, -.34, -.04), (0, -.5, -.06)], lambda t: .09 - .05 * t, 8); worm("oldbone", [(0, -.2, -.1), (0, -.35, -.12), (0, -.5, -.1)], lambda t: .04, 6)
        [spike("bone", (x, -.48 + i * .04, -.08), (x, -.47 + i * .04, -.17), .012, 4) for i, x in enumerate((-.03, .03, -.03, .03))]
        for q in (-1, 1):
            ball("ember", (q * .09, -.2, .06), .035, 8); spike("oldbone", (q * .08, .02, .08), (q * .2, .22, .3), .035, 5, (0, 0, .06)); tube("oldbone", [(q * .09, -.4, -.04), (q * .2, -.55, -.1), (q * .3, -.58, -.28), (q * .28, -.5, -.42)], .01, 4)
        if p.fr == "slam": tube("yellow", [(0, -.52, -.06), (-.1, -.78, -.02), (.08, -.98, -.1), (-.06, -1.2, -.04), (.04, -1.4, -.1)], .03, 5); tube("white", [(0, -.52, -.06), (-.1, -.78, -.02), (.08, -.98, -.1), (-.06, -1.2, -.04), (.04, -1.4, -.1)], .014, 4)
    for q, s in ((-1, 1.), (1, .9)):                                 # two sails of paper on bone spars
        b = V((q * .12, .34, .75)); tip = V((q * .95, .55 + p(0, windup=.2), 1.4 + p(0, windup=.3) + (p.fr == "exposed") * -.8)); tube("oldbone", [b, tip], .028, 6); tube("oldbone", [b, V((q * 1.1, .6, .25))], .022, 6)
        slab("d2a45e matte", b, V((q, .2, .0)), (0, 0, 1), [(0, 0), (.9, .72), (.94, .3), (.8, -.1), (.55, -.2), (.3, -.34)], .014); slab("cloth_r", b, V((q, .2, .0)), (0, 0, 1), [(.3, -.34), (.55, -.2), (.8, -.1), (.8, -.16), (.55, -.28), (.3, -.4)], .02)
        for k in range(4): tube("oldbone", [b + V((q * .08 * k, 0, 0)), b.lerp(tip, .25 + .22 * k) + V((0, 0, -.5 + .08 * k))], .013, 4)
        for k in range(5): a = V((q * (.6 + .09 * k), .55, .55 + .13 * k)); slab(["cloth_r", "cloth_y", "cloth_t", "cloth_w", "cloth_n"][k], a + V((0, 0, .1)), V((0, 0, -1)), V((1, 0, 0)), [(0, -.07), (.28, -.06), (.36, 0), (.28, .06), (0, .07)], .012)
    for i in range(6): a = V((-.12 + .1 * i, .95 + i * .08, .1)); slab(["cloth_r", "cloth_y", "cloth_t", "cloth_w", "cloth_n", "cloth_r"][i], a, V((0, 0, 1)), V((1, 0, 0)), [(0, -.05), (.24, -.05), (.3, 0), (.24, .05), (0, .05)], .01); tube("wood", [a, a + V((0, .1, 0))], .01, 4)


@foe("Cairn Walker", "hide")
def cairn(p):                                                       # balanced stones that walk, lugging one huge boulder fist
    tip = p(.12, windup=-.15, slam=.45, hurt=-.25, exposed=.3); y = p(0, windup=.16, slam=-.3, hurt=.2); sag = p(0, exposed=-.2); flap = p(0, idle2=.25, windup=.7, slam=-.6, hurt=.4)
    def stack(cx, cy, base, specs, mat="stone"):
        z = base
        for i, (rx, ry, rz, ox) in enumerate(specs): z += rz * .85; chunk(mat if i % 3 else "darkstone", (cx + ox, cy, z), (rx, ry, rz), 9, .2); z += rz * .85
        return z
    with at(T((0, y, 0))):
        for q in (-1, 1): stack(q * .3, .05 * q, 0, [(.26, .3, .16, 0), (.22, .24, .15, q * .04), (.2, .22, .13, -q * .03)], "mossy")
        with at(T((0, 0, .8 + sag)) @ Ro(tip * 60, "X")):
            chunk("darkstone", (0, 0, .02), (.5, .3, .2), 9, .2); [chunk("stone", (q * .3, 0, .06), (.3, .28, .22), 8, .25) for q in (-1, 1)]    # hip stones
            zt = stack(.04, 0, .15, [(.42, .32, .17, 0), (.32, .28, .15, .07), (.46, .34, .2, -.06), (.3, .26, .15, .05)])
            chunk("sandstone", (-.02, -.05, zt + .2), (.2, .2, .19), 8, .2); ball("teal", (-.07, -.22, zt + .22), .03, 6); ball("teal", (.07, -.22, zt + .22), .03, 6); chunk("darkstone", (0, -.06, zt + .33), (.22, .18, .06), 6, .2)
            for q in (-1, 1):                                          # long heavy arms: chains of shrinking rocks
                s = V((q * .52, 0, .72)); h = V((-.8, p(-.35, windup=.15, slam=-.95, hurt=.1), p(-.2, windup=1.75, slam=.05, exposed=-.55, hurt=.2))) if q < 0 else V((.85, -.1, -.3 + sag))
                pts = path([s, bend(s, h, .72, .72, V((q, .4, -.5))), h], 4)
                for i, c in enumerate(pts): chunk("stone" if i % 2 else "darkstone", c, .21 - .09 * i / len(pts), 8, .25)
                if q < 0: chunk("stone", h + V((0, -.08, -.05)), (.36, .32, .34), 10, .22); chunk("mossy", h + V((-.1, -.2, .15)), (.16, .12, .1), 7, .4); chunk("darkstone", h + V((.1, .05, -.2)), (.2, .2, .14), 7, .3)
                else: chunk("stone", h, .17, 8, .25)
            top = V((0, -.0, zt + .4)); sh = V((-.5, -.12, .86)); rp = [top, V((-.2, -.18 + flap * .1, zt + .0)), V((-.38, -.22, zt - .2)), sh]; tube("grip", path(rp, 4), .018, 4)
            for k in range(6):
                t = (k + .5) / 6; c = V(path(rp, 4)[int(t * (len(path(rp, 4)) - 1))]); L = .34 + .1 * (k % 3); j = [(0, -.07), (.5 * L, -.06), (.62 * L, -.1), (L * .8, -.03), (L, -.01), (.85 * L, .03), (.55 * L, .08), (.3 * L, .05), (0, .07)]
                slab(["cloth_r", "cloth_y", "cloth_t", "cloth_w", "cloth_n", "cloth_r"][k], c, V((-.25 * flap - .15, .3 * flap, -1)), V((1, 0, 0)), j, .01)
            tube("darkwood", [(.4, .3, .1), (.35, .35, zt + .2)], .03, 5)
            for i in range(10): chunk("moss", (R.uniform(-.45, .45), R.uniform(-.3, -.12), R.uniform(.1, zt)), (.08, .05, .06), 5, .4)


@foe("Vulture Monk", "cruel")
def monk(p):                                                        # hunched, a bald neck out of a ruff, wings wrapped round him as a cloak
    hunch = p(24, windup=12, slam=36, hurt=8, exposed=44); y = p(0, windup=.12, slam=-.3, hurt=.18); sp = p(.12, windup=.8, slam=.3, hurt=.4, exposed=-.1)
    with at(T((0, y, 0))):
        rag("8a6a3a matte", (0, 0, .02), (.36, .3), (0, 0, .95), (.25, .22), 9, .3, .012, seed=3)
        with at(T((0, 0, .85)) @ Ro(hunch, "X")):
            loft("8a6a3a matte", [((0, 0, -.1), .3, .24), ((0, 0, .3), .34, .26), ((0, 0, .62), .36, .26), ((0, 0, .78), .24, .2)], 12)
            for r in range(6):                                          # the cloak: rows of dark feathers wrapped round the back and sides
                for i in range(15):
                    a = (i / 14 - .5) * pi * 1.7; d = V((math.sin(a), math.cos(a) * .8, 0)); z = .74 - .17 * r; L = .38 + .05 * r
                    slab("36313c matte" if (i + r) % 2 else "4a3a34 matte", d * (.36 + .02 * r) * V((1, 1, 0)) + V((0, .02, z)), V((d.x * (.15 + sp), d.y * (.15 + sp), -1)), V((-d.y, d.x, 0)), [(0, -.07), (.6 * L, -.09), (L, 0), (.6 * L, .09), (0, .07)], .02)
            tube("5a3a24 matte", [(-.34, -.2, .72), (-.1, -.3, .3), (.2, -.28, -.1), (.3, -.2, -.5)], .07, 6); tube("cloth_b", [(-.1, -.3, .3), (-.2, -.3, -.5)], .05, 5)
            for i in range(24):                                         # the ruff
                a = tau * i / 24; d = V((math.cos(a), math.sin(a) * .8, .3)); slab("d8cfb8 matte" if i % 2 else "a89a84 matte", V((0, -.12, .74)) + d * .1, d, V((0, 0, 1)), [(0, -.05), (.22, -.07), (.32, 0), (.22, .07), (0, .05)], .02)
            nk = [V((0, -.05, .7)), V((0, -.3, .86)), V((0, -.58, .84)), V((0, -.78, .66))]; worm("b99a86 matte", nk, lambda t: .11 - .04 * t, 10); [ball("a58a78 matte", nk[1].lerp(nk[3], t), (.1, .035, .1), 6) for t in (.1, .4, .7)]
            with at(T(nk[-1] + V((0, -.08, .02))) @ Ro(p(0, slam=20, windup=-10), "X")):
                ball("b99a86 matte", (0, 0, 0), (.14, .19, .13), 12); worm("b8a060 matte", [(0, -.14, .02), (0, -.3, .0), (0, -.4, -.08), (0, -.42, -.2)], lambda t: .075 - .06 * t, 8); ball("red", (-.1, -.07, .05), .024, 6); ball("red", (.1, -.07, .05), .024, 6); slab("a58a78 matte", (0, -.06, .1), (0, 0, 1), (1, 0, 0), [(-.12, 0), (.12, 0), (.08, .05), (-.08, .05)], .02)
        sh = here((-.3, -.05, .6)) - V((0, y, 0)); hd = V((-.42, p(-.5, windup=-.05, slam=-.85), p(.95, windup=1.8, slam=.7)))
        d = p(V((0, 0, 1)), windup=V((0, .8, .55)), slam=V((0, -.85, -.5)), hurt=V((0, .3, 1)), exposed=V((0, -.3, .9))).normalized()
        tube("darkwood", [hd - d * .75, hd + d * 1.0], .032, 6); tip = hd + d * 1.0; loft("brass", [(tip + d * .06, .04, .04), (tip - d * .08, .15, .15), (tip - d * .28, .21, .21)], 14); ball("iron", tip - d * .3, .05, 6)
        worm("8a6a3a matte", [sh, bend(sh, hd, .4, .42, V((-1, .3, -.2))), hd], lambda t: .09 - .03 * t, 8); ball("b99a86 matte", hd, .06, 6); [spike("black", hd + V((-.03 + .03 * k, -.04, 0)), hd + V((-.04 + .04 * k, -.13, -.06)), .015, 4) for k in range(3)]


@foe("Gale Harpy", "relentless")
def harpy(p):                                                       # a gaunt feathered thing that streams into a whirlwind of grey-blue ribbons
    z0 = p(1.0, idle2=1.04, windup=1.25, slam=.8, hurt=.9, exposed=.5); y = p(0, windup=.25, slam=-.5, hurt=.3); flap = p(0, idle2=8, windup=-35, slam=40, hurt=20, exposed=55); sw = p(0, idle2=10, windup=-25, slam=30)
    with at(T((0, y, 0))):
        for k in range(6):                                          # wide ragged ribbons spiralling up
            a0 = k * tau / 6; w0 = .04 + .03 * (k % 3); m = ["6a7ea0 ghost", "8a9cb4 ghost", "4e5c7c ghost"][k % 3]; tn = 1.6 + .3 * (k % 2)
            grid(m, lambda u, v: (math.cos(a0 + u * tn * tau + sw * .04) * (.1 + .75 * u ** 1.1), math.sin(a0 + u * tn * tau + sw * .04) * (.1 + .75 * u ** 1.1) * .9, .05 + u * (z0 + .1) + (v - .5) * (w0 + .16 * u) + .04 * math.sin(u * 17 + a0)), 60, 2, False, .012, 0)
        for i in range(12):                                         # things the wind carries
            u = R.uniform(.1, .95); a = R.uniform(0, tau) + u * 3 + sw * .04; c = V((math.cos(a) * (.1 + .8 * u), math.sin(a) * (.1 + .8 * u) * .9, .1 + u * z0))
            [chunk("stone", c, (.05, .04, .04), 5, .4), chunk("leaf", c, (.06, .03, .01), 5), slab("furgrey", c, V((R.uniform(-1, 1), R.uniform(-1, 1), .2)), (0, 0, 1), [(0, -.02), (.16, -.03), (.2, 0), (.16, .03), (0, .02)], .008)][i % 3]
        loft("furdark", [((0, 0, z0 - .1), .1, .09), ((0, 0, z0 + .2), .18, .13), ((0, 0, z0 + .5), .25, .16), ((0, 0, z0 + .64), .14, .11)], 12)
        for i in range(16): a = tau * i / 16; d = V((math.cos(a), math.sin(a) * .7, 0)); slab("8a8480 matte" if i % 2 else "4a3a34 matte", d * .12 + V((0, 0, z0 + .2)), d * .3 + V((0, 0, -1)), V((-d.y, d.x, 0)), [(0, -.045), (.35, -.06), (.5, 0), (.35, .06), (0, .045)], .015)
        for k in range(4): tube("oldbone", [V((-.14, -.14, z0 + .25 + .1 * k)), V((.14, -.14, z0 + .25 + .1 * k))], .012, 4)
        for q in (-1, 1):
            s = V((q * .25, -.02, z0 + .52)); h = V((q * .32, p(-.55, windup=-.25, slam=-.9), p(z0 + .1, windup=z0 + .65, slam=z0 + .1)))
            worm("a89a84 matte", [s, bend(s, h, .32, .32, V((q, 0, -.6))), h], lambda t: .06 - .03 * t, 7); ball("a89a84 matte", h, .06, 6); [spike("oldbone", h, h + V((q * .05 * (k - 1), -.18, -.06 - .03 * abs(k - 1))), .02, 4, (0, 0, -.03)) for k in range(4)] if False else [spike("oldbone", h + V((.025 * (k - 1.5), 0, 0)), h + V((.04 * (k - 1.5), -.2, -.08)), .02, 4, (0, 0, -.04)) for k in range(4)]
            with at(T((q * .22, .1, z0 + .56)) @ Ro(-q * (25 - flap), "Y")):
                tube("furgrey", [(0, 0, 0), (q * .45, .05, .12), (q * .85, .1, .08)], .045, 6, .45)
                for i in range(13): f = i / 12; ph = math.radians(-20 + f * 100); slab("d8d4cc matte" if i % 2 else "85827e matte", V((q * (.08 + f * .75), .06 + f * .06, .1 - .1 * f)), V((q * math.cos(ph), math.sin(ph) * .8, -.2 - .45 * (1 - f))), V((0, 0, 1)), [(0, -.05), (.5, -.075), (.68 + .15 * f, 0), (.5, .075), (0, .05)], .014)
        hd = V((0, -.08, z0 + .85)); worm("a89a84 matte", [(0, 0, z0 + .55), (0, -.05, z0 + .68), hd], lambda t: .07, 7)
        with at(T(hd) @ Ro(p(0, slam=15, windup=-12), "X")):
            ball("b0a190 matte", (0, 0, .06), (.135, .16, .17), 12); ball("void", (0, -.15, -.04), (.07, .04, .05), 8); [spike("bone", (x, -.17, -.0), (x, -.17, -.09), .012, 4) for x in (-.04, -.02, 0, .02, .04)]
            for q in (-1, 1): ball("yellow", (q * .075, -.1, .09), .022, 6); slab("4a3a34 matte", (q * .08, -.1, .14), (q, .0, .15), (0, 0, 1), [(-.02, -.02), (.1, .02), (.1, .05), (-.02, .0)], .03)
            for i in range(22): a = R.uniform(-1, 1); spike("a8a49c matte" if i % 2 else "6a5a54 matte", (a * .1, .04, .12 + R.uniform(0, .06)), (a * .3, .26 + R.random() * .12, R.uniform(.0, .3)), .02, 4, (0, 0, .08))


@foe("Cloud-Bearded Giant", "gate")
def cloudgiant(p):                                                  # a storm giant of dark thunderhead: pale crown, long wisp beard, a bolt in his fist
    y = p(0, windup=.15, slam=-.45, hurt=.25); lean = p(0, windup=-8, slam=14, hurt=-10, exposed=16); sag = p(0, exposed=-.35)
    def gr(t): t = max(0, min(1, t)); k = round(t * 6) / 6; return "%02x%02x%02x matte" % tuple(int(a + (b - a) * k) for a, b in ((0x38, 0xc4), (0x40, 0xce), (0x56, 0xe0)))
    cl = lambda c, r: ball(gr((V(c).z - .5) / 2.3), c, (r * 1.1, r, r * .9) if not isinstance(r, tuple) else r, 12)
    def bolt(a, d, L):
        u = perp(d); v = d.cross(u); pts = [a + d * (L * i / 6) + u * (.1 * (-1) ** i if 0 < i < 6 else 0) + v * (.06 * (-1) ** (i // 2) if 0 < i < 6 else 0) for i in range(7)]
        for r_, m in ((.05, "yellow"), (.022, "white")): tube(m, pts, r_, 5)
        for s_, sg in ((3, 1), (4, -1)): b = [pts[s_] + (d * .6 + u * sg * .7) * (.2 * k) for k in range(1, 4)]; tube("yellow", [pts[s_]] + b, .03, 4); tube("white", [pts[s_]] + b, .014, 4)
    with at(T((0, y, 0))):
        for i in range(30): a = R.uniform(0, tau); r = R.uniform(0, .75); z = R.uniform(.45, 1.35); cl((math.cos(a) * r, math.sin(a) * r * .7, z + sag * .5), R.uniform(.2, .34) * (1.1 - .3 * (1.35 - z)))    # the legs thin into dark cloud
        for i in range(34): tube("6c7a98 ghost", [V((R.uniform(-.7, .7), R.uniform(-.5, .5), .5)), V((R.uniform(-.7, .7), R.uniform(-.5, .5), R.uniform(0, .25)))], .012, 4) if False else tube("6c7a98 ghost", (lambda x, yy: [V((x, yy, R.uniform(.35, .6))), V((x + R.uniform(-.05, .05), yy, R.uniform(0, .25)))])(R.uniform(-.7, .7), R.uniform(-.5, .5)), .013, 4)
        with at(T((0, 0, 1.3 + sag)) @ Ro(lean, "X")):
            for i in range(40): a = R.uniform(0, tau); r = R.uniform(0, .6) * (1 + (i % 3) * .1); z = R.uniform(0, .95); cl((math.cos(a) * r * (1 + z * .5), math.sin(a) * r * .75, z), R.uniform(.24, .4))
            for q in (-1, 1): [cl((q * (.72 + R.uniform(-.1, .15)), R.uniform(-.15, .1), .85 + R.uniform(-.1, .25)), R.uniform(.22, .34)) for _ in range(5)]
            hd = V((0, -.12, 1.3)); cl(hd, (.32, .3, .32)); cl(hd + V((0, -.24, -.05)), (.09, .14, .1)); cl(hd + V((0, -.3, -.2)), (.14, .08, .08)) if False else None
            for q in (-1, 1): cl(hd + V((q * .14, -.2, .18)), (.14, .1, .08)); ball("ice_g", hd + V((q * .11, -.23, .06)), .032, 6)
            for i in range(10): cl(hd + V((R.uniform(-.28, .28), R.uniform(-.1, .1), R.uniform(.22, .42))), R.uniform(.1, .2))
            for i in range(26): x = R.uniform(-.2, .2); worm("dfe4f0 ghost" if i % 2 else "b0bcd0 ghost", [hd + V((x, -.22, -.18)), hd + V((x * 1.3, -.34 - .1 * sag, -.55)), hd + V((x * 1.5, -.3 + R.uniform(-.1, .1) - .12, -1.0 + R.uniform(-.1, .1)))], lambda t: .07 * (1 - t) + .012, 6)
            s = V((-.78, 0, .9)); h = V((-1.0, p(-.5, windup=.3, slam=-1.15, hurt=-.1), p(.55, windup=1.2, slam=.55, exposed=-.3, hurt=.9)))
            for i, c in enumerate(path([s, bend(s, h, .75, .75, V((-1, .3, -.3))), h], 4)): cl(c, .25 - .07 * i / 12)
            cl(h, (.2, .2, .2)); d = p(V((0, -.15, 1)), windup=V((0, .8, .6)), slam=V((0, -1, .12)), hurt=V((0, .3, 1)), exposed=V((0, 0, -.3))).normalized(); bolt(h - d * .45, d, 1.6)
            for i in range(5): cl(V((.78, 0, .9)).lerp(V((.95, .3, .3 - .3 * (p.fr == "exposed") + .5 * (p.fr == "windup"))), i / 4), .24 - .03 * i)

