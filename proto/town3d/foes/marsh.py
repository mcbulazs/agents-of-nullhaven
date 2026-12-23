"""The Drowned Marsh: rot, reeds and a sunken church."""
from foekit import *
NAME = "The Drowned Marsh"


@foe("Heron Priest", "cruel")
def heron(p):                                                       # a wading bird in rotten vestments, a smoking censer hanging from its beak
    y = p(0, windup=.2, slam=-.3, hurt=.2, exposed=.05); lean = p(0, windup=-9, slam=14, hurt=-10, exposed=20)
    hd = p(V((0, -.25, 2.2)), idle2=V((0, -.25, 2.17)), windup=V((0, .4, 2.2)), slam=V((0, -1.05, 1.2)), hurt=V((0, .3, 1.9)), exposed=V((0, -.5, 1.2))); s = V((0, -.2, 1.3))
    with at(T((0, y, 0))):
        for q in (-1, 1):
            tube("pale", [(q * .12, .05, 1.08), (q * .15, .26, .62), (q * .15, .0, .15), (q * .15, -.02, .05)], .026, 6); [spike("pale", (q * .15, -.02, .04), (q * .15 + q * k * .06, -.3, .012), .022, 5) for k in (-1, 0, 1)]; spike("pale", (q * .15, .0, .04), (q * .15, .2, .012), .02, 5)
            tube("furgrey", [(q * .12, .05, 1.08), (q * .15, .26, .62)], .045, 6, .6)
        with at(T((0, 0, 1.12)) @ Ro(lean, "X")):
            ball("furgrey", (0, 0, 0), (.24, .4, .24), 16); [slab("furdark", (0, .38, .0), (0, 1, -.3), (1, 0, 0), [(-.1 + i * .1, -.02), (-.06 + i * .1, .5), (-.02 + i * .1, -.02)], .015) for i in range(-1, 2)]
            for q in (-1, 1): slab("furdark", (q * .28, -.1, .12), (0, 1, -.4), (q, 0, 0), [(-.1, .04), (.45, .02), (.62, -.1), (.5, -.22), (.2, -.2), (-.1, -.12)], .03)
            rag("cloth_v", (0, .0, .2), (.27, .42), (0, .08, -.5), (.36, .52), 10, .35, .012, .12, 2, (0, .5)); rag("cloth_y", (0, -.02, .2), (.265, .41), (0, .0, .0), (.3, .46), 8, 0, .02, .05, 1, (.52, 1))
            slab("gold", (-.34, -.12, -.02), (0, 1, 0), (0, 0, 1), [(-.03, -.12), (.03, -.12), (.03, -.03), (.12, -.03), (.12, .03), (.03, .03), (.03, .2), (-.03, .2), (-.03, .03), (-.12, .03), (-.12, -.03), (-.03, -.03)], .02)
        m1 = s + (hd - s) * .35 + V((0, .24, 0)); m2 = s + (hd - s) * .72 + V((0, -.12, 0)); worm("furgrey", [s, m1, m2, hd], lambda t: .11 - .065 * t, 12); tube("white", [(0, -.18, 1.3), (0, -.22, 1.1)], .01, 3)
        with at(T(hd) @ Ro(p(0, slam=-8, windup=10), "X")):
            ball("furgrey", (0, 0, 0), (.075, .11, .075), 12); spike("cloth_y", (0, -.07, 0), (0, -.66, -.1), .048, 6); spike("furdark", (0, .05, .04), (0, .34, .14), .02, 4, (0, 0, .05)); [spike("white", (0, .0, .06), (0, .1 + i * .05, .2 + i * .02), .014, 4) for i in range(3)]
            ball("yellow", (-.065, -.06, .03), .034, 8); ball("void", (-.04, -.1, .04), .02, 6)
            tube("iron", [(0, -.42, -.07), (0, -.42, -.26), (0, -.40, -.46)], .012, 4); ball("brass", (0, -.4, -.55), (.1, .1, .09), 12); ball("ember", (0, -.4, -.62), (.07, .07, .05), 8); [spike("brass", V((0, -.4, -.5)) + V((math.cos(a) * .09, math.sin(a) * .09, 0)), V((0, -.4, -.64)) + V((math.cos(a) * .1, math.sin(a) * .1, 0)), .015, 4) for a in (0, 2.1, 4.2)]
            [ball("ghostpale", (R.uniform(-.1, .1), -.4 + R.uniform(-.05, .05), -.45 + .12 * i), .03 + .01 * i, 6) for i in range(1, 5)]
        [chunk("mossy", (R.uniform(-.2, .2), R.uniform(-.2, .2), .03), (.1, .1, .05), 6) for _ in range(5)]


