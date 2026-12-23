"""The Sun Tombs: sand, gold, bandages and patient stone."""
from foekit import *
NAME = "The Sun Tombs"


@foe("Waking Sarcophagus", "relentless")
def sarcophagus(p):                                                 # a painted coffin standing up, its lid held as a shield, a gaunt mummy inside
    lean = p(0, idle2=1.5, windup=-12, slam=12, hurt=-9, exposed=16); y = p(0, windup=.25, slam=-.5, hurt=.18, exposed=.0); reach = p(0, windup=-.2, slam=1., hurt=-.1, exposed=-.4)
    sh_ = p(V((-.7, -.5, 0)), windup=V((-.95, .05, .2)), slam=V((-.5, -1.0, 0)), hurt=V((-.8, -.1, 0)), exposed=V((-1.05, -.1, -.25)))
    with at(T((0, y, 0)) @ Ro(lean, "X")):
        loft("4e3828 matte", [((0, 0, .02), .22, .18), ((0, 0, .9), .34, .22), ((0, 0, 1.5), .5, .25), ((0, 0, 1.78), .4, .22), ((0, 0, 1.98), .2, .15)], 8, sub=0)
        for z in (.4, .8, 1.2): tube("gold", [V((math.cos(a) * (.27 + .15 * z), math.sin(a) * .2, z)) for a in [tau * i / 8 for i in range(9)]], .02, 4, close=True)
        ball("void", (0, -.17, 1.0), (.3, .12, .86), 10); [slab("black", (q * .3, -.22, 1.0), (0, 1, 0), (0, 0, 1), [(0, -.8), (.1, -.7), (.1, .7), (0, .8)], .04) for q in (-1, 1)]
        loft("9a8a6a matte", [((0, -.12, .75), .15, .1), ((0, -.14, 1.1), .27, .14), ((0, -.14, 1.5), .3, .15)], 10)       # the wrapped chest
        for i in range(7):
            for q in (-1, 1): tube("b9ab98 matte", [V((q * (.3 - .1 * i * .0 - .02), -.27, 1.55 - .0 * i)) + V((q * -.0, 0, -.1 * i * .0)), V((-q * .26, -.28, 1.0 + .08 * i))] if False else [V((q * .28, -.27, 1.55 - .1 * i)), V((-q * .1, -.29, 1.35 - .1 * i - .08)), V((-q * .27, -.27, 1.15 - .1 * i))], .014, 4)
        ball("b9ab98 matte", (0, -.15, 1.8), (.13, .13, .16), 10); ball("void", (0, -.27, 1.74), (.09, .04, .08), 8); [ball("teal", (q * .055, -.265, 1.82), .026, 6) for q in (-1, 1)]; [ball("void", (q * .06, -.25, 1.82), (.04, .03, .04), 6) for q in (-1, 1)]
        for q in (-1, 1):
            sh = V((q * .3, -.15, 1.55)); h = V((q * .42, -.7 - .55 * reach, 1.2 + .25 * reach)) if q > 0 else V(sh_) + V((.42, -.02, 1.15)); e = bend(sh, h, .5, .55, (q, .3, -1)); pts = [sh, e, h]
            worm("9a8a6a matte", pts, lambda t: .075 - .035 * t, 9); [tube("b9ab98 matte", [V((math.cos(a) * .075 * (1 - .4 * t), math.sin(a) * .075 * (1 - .4 * t), 0)) + (e.lerp(h, t) if t > .0 else e) for a in [tau * i / 8 for i in range(9)]], .012, 4, close=True) for t in (.2, .5, .8)]
            [tube("b9ab98 matte", [e.lerp(h, .3 + .2 * k) + V((0, 0, -.02)), e.lerp(h, .3 + .2 * k) + V((q * .05 * k, .1 * k, -.2 - .06 * k))], .012, 4, taper=.3) for k in range(3)]
            ball("b9ab98 matte", h, (.06, .07, .05), 8); [spike("b9ab98 matte", h, h + V((q * .03 * k, -.15, -.05 - .03 * abs(k))), .015, 4, (0, 0, -.03)) for k in (-1, 0, 1, 2)]
    with at(T((0, y, 0)) @ T(V(sh_)) @ Ro(-30 + 20 * (p.fr == "slam"), "Z")):               # the lid, held as a shield
        slab("darkwood", (0, 0, .05), (1, 0, 0), (0, 0, 1), [(-.2, .0), (.2, .0), (.42, .95), (.47, 1.4), (.38, 1.7), (.2, 1.9), (-.2, 1.9), (-.38, 1.7), (-.47, 1.4), (-.42, .95)], .1)
        for k, z in enumerate((.25, .45, .65, .85, 1.05)): w = .2 + .22 * z; slab("lapis" if k % 2 else "gold", (0, -.06, .05), (1, 0, 0), (0, 0, 1), [(-w, z), (w, z), (w + .01, z + .1), (-w - .01, z + .1)], .02)
        slab("lapis", (0, -.07, .05), (1, 0, 0), (0, 0, 1), [(-.24, 1.3), (.24, 1.3), (.34, 1.5), (.3, 1.75), (.0, 1.84), (-.3, 1.75), (-.34, 1.5)], .03); [slab("gold", (0, -.085, .05), (1, 0, 0), (0, 0, 1), [(s * .24, 1.3), (s * .3, 1.3), (s * .38, 1.5), (s * .32, 1.75), (s * .27, 1.72), (s * .33, 1.5)], .02) for s in (-1, 1)]
        ball("gold", (0, -.1, 1.55), (.13, .03, .17), 10); [ball("void", (q * .05, -.13, 1.6), (.025, .01, .014), 6) for q in (-1, 1)]; ball("gold", (0, -.12, 1.2), (.1, .03, .1), 8)
        [chunk("darkwood", (R.uniform(-.4, .4), -.04, R.uniform(.1, 1.8)), (.05, .03, .05), 5, .3) for _ in range(6)]


