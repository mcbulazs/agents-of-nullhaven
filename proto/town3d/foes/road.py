"""The Old Roads: abandoned highways."""
from foekit import *
NAME = "The Old Roads"
ring = lambda c, rx, ry, n=14: [(c[0] + math.cos(a) * rx, c[1] + math.sin(a) * ry, c[2]) for a in [tau * i / n for i in range(n)]]


@foe("Walking Tollgate", "relentless")
def tollgate(p):                                                    # a toll booth gone walking on its two posts, the barrier pole swung like a club
    y = p(0, windup=.2, slam=-.35, hurt=.2, exposed=.0); sw = p(0, windup=.1, slam=-.25); rot = p(-6, windup=-58, slam=12, hurt=-30, exposed=24); drop = p(0, idle2=.02, exposed=-.12)
    for q in (-1, 1):
        hip = V((q * .52, y, 1.25 + drop)); ft = V((q * .58, (-.2 + sw) if q < 0 else (.15 - sw * .6), .08)); kn = bend(hip, ft, .65, .62, (0, -1, 0)); worm("wood", [hip + V((0, 0, .1)), kn, ft + V((0, 0, .05))], lambda t: .12 - .03 * t, 10)
        for t in (.25, .55, .8): tube("iron", ring(hip.lerp(kn, t) if t < .6 else kn.lerp(ft, t - .4), .13, .13, 10), .018, 5, close=True)
        chunk("rust", ft + V((0, -.05, -.02)), (.15, .22, .07), 8, .12)
    with at(T((0, y, drop))):
        slab("wood", (0, 0, 1.2), (1, 0, 0), (0, 0, 1), [(-.7, 0), (.7, 0), (.7, .85), (-.7, .85)], .6)
        for i in range(8): slab("darkwood" if i % 3 else "wood", (-.62 + .18 * i, -.31, 1.2), (0, 0, 1), (1, 0, 0), [(0, -.07), (.82, -.07), (.82, .07), (0, .07)], .03)
        for q in (-1, 1): slab("8a4a36 matte", (0, q * .3, 2.0), (1, 0, 0), (0, -q * .8, -.5), [(-.82, 0), (.82, 0), (.82, .52), (-.82, .52)], .04); [slab("a86044 matte", (-.7 + .3 * i, q * .3 - q * .04, 2.0), (1, 0, 0), (0, -q * .8, -.5), [(0, .1), (.22, .1), (.22, .2), (0, .2)], .05) for i in range(5)]
        tube("darkwood", [(-.86, 0, 2.0), (.86, 0, 2.0)], .045, 6)
        for q in (-1, 1):
            c = V((q * .3, -.38, 1.55)); [tube("iron", ring(c + V((0, 0, z)), .09, .09, 8), .014, 5, close=True) for z in (-.1, .1)]; ball("fire", c, .08, 10); ball("brass", c + V((0, 0, .13)), (.1, .1, .04), 8); ball("brass", c + V((0, 0, -.12)), (.1, .1, .03), 8); tube("iron", [c + V((0, 0, .15)), c + V((0, .05, .3))], .014, 4)
            [tube("iron", [c + V((math.cos(a) * .09, math.sin(a) * .09, -.1)), c + V((math.cos(a) * .09, math.sin(a) * .09, .1))], .012, 4) for a in (0, 1.57, 3.14, 4.7)]
        tube("iron", path([(-.45, -.34, 1.2), (-.2, -.36, 1.0), (0, -.36, .98), (.2, -.36, 1.0), (.45, -.34, 1.2)]), .02, 5); chunk("brass", (0, -.36, .86), (.13, .08, .1), 8, .1); ball("void", (0, -.45, .88), (.04, .01, .025), 6)
        slab("parchment", (0, -.33, 1.75), (1, 0, 0), (0, 0, 1), [(-.3, 0), (.3, 0), (.3, .13), (-.3, .13)], .02)
        with at(T((-.68, -.05, 1.62)) @ Ro(rot, "X")):
            for i in range(6): loft("8a4a40 matte" if i % 2 else "c8bca0 matte", [((0, -.27 * i + .05, 0), .065, .065), ((0, -.27 * (i + 1) + .05, 0), .065, .065)], 8, sub=0)
            [spike("rust", (math.cos(a) * .06, -1.58, math.sin(a) * .06), (math.cos(a) * .14, -1.8, math.sin(a) * .14), .018, 4) for a in (0, 1.57, 3.14, 4.7)]; chunk("stone", (0, .5, 0), (.17, .17, .17), 8, .2); ball("iron", (0, 0, 0), .11, 10)
        tufts("moss", lambda: (here((R.uniform(-.7, .7), R.uniform(-.25, .25), 2.05)), V((0, 0, 1))), (0, 0, 1), .12, .014, 18, .5)