@foe("Coin Idol", "hide")
def idol(p):                                                        # a toad idol: carved grey stone on its camera side, warty flesh on the other, gold pouring from its mouth
    y = p(0, windup=.2, slam=-.35, hurt=.2, exposed=.1); sq = p(1., idle2=1.02, windup=.9, slam=1.1, exposed=.82); tz = p(0, windup=.0, slam=.6, hurt=.1, exposed=.05); jaw = p(.05, windup=.02, slam=.3, hurt=.1, exposed=.18); mz = .6 * sq + .12
    slab("darkstone", (-.62, -1.7, .15), (1, 0, 0), (0, 1, 0), [(0, 0), (1.24, 0), (1.24, 2.3), (0, 2.3)], .3); [chunk("mossy", (R.uniform(-.55, .55), R.uniform(-1.6, .5), .3), (.14, .11, .05), 6) for _ in range(6)]
    with at(T((0, y, .3)) @ Ro(p(0, windup=-12, slam=14, hurt=-8, exposed=10), "X")):
        flesh = "5a5a34 wet"; ball(flesh, (0, 0, .5 * sq), (.62, .55, .5 * sq), 20); [ball("6c6a3c wet", (R.uniform(-.1, .55), R.uniform(-.45, .3), .62 * sq + R.uniform(0, .3)), R.uniform(.03, .06), 6) for _ in range(16)]
        for k in range(6):                                           # the stone half: carved blocks in courses, straight seams between them
            for i in range(6):
                a = pi * .5 + pi * i / 7.5; z = .12 + .17 * k * sq; e = (1 - ((z / sq - .5) / .62) ** 2) ** .5 if abs(z / sq - .5) < .6 else .2; (k == 5 and i % 2) or chunk("8b8780 matte" if (i + k) % 3 else "6c6a64 matte", (math.cos(a) * .6 * e * 1.0 + (0 if i not in (0, 8) else 0), math.sin(a) * .54 * e, z + .03), (.115, .115, .09), 6, .08)
        [tube("void", [(-.6, -.05 + .1 * i, .2 + .1 * i), (-.5, .15, .7 + .08 * i)], .013, 4) for i in range(3)]
        for q in (-1, 1):
            leg = [V((q * .45, -.2, .5)), V((q * .62, -.55, .3)), V((q * .55, -.78, .08))]
            if q > 0: tube(flesh, leg, .17, 8, .55); [ball(flesh, (.55 + k * .09, -.86, .06), (.06, .1, .05), 6) for k in (-1, 0, 1)]
            else: [chunk("8b8780 matte" if k % 2 else "6c6a64 matte", leg[0].lerp(leg[1], k / 2) if k < 3 else leg[2], (.16 - .02 * k, .14, .12 - .015 * k), 6, .1) for k in range(4)]; [chunk("8b8780 matte", (-.55 - k * .09, -.86, .06), (.06, .1, .05), 5) for k in (-1, 0, 1)]
        ball(flesh, (0, -.45, .55 * sq + .12), (.46, .3, .24), 14)
        with at(T((0, -.66, mz)) @ Ro(jaw * 70, "X")):               # a wide flat mouth, the lower lip dropping as the coins pour
            ball("void", (0, -.02, 0), (.4, .1, .035), 10); ball(flesh, (0, -.05, -.05), (.43, .12, .06), 10); [ball("gold", (R.uniform(-.3, .3), -.1 - .01 * i, -.03 + .01 * (i % 2)), (.06, .015, .06), 8) for i in range(6)]
        for i in range(15):                                          # the stream of coins down to the plinth
            t = i / 14; s = .3 + tz * 1.3; ball("gold", (R.uniform(-.2, .2) * (.3 + t), -.78 - 1.1 * t * s, max(.03, mz - (mz + .0) * t ** 1.2)), (.055, .016, .055), 8)
        for q in (-1, 1):
            m = "8b8780 matte" if q < 0 else flesh; c = V((q * .31, -.44, .7 * sq + .2)); ball(m, c, (.12, .1, .1), 10); ball("void", c + V((0, -.07, -.01)), (.07, .03, .05), 8); ball("ember", c + V((0, -.1, -.01)), .02, 6); ball(m, c + V((0, -.02, .06)), (.15, .13, .07), 10)
    with at(T((0, y + .5, .3))):
        slab("6c6a64 matte", (0, 0, 0), (1, 0, 0), (0, 0, 1), [(-.4, 0), (.4, 0), (.4, .9), (.25, 1.25), (0, 1.35), (-.25, 1.25), (-.4, .9)], .14)
        [tube("8b8780 matte", [V((math.cos(a) * r, -.08, .85 + math.sin(a) * r)) for a in [tau * i / 20 for i in range(21)]], .018, 4) for r in (.22, .12)]; [tube("mossy", [(x, -.07, 1.3 - .08 * (x > 0)), (x * 1.05, -.08, .9 - .25 * abs(math.sin(x * 9)))], .014, 4) for x in (-.3, -.18, -.05, .1, .22, .32)]