@foe("Cracked Sphinx", "cruel")
def sphinx(p):                                                      # a lean stone lion with folded stone wings and a broken golden mask
    y = p(0, windup=.4, slam=-.75, hurt=.25); z0 = p(0, windup=-.12, slam=.22, hurt=.04, exposed=-.25); head = p(0, idle2=.02, windup=-.08, slam=-.1, exposed=-.35); reach = p(0, windup=-.12, slam=1., hurt=-.1, exposed=-.3)
    CUR[0] = CUR[0] @ Sc(1.05) @ T((.0, -.1, 0))
    with at(T((0, y, z0))):
        for i in range(13):                                                                 # the body: weathered blocks round a spine
            t = i / 12; c = V((0, .95 - 1.4 * t, .58 + .5 * t ** 1.6)); rx = .26 + .05 * math.sin(pi * t); rz = .26 + .1 * t
            for k in range(7): a = tau * k / 7 + .5 * i; chunk(("sandstone", "stone", "oldbone", "sandstone")[(i + k) % 4], c + V((math.cos(a) * rx, 0, math.sin(a) * rz)), (.15, .15, .12), 7, .25)
        loft("darkstone", [((0, 1.0, .55), .2, .24), ((0, .3, .72), .27, .3), ((0, -.4, 1.05), .26, .34)], 10)
        for q in (-1, 1):
            h = V((q * .26, .8, .55)); k = V((q * .3, .95, .28)); f = V((q * .26, .78, .04)); worm("sandstone", [h, k, f], lambda t: .17 - .09 * t, 9); [chunk("sandstone", h.lerp(k, t) + V((q * .1, 0, 0)), (.11, .15, .11), 6, .3) for t in (.1, .5)]; ball("sandstone", f + V((0, -.1, .0)), (.09, .15, .05), 7)
            s = V((q * .27, -.35, .95)); pw = V((q * .27, -.95 - .55 * reach * (1 if q < 0 else .7), .06 + .3 * reach * (q < 0))); e = V((q * .27, -.7 - .2 * reach, .55 + .2 * reach)); worm("sandstone", [s, e, pw], lambda t: .2 - .08 * t, 9); [chunk("sandstone" if j % 2 else "oldbone", (s.lerp(e, j / 2.) if j < 3 else e.lerp(pw, (j - 2) / 2.)) + V((0, -.03, 0)), (.14, .14, .13), 6, .35) for j in range(5)]; ball("sandstone", pw + V((0, -.07, 0)), (.11, .15, .06), 8); [spike("oldbone", pw + V((q * .05 * j, -.17, -.02)), pw + V((q * .05 * j, -.3, -.05)), .02, 4) for j in (-1, 0, 1)]
            for r in range(4):                                                               # the wing: rows of feathers
                for j in range(5): slab("oldbone" if (r + j) % 2 else "sandstone", (q * (.4 + .02 * r), -.2 + .13 * j + .06 * r, 1.12 - .13 * r), (q * .5, 1, -.3), (0, 0, q), [(0, -.07), (.45 + .03 * r, -.07), (.58 + .03 * r, 0), (.45 + .03 * r, .07), (0, .07)], .03)
            tube("oldbone", [V((q * .4, -.25, 1.2)), V((q * .45, .1, 1.25)), V((q * .45, .7, 1.1))], .025, 5)
        worm("sandstone", [(0, 1.1, .52), (0, 1.5, .4), (.2, 1.7, .25), (.4, 1.5, .25)], lambda t: .08 - .03 * t, 8); [chunk("lapis", (0.0 + .0, 1.15 + .12 * j, .5 - .02 * j), (.06, .06, .05), 5) for j in range(1)]; ball("gold", (.4, 1.5, .25), .09, 8)
        hd = V((0, -.55, 1.55 + head))
        loft("sandstone", [((0, -.25, .95), .27, .3), ((0, -.4, 1.2), .22, .25), (hd + V((0, .1, -.1)), .2, .2)], 10)
        with at(T(hd) @ Ro(p(0, windup=-12, slam=14, exposed=24), "X")):
            ball("gold", (0, -.02, .02), (.23, .13, .31), 12); ball("void", (-.1, -.1, -.02), (.11, .07, .19), 10); ball("white", (-.09, -.07, .0), (.06, .035, .12), 8); ball("gold", (0, -.15, -.07), (.07, .06, .1), 8)
            for j in range(7): a = j * .9; spike("gold", V((-.1 + .12 * math.cos(a), -.12, .0 + .2 * math.sin(a))), V((-.1 + .17 * math.cos(a), -.17, .0 + .27 * math.sin(a))), .022, 4)
            ball("teal", (.07, -.13, .1), .03, 6); [slab("black", (q * .22, 0, .2), (0, 0, 1), (0, 1, 0), [(0, 0), (.0, .0)] if False else [(0, -.01), (.02, .01), (.01, .0)], .01) for q in (1,)]
            slab("void", (.03, -.14, .27), (0, 0, -1), (1, 0, 0), [(0, 0), (.1, .03), (.2, -.02), (.3, .03), (.4, 0)], .012)
            for q in (-1, 1):
                slab("gold", (q * .2, .0, .24), (0, .12, -1), (0, q, 0), [(0, -.12), (0, .2), (.55, .28), (.55, -.1)], .05)
                for j in range(6): slab("lapis" if j % 2 else "gold", (q * .225, .0, .22 - j * .09), (0, .12, -1), (0, q, 0), [(0, -.12), (0, .2), (.05, .21), (.05, -.12)], .02)
            ball("gold", (0, .0, .3), (.24, .15, .06), 9)
        [chunk("darkstone", (R.uniform(-.3, .3), R.uniform(-.3, 1.0), R.uniform(.5, 1.1)), (.05, .05, .04), 5, .4) for _ in range(10)]