@foe("Faceless Highwayman", "cruel")
def highwayman(p):                                                  # a coat full of stolen clocks and purses, nothing under the hat, two flintlocks
    lean = p(0, windup=-8, slam=9, hurt=-12, exposed=14); y = p(0, windup=.12, slam=-.2, hurt=.14); fl = p(.001, slam=.14)
    with at(T((0, y, 0))):
        for q in (-1, 1):
            hip = V((q * .13, 0, .85)); ft = V((q * .17, -.1 if q < 0 else .06, .06)); kn = bend(hip, ft, .4, .4, (0, -1, 0)); worm("leather", [hip, kn, ft], lambda t: .08 - .02 * t, 10); chunk("leather", ft + V((0, -.08, 0)), (.1, .17, .09), 8, .1); slab("leather", kn + V((0, -.02, .05)), (0, 0, 1), (1, 0, 0), [(-.05, -.12), (.2, -.14), (.2, .14), (-.05, .12)], .02)
        with at(Ro(lean, "X")):
            rag("cloth_n", (0, 0, 1.62), (.27, .18), (0, 0, .34), (.43, .33), folds=13, tear=.3, amp=.2, seed=4); [slab("cloth_k", (q * .04, -.2, 1.62), (q * .25, -.08, -1), (q, 0, .2), [(0, 0), (.6, 0), (0, .13)], .02) for q in (-1, 1)]; [tube("gold", [(0, -.22, 1.45), (k * .05, -.3, 1.2), (k * .12, -.3, 1.05)], .008, 4) for k in (-1, 0, 1)]; [(ball("brass", (k * .12, -.31, .98), (.075, .025, .075), 8), ball("cloth_w", (k * .12, -.335, .98), (.055, .01, .055), 8)) for k in (-1, 0, 1)]; loft("cloth_n", [((0, 0, 1.3), .27, .18), ((0, 0, 1.62), .31, .2), ((0, 0, 1.75), .18, .14)], 14); tube("leather", ring((0, 0, 1.2), .29, .2, 14), .03, 5, close=True)
            rag("cloth_k", (0, .02, 1.66), (.36, .26), (0, .1, .25), (.62, .5), folds=7, tear=.4, amp=.14, seed=9, arc=(.9, 1.6)); chunk("brass", (0, -.2, 1.2), (.06, .03, .06), 6, .05)
            for i in range(32):
                a = tau * R.uniform(.28, .72); z = R.uniform(.45, 1.5); r = .36 + .3 * (1.55 - z) / 1.2; c = V((math.cos(a) * r * .9, math.sin(a) * r * .8 + .12, z))
                with at(T(c) @ Ro(math.degrees(a) - 90, "Z")):
                    if i % 3: ball("brass", (0, 0, 0), (.1, .03, .1), 8); ball("cloth_w", (0, .025, 0), (.075, .012, .075), 8); tube("iron", [(0, .03, 0), (0, .03, .03)], .012, 4); tube("iron", [(0, .03, 0), (.03, .03, 0)], .012, 4)
                    else: ball("leather", (0, 0, -.04), (.08, .06, .09), 8); tube("gold", [(0, 0, .04), (0, 0, .09)], .02, 5); ball("gold", (.03, 0, -.1), .03, 6)
            ball("void", (0, -.02, 1.88), (.17, .18, .2), 14); tube("blood", [(-.12, -.12, 1.68), (0, -.2, 1.62), (.12, -.12, 1.68)], .045, 6)
            def hatf(u, v): a = u * tau; k = (a % (tau / 3)) - tau / 6; r = v * .4 / math.cos(k) * .8; return V((math.cos(a) * r, math.sin(a) * r, 2.0 + .22 * v ** 3 + .02 * math.cos(a * 3) * v))
            grid("cloth_k", hatf, 60, 8, True, .03); loft("cloth_k", [((0, 0, 2.0), .24, .24), ((0, 0, 2.2), .2, .2), ((0, 0, 2.28), .13, .13)], 12); tube("gold", [(math.cos(a) * .25, math.sin(a) * .25, 2.04) for a in [tau * i / 14 for i in range(14)]], .015, 4, close=True)
            tube("cloth_r", path([(-.2, -.25, 2.12), (-.4, -.1, 2.35), (-.5, .15, 2.3), (-.45, .35, 2.1)]), .018, 5, .4)
            for q in (-1, 1):
                s = V((q * .34, 0, 1.5)); d = V(p((q * .1, -1, .1), windup=(q * .2, -.3, 1), slam=(q * .03, -1, 0), hurt=(q * .1, -.2, 1))).normalized(); h = V((q * .4, p(-.5, windup=-.2, slam=-.62), p(1.12, windup=1.5, slam=1.4, hurt=1.4))); e = bend(s, h, .4, .38, (q, .3, -1))
                tube("cloth_n", [s, e], .08, 8, .8); tube("cloth_n", [e, h], .065, 8, .9); ball("leather", h, .065, 8); tube("black", [h + d * .05, h + d * .5], .03, 6, .8); ball("brass", h + d * .5, .035, 6); tube("wood", [h - d * .02, h - d * .08 + V((0, .08, -.16))], .04, 6)
                chunk("wood", h - d * .05 + V((0, .1, -.1)), (.04, .05, .08), 6, .05); [spike("fire" if k % 2 else "ember", h + d * .53, h + d * .53 + (d * .7 + V((math.cos(k * 1.1), math.sin(k * 1.1), 0)) * (.6 if k % 2 else .35)) * (.02 + fl * (1.6 if k % 2 else 1.1)), .035, 4) for k in range(9)]; ball("cloth_grey", h + d * .85 + V((0, 0, .08)), fl * 1.1, 8); ball("cloth_grey", h + d * 1.0 + V((0, 0, .2)), fl * .8, 8)


