"""The Green Margin: farmland and hedgerows gone wild."""
from foekit import *
NAME = "The Green Margin"


HG = "2e4a28 matte"; LF = "5f8a3c matte"; ST = "4a3a30 matte"; THN = "6a5a48 matte"; IRN = "7c786f matte"; RUS = "8a6046 matte"; WINE = "8a2a3a matte"


@foe("Old Millback", "hide")
def millback(p):                                                    # a giant snail that has grown into a ruined mill
    rear = p(0, windup=14, slam=-9, hurt=8, exposed=-5); y = p(0, windup=.16, slam=-.22, hurt=.14); neck = p(1., idle2=.97, windup=1.18, slam=.62, hurt=.8, exposed=.45); reach = p(0, windup=.12, slam=-.42, exposed=-.12)
    with at(T((0, y, 0))):
        def foot(u, v): a = u * tau; w = 1 + .05 * math.sin(a * 9); return V((math.cos(a) * .34 * w * (1 - .55 * v ** 3), .10 + math.sin(a) * .92 * w * (1 - .3 * v), .20 * v + .02))
        grid("c9a86a wet", foot, 44, 6, True); ball("c9a86a wet", (0, .05, .2), (.27, .72, .16), 18)
        [ball("a88448 wet", (R.uniform(-.24, .24), R.uniform(-.55, .7), .29), (.05, .06, .03), 8) for _ in range(22)]
        hd = V((0, -.86 + reach, .98 * neck)); worm("c9a86a wet", [(0, -.35, .2), (0, -.70, .32), (0, -.84 + reach * .4, .62 * neck), hd], lambda t: .24 - .10 * t, 16)
        with at(T(hd) @ Ro(p(4, windup=-22, slam=20, hurt=-28, exposed=30), "X")):
            ball("c9a86a wet", (0, -.05, .03), (.15, .19, .14), 16); ball("void", (0, -.20, -.03), (.09, .05, p(.025, windup=.06, slam=.085)), 12); [spike("bone", (x, -.235, .02), (x, -.25, -.06), .017, 5) for x in (-.06, -.02, .02, .06)]
            for q in (-1, 1):
                e = V((q * .16, p(-.16, windup=.02, slam=-.34, hurt=.12, exposed=-.24), p(.38, idle2=.36, exposed=.08, hurt=.30))); worm("c9a86a wet", [(q * .07, -.03, .1), (q * .11, -.04, .24), e], lambda t: .036 - .012 * t, 9); ball("bone", e, .058, 12); ball("yellow", e + V((0, -.034, 0)), .036, 10); worm("a88448 wet", [(q * .07, -.18, .0), (q * .13, -.29, -.05), (q * .15, -.34, .02)], lambda t: .02, 7, 3)
    with at(T((0, y + .30, .30)) @ Ro(rear, "X")):                  # the mill: a stone drum, a crooked shingle roof, a broken wheel
        for k in range(6):
            r = .50 - .022 * k
            for i in range(13):
                a = tau * (i + .5 * (k % 2)) / 13; (k == 5 and i in (2, 3, 9)) or chunk("stone" if (i * 7 + k) % 4 else "mossy", (math.cos(a) * r, math.sin(a) * r, .10 + .155 * k), (.135, .135, .088), 8, .15)
        loft("darkwood", [((0, 0, .1), .42, .42), ((0, 0, .95), .38, .38)], 18)
        with at(T((.02, .04, .96)) @ Ro(-9, "Y")):
            for k in range(6):
                r = .60 - .1 * k; n = max(5, 20 - 3 * k)
                for i in range(n): a = tau * (i + .5 * (k % 2)) / n; d = V((math.cos(a), math.sin(a), 0)); (i + 2 * k) % 11 == 4 or slab("8a4a36 matte" if (i + k) % 3 else "a86044 matte", d * (r - .14) + V((0, 0, .13 * k + .13)), d + V((0, 0, -.95)), (-d.y, d.x, 0), [(0, -.10), (.23, -.10), (.25, 0), (.23, .10), (0, .10)], .03)
            loft("darkwood", [((0, 0, 0), .5, .5), ((0, 0, .72), .04, .04)], 16); tube("darkwood", [(0, 0, .6), (.02, .02, .98)], .025); slab("brass", (.02, .02, .92), (0, -1, .1), (0, 0, 1), [(-.12, -.05), (.1, -.02), (.1, -.06), (.2, .02), (.1, .09), (.1, .04), (-.12, .06)], .015)
        slab("darkwood", (-.515, -.16, .12), (0, 0, 1), (0, 1, 0), [(0, -.12), (.34, -.12), (.42, 0), (.34, .12), (0, .12)], .04); ball("yellow", (-.50, .12, .68), (.03, .06, .08), 10)
        with at(T((-.62, .30, .42)) @ Ro(p(0, idle2=6, windup=-20, slam=40, hurt=-10), "X")):   # the wheel turns as it strikes
            for q in (-.07, .07): tube("wood", [V((q, math.cos(a) * .36, math.sin(a) * .36)) for a in [tau * i / 28 for i in range(28)]], .024, 6, close=True)
            for i in range(10): a = tau * i / 10; d = V((0, math.cos(a), math.sin(a))); i % 5 and tube("darkwood", [(0, 0, 0), d * .36], .02, 6); i != 3 and slab("wood", d * .30, d, (1, 0, 0), [(0, -.10), (.15, -.10), (.15, .10), (0, .10)], .025)
            ball("iron", (-.03, 0, 0), .06, 12)
        [chunk("moss", (math.cos(a) * .47, math.sin(a) * .47, z), (.11, .11, .06), rough=.5) for a, z in ((3.4, .98), (4.2, .3), (2.7, .62), (5.0, .95))]
        tufts("leaf", lambda: (here((R.uniform(-.5, -.35), R.uniform(-.3, .3), R.uniform(.9, 1.))), V((-1, 0, 0))), (0, 0, -1), .26, .014, 30, .25)