@foe("Sunroller", "relentless")
def sunroller(p):                                                   # a giant scarab driving a burning sun disc before it
    x = p(0, windup=.45, slam=-.5, hurt=.25); spin = p(0, idle2=10, windup=-40, slam=80, hurt=-20); rear = p(0, windup=16, slam=-10, hurt=6, exposed=-6); dy = p(0, windup=.2, slam=-.35)
    with at(T((0, .35 + x * .5, 0)) @ Ro(rear, "X") @ Sc(1.15)):                                    # the beetle, behind and low
        ball("4a5654 wet", (0, .45, .5), (.4, .62, .34), 16); ball("4a5654 wet", (0, -.1, .5), (.3, .3, .26), 12); ball("chitin_k", (0, -.4, .52), (.22, .18, .2), 11)
        tube("brass", [(0, .45, .83), (0, .45 - .2, .8), (0, -.05, .76)], .012, 4) ; [tube("gold", [V((q * .05, .02 - .15 * k, .68)), V((q * .38, .45 - .23 * k, .7))], .014, 5) for q in (-1, 1) for k in range(1, 3)]
        for q in (-1, 1):
            spike("black", (q * .1, -.5, .6), (q * .3, -.75 + .1 * (q < 0) * rear * 0, .8), .035, 6, (q * .05, -.04, .08)); ball("yellow", (q * .1, -.56, .56), .04, 8)
            for k, (a, b, c) in enumerate(((-.2, -.1, 0), (.35, .15, .05), (.7, .1, .05))):                      # six legs
                s = V((q * .3, a + .2, .45)); k0 = V((q * .7, a + .2, .55 + .1 * (k == 0))); f = V((q * .85, a + (-.2 if k == 0 else .1) + dy * (k < 2) * -.5, 0.02 + .5 * (k == 0) * (-dy * 1.5 + .25))); tube("chitin_k", [s, k0, f], .05, 6, .6); [spike("black", f, f + V((q * .08, -.05 * j, -.06)), .015, 4) for j in (-1, 1)]
    with at(T((0, -.75 + x, .86)) @ Ro(spin, "X")):                             # the disc, axis along x
        loft("gold", [((-.12, 0, 0), .8, .8), ((-.15, 0, 0), .74, .74), ((.15, 0, 0), .74, .74), ((.12, 0, 0), .8, .8)], 24, (0, 1, 0))
        loft("fire", [((-.2, 0, 0), .6, .6), ((-.15, 0, 0), .62, .62)], 20, (0, 1, 0)); loft("ember", [((-.22, 0, 0), .4, .4), ((-.2, 0, 0), .42, .42)], 20, (0, 1, 0)); loft("white", [((-.24, 0, 0), .17, .17), ((-.22, 0, 0), .2, .2)], 16, (0, 1, 0))
        for i in range(12): a = tau * i / 12; d = V((0, math.cos(a), math.sin(a))); spike("ember" if i % 2 else "ember", d * .76 + V((-.1, 0, 0)), d * 1.08 + V((-.12, 0, 0)), .05, 5)
    for q in (-1, 1): worm("chitin_k", [V((q * .12, .05 + x * .5, .68)), V((q * .22, -.3 + x * .7, .85)), V((q * .15, -.6 + x * .9, .98))], lambda t: .06, 7)