@foe("Hearse Coach", "cruel")
def hearsecoach(p):                                                 # a broken funeral coach crawling on its shafts, which end in claws
    tilt = p(0, idle2=-.8, windup=-9, slam=7, hurt=-8, exposed=6); y = p(0, windup=.2, slam=-.4, hurt=.25)
    with at(T((0, y, 0))):
        with at(T((0, .45, .5)) @ Ro(tilt, "X") @ T((0, -.45, -.5))):
            slab("cloth_k", (0, 0, .6), (0, 1, 0), (0, 0, 1), [(-.9, .0), (.9, 0), (.9, .95), (-.9, .95)], 1.0)
            for yy in (-.4, .4): slab("void", (-.505, yy, .72), (0, 1, 0), (0, 0, 1), [(-.2, 0), (.2, 0), (.2, .55), (-.2, .55)], .02); tube("gold", [(-.52, yy - .22, .72), (-.52, yy + .22, .72), (-.52, yy + .22, 1.3), (-.52, yy - .22, 1.3)], .018, 5, close=True)
            tube("gold", [(-.52, -.85, .62), (-.52, .85, .62)], .025, 5); tube("gold", [(-.52, -.85, 1.52), (-.52, .85, 1.52)], .025, 5)
            loft("cloth_k", [((0, -.92, 1.55), .56, .06), ((0, 0, 1.68), .58, .15), ((0, .92, 1.55), .56, .06)], 14); slab("cloth_r", (-.5, -.1, .98), (0, 1, 0), (0, 0, 1), [(-.1, 0), (.1, 0), (.14, .5), (-.14, .5)], .02)
            for sx in (-1, 1):
                for sy in (-1, 1): spike("black", (sx * .5, sy * .85, 1.65), (sx * .55, sy * .95 + .1, 2.15), .045, 5, (0, 0, .05)); ball("black", (sx * .5, sy * .85, 1.65), .07, 8)
            [spike("black", (0, .1 * i - .4, 1.75), (R.uniform(-.1, .1), .1 * i - .4 + R.uniform(-.2, .2), 2.2 - .03 * i), .03, 5) for i in range(9)]
            for q in (-1, 1): ball("void", (q * .32, -.935, .82), (.075, .02, .075), 8); ball("teal", (q * .32, -.92, .82), .04, 8)
            [spike("bone", (x * .13, -.94, .45), (x * .13, -1.0, .3 + .04 * (x % 2)), .03, 5) for x in range(-3, 4)]; ball("void", (0, -.95, .5), (.4, .03, .1), 10)
            tube("iron", [(-.2, -1.0, 1.4), (-.2, -1.25, 1.55), (-.2, -1.2, 1.2)], .015, 4); ball("teal", (-.2, -1.2, 1.12), .06, 8)
        for q in (-1, 1):
            with at(T((q * .6, .45, .5)) @ Ro(p(0, idle2=2, windup=-14, slam=60), "X")):
                [tube("wood", ring((0, 0, 0), .44, .44, 28) and [(q * .06 + 0, math.cos(a) * .44, math.sin(a) * .44) for a in [tau * i / 28 for i in range(28)]], .03, 6, close=True) for q in (-.0,)] if False else None
                for sd in (-.07, .07): tube("wood", [(sd, math.cos(a) * .44, math.sin(a) * .44) for a in [tau * i / 28 for i in range(28)]], .028, 6, close=True)
                for i in range(12): a = tau * i / 12; (q < 0 and i in (4, 5)) or tube("darkwood", [(0, 0, 0), (0, math.cos(a) * .44, math.sin(a) * .44)], .022, 5)
                ball("iron", (0, 0, 0), .07, 8); [chunk("iron", (sd * 2, math.cos(a) * .44, math.sin(a) * .44), (.04, .06, .06), 5, .1) for sd in (.0,) for a in (.3, 1.9, 3.5, 5.0)]
            s = V((q * .42, -.8, .75)); h = V((q * .62, p(-.95, windup=-.7, slam=-1.25), p(.08, windup=.9, slam=.35))); e = bend(s, h, .6, .6, (q, 0, 1)); worm("darkwood", [s, e, h], lambda t: .08 - .03 * t, 8); tube("iron", ring(s.lerp(e, .5), .08, .08, 8), .016, 4, close=True)
            for f in range(4): ang = (f - 1.5) * .34; hv = h + V((math.sin(ang) * .12, 0, 0)); spike("bone", hv, hv + V((math.sin(ang) * .22, p(-.22, windup=-.15, slam=-.4), p(-.04, windup=.1, slam=.0))), .028, 5, (0, 0, .08))
            ball("black", h, (.1, .08, .06), 8)