@foe("Drowned Bellringer", "cruel")
def ringer(p):                                                      # a sunken sexton hauling a huge church bell, which he swings like a flail
    sw = p(-50, idle2=-45, windup=78, slam=-82, hurt=34, exposed=2); lean = p(8, windup=-18, slam=26, hurt=-14, exposed=34); y = p(0, windup=.12, slam=-.2, hurt=.14, exposed=-.08)
    with at(T((0, y, 0))):
        chunk("swamp", (0, .1, .2), (.62, .55, .3), 10, .3); [chunk("mossy", (R.uniform(-.5, .5), R.uniform(-.4, .5), .17), (.12, .12, .06), 6) for _ in range(8)]; [tube("cloth_g", [(a, b, .1), (a + R.uniform(-.1, .1), b - .1, .5 + R.uniform(0, .5))], .015, 4) for a in (-.5, -.35, .4, .55) for b in (.3, .45)]
        with at(T((0, .05, .75)) @ Ro(lean, "X")):
            loft("pale", [((0, 0, 0), .26, .17), ((0, 0, .3), .28, .19), ((0, -.02, .62), .33, .2), ((0, -.04, .8), .27, .17)], 14, (1, 0, 0)); rag("cloth_k", (0, 0, .78), (.34, .22), (0, .06, -.1), (.42, .28), 9, .3, .01, .12, 4)
            ball("pale", (0, -.1, 1.0), (.14, .16, .15), 12); [tube("darkwood", [(q * .06, -.22, 1.0), (q * .1, -.32, .93)], .01, 3) for q in (-1, 1)]; ball("teal", (-.07, -.24, 1.04), .032, 8); ball("teal", (.07, -.24, 1.04), .032, 8); ball("void", (0, -.25, .94), (.05, .02, .04), 6)
            [tube("cloth_g", [(R.uniform(-.1, .1), -.02, 1.12), (R.uniform(-.2, .2), R.uniform(.0, .2), .9 - .1 * i)], .012, 4) for i in range(7)]
            hand = V((-.42, -.45, .64)); tube("pale", [(-.28, -.02, .75), (-.4, -.2, .7), hand], .06, 8, .7); tube("pale", [(.28, -.02, .75), (.3, -.2, .55), hand + V((.12, -.04, .0))], .06, 8, .7); ball("pale", hand, .07, 8)
        piv = V((-.44, -.5, 1.62))
        with at(T(piv) @ Ro(sw, "X")):
            tube("rust", [(0, 0, 0), (0, 0, -.2)], .02, 5)
            loft("4f7a68 metal", [((0, 0, -.15), .1, .1), ((0, 0, -.25), .16, .16), ((0, 0, -.5), .22, .22), ((0, 0, -.8), .32, .32), ((0, 0, -1.05), .44, .44), ((0, 0, -1.1), .47, .47)], 18, (1, 0, 0), thick=.03)
            tube("brass", [V((math.cos(a) * .46, math.sin(a) * .46, -1.1)) for a in [tau * i / 18 for i in range(18)]], .03, 5, close=True); tube("iron", [(0, 0, -.5), (0, 0, -1.1)], .02, 5); ball("iron", (0, 0, -1.15), .09, 8)
            [tube("brass", [(math.cos(a) * .2, math.sin(a) * .2, -.6), (math.cos(a) * .44, math.sin(a) * .44, -1.05)], .012, 3) for a in [tau * i / 6 for i in range(6)]]
            [tufts("cloth_g", lambda: (V((math.cos(a) * .34, math.sin(a) * .34, -.8)), V((math.cos(a), math.sin(a), 0))), (0, 0, -1), .25, .012, 4, .3) for a in (0, 2, 4)]