@foe("Jar-Bearer", "cruel")
def jarbearer(p):                                                   # a robed keeper with four stout arms, each holding a canopic jar with an animal head
    lean = p(0, idle2=1, windup=-10, slam=11, hurt=-8, exposed=15); y = p(0, windup=.2, slam=-.3, hurt=.14); th = p(0, windup=-.45, slam=1., hurt=-.15, exposed=-.3); up = p(0, windup=.2, exposed=-.35)
    with at(T((0, y, 0)) @ Ro(lean, "X")):
        rag("cloth_k", (0, 0, .02), (.44, .36), (0, 0, 1.25), (.2, .16), folds=7, tear=.35, seed=2); rag("2a2630 matte", (0, -.02, .02), (.48, .38), (0, -.02, 1.0), (.3, .22), folds=11, tear=.5, seed=9, amp=.2, arc=(.1, .9)); rag("cloth_v", (0, 0, .2), (.4, .32), (0, 0, .9), (.3, .24), folds=5, tear=.5, seed=4, amp=.2, arc=(.6, 1.0))
        loft("cloth_k", [((0, 0, 1.0), .22, .17), ((0, 0, 1.3), .32, .2), ((0, 0, 1.5), .22, .15)], 12)
        slab("gold", (0, -.19, 1.5), (1, 0, 0), (0, 0, 1), [(-.25, 0), (.25, 0), (.18, -.2), (.0, -.32), (-.18, -.2)], .03); [ball("lapis", (k * .09, -.215, 1.4 - .03 * abs(k)), .028, 6) for k in (-2, -1, 0, 1, 2)]; loft("gold", [((0, 0, 1.44), .3, .2), ((0, 0, 1.52), .24, .17)], 12)
        ball("cloth_k", (0, .0, 1.68), (.17, .17, .2), 10); ball("b9ab98 matte", (0, -.1, 1.66), (.1, .06, .13), 9); ball("void", (0, -.15, 1.66), (.07, .03, .08), 7); [ball("teal", (q * .045, -.17, 1.7), .022, 6) for q in (-1, 1)]; loft("gold", [((0, 0, 1.78), .16, .15), ((0, 0, 2.0), .08, .08), ((0, 0, 2.1), .02, .02)], 8)
        for i, (q, hi, kind) in enumerate(((-1, 1, "jackal"), (1, 1, "falcon"), (-1, 0, "baboon"), (1, 0, "man"))):
            thrown = hi * th; j = V((q * (.8 if hi else .62), -.32 - .95 * thrown - .15 * (not hi) * th, (1.65 if hi else .95) + .1 * up))
            sh = V((q * .3, 0, 1.4 if hi else 1.25)); e = bend(sh, j + V((-q * .15, .0, -.1)), .55, .6, (q, .3, -1)); worm("9a8a6a matte", [sh, e, j + V((-q * .15, .0, -.1))], lambda t: .1 - .04 * t, 9)
            for t in (.25, .55, .8): c = sh.lerp(e, t) if t < .6 else e.lerp(j + V((-q * .15, 0, -.1)), t); tube("b9ab98 matte", [c + V((math.cos(a) * .09 * (1 - .3 * t), math.sin(a) * .09 * (1 - .3 * t), 0)) for a in [tau * m / 8 for m in range(9)]], .014, 4, close=True)
            loft("b9ab98 matte", [(j + V((0, 0, -.17)), .08, .08), (j + V((0, 0, -.07)), .16, .16), (j + V((0, 0, .06)), .175, .175), (j + V((0, 0, .13)), .12, .12), (j + V((0, 0, .17)), .1, .1)], 12)
            tube("gold", [j + V((.17 * math.cos(a), .17 * math.sin(a), .1)) for a in [tau * m / 12 for m in range(13)]], .014, 4, close=True); [slab("black", j + V((m * .05 - .05, -.175, -.1)), (1, 0, 0), (0, 0, 1), [(0, 0), (.04, .0), (.04, .09 + .03 * m), (0, .06)], .012) for m in range(3)]
            c = j + V((0, 0, .2))
            if kind == "jackal": ball("furblack", c + V((0, 0, .08)), (.11, .12, .12), 9); loft("furblack", [(c + V((0, -.08, .06)), .06, .05), (c + V((0, -.3, .02)), .035, .03)], 8); ball("black", c + V((0, -.3, .03)), .035, 6); [spike("furblack", c + V((s * .07, .05, .12)), c + V((s * .1, .06, .36)), .035, 5) for s in (-1, 1)]; [ball("fire", c + V((s * .06, -.14, .12)), .02, 6) for s in (-1, 1)]
            if kind == "falcon": ball("cloth_n", c + V((0, 0, .08)), (.11, .12, .12), 9); spike("brass", c + V((0, -.1, .09)), c + V((0, -.27, .0)), .05, 5, (0, 0, .03)); [ball("red", c + V((s * .07, -.09, .13)), .022, 6) for s in (-1, 1)]; slab("cloth_n", c + V((0, .1, .1)), (0, .3, 1), (1, 0, 0), [(-.1, 0), (.1, 0), (0, .2)], .03)
            if kind == "baboon": ball("furgrey", c + V((0, 0, .08)), (.13, .12, .12), 9); ball("furgrey", c + V((0, -.12, .03)), (.08, .1, .07), 8); ball("black", c + V((0, -.2, .03)), .03, 6); ball("furdark", c + V((0, -.04, .17)), (.12, .07, .04), 7); [ball("fire", c + V((s * .055, -.1, .12)), .02, 6) for s in (-1, 1)]; [spike("furgrey", c + V((s * .12, .0, .1)), c + V((s * .22, .0, .2)), .03, 4) for s in (-1, 1)]
            if kind == "man": ball("9a8a6a matte", c + V((0, 0, .08)), (.1, .1, .12), 9); ball("void", c + V((0, -.09, .07)), (.07, .03, .03), 6); [ball("teal", c + V((s * .045, -.09, .13)), .02, 6) for s in (-1, 1)]; slab("gold", c + V((0, .02, .07)), (1, 0, 0), (0, 0, 1), [(-.12, 0), (.12, 0), (.14, .2), (0, .27), (-.14, .2)], .06)
            if kind == "baboon":                                                           # this jar is cracked and leaks
                slab("void", j + V((-.06, -.17, -.1)), (.3, 0, 1), (1, 0, 0), [(0, 0), (.1, .03), (.2, -.02), (.3, .04)], .012); worm("green", [j + V((-.08, -.17, .0)), j + V((-.14, -.22, .25)), j + V((-.02, -.18, .5)), j + V((.1, -.12, .78))], lambda t: .03 * (1 - t) + .008, 7)
                [ball("green", j + V((-.1 + R.uniform(-.1, .12), -.2 + R.uniform(-.08, .0), .3 + R.uniform(0, .5))), R.uniform(.015, .035), 5) for _ in range(6)]
            ball("b9ab98 matte", j + V((-q * .15, 0, -.1)), (.07, .08, .06), 8)