@foe("Hangman's Crow", "cruel")
def gallowscrow(p):                                                 # a crow as tall as a man in a hangman's hood, a noose round its neck
    lean = p(0, windup=-12, slam=30, hurt=-16, exposed=22); y = p(0, windup=.15, slam=-.5, hurt=.2)
    for q in (-1, 1):
        hip = V((q * .13, .1 + y * .5, .78)); ft = V((q * .17, -.12 + y * .5 + (.1 if q > 0 else 0), .03)); kn = bend(hip, ft, .4, .4, (0, 1, 0)); worm("black", [hip, kn, ft + V((0, 0, .04))], lambda t: .06 - .03 * t, 8)
        [spike("black", ft + V((0, 0, .03)), ft + V((math.sin(a) * .1, -.22, -.0)), .022, 4) for a in (-.5, 0, .5)]; spike("black", ft + V((0, 0, .03)), ft + V((0, .15, 0)), .02, 4)
    with at(T((0, y + .05, .8)) @ Ro(lean, "X") @ T((0, 0, -.8))):
        loft("furblack", [((0, .65, .85), .06, .05), ((0, .3, .95), .28, .3), ((0, -.15, 1.1), .3, .34), ((0, -.4, 1.28), .17, .18)], 14)
        tufts("furblack", lambda: ((lambda a, t: (here((math.cos(a) * .3, .25 - .6 * t, .95 + .3 * t + math.sin(a) * .3)), turn((math.cos(a), 0, math.sin(a)))))(R.uniform(0, tau), R.random())), (0, .5, -.3), .17, .014, 55, .6)
        worm("furblack", [(0, -.3, 1.2), (0, -.45, 1.4), (0, -.5, 1.58)], lambda t: .14 - .05 * t, 10)
        loft("cloth_k", [((0, -.48, 1.46), .2, .2), ((0, -.46, 1.7), .15, .15), ((0, -.4, 1.98), .01, .01)], 12); rag("cloth_k", (0, -.47, 1.5), (.24, .22), (0, -.4, 1.1), (.34, .28), folds=6, tear=.35, amp=.1, seed=3)
        spike("black", (0, -.6, 1.6), (0, -1.05, 1.47), .075, 6, (0, 0, -.06)); spike("black", (0, -.6, 1.56), (0, -.98, 1.4), .05, 6)
        for q in (-1, 1): ball("red", (q * .08, -.62, 1.7), .028, 8)
        tube("wrap", ring((0, -.46, 1.38), .18, .17, 14), .03, 6, close=True); ball("wrap", (-.1, -.62, 1.32), .06, 8); tube("wrap", [(-.1, -.62, 1.3), (-.12, -.64, 1.0), (-.08, -.6, .72)], .022, 5); tube("wrap", ring((0, -.46, 1.34), .2, .18, 14), .02, 5, close=True)
        for i in range(6): a = (i - 2.5) * .22; slab("furblack", (0, .6, .85), (math.sin(a), .8, -.5), (1, 0, 0), [(0, -.07), (.5, -.08), (.62, 0), (.5, .08)], .015)
        for q in (-1, 1):
            r = V((q * .3, -.05, 1.2)); ang = math.radians(p(-75, idle2=-72, windup=40, slam=8, hurt=-20, exposed=-85)); sp = p(0, slam=-.3, windup=.15)
            for i in range(10):
                th = ang + (i - 4.5) * .12; w = V((q * math.cos(th), sp * (i / 9) - .1, math.sin(th))); L = 1.0 - .04 * abs(i - 3); slab("furblack" if i % 2 else "furdark", r + V((q * .02 * i, 0, 0)), w, (0, 1, 0), [(0, -.085), (L, -.07), (L * 1.04, .0), (L, .07), (0, .085)], .016)
            wa = r + V((q * math.cos(ang) * .45, 0, math.sin(ang) * .45)); tube("furdark", [r, wa], .06, 6, .7); ball("furblack", r, .1, 8)