@foe("Eel Knot", "hide")
def eelknot(p):                                                     # a crouching man made of tangled eels, which unravel as it lunges
    reach = p(0, windup=-.25, slam=.55, hurt=-.3, exposed=-.15); y = p(0, windup=.18, slam=-.25, hurt=.2, exposed=.15); sag = p(0, hurt=.1, exposed=.35); hz = p(1.5, idle2=1.52, windup=1.62, slam=1.25, hurt=1.3, exposed=.95)
    sk = ["4a5e60 wet", "3e4a34 wet", "5e6a72 wet", "4a303a wet"]
    def eel(pts, r, j=.05, mats=sk):
        a = [V(q) + V((R.gauss(0, j), R.gauss(0, j), R.gauss(0, j))) for q in pts]; m = mats[R.randrange(4)]; worm(m, a, lambda t: r * (1 - .4 * abs(t - .5)), 8, 4)
    with at(T((0, y, 0))):
        for q in (-1, 1):                                           # legs: a crouch of coiled eels
            for i in range(5): eel([(q * .12, .15 + .1 * i % .2, .75 - sag * .2), (q * (.34 + .03 * i), .3, .5), (q * .3, -.3 - .05 * i, .3), (q * (.34 + .06 * i), -.58, .05)], .05)
        for i in range(10): eel([(R.uniform(-.2, .2), .5, .45), (R.uniform(-.3, .3), .35, .85 - sag * .2), (R.uniform(-.3, .3), .0, 1.1 - sag * .3), (R.uniform(-.2, .2), -.22, hz - .28 - sag * .2)], .062, .06)
        for i in range(8): a = i * 2.4; eel([(math.cos(a) * .22, .1 + math.sin(a) * .2, 1.3 - sag * .25), (math.cos(a + 1) * .3, -.15 + math.sin(a) * .25, 1.2 - sag * .25), (math.cos(a + 2) * .25, .3, .8)], .05, .04)
        for q in (-1, 1):                                           # arms unravel forwards
            for i in range(5): eel([(q * .3, 0, 1.2 - sag * .25), (q * (.45 + .03 * i), -.3 + reach * .5, .95 - sag * .3 + .03 * i), (q * (.4 + .05 * i), -.7 + reach, .55 + .05 * i - sag * .3), (q * (.36 + .08 * i), -.95 + reach * 1.2, .35 + .1 * i - sag * .2 - reach * .2)], .045, .02)
        for i in range(9): a = i * .9; eel([(math.cos(a) * .12, -.12 + math.sin(a) * .1, hz - .18), (math.cos(a) * .17, -.2 + math.sin(a) * .13, hz), (math.cos(a + 1) * .15, -.12 + math.sin(a) * .1, hz + .15)], .045, .02)
        [ball("yellow", (q * .09, -.36, hz + .03), .034, 8) for q in (-1, 1)]; [ball("void", (0, -.33 - .03 * i, hz - .1 - .06 * i), (.04, .02, .03), 6) for i in range(1)]
        [tube("ghostpale", [(a, b, .01), (a * 1.2, b - .15, .02)], .02, 4) for a, b in ((-.5, -.6), (.2, -.7), (.5, .3))]