@foe("Hourglass Djinn", "hide")
def djinn(p):                                                       # a column of sand rising out of a broken hourglass, a bearded sand giant
    rise = p(0, idle2=.03, windup=.08, slam=-.05, hurt=-.1, exposed=-.35); sway = p(0, windup=.3, slam=-.45, hurt=.2, exposed=.12); a1 = p(0, windup=1., slam=-1., hurt=.3, exposed=-.7); orb = p(0, idle2=.15, windup=.5, slam=-.5, exposed=-.2)
    def lower(u, v): a = u * tau; top = 1.0 + .26 * abs(math.sin(a * 3.5)) + .08 * math.sin(a * 9); r = (.44 * (1 - .5 * v ** 1.6)) * (1 if v > .05 else .5 + 10 * v); return V((math.cos(a) * r, math.sin(a) * r, .1 + (top - .1) * v))
    grid("6f8f98 glass", lower, 22, 9, True, .015, 0); ball("sand", (0, 0, .35), (.4, .4, .26), 14); chunk("sand", (0, .0, .58), (.3, .3, .06), 8, .2)
    for i in range(4): a = tau * i / 4 + .4; tube("darkwood", [V((math.cos(a) * .52, math.sin(a) * .52, .04)), V((math.cos(a) * .5, math.sin(a) * .5, .75 + .1 * (i % 2)))], .035 if i % 2 else .04, 6); [tube("brass", [V((math.cos(a) * .53, math.sin(a) * .53, z)), V((math.cos(a) * .53 + .001, math.sin(a) * .53, z + .04))], .05, 6) for z in (.15, .6)]
    loft("darkwood", [((0, 0, -.0), .62, .62), ((0, 0, .08), .6, .6)], 20); tube("brass", [V((math.cos(a) * .5, math.sin(a) * .5, .1)) for a in [tau * i / 24 for i in range(25)]], .03, 5, close=True)
    tube("brass", [V((math.cos(a) * .5, math.sin(a) * .5, .95)) for a in [tau * i / 24 * .62 for i in range(15)]], .03, 5)
    with at(T((sway * .25, 0, rise))):
        pts = [V((0, 0, .5)), V((.12, .02, .9)), V((-.1, -.03, 1.2)), V((.06, -.05, 1.45)), V((0, -.05, 1.62))]; worm("sand", pts, lambda t: .13 + .05 * math.sin(t * 9) + .1 * t, 14)
        for s in range(3): worm("sand", [V((math.cos(1.2 * k + s * 2.1) * (.2 + .03 * k), math.sin(1.2 * k + s * 2.1) * (.2 + .03 * k), .7 + .22 * k)) for k in range(5)], lambda t: .03 * (1 - t) + .01, 7)
        loft("sand", [((0, -.05, 1.5), .22, .17), ((0, -.07, 1.75), .38, .2), ((0, -.08, 1.9), .4, .2), ((0, -.08, 2.0), .24, .17)], 14)
        for q in (-1, 1): chunk("sand", (q * .36, -.08, 1.92), (.14, .14, .1), 8, .3)
        hd = V((0, -.1, 2.12)); ball("sand", hd, (.12, .12, .14), 10); loft("sand", [(hd + V((0, -.08, -.08)), .1, .06), (hd + V((0, -.12, -.4)), .06, .03)], 9); spike("sand", hd + V((0, -.12, 0)), hd + V((0, -.2, -.06)), .02, 4); ball("sand", hd + V((0, -.1, -.08)), (.08, .05, .04), 6)
        [ball("teal", hd + V((q * .05, -.11, .04)), .024, 6) for q in (-1, 1)]; [tube("black", [hd + V((q * .02, -.12, .08)), hd + V((q * .09, -.1, .07))], .014, 4) for q in (-1, 1)]
        for k in range(4): tube("cloth_t" if k % 2 else "cloth_n", [hd + V((math.cos(a) * (.14 + .01 * k), math.sin(a) * (.14 + .01 * k), .09 + .045 * k)) for a in [tau * i / 12 for i in range(13)]], .035, 5, close=True)
        ball("cloth_t", hd + V((0, 0, .27)), (.11, .11, .07), 8); ball("teal", hd + V((0, -.14, .14)), .025, 6)
        for q in (-1, 1):
            sh = V((q * .4, -.08, 1.88)); h = V((q * .75, -.7, 1.35)) if q > 0 else V((-.8, -.6 - .55 * a1, 1.3 + .5 * a1)); e = bend(sh, h, .5, .55, (q, .3, -1)); worm("sand", [sh, e, h], lambda t: .15 - .06 * t, 10)
            ball("sand", h, (.1, .1, .08), 8); [spike("sand", h, h + V((q * .05 * k, -.18, -.05 * abs(k))), .025, 4) for k in (-1, 0, 1, 2)]; [worm("sand", [h, h + V((q * .05, .15, -.15 - .1 * k)), h + V((q * .1, .4, -.5 - .2 * k))], lambda t: .03 * (1 - t) + .006, 6) for k in range(3)]
        [ball("sand", V((R.uniform(-.7, .7), R.uniform(-.5, .3), R.uniform(.9, 2.3))), R.uniform(.015, .035), 5) for _ in range(18)]
    for k in range(9): a = tau * k / 9 + orb; r = .75 + .08 * (k % 3); slab("6f8f98 glass", (math.cos(a) * r, math.sin(a) * r * .7, 1.1 + .13 * k), (math.cos(a + 1), math.sin(a + 1), .5), (0, 0, 1), [(0, 0), (.14, .03), (.06, .17)], .015)