@foe("Milestone Tortoise", "hide")
def milestone(p):                                                   # a tortoise whose shell is a heap of stacked milestones
    hx = p(-1.0, idle2=-1.04, windup=-.62, slam=-1.3, hurt=-.7, exposed=-.8); y = p(0, windup=.15, slam=-.3, hurt=.12); tl = p(0, windup=-6, slam=5, hurt=-5, exposed=6)
    with at(T((0, y, 0))):
        for sx in (-1, 1):
            for sy in (-1, 1): hip = V((sx * .6, sy * .5, .5)); ft = V((sx * .78, sy * .55 + (.12 if sy < 0 else 0) * (y != 0), .05)); worm("rot", [hip, hip.lerp(ft, .5) + V((sx * .1, 0, 0)), ft], lambda t: .19 - .06 * t, 10); [spike("bone", ft + V((sx * .05, -.05, 0)), ft + V((sx * .14, -.18 + .05 * i, -.02)), .03, 4) for i in (0, 1, 2)]
        with at(T((0, .1, 0)) @ Ro(tl, "X")):
            loft("darkstone", [((0, 0, .25), .82, 1.08), ((0, 0, .6), .72, .95), ((0, 0, .95), .44, .6), ((0, 0, 1.12), .1, .14)], 18)
            for ri, (rx, ry, z, n, lean, sc) in enumerate(((.8, 1.04, .3, 16, .5, 1.0), (.58, .8, .6, 11, .45, .9), (.32, .46, .9, 6, .3, .75))):
                for i in range(n):
                    a = tau * (i + .5 * (ri % 2)) / n; c = V((math.cos(a) * rx, math.sin(a) * ry, z)); rad = V((math.cos(a) * ry, math.sin(a) * rx, 0)).normalized(); tg = V((-math.sin(a) * rx, math.cos(a) * ry, 0)).normalized(); up = V((0, 0, 1)) + rad * lean
                    slab("stone" if (i + ri) % 3 else "mossy", c, tg, up, [(-.13 * sc, 0), (.13 * sc, 0), (.13 * sc, .22), (.09 * sc, .33), (0, .37), (-.09 * sc, .33), (-.13 * sc, .22)], .12)
                    for k in (-1, 0, 1): k == 0 and i % 2 or slab("darkstone", c + rad * .065 + up.normalized() * .12, tg, up, [(k * .04 - .01, 0), (k * .04 + .01, 0), (k * .04 + .01, .11), (k * .04 - .01, .11)], .01)
            slab("sandstone", (0, -.05, 1.0), (1, 0, 0), (0, 0, 1), [(-.14, 0), (.14, 0), (.14, .35), (.07, .44), (-.07, .44), (-.14, .35)], .14); slab("brass", (-.08, -.12, 1.16), (1, 0, 0), (0, 0, 1), [(-.06, 0), (.06, 0), (.06, .12), (-.06, .12)], .01)
            [chunk("moss", (R.uniform(-.7, .7), R.uniform(-.9, .9), R.uniform(.35, .8)), (.12, .12, .05), 6, .5) for _ in range(6)]
        hd = V((0, -1.15 + hx * .0 + (hx + 1) * .5, .5 + .1 * (hx + 1))); worm("rot", [(0, -.7, .45), (0, -.95 + (hx + 1) * .3, .5), hd], lambda t: .2 - .05 * t, 10)
        with at(T(hd) @ Ro(p(0, windup=-14, slam=18), "X")):
            loft("rot", [((0, .05, 0), .17, .15), ((0, -.2, -.02), .15, .13), ((0, -.38, -.04), .08, .07)], 10); spike("bone", (0, -.3, -.02), (0, -.5, -.09), .07, 6, (0, 0, -.03)); spike("bone", (0, -.3, -.1), (0, -.44, -.06), .05, 5)
            for q in (-1, 1): ball("ember", (q * .13, -.12, .06), .028, 7); slab("darkstone", (q * .1, -.1, .1), (q * .5, -1, 0), (0, 0, 1), [(0, 0), (.14, 0), (.12, .04), (0, .05)], .03)