@foe("Bramble Knight", "cruel")
def hedgeknight(p):                                                 # rusted armour in pieces, held up and moved by a thorn hedge, wine-red roses in the open visor
    lean = p(0, windup=-12, slam=15, hurt=-14, exposed=15); y = p(0, windup=.15, slam=-.25, hurt=.18, exposed=.05); step = p(0, windup=.14, slam=-.2)
    with at(Sc(1.08) @ T((0, y, 0))):
        for q in (-1, 1):
            hip = V((q * .15, 0, .9)); ft = V((q * .19, (-.14 + step) if q < 0 else (.1 - step * .5), .05)); kn = bend(hip, ft, .46, .46, (0, -1, 0))
            for k in range(3):
                ph = k * 2.1 + q; o = lambda a, r: V((math.cos(ph + a) * r, math.sin(ph + a) * r, 0)); worm(ST, [hip + o(0, .09), kn + o(1.6, .1), kn.lerp(ft, .5) + o(3.2, .09), ft + V((0, 0, .02))], lambda t: .05 - .025 * t, 7)
            [spike(ST, ft + V((0, 0, .06)), ft + V((math.sin(a) * .2, -.2, -.0)), .03, 4) for a in (-.7, 0, .7)]
            tufts(LF, lambda: ((lambda t: (here(hip.lerp(kn, t) if t < .5 else kn.lerp(ft, t - .5)) + V((R.gauss(0, .06), R.gauss(0, .06), 0)), V((q, 0, 0))))(R.random())), (0, 0, -1), .15, .014, 26, .8)
        chunk(IRN, (-.2, -.07, .45), (.1, .1, .22), 8, .15)
        ball(HG, (0, 0, .92), (.3, .24, .2), 10)
        with at(T((0, 0, .9)) @ Ro(lean, "X")):
            loft(HG, [((0, 0, 0), .26, .2), ((0, 0, .3), .34, .24), ((0, 0, .6), .38, .25), ((0, 0, .78), .2, .16)], 12)
            for i in range(10): a0 = R.uniform(0, tau); worm(ST, [(math.cos(a0 + j * .8) * .32, math.sin(a0 + j * .8) * .24, .06 + .17 * j) for j in range(5)], lambda t: .035 - .012 * t, 6)
            tufts(LF, lambda: ((lambda a, z: (here((math.cos(a) * .35, math.sin(a) * .27, z)), turn((math.cos(a), math.sin(a), .1))))(R.uniform(0, tau), R.uniform(-.05, .85))), (0, 0, .3), .17, .016, 170, .8)
            tufts(THN, lambda: ((lambda a, z: (here((math.cos(a) * .35, math.sin(a) * .27, z)), turn((math.cos(a), math.sin(a), R.gauss(0, .5)))))(R.uniform(0, tau), R.uniform(-.05, .85))), (0, 0, .3), .15, .012, 50, .9)
            chunk(IRN, (0, -.24, .42), (.3, .1, .26), 10, .14); chunk(RUS, (.04, -.3, .3), (.2, .05, .12), 8, .2); chunk(IRN, (-.06, -.22, .12), (.3, .09, .1), 8, .16); chunk(RUS, (.08, .24, .5), (.28, .08, .24), 8, .2)
            worm(ST, [(0, 0, .75), (0, -.04, .95), (0, -.05, 1.0)], lambda t: .1, 8); tufts(LF, lambda: (here((R.gauss(0, .1), R.gauss(0, .08) - .03, R.uniform(.7, .95))), turn((R.gauss(0, 1), R.gauss(0, 1), .3))), (0, 0, .5), .15, .014, 30, .9)
            chunk(IRN, (0, -.04, 1.08), (.17, .19, .2), 10, .12); chunk(RUS, (.0, -.12, 1.2), (.1, .06, .06), 6, .3); ball("void", (0, -.17, 1.04), (.12, .05, .07), 10)
            for q in (-1, 1): ball("ember", (q * .05, -.19, 1.05), .02, 6)
            for x, z, k in ((-.07, 1.0, 0), (.06, 1.04, 1), (-.01, .95, 1)): ball(WINE, (x, -.23, z), .075, 8); ball("5a1a28 matte", (x, -.26, z + .01), .034, 8); tube(ST, [(x, -.22, z), (x * 2, -.08, z - .04)], .012, 5)
            for i in range(5): spike(ST, (0, -.04 + .03 * i, 1.22 + .02 * i), (0, .06 + .08 * i, 1.46 - .03 * i), .03, 5)
            for k in range(3): chunk(IRN if k % 2 else RUS, (-.5, 0, .8 - .09 * k), (.2 - .02 * k, .17, .08), 8, .14)
            ball(HG, (.5, 0, .72), (.2, .2, .2), 8); tufts(LF, lambda: (here((.5 + R.gauss(0, .1), R.gauss(0, .1), .72 + R.gauss(0, .1))), turn((R.gauss(0, 1), R.gauss(0, 1), 1))), (0, 0, 1), .16, .014, 24, .8)
            s = V((-.5, 0, .7)); h = V((-.45, p(-.32, windup=.18, slam=-.5), p(.15, windup=.9, slam=-.15, hurt=.3))); e = bend(s, h, .42, .42, (-1, .2, -.3)); d = V(p((0, -.2, .98), windup=(0, .8, .6), slam=(0, -.97, -.2), hurt=(0, .3, .95))).normalized(); Lw = 1.25
            worm(ST, [s, e, h], lambda t: .07 - .02 * t, 8); chunk(IRN, h, (.1, .12, .1), 8, .15); [spike(IRN, h + d * .05, h + d * .17 + V((math.cos(a) * .04, math.sin(a) * .04, 0)), .02, 4) for a in (0, 2, 4)]
            worm(ST, [h, h + d * Lw * .35 + V((0, 0, .06)), h + d * Lw * .7 + V((0, 0, -.04)), h + d * Lw], lambda t: .045 - .035 * t, 7)
            tufts(THN, lambda: (here(h + d * R.uniform(.05, Lw)), turn((R.gauss(0, 1), R.gauss(0, 1), R.gauss(0, 1)))), d, .12, .012, 36, .95); tufts(LF, lambda: (here(h + d * R.uniform(.05, Lw)), turn((R.gauss(0, 1), R.gauss(0, 1), R.gauss(0, 1)))), d, .12, .014, 24, .9)
            worm(ST, [(.5, 0, .7), (.6, -.15, .45), (.55, -.3, .25)], lambda t: .05 - .02 * t, 7); tufts(LF, lambda: (here((.55 + R.gauss(0, .06), -.15 + R.gauss(0, .1), R.uniform(.2, .6))), turn((R.gauss(0, 1), R.gauss(0, 1), R.gauss(0, 1)))), d, .12, .014, 12, .9)