@foe("Anubar, Jackal Colossus", "gate")
def jackal(p):                                                      # a jackal-headed colossus of weathered stone blocks, an obelisk for a club
    lean = p(0, idle2=1.2, windup=-12, slam=16, hurt=-10, exposed=18); y = p(0, windup=.25, slam=-.35, hurt=.15)
    ob = p((V((-.55, -.7, 0)), V((0, -.08, 1))), windup=(V((-.5, -.3, 2.1)), V((0, .9, .4))), slam=(V((-.5, -.45, 1.6)), V((0, -.8, -.5))), hurt=(V((-.55, -.5, .2)), V((0, .2, 1))), exposed=(V((-.55, -.7, 0)), V((0, -.5, .9))))
    CUR[0] = CUR[0] @ Sc(.76) @ T((0, y, 0))
    def box(m, c, h0, h1, hz):                                      # a block, h = (half width, half depth) at the foot and at the top
        c = V(c); vs = [c + V((sx * h[0], sy * h[1], z * hz)) for z, h in ((-1, h0), (1, h1)) for sx, sy in ((-1, -1), (1, -1), (1, 1), (-1, 1))]
        return obj(m, vs, [[0, 3, 2, 1], [4, 5, 6, 7], [0, 1, 5, 4], [1, 2, 6, 5], [2, 3, 7, 6], [3, 0, 4, 7]], sub=0)
    for q, st in ((-1, -.38), (1, .12)):                                                 # legs of statue blocks, the near one stepping forward
        x = q * .32; box("stone", (x, st - .08, .08), (.3, .5), (.3, .5), .08); box("sandstone", (x, st, .4), (.26, .26), (.22, .24), .25); box("darkstone", (x, st, .7), (.28, .28), (.28, .28), .06); box("stone", (x, st, 1.05), (.3, .3), (.33, .3), .3)
        tube("gold", [V((x + math.cos(a) * .27, st + math.sin(a) * .27, .3)) for a in [tau * i / 8 for i in range(9)]], .025, 4, close=True); [chunk("oldbone", (x + R.uniform(-.2, .2), st - .27, .3 + .3 * k), (.07, .03, .08), 5, .3) for k in range(4)]
    with at(T((0, 0, 1.0)) @ Ro(lean, "X")):
        rag("b9ab98 matte", (0, 0, .35), (.42, .32), (0, 0, -.45), (.52, .42), folds=10, tear=.3, seed=4, amp=.08)
        slab("gold", (0, -.34, .35), (1, 0, 0), (0, 0, 1), [(-.4, 0), (.4, 0), (.34, -.95), (-.34, -.95)], .03)
        for k in range(5): w = .4 - .012 * k * 5; slab("lapis" if k % 2 else "gold", (0, -.36, .35 - .05 - .17 * k), (1, 0, 0), (0, 0, 1), [(-w, 0), (w, 0), (w - .015, -.11), (-w + .015, -.11)], .02)
        tube("gold", [V((-.4, -.34, .35)), V((.4, -.34, .35))], .035, 5); box("stone", (0, 0, .5), (.45, .3), (.5, .32), .1)
        for r in range(4):                                                               # the chest: courses of blocks with gold inlay
            for c in range(4): box(("stone", "sandstone", "darkstone")[(r + c) % 3], (-.66 + .44 * c + .12 * (r % 2) * 0 - (.2 if r % 2 else 0) * 0, 0, .75 + .26 * r), (.21, .3), (.21 + .01 * r, .3), .12)
        for z in (.88, 1.4): slab("gold", (0, -.32, z), (1, 0, 0), (0, 0, 1), [(-.7, 0), (.7, 0), (.7, .07), (-.7, .07)], .03)
        slab("gold", (0, -.33, 1.0), (1, 0, 0), (0, 0, 1), [(-.1, 0), (.1, 0), (.18, .3), (0, .4), (-.18, .3)], .03); loft("gold", [((0, 0, 1.78), .5, .36), ((0, -.02, 1.88), .42, .32)], 12, sub=0); [ball("lapis", (k * .12, -.33, 1.8), (.04, .02, .05), 6) for k in range(-3, 4)]
        for q in (-1, 1): box("stone", (q * .72, 0, 1.6), (.26, .3), (.3, .3), .18); chunk("sandstone", (q * .78, 0, 1.85), (.2, .22, .1), 7, .2); tube("gold", [V((q * .72 + math.cos(a) * .3, math.sin(a) * .3, 1.55)) for a in [tau * i / 8 for i in range(9)]], .03, 4, close=True)
        B, D = ob; D = D.normalized(); M = D.to_track_quat("Z", "Y").to_matrix().to_4x4(); base = V(B) - V((0, 0, 1.0))
        for q, s in ((-1, .3), (1, .85)):
            sh = V((q * .72, -.02, 1.5)); h = base + D * s; e = bend(sh, h, .75, .75, (q * .3 + .5, .6, -1)); worm("sandstone", [sh, e, h], lambda t: .17 - .06 * t, 10)
            [box("stone" if k % 2 else "sandstone", sh.lerp(e, k / 2.5 + .0) + V((0, 0, .0)), (.17, .17), (.15, .15), .12) for k in (0, 1, 2)]; tube("gold", [e.lerp(h, .4) + V((math.cos(a) * .12, 0, math.sin(a) * .12)) for a in [tau * i / 8 for i in range(9)]], .03, 4, close=True); ball("darkstone", h, (.14, .14, .12), 8)
        with at(T(base) @ M):                                                          # the obelisk, four sided, z along its length
            def fr(z0, z1, h0, h1, m): vs = [V((sx * h, sy * h, z)) for z, h in ((z0, h0), (z1, h1)) for sx, sy in ((-1, -1), (1, -1), (1, 1), (-1, 1))]; return obj(m, vs, [[0, 3, 2, 1], [4, 5, 6, 7], [0, 1, 5, 4], [1, 2, 6, 5], [2, 3, 7, 6], [3, 0, 4, 7]], sub=0)
            hs = lambda z: .2 - .09 * (z + .3) / 1.8; fr(-.3, 1.5, .2, .11, "sandstone"); fr(1.5, 1.8, .11, .008, "gold"); fr(1.4, 1.5, .115, .115, "gold")
            for k in range(8):
                z = .1 + .16 * k; g = [[(0, -.03), (.05, -.03), (.05, .03), (0, .03)], [(0, -.04), (.05, 0), (0, .04), (.02, 0)], [(0, -.03), (.03, -.03), (.03, .0), (.05, .0), (.05, .03), (0, .03)]][k % 3]
                slab("black", (-hs(z) - .01, 0, z), (0, 0, 1), (0, 1, 0), g, .015); slab("black", (0, -hs(z) - .01, z), (1, 0, 0), (0, 0, 1), [(a_, b_) for b_, a_ in g], .015)
        hd = V((0, -.08, 2.0))
        with at(T(hd) @ Sc(1.4)):
            ball("stone", (0, .05, .0), (.24, .26, .22), 10); loft("sandstone", [((0, -.15, .0), .16, .14), ((0, -.4, -.04), .12, .1), ((0, -.62, -.08), .08, .07)], 8, sub=0); ball("black", (0, -.62, -.05), (.05, .05, .045), 6)
            [ball("fire", V((q * .1, -.26, .08)), .035, 6) for q in (-1, 1)]; [tube("black", [V((q * .05, -.3, .13)), V((q * .15, -.3, .1))], .02, 4) for q in (-1, 1)]
            for q in (-1, 1):
                slab("stone", (q * .12, .05, .18), (q * .2, 0, 1), (0, 1, 0), [(0, -.1), (.1, -.14), (.6, 0), (.12, .08)], .05); slab("gold", (q * .12 + q * .02, .05, .2), (q * .15, 0, 1), (0, 1, 0), [(0, -.03), (.3, 0), (.0, .04)], .03)
                slab("gold", (q * .24, .0, .12), (0, .1, -1), (0, 1, 0), [(0, -.12), (0, .15), (.6, .22), (.6, -.1)], .05)
                for k in range(5): slab("lapis", (q * .265, .0, .1 - .1 * k), (0, .1, -1), (0, 1, 0), [(0, -.12), (0, .15), (.05, .15), (.05, -.12)], .02)