@foe("Boat Crab", "relentless")
def boatcrab(p):                                                    # a mud-green crab living under an upturned rowing boat, an oar clamped in its great claw
    y = p(0, windup=.15, slam=-.1, hurt=.2, exposed=0); dz = p(0, idle2=.02, exposed=-.12, hurt=.03); oar = p(5, idle2=9, windup=58, slam=-85, hurt=40, exposed=30); step = p(0, idle2=.04, windup=-.05, slam=.08); lift = p(0, windup=.45, slam=-.05, exposed=-.2)
    zg = lambda l: 1.0 - .3 * (l / 1.3) ** 2; dp = lambda l: .55 * max(0, 1 - (l / 1.3) ** 2) ** .55; wd = lambda l: .6 * max(0, 1 - (l / 1.3) ** 2) ** .5
    hp = lambda l, a, r=1: V((wd(l) * r * math.cos(a), l, zg(l) + dp(l) * r * max(0, math.sin(a)) ** .8))
    crab = "4c5e3c wet"; sh = "6e7e52 wet"
    with at(T((0, y, dz))):
        for s in range(6):                                           # overlapping strakes, one painted, a hole in the side showing the ribs
            a0, a1 = pi * s / 6, pi * (s + 1) / 6; grid(("5c6e66 matte", "4a3c30 matte", "5a4838 matte")[s % 3], lambda u, v, a0=a0, a1=a1: hp(-1.3 + 2.6 * u, min(pi, a0 + (a1 - a0) * v * 1.12), 1 + .04 * (1 - v)), 26, 2, False, .03, 0, lambda u, v, s=s: s in (3, 4) and .55 < u < .72)
        [tube("darkwood", [hp(l, pi * k / 10, .93) for k in range(11)], .03, 5) for l in (-.3, -.1, .1, .3, .55, .8)]; tube("2e2620 matte", [hp(-1.3 + 2.6 * k / 18, pi / 2, 1.05) for k in range(19)], .05, 5)
        [tube("darkwood", [hp(-1.3 + 2.6 * k / 18, a, 1.0) for k in range(19)], .035, 5) for a in (0, pi)]; spike("darkwood", (0, -1.3, 1.02), (0, -1.65, .78), .05, 5); spike("darkwood", (0, 1.3, 1.02), (0, 1.6, .83), .05, 5)
        [slab("5c6e66 matte", hp(R.uniform(-1, 1), pi * R.uniform(.55, .95), 1.06), (R.uniform(-1, 1), R.uniform(-1, 1), 1), (R.random(), R.random(), 0) and V((1, .3, 0)), [(-.05, -.02), (.06, -.02), (.04, .06), (-.03, .04)], .008) for _ in range(10)]
        def net(u, v): return V((-.58 - .05 * math.sin(u * 9) - .1 * v, -.2 + u * 1.1, .94 - v * .55 + .03 * math.sin(u * 13)))
        grid("6a6048 matte", net, 14, 8, False, .004, 0, lambda u, v: (int(u * 14) + int(v * 8)) % 2 == 0 or (v > .55 and int(u * 14) % 3 == 0)); tube("rust", [net(i / 14, 0) for i in range(15)], .015, 4)
        ch = [V((-.12 - .02 * i, -1.2 + .02 * i, .9 - .065 * i)) for i in range(8)]; [ball("rust", c, (.05, .022, .035) if i % 2 else (.022, .05, .035), 6) for i, c in enumerate(ch)]; e = ch[-1] + V((0, 0, -.05)); tube("rust", [e, e + V((0, 0, -.28))], .028, 5); tube("rust", [e + V((-.12, 0, -.2)), e + V((-.02, 0, -.12)), e + V((0, 0, -.12)), e + V((.1, 0, -.12))], .02, 4) if False else tube("rust", [e + V((-.16, 0, -.34)), e + V((-.12, 0, -.4)), e + V((0, 0, -.44)), e + V((.12, 0, -.4)), e + V((.16, 0, -.34))], .025, 5); tube("rust", [e + V((-.12, 0, -.08)), e + V((.12, 0, -.08))], .02, 4)
        ball(crab, (0, -.1, .38), (.52, .68, .26), 16); [chunk(sh, (R.uniform(-.4, .4), R.uniform(-.6, .4), .54), (.06, .06, .03), 5, .3) for _ in range(12)]
        for q in (-1, 1):
            for k in range(3):
                yy = -.45 + k * .4; ph = step * (1 if k % 2 else -1); kn = V((q * .92, yy - .05, .6)); ft = V((q * 1.18, yy - .15 + ph, .03))
                tube(crab, [(q * .4, yy, .38), kn, (q * 1.1, yy - .1 + ph, .3), ft], .075, 7, .45); ball(sh, kn, .075, 7); spike("coal", ft + V((0, 0, .1)), ft + V((q * .04, -.04, -.01)), .035, 4)
            if q > 0: e = V((.22, -.85, .46)); tube(crab, [(.1, -.7, .4), e], .025, 4); ball("ember", e + V((0, -.03, .03)), .028, 6)
            else: e = V((-.22, -.85, .46)); tube(crab, [(-.1, -.7, .4), e], .025, 4); ball("ember", e + V((0, -.03, .03)), .028, 6)
        cl = V((-.85, -.8, .6 + lift)); tube(crab, [(-.4, -.4, .4), (-.85, -.55, .35 + lift * .5), cl], .12, 8, .75); ball(sh, V((-.85, -.55, .35 + lift * .5)), .12, 8)
        with at(T(cl) @ Ro(-oar, "X")):                              # the great claw clamps the oar's shaft
            tube("wood", [(0, 0, -.35), (0, 0, .9)], .03, 6); slab("5a4838 matte", (0, 0, .85), (0, 0, 1), (1, 0, 0), [(0, -.07), (.3, -.14), (.5, -.12), (.5, .12), (.3, .14), (0, .07)], .035)
            ball(crab, (0, .08, 0), (.3, .26, .24), 12); [spike(crab, (q * .17, .05, 0), (q * .02, -.32, 0), .13, 6, (q * -.04, 0, 0)) for q in (-1, 1)]; [chunk(sh, (q * .1, -.2, .08 * k), (.05, .06, .04), 5, .3) for q in (-1, 1) for k in (-1, 1)]; tube("iron", [(0, 0, .04), (0, 0, .5)], .035, 5) if False else None
        ball(crab, (.55, -.75, .32), (.12, .2, .1), 8); spike(crab, (.6, -.85, .34), (.62, -1.1, .3), .06, 5)