@foe("Harvest Reaper", "relentless")
def strawman(p):                                                    # a straw effigy walking on four stilts, a scythe in each hand
    lean = p(0, windup=-10, slam=14, hurt=-14, exposed=18); y = p(0, windup=.2, slam=-.35, hurt=.18, exposed=.05)
    for fx, fy in ((-.8, -.55), (.8, -.55), (-.7, .6), (.7, .6)):
        foot = V((fx, fy + (y * .5 if fy < 0 else 0), .03)); hip = V((fx * .3, fy * .3 + y, 1.2)); kn = bend(hip, foot, .85, .85, (fx * .5, fy * .5, 1))
        tube("wood", [hip, kn], .05, 7, .8); tube("wood", [kn, foot], .04, 7, .8)
        for t in (.1, .5, .9): ball("a08040 matte", hip.lerp(kn, t), .065, 7)
        ball("a08040 matte", kn, .075, 8); [spike("darkwood", foot + V((0, 0, .1)), foot + V((math.cos(a) * .12, math.sin(a) * .12, -.03)), .03, 4) for a in (0, 2.1, 4.2)]
    with at(T((0, y, 1.25)) @ Ro(lean, "X")):
        loft("a08040 matte", [((0, 0, -.25), .3, .24), ((0, 0, .15), .38, .3), ((0, 0, .55), .3, .24), ((0, 0, .7), .12, .12)], 14)
        tufts("a08040 matte", lambda: ((lambda a, z: (here((math.cos(a) * .33, math.sin(a) * .27, z)), turn((math.cos(a), math.sin(a), 0))))(R.uniform(0, tau), R.uniform(-.2, .6))), (0, 0, -1), .26, .02, 70, .6)
        tube("cloth_b", [(math.cos(a) * .37, math.sin(a) * .29, .0) for a in [tau * i / 16 for i in range(16)]], .02, 5, close=True); tube("darkwood", [(-.62, 0, .55), (.62, 0, .55)], .035, 6)
        ball("a89468 matte", (0, -.02, .95), (.2, .22, .24), 14); [chunk("6e5a3c matte", (x * .1, -.17, .9 + k * .1), (.05, .03, .04), 5, .3) for k, x in ((0, -1), (1, 1))]; ball("void", (0, -.2, .86), (.09, .03, .02), 8); [ball("void", (x * .05, -.215, .86 + .03 * (i % 2)), .013, 5) for i, x in enumerate(range(-3, 4))]
        for q in (-1, 1): ball("void", (q * .08, -.2, 1.0), .05, 7); ball("ember", (q * .08, -.19, 1.0), .022, 6)
        loft("a08040 matte", [((0, 0, 1.08), .46, .46), ((0, 0, 1.12), .4, .4)], 16); loft("a08040 matte", [((0, 0, 1.1), .22, .22), ((0, 0, 1.28), .17, .17)], 14); tube("cloth_r", [(math.cos(a) * .22, math.sin(a) * .22, 1.14) for a in [tau * i / 14 for i in range(14)]], .02, 5, close=True)
        for q in (-1, 1):
            s = V((q * .6, 0, .55)); h = V((q * .62, p(-.4, windup=.4, slam=-.85), p(.2, windup=1.0, slam=.05))); e = bend(s, h, .45, .45, (q, 0, -.4)); d = V((q * .1, p(-.2, windup=.5, slam=-.95), p(.95, windup=.85, slam=-.2))).normalized(); c = V((0, -d.z, d.y)); top = h + d * .85
            tube("darkwood", [s, e], .045, 7, .8); tube("darkwood", [e, h], .04, 7); tube("wood", [h - d * .55, top], .03, 7); ball("a08040 matte", h, .07, 8)
            bl = [top + c * t * .9 - d * t * t * .4 for t in (0, .25, .5, .75, 1)]; loft("steel", [(pt, .012, .075 * (1 - t) ** .7 + .01) for pt, t in zip(bl, (0, .25, .5, .75, 1))], 6, (1, 0, 0), sub=0); tube("iron", [top - d * .06, top + d * .06], .03, 6)