@foe("Keeper of the Bridge", "gate")
def bridgekeeper(p):                                                # a giant hunched beneath the stone arch of a bridge, which he wears as a yoke
    lean = p(0, idle2=1.5, windup=-9, slam=18, hurt=-12, exposed=14); y = p(0, windup=.2, slam=-.5, hurt=.25)
    for q in (-1, 1):
        hip = V((q * .26, .35 + y * .4, .98)); ft = V((q * .36, (.02 - .3 * (y < 0)) if q < 0 else .25, .06)); kn = bend(hip, ft, .55, .55, (0, -1, 0)); worm("58604e matte", [hip, kn, ft + V((0, 0, .05))], lambda t: .2 - .07 * t, 10); chunk("58604e matte", ft + V((0, -.08, 0)), (.16, .24, .08), 8, .12); chunk("stone", kn + V((0, -.12, 0)), (.14, .1, .14), 6, .3)
    with at(T((0, y, 0)) @ T((0, .3, .95)) @ Ro(lean, "X") @ T((0, -.3, -.95))):
        rag("cloth_b", (0, .3, 1.05), (.38, .3), (0, .2, .5), (.46, .36), folds=8, tear=.4, amp=.1, seed=7)
        loft("58604e matte", [((0, .3, .95), .38, .3), ((0, .1, 1.3), .5, .38), ((0, -.1, 1.55), .62, .42), ((0, -.2, 1.66), .4, .3)], 14); [ball("58604e matte", (q * .55, .0, 1.62), (.3, .3, .26), 10) for q in (-1, 1)]
        tufts("moss", lambda: ((lambda a, z: (here((math.cos(a) * .55, .05 + math.sin(a) * .38, z)), V((0, 0, 1))))(R.uniform(0, tau), R.uniform(1.4, 1.8))), (0, 0, 1), .16, .02, 24, .5)
        hd = V((0, -.62, 1.5)); worm("58604e matte", [(0, -.15, 1.55), (0, -.4, 1.52), hd], lambda t: .22, 8); ball("58604e matte", hd + V((0, -.08, -.04)), (.21, .23, .22), 12); slab("darkstone", hd + V((0, -.26, .08)), (1, 0, 0), (0, 0, 1), [(-.2, 0), (.2, 0), (.22, .05), (-.2, .05)], .1)
        for q in (-1, 1): ball("ember", hd + V((q * .09, -.3, .04)), .03, 7); spike("oldbone", hd + V((q * .1, -.28, -.12)), hd + V((q * .12, -.34, .05)), .03, 5)
        for q in (-1, 1):
            s = V((q * .64, 0, 1.45)); h = V((q * .7, p(-.6, windup=-.1, slam=-1.0), p(.2, windup=1.0, slam=.15))); e = bend(s, h, .6, .6, (q, .2, -.6)); worm("58604e matte", [s, e, h], lambda t: .17 - .05 * t, 10); chunk("58604e matte", h, (.15, .15, .14), 8, .2); chunk("stone", e, (.12, .1, .12), 6, .3)
        with at(T((0, .15, 1.45)) @ Ro(-8, "X")):
            for rr, ns in ((.92, 15), (1.2, 18)):
                for i in range(ns): a = pi * (i + .5) / ns; c = V((math.cos(a) * rr * 1.0, 0, math.sin(a) * rr)); chunk("stone" if i % 3 else "mossy", c, (.19, .3, .19), 8, .15)
            for sx in (-1, 1):
                for k in range(5): chunk("stone" if k % 2 else "mossy", (sx * (1.06 + .02 * (k % 2)), 0, -.15 - .28 * k), (.2, .3, .16), 8, .15)
            for i in range(9): chunk("darkstone", (-1.1 + .275 * i, 0, 1.38 - .15 * abs(i - 4) * .0 + .06 * (i % 2)), (.16, .28, .12), 6, .2) if False else None
            for i in range(10): a = pi * (i + .5) / 10; chunk("mossy", (math.cos(a) * 1.35, .22 * (-1) ** i, math.sin(a) * 1.35 - .05), (.1, .1, .08), 6, .4)
            tufts("leaf", lambda: ((lambda a: (here((math.cos(a) * 1.3, R.uniform(-.2, .2), math.sin(a) * 1.3)), V((0, 0, 1))))(R.uniform(.3, 2.8))), (0, 0, 1), .22, .018, 24, .5); [chunk("black", (math.cos(a) * 1.0, -.31, math.sin(a) * 1.0), (.05, .02, .05), 5) for a in (.5, 1.6, 2.7)]