@foe("Chapel Hydra", "gate")
def hydra(p):                                                       # a sunken chapel; three long necks grow out of its roof and windows
    sink = p(0, hurt=-.04, exposed=-.18); y = p(0, windup=.05, slam=-.1, hurt=.06)
    H = [p(V(a), idle2=V(a) + V((0, 0, .04)), windup=V(b), slam=V(c), hurt=V(d), exposed=V(e)) for a, b, c, d, e in (
        ((-.1, -.95, 2.4), (-.15, .0, 2.65), (-.3, -1.45, 1.25), (.1, -.1, 2.2), (-.2, -.9, 1.5)),
        ((-.95, -.75, 1.9), (-.9, -.1, 2.3), (-1.4, -1.2, 1.1), (-.7, -.3, 1.7), (-1.0, -.9, .95)),
        ((.45, .1, 2.4), (.5, .75, 2.6), (.25, -1.0, 2.0), (.55, .5, 2.25), (.5, -.2, 1.5)))]
    O = [V((0, -.25, 1.3)), V((-.7, -.4, .85)), V((.2, .35, 1.35))]
    with at(T((0, y, sink))):
        chunk("swamp", (0, 0, .05), (1.5, 1.5, .18), 12, .25)
        for k in range(6):                                          # walls of rough stone blocks, a doorway in the front, a hole in the side
            for i in range(11):
                x = -.75 + i * .15 + .075 * (k % 2); (i in (4, 5, 6) and k < 4) or chunk("stone" if (i + k) % 3 else "mossy", (x, -.85, .1 + .15 * k), (.085, .08, .075), 6, .2)
                for s in (-1, 1): (s < 0 and k in (2, 3) and i in (3, 4, 5, 6)) or chunk("stone" if (i + k) % 3 else "darkstone", (s * .78, -.85 + i * .17 + .08 * (k % 2), .1 + .15 * k), (.08, .085, .075), 6, .18)
        for i in range(10):
            for sd in range(-1, 2, 2):                              # roof: two sloped planes of shingles
                [slab("cloth_n" if (i + j) % 4 else "darkwood", (sd * (.12 + .1 * j * 1), -.95 + i * .2, 1.38 - j * .07 * 1.0), (sd, 0, -.55), (0, 1, 0), [(0, -.1), (.2, -.1), (.2, .1), (0, .1)], .03) for j in range(7) if (i + j) % 7 != 3]
        ball("void", (-.2, -.86, .3), (.14, .06, .3), 8); [ball("teal", (-.8 + 0, -.5 + .4 * i, .8), (.03, .07, .12), 6) for i in range(3)]
        slab("stone", (0, -.92, .95), (1, 0, 0), (0, 0, 1), [(-.8, 0), (.8, 0), (.1, .62), (-.1, .62)], .08); tube("iron", [(0, -.97, 1.05), (0, -.97, 1.5)], .025, 4); tube("iron", [(-.12, -.97, 1.35), (.12, -.97, 1.35)], .025, 4)
        for i, (h, o) in enumerate(zip(H, O)):                       # three necks, each its own length and curl
            a = o + V((0, 0, .0)); b = h + V((0, 0, -.9)) * (1 if i != 1 else .6); d = h - o
            npts = [a, o + d * .3 + V((0, .35 * (1 - i * .2), .5)), o + d * .65 + V((0, .12, .2)), h + V((0, .22, -.25)), h]; worm("4a5c3a wet", npts, lambda t, i=i: .17 - .09 * t, 14, 5)
            pp = path(npts, 5); L = len(pp)
            for k, q in enumerate(pp):                               # rows of dull scale plates and a ridge down the back of the neck
                w = .17 - .09 * k / L; k % 2 or chunk("34402a matte", q + V((0, w * .55, w * .85)), (w * .5, .05, .045), 5, .2); k % 3 or [chunk("5c6c44 matte", q + V((s * w * .75, -w * .3, w * .35)), (.05, .04, .03), 5, .2) for s in (-1, 1)]
            with at(T(h) @ Ro(p(-8, windup=22, slam=-30, hurt=24, exposed=-45), "X")):
                ball("4a5c3a wet" if i != 1 else "4a5c3a wet", (0, 0, 0), (.14, .22, .13), 12); spike("4a5c3a wet" if i != 1 else "4a5c3a wet", (0, -.12, -.02), (0, -.42, -.04), .1, 8)
                with at(Ro(p(-5, windup=-4, slam=-40, hurt=-14, exposed=-48), "X")): spike("darkwood", (0, -.1, -.08), (0, -.4, -.12), .07, 6); [spike("bone", (q * .06, -.3 - .02 * k, -.07), (q * .06, -.3 - .02 * k, -.2), .014, 3) for q in (-1, 1) for k in range(3)]
                [ball("yellow", (q * .1, -.1, .08), .04, 8) for q in (-1, 1)]; [spike("bone", (q * .1, .1, .1), (q * .2, .35, .22), .035, 5, (0, 0, .06)) for q in (-1, 1)]
            [spike("scale_k", o + d * t + V((0, 0, .14 * (1 - t))), o + d * t + V((0, .1, .3 * (1 - t) + .1)), .03, 4) for t in (.25, .4, .55, .7)]
        [tube("cloth_g", [(R.uniform(-.8, .8), R.uniform(-1, 1), .3), (R.uniform(-.8, .8), R.uniform(-1, 1), .7)], .012, 4) for _ in range(6)]