@foe("Furrowback", "hide")
def furrowback(p):                                                  # a boar the size of a cart, bristled shoulders, its back a ploughed field with wheat and a fence
    y = p(0, windup=.3, slam=-.7, hurt=.25, exposed=.1); hd = p(10, windup=-16, slam=32, hurt=-14, exposed=24); lift = p(0, idle2=.02, exposed=-.1)
    RG = [(.95, .7, .4, .4), (.3, .8, .55, .5), (-.35, 1.0, .62, .55), (-.75, .8, .5, .5)]
    rg = lambda yy: next(tuple(a[k] + (b[k] - a[k]) * (yy - a[0]) / (b[0] - a[0]) for k in range(4)) for a, b in zip(RG, RG[1:]) if b[0] <= yy <= a[0])
    top = lambda yy: (lambda r: r[1] + r[3] * .96)(rg(yy)); FUR = "4a3a34 matte"
    with at(Sc(1.12) @ T((0, y, lift))):
        loft(FUR, [((0, a, b), c, d) for a, b, c, d in [(r[0], r[1], r[2], r[3]) for r in []]] or [((0, r[0], r[1]), r[2], r[3]) for r in RG], 16)
        tufts("2a2428 matte", lambda: ((lambda yy, a: (lambda r: (here((math.cos(a) * r[2], yy, r[1] + math.sin(a) * r[3])), turn((math.cos(a), -.3, math.sin(a)))))(rg(yy)))(R.uniform(-.7, .9), R.uniform(-.4, pi + .4))), (0, -.5, .2), .2, .016, 200, .6)
        loft("3a2a22 matte", [((0, yy, top(yy) - .02), .5 * rg(yy)[2] / .6, .1) for yy in (.9, .3, -.35, -.72)], 12)
        for i, x in enumerate((-.4, -.2, 0, .2, .4)):
            tube("4a3626 matte" if i % 2 else "3a2a22 matte", [(x * (1 - .12 * ((yy + .3) ** 2)), yy, top(yy) + .05) for yy in (.9, .65, .4, .15, -.1, -.35, -.6)], .075, 8, 1)
        tufts("b49a3a matte", lambda: ((lambda x, yy: (here((x * (1 - .12 * ((yy + .3) ** 2)), yy, top(yy) + .08)), V((R.gauss(0, .2), R.gauss(0, .2), 1))))(R.choice((-.4, -.2, 0, .2, .4)), R.uniform(-.62, .88))), (0, 0, 1), .34, .014, 110, .3)
        tufts("6a7a30 matte", lambda: ((lambda x, yy: (here((x * (1 - .12 * ((yy + .3) ** 2)), yy, top(yy) + .08)), V((R.gauss(0, .2), R.gauss(0, .2), 1))))(R.choice((-.4, -.2, 0, .2, .4)), R.uniform(-.62, .88))), (0, 0, 1), .22, .014, 40, .3)
        for i, yy in enumerate((.7, .15, -.4)):
            xx = -.46; a = V((xx, yy, top(yy) - .12)); b = V((xx - .1 * (i + 1), yy, top(yy) + .6 - .1 * (i == 1))); tube("darkwood", [a, b], .035, 6, .8); ball("4a3626 matte", a + V((0, 0, .1)), (.09, .09, .05), 6)
            if i < 2: tube("wood", [b + V((0, 0, -.1)), V((xx - .1 * (i + 2), yy - .55, top(yy - .55) + .5 - .1 * (i == 0)))], .022, 5); tube("wood", [b + V((0, 0, -.3)), V((xx - .1 * (i + 2), yy - .55, top(yy - .55) + .3))], .02, 5)
        for sd in (-1, 1):
            for i in range(5):
                yy = R.uniform(-.7, .9); r = rg(yy); x = sd * r[2] * .95; worm("4a3a30 matte", [(sd * (r[2] - .15), yy, r[1] + r[3] * .8), (x, yy, r[1] + r[3] * .3), (x * 1.05, yy, r[1] - r[3] * .3 - R.uniform(0, .25))], lambda t: .03 - .015 * t, 6)
                chunk("5a6a34 matte", (sd * r[2] * .88, yy, r[1] + r[3] * .55), (.12, .14, .06), 6, .5)
        for lx, ly in ((-.4, .6), (.4, .6), (-.4, -.35), (.4, -.4)):
            a = V((lx, ly, .65)); b = V((lx * 1.1, ly + (.05 if ly > 0 else -.05), .1 - lift)); worm(FUR, [a, V((lx * 1.2, ly, .35)), b], lambda t: .17 - .07 * t, 8); [chunk("black", b + V((s_ * .035, -.03, -.05)), (.04, .07, .06), 5, .1) for s_ in (-1, 1)]
        tufts("2a2428 matte", lambda: ((lambda lx, ly: (here((lx * 1.1 + R.gauss(0, .05), ly, R.uniform(.1, .6))), V((lx, 0, -.2))))(R.choice((-.4, .4)), R.choice((.6, -.38))), ), (0, 0, -1), .12, .014, 26, .7) if False else None
        with at(T((0, -.7, .85)) @ Ro(hd, "X")):
            loft(FUR, [((0, .1, 0), .32, .32), ((0, -.3, -.15), .24, .22), ((0, -.65, -.33), .15, .14), ((0, -.78, -.38), .11, .1)], 12)
            ball("5a4438 matte", (0, -.82, -.38), (.14, .05, .12), 10); [ball("void", (q * .05, -.87, -.38), .022, 6) for q in (-1, 1)]
            for q in (-1, 1): ball("void", (q * .17, -.25, -.03), .035, 6); ball("ember", (q * .17, -.27, -.03), .018, 5); spike("bone", (q * .1, -.6, -.4), (q * .22, -.72, .05), .04, 6, (q * .05, -.06, 0)); slab(FUR, (q * .22, .05, .22), (q, 0, .3), (0, 1, 0), [(0, -.08), (.2, -.14), (.25, .05), (.05, .1)], .02)
            tufts("2a2428 matte", lambda: ((lambda t, a: (here((math.cos(a) * .3 * (1 - t * .6), .1 - .8 * t, -.3 * t + math.sin(a) * .28 * (1 - t * .6))), turn((math.cos(a), -.3, math.sin(a)))))(R.random(), R.uniform(0, tau))), (0, -.5, .3), .12, .012, 40, .6)


@foe("Skep Warden", "hide")
def beewarden(p):                                                   # a beekeeper's coat and veil hat held up by bees, a straw skep for a chest
    lift = p(.38, idle2=.43, windup=.5, slam=.35, hurt=.3, exposed=.1); y = p(0, windup=.15, slam=-.3, hurt=.15)
    with at(T((0, y, lift))):
        rag("cloth_b", (0, 0, 1.55), (.3, .2), (0, 0, .45), (.5, .38), folds=8, tear=.3, amp=.1, seed=2); tube("leather", [(math.cos(a) * .42, math.sin(a) * .31, 1.05) for a in [tau * i / 16 for i in range(16)]], .025, 5, close=True)
        for i, (a, z) in enumerate(((4.0, .8), (5.2, .65), (3.3, .6), (5.8, .9))): chunk("cloth_y", (math.cos(a) * .42, math.sin(a) * .33, z), (.1, .07, .1), 6, .1)
        for k in range(1, 6): r = .055 * k; tube("straw", [(math.cos(a) * r, -.14 - .2 * math.sqrt(max(0, 1 - (r / .29) ** 2)), 1.2 + math.sin(a) * r) for a in [tau * i / 16 for i in range(16)]], .026, 5, close=True)
        ball("void", (0, -.35, 1.14), (.07, .03, .05), 8)
        loft("cloth_w", [((0, 0, 1.9), .6, .6), ((0, 0, 1.98), .5, .5)], 18); loft("cloth_w", [((0, 0, 1.95), .24, .24), ((0, 0, 2.1), .2, .2), ((0, 0, 2.13), .02, .02)], 14); tube("leather", [(math.cos(a) * .24, math.sin(a) * .24, 2.0) for a in [tau * i / 14 for i in range(14)]], .02, 5, close=True)
        rag("2a2a35 ghost", (0, 0, 1.93), (.38, .38), (0, 0, 1.45), (.3, .24), tear=.35, amp=.1, seed=5, thick=.004); ball("void", (0, -.01, 1.76), (.16, .16, .2), 12)
        for q in (-1, 1): ball("c8a040 glow", (q * .06, -.14, 1.78), .022, 8)
        for q in (-1, 1):
            s = V((q * .3, 0, 1.45)); h = V((q * .55, p(-.45, windup=.1, slam=-.85), p(1.15, windup=1.7, slam=1.35))); e = bend(s, h, .42, .4, (q, 0, -1)); tube("cloth_w", [s, e], .1, 8, .75); tube("cloth_w", [e, h], .08, 8, .9); chunk("leather", h + V((0, -.03, 0)), (.09, .08, .1), 8, .1)
        for i in range(100):
            a = R.uniform(0, tau); rr = R.uniform(0, 1) ** .5; c = V((math.cos(a) * rr * .55, math.sin(a) * rr * .4, R.uniform(-.3 - lift, .5))) if i < 70 else (V((-.5 if i % 2 else .5, p(-.45, windup=.1, slam=-.85) * 1.1, 1.3)) + V((R.gauss(0, .12), R.gauss(0, .15) - (i % 5) * .08 * (p(0, slam=2.5) > 0), R.gauss(0, .12)))); c.z = max(c.z, .04)
            ball("yellow" if i % 5 == 0 else "b8782a matte", c, (.034, .05, .032), 6); ball("void", c + V((0, .03, 0)), (.036, .022, .033), 6); ball("film", c + V((R.choice((-.04, .04)), .0, .04)), (.05, .014, .02), 5)


@foe("White Stag of the Orchard", "gate")
def whitestag(p):                                                   # an old white stag whose antlers are a whole living orchard tree, hung with fruit and lanterns
    rear = p(0, idle2=-1.5, windup=-16, slam=6, hurt=-10, exposed=4); y = p(0, slam=-.2, hurt=.1); fz = p(.1, slam=.4, exposed=.28)
    hh = V((0, .85, 1.1)); SK = Sc(.85); CR = "d8d0b8 matte"; GR = "9a9a90 matte"; BK = "5a4636 matte"
    def leg(hp, ft, pole, a, b):
        ft = V(ft); an = ft + V((0, 0, .2)); kn = bend(hp, an, a, b, pole); worm(CR, [hp, kn, an, ft], lambda t: .075 - .04 * t, 10); ball("black", ft + V((0, -.02, -.05)), (.04, .06, .05), 6); ball(GR, kn, .06, 6)
    with at(SK):
        for q in (-1, 1): leg(hh + V((q * .2, 0, 0)), (q * .22, .85, .1), (0, 1, 0), .65, .6)
    with at(SK @ T(hh) @ Ro(rear, "X") @ T(-hh) @ T((0, y, 0))):
        loft(CR, [((0, .95, 1.15), .24, .28), ((0, .45, 1.22), .25, .3), ((0, -.2, 1.28), .3, .38), ((0, -.5, 1.3), .3, .4), ((0, -.75, 1.5), .2, .22)], 16)
        [chunk(GR if i % 2 else "mossy", (-.28 + 0 * i, .6 - .28 * i, 1.3 - .02 * i), (.04, .22, .12), 6, .4) for i in range(4)]; chunk("moss", (.0, .35, 1.5), (.16, .2, .05), 6, .5)
        worm(CR, [(0, -.55, 1.5), (0, -.75, 1.9), (0, -.95, 2.2)], lambda t: .22 - .1 * t, 12)
        tufts("e6dfc8 matte", lambda: ((lambda t, a: (here((math.cos(a) * .16, -.5 - .45 * t, 1.5 + .7 * t + math.sin(a) * .16)), V((math.cos(a) * .3, -.3 * (1 - t), -1))))(R.random(), R.uniform(0, tau))), (0, 0, -1), .2, .018, 60, .6)
        loft(CR, [((0, -.98, 2.3), .1, .12), ((0, -1.22, 2.2), .075, .09), ((0, -1.45, 2.1), .05, .055)], 10); ball("void", (0, -1.47, 2.09), .035, 6)
        for q in (-1, 1): ball("void", (q * .1, -1.06, 2.32), .035, 6); ball("c8a040 glow", (q * .1, -1.08, 2.32), .02, 6); slab(CR, (q * .1, -.95, 2.36), (q, 0, .4), (0, 1, .3), [(0, -.04), (.22, -.07), (.28, .03), (.05, .06)], .02)
        for q in (-1, 1): leg(V((q * .2, -.5, 1.1)), (q * .22, -.55, fz), (0, -1, 0), .6, .55)
        for q in (-1, 1):
            tr = [V((q * .08, -1.02, 2.4)), V((q * .3, -1.0, 2.7)), V((q * .62, -.95, 2.95)), V((q * 1.0, -.9, 3.15))]; worm(BK, tr, lambda t: .07 - .035 * t, 8)
            br = (((q * .3, -1.0, 2.7), (q * .55, -.7, 3.0), (q * .8, -.6, 3.25)), ((q * .3, -1.0, 2.7), (q * .1, -1.1, 3.0), (q * .2, -1.1, 3.3)), ((q * .62, -.95, 2.95), (q * .75, -1.2, 3.1), (q * 1.0, -1.3, 3.3)), ((q * .62, -.95, 2.95), (q * .45, -.95, 3.15), (q * .45, -.9, 3.35)), ((q * .8, -.92, 3.05), (q * 1.1, -.8, 2.95), (q * 1.25, -.8, 3.1)))
            for a, b, c in br: worm(BK, [a, b, c], lambda t: .035 - .02 * t, 6)
            tufts(BK, lambda: ((lambda t: (here(tr[0].lerp(tr[-1], t) + V((R.gauss(0, .08), R.gauss(0, .08), 0))), V((R.gauss(0, 1), R.gauss(0, 1), 1))))(R.random())), (0, 0, 1), .22, .012, 16, .8)
            for i in range(22): c = V((q * R.uniform(.15, 1.25), R.uniform(-1.35, -.6), R.uniform(2.85, 3.35))); ball("3f5e30 matte" if i % 3 else "5a7a38 matte", c, R.uniform(.07, .12), 6)
            tufts("47683a matte", lambda: (here((q * R.uniform(.1, 1.25), R.uniform(-1.3, -.6), R.uniform(2.7, 3.35))), V((R.gauss(0, 1), R.gauss(0, 1), R.gauss(0, 1)))), (0, 0, 1), .16, .014, 60, .9)
            for x, yy, z, k in ((.45, -.9, 2.7, 0), (.75, -.95, 2.8, 1), (1.05, -.85, 3.0, 0), (.25, -1.05, 2.75, 1), (.9, -1.2, 3.0, 0)):
                c = V((q * x, yy, z - .2)); tube(ST, [c + V((0, 0, .2)), c], .008, 4); ball("9a3a30 matte" if k else "7a3030 matte", c, .055, 8)
            c = V((q * .6, -.9, 2.5)); tube("iron", [c + V((0, 0, .45)), c + V((0, 0, .15))], .01, 4); [tube("iron", [c + V((math.cos(a) * .06, math.sin(a) * .06, .13)), c + V((math.cos(a) * .06, math.sin(a) * .06, -.05))], .008, 4) for a in (0, 1.57, 3.14, 4.7)]; ball("fire", c + V((0, 0, .04)), .035, 8); ball("iron", c + V((0, 0, .16)), (.07, .07, .025), 6)
