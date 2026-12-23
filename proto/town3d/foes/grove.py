"""The Blighted Grove: old woods gone to the blight."""
from foekit import *
NAME = "The Blighted Grove"
M3 = lambda a, ax: Matrix.Rotation(math.radians(a), 3, ax)


@foe("Rootstalker", "relentless")
def rootstalker(p):                                                 # a fox-faced stump that walks on its roots
    fw = p(0, windup=.22, slam=-.5, hurt=.3, exposed=.1); dz = p(0, idle2=.03, windup=.1, slam=-.06, hurt=-.04, exposed=-.4); pitch = p(0, windup=-14, slam=16, hurt=-12, exposed=12); jaw = p(6, windup=2, slam=36, hurt=16, exposed=24)
    for q in (-1, 1):
        for j in range(4):
            yj = -.5 + .33 * j; fr = j == 0; hip = V((q * .34, yj * .6 + fw, .78 + dz)); ft = V((q * (1.0 + .12 * (j % 2) + p(0, exposed=.15)), yj * 1.5 + (p(0, windup=.2, slam=-.6) if fr else 0), p(0, windup=.85, slam=.2) if fr else 0)); kn = hip.lerp(ft, .45) + V((q * .3, 0, .5))
            worm("darkbark", [hip, kn, ft + V((0, 0, .03))], lambda t: .085 - .06 * t, 9, 4, lambda t, v: 1 + .22 * math.sin(t * 5 + j) * (1 - v) + .08 * math.sin(t * 13)); ball("bark", kn, (.1, .1, .09), 9)
            for a in (-.8, 0, .8): spike("darkbark", ft + V((0, 0, .04)), ft + V((q * .15 * math.cos(a) + .02, .18 * math.sin(a) - .08, -.02)), .022, 5)
    with at(T((0, fw, dz)) @ Ro(pitch, "X")):
        loft("bark", [((0, .12, .5), .5, .44), ((0, .1, .75), .47, .42), ((0, .04, 1.1), .42, .38), ((0, -.02, 1.32), .36, .32)], 22, mod=lambda t, v: 1 + .1 * math.sin(t * 9 + v * 2) + .05 * math.sin(t * 23))
        for k in range(4):
            for i in range(11): a = tau * (i + .5 * (k % 2)) / 11; i * k % 5 == 3 or chunk("bark" if (i + k) % 3 else "darkbark", (math.cos(a) * (.46 - .03 * k), .08 + math.sin(a) * (.42 - .03 * k), .56 + .2 * k), (.09, .09, .12), 7, .3)
        ball("wood", (0, 0, 1.32), (.33, .3, .035), 12); [tube("darkwood", [(0, 0, 1.32), (math.cos(a) * .22, math.sin(a) * .2, 1.335)], .01, 4) for a in (0, 1.3, 2.6, 3.9, 5.2)]
        spike("darkbark", (.15, .1, 1.3), (.3, .15, 1.75), .05, 6, (.05, 0, 0)); spike("darkbark", (-.1, .15, 1.3), (-.2, .22, 1.62), .035, 5); [ball("leaf", (.3 + R.uniform(-.1, .1), .15 + R.uniform(-.1, .1), 1.6 + R.uniform(0, .15)), .05, 6) for _ in range(5)]
        for z, a, s in ((.85, 4.4, .16), (1.05, 4.9, .12), (.6, 3.9, .12)): ball("8a3a30 matte", (math.cos(a) * .44, .1 + math.sin(a) * .4, z), (s, s * .8, .03), 10)
        chunk("50683a matte", (.3, .35, 1.25), (.18, .14, .07), 8, .5); chunk("50683a matte", (-.35, .2, 1.0), (.1, .14, .1), 8, .5)
        with at(T((0, -.5, 1.0)) @ Ro(p(0, windup=-12, slam=14), "X")):    # the fox
            ball("8a4e2e matte", (0, .05, .02), (.2, .24, .19), 14); worm("8a4e2e matte", [(0, -.1, -.03), (0, -.3, -.04), (0, -.5, -.07)], lambda t: .14 - .09 * t, 10); ball("coal", (0, -.5, -.03), .04, 8)
            tufts("furwhite", lambda: (here((R.uniform(-.2, .2), R.uniform(-.2, .1), -.12)), turn((R.choice((-1, 1)), -.3, -.5))), (0, 0, -1), .12, .012, 16, .8)
            with at(T((0, -.14, -.1)) @ Ro(jaw, "X")): worm("furwhite", [(0, 0, 0), (0, -.15, -.01), (0, -.34, -.01)], lambda t: .09 - .05 * t, 8); [spike("bone", (q * .045, -.1 - .08 * i, .0), (q * .045, -.11 - .08 * i, .09), .014, 4) for q in (-1, 1) for i in range(3)]
            [spike("bone", (q * .05, -.26 - .1 * i, -.075), (q * .05, -.27 - .1 * i, -.17), .014, 4) for q in (-1, 1) for i in range(2)]
            for q in (-1, 1):
                slab("8a4e2e matte", (q * .1, .05, .16), (q * .45, 0, 1), (0, 1, 0), [(0, -.1), (.16, -.06), (.3, 0), (.16, .06), (0, .1)], .035); slab("darkbark", (q * .105, .035, .17), (q * .45, 0, 1), (0, 1, 0), [(.02, -.05), (.14, -.03), (.22, 0), (.14, .03), (.02, .05)], .037)
                ball("yellow", (q * .1, -.21, .07), (.03, .02, .02), 8); slab("coal", (q * .1, -.2, .13), (q * 1, 0, .3), (0, 1, 0), [(0, -.01), (.07, -.035), (.07, .03)], .01)


@foe("Sporecowl", "cruel")
def sporecowl(p):                                                   # a robed monk under a rotting toadstool hood, swinging a censer of spores
    lean = p(0, idle2=1.5, windup=-9, slam=13, hurt=-12, exposed=20); cs = V({"idle": (-.75, -.5, .7), "windup": (-.6, .55, 1.55), "slam": (-.5, -1.2, .45), "hurt": (-.4, .3, .9), "exposed": (-.5, -.35, .25)}.get(p.fr, (-.5, -.42, .74)))
    with at(Ro(lean, "X")):
        rag("6a5e4a matte", (0, 0, .03), (.52, .44), (0, 0, .8), (.36, .3), 11, .5, .008, .15, 1); rag("8a7e64 matte", (0, 0, .45), (.4, .34), (0, 0, 1.3), (.2, .18), 8, .35, .008, .13, 5); rag("4a4234 matte", (0, 0, .2), (.5, .42), (0, 0, .6), (.4, .34), 6, .6, .008, .2, 9, (0, .6)); loft("cloth_k", [((0, 0, .05), .34, .3), ((0, 0, 1.3), .18, .16)], 14)
        for i in range(16): a = R.uniform(0, tau); z = R.uniform(.1, 1.2); r = .5 - .25 * z; ball(("a89878 matte", "6a4a3a matte", "8a7a5a matte")[i % 3], (math.cos(a) * r, math.sin(a) * r * .88, z), (.09, .09, .025), 8)
        for i in range(8): a = tau * i / 8 + .3; tube("b0a68c matte", [(math.cos(a) * .4, math.sin(a) * .35, .1), (math.cos(a) * .7, math.sin(a) * .62, .03), (math.cos(a) * 1.0, math.sin(a) * .85, .01)], .012, 4, .5)
        ball("4a4234 matte", (0, 0, 1.22), (.3, .2, .12), 12); ball("void", (0, -.1, 1.45), (.17, .15, .17), 12); [ball("8aa860 glow", (q * .06, -.235, 1.46), (.022, .012, .02), 6) for q in (-1, 1)]
        def dome(u, v): a = u * tau; b = v * pi / 2; return V((math.cos(a) * .55 * math.sin(b), -.04 + math.sin(a) * .52 * math.sin(b), 1.7 + .3 * math.cos(b) - .3 * math.sin(b) ** 3 + .02 * math.sin(a * 9) * v ** 2))
        grid("6a3a30 matte", dome, 36, 8, True); rag("5a3028 matte", (0, -.04, 1.5), (.55, .52), (0, -.04, 1.3), (.52, .5), 15, .8, .008, .12, 2); grid("5a4a38 matte", lambda u, v: V((math.cos(u * tau) * .52 * (1 - v), -.04 + math.sin(u * tau) * .5 * (1 - v), 1.42 + .2 * v)), 36, 3, True)
        for i in range(34): a = tau * i / 34; d = V((math.cos(a), math.sin(a), 0)); slab("b0a68c matte", d * .1 + V((0, -.04, 1.43)), d, (0, 0, 1), [(0, -.006), (.42, -.012), (.42, .012), (0, .006)], .012)
        for a, b in ((.4, .5), (2.1, .55), (3.9, .45), (5.4, .5)): ball("8a7a5a matte", (math.cos(a) * .55 * math.sin(b * 1.4), -.04 + math.sin(a) * .52 * math.sin(b * 1.4), 1.7 + .3 * math.cos(b * 1.4) - .3 * math.sin(b * 1.4) ** 3 + .01), (.08, .06, .03), 8)
        hand = V((-.55, -.4, 1.0)); worm("8a7e64 matte", [(-.24, 0, 1.2), (-.45, -.1, 1.15), hand], lambda t: .1 - .03 * t, 10); ball("rot", hand, .05, 8)
        with at(T((.45, -.3, 0))):
            worm("darkwood", [(0, 0, 0), (-.08, .03, .5), (.05, 0, 1.0), (-.06, -.03, 1.5), (0, 0, 1.95)], lambda t: .04 - .015 * t, 7, 4, lambda t, v: 1 + .3 * math.sin(t * 5 + v * 20) * .3); [spike("darkwood", (0, 0, 1.5), (.18 * a, .08 * a, 1.9), .015, 4) for a in (-1, 1)]
            for i, (x, y, z, s) in enumerate(((0, 0, 2.0, .09), (.1, .03, 1.95, .06), (-.1, -.04, 1.97, .07), (.05, -.09, 1.98, .05), (-.05, .08, 1.93, .05))): tube("e0e6b8 matte", [(x, y, z - .05), (x, y, z + .02)], .012, 4); ball("e0e6b8 glow", (x, y, z + .03), (s, s, s * .5), 8)
            worm("8a7e64 matte", [(-.24, 0, 1.2), (-.05, -.1, 1.1), (-.02, -.1, 1.0)], lambda t: .09 - .03 * t, 8)
    tube("iron", [Ro(lean, "X") @ hand, cs + V((0, 0, .17))], .014, 4); ball("brass", cs, (.15, .15, .13), 12); ball("black", cs + V((0, 0, .13)), (.08, .08, .04), 8); [ball("green", cs + V((R.uniform(-.2, .2), R.uniform(-.2, .2) - (.15 if p.fr == "slam" else 0), .08 + .08 * i)), .026 + .008 * (i % 3), 6) for i in range(9)]
    for a in (0, 1.5, 3, 4.5): spike("brass", cs + V((math.cos(a) * .1, math.sin(a) * .1, 0)), cs + V((math.cos(a) * .15, math.sin(a) * .15, -.05)), .02, 4)


@foe("Owlmother", "hide")
def owlmother(p):                                                   # an antlered owl-witch in a cloak of feathers, with raking talons
    lean = p(0, idle2=1.2, windup=-8, slam=12, hurt=-10, exposed=16); op = p(.0, idle2=.1, windup=1., slam=.45, hurt=.15, exposed=.05); sw = p(0, windup=.3, slam=-.5)
    with at(Ro(lean, "X")):
        loft("furdark", [((0, 0, .18), .42, .36), ((0, 0, .6), .33, .3), ((0, 0, 1.2), .22, .2), ((0, -.03, 1.42), .15, .15)], 16)
        for k in range(6):
            z = .3 + .2 * k; r = .42 - .19 * z; n = 11
            for i in range(n): a = tau * (i + .5 * (k % 2)) / n; d = V((math.cos(a), math.sin(a), 0)); slab(("furbrown", "furtan", "furdark")[(i + k) % 3], d * r + V((0, 0, z + .1)), d * .45 + V((0, 0, -.9)), (-d.y, d.x, 0), [(0, -.07), (.2, -.09), (.31, 0), (.2, .09), (0, .07)], .02)
        ball("furtan", (0, -.08, 1.56), (.25, .22, .25), 14)
        for ring, (r0, r1, mt) in enumerate((("0", .19, "a8966e matte"), ("1", .13, "c8b894 matte"))):
            for i in range(24): a = tau * (i + .5 * ring) / 24; d = V((math.cos(a), 0, math.sin(a))); slab(mt if i % 2 else "8a7a5a matte", V((0, -.3, 1.56)) + d * .03, d, (-d.z, 0, d.x), [(0, -.025), (.12 + ring * .03 if ring == 0 else .12, -.035), (r1 + (.06 if ring == 0 else 0), 0), (.12, .035), (0, .025)], .012)
        [ball("void", (q * .075, -.335, 1.575), (.05, .025, .05), 8) for q in (-1, 1)]; [ball("ember", (q * .075, -.355, 1.575), (.022, .012, .022), 8) for q in (-1, 1)]
        spike("3a2a22 matte", (0, -.34, 1.55), (0, -.52, 1.4), .05, 6, (0, 0, -.06)); [spike("furdark", (q * .15, -.12, 1.74), (q * .24, -.1, 1.98), .035, 5) for q in (-1, 1)]
        for q in (-1, 1):
            tube("darkbark", [(q * .1, -.04, 1.7), (q * .18, -.05, 1.9), (q * .3, -.08, 2.08), (q * .28, -.1, 2.26)], .026, 6, .55); [spike("darkbark", a, b, .018, 5) for a, b in (((q * .18, -.05, 1.9), (q * .4, -.04, 1.98)), ((q * .3, -.08, 2.08), (q * .46, -.14, 2.22)), ((q * .3, -.08, 2.08), (q * .18, -.04, 2.26)))]
            sh = V((q * .24, 0, 1.2)); ang = [25 + k * 17 * op for k in range(9)]
            for k, aa in enumerate(ang):
                a = math.radians(aa); d = V((q * math.sin(a), sw, -math.cos(a))); L = 1.05 - .02 * k; slab(("furbrown", "furtan", "furdark")[k % 3], sh + V((q * .01 * k, 0, 0)), d, V((0, 1, 0)) if abs(d.y) < .5 else V((1, 0, 0)), [(0, -.06), (L * .5, -.1), (L * .95, -.05), (L, 0), (L * .9, .05), (L * .5, .1)], .018)
            ball("furtan", sh, (.1, .08, .1), 8)
            hd = V({"windup": (q * .5, .3, 1.75), "slam": (q * .32, -1.0, .95), "hurt": (q * .35, -.1, 1.0), "exposed": (q * .3, -.35, .4)}.get(p.fr, (q * .38, -.38, .85))); dc = V({"windup": (0, .6, .8), "slam": (0, -1, -.3)}.get(p.fr, (0, -.6, -.7))).normalized(); sx = V((1, 0, 0))
            worm("8a7a5a matte", [sh, sh.lerp(hd, .5) + V((q * .06, -.1, .05)), hd], lambda t: .06 - .028 * t, 8); ball("8a7a5a matte", hd, (.06, .06, .05), 7)
            for a in (-1.5, -.5, .5, 1.5): spike("oldbone", hd, hd + dc * .3 + sx * .07 * a - V((0, 0, .03)) * abs(a), .02, 4, V((0, 0, -.05)))
            for dx in (-.07, 0, .07): spike("oldbone", V((q * .1, -.05, .22)), V((q * .1 + dx, -.2 - abs(dx), .0)), .02, 4)
            tube("oldbone", [(q * .1, -.02, .3), (q * .1, -.06, .18), (q * .1, -.05, .03)], .024, 5)
        for a in (.5, 1.2, 2.4, 4.0, 5.2): ball("teal", (math.cos(a) * .5, math.sin(a) * .45, .5 + .1 * math.sin(a * 3)), .025, 5)


@foe("Gorge Lily", "cruel")
def gorgelily(p):                                                   # a creeping vine with two snapping blooms
    CUR[0] = T((-.4, .35, 0)) @ Ro(35, "Z") @ Sc(.85)                                             # turned so the long body shows from the camera
    sh = {"windup": V((0, .5, .4)), "slam": V((0, -.8, -.45)), "hurt": V((.1, .35, -.2)), "exposed": V((0, -.1, -.6))}.get(p.fr, V((0, 0, .03 if p.fr == "idle2" else 0))); hb = V((-.1, -.5, 1.1)) + sh; mid = V((.05, -.2, .45)) + sh * .4
    pts = [(.3, 1.15, .06), (-.3, .85, .1), (.25, .5, .14), (-.2, .15, .2), mid, hb]; pp = path(pts, 5); L = len(pp)
    worm("4f6a34 matte", pts, lambda t: .05 + .045 * t, 10, 5, lambda t, v: 1 + .1 * math.sin(v * 40))
    for i in range(2, L - 3, 3): d = (pp[i + 1] - pp[i]).normalized(); n = perp(d); spike("darkbark", pp[i] + n * .04, pp[i] + n * .14 + V((0, 0, .06)), .016, 4); spike("darkbark", pp[i] - n * .04, pp[i] - n * .14 + V((0, 0, .06)), .016, 4)
    for i, q in ((4, -1), (10, 1), (16, -1), (22, 1)): slab("4f6a34 matte" if i % 2 else "50683a matte", pp[i], V((q * 1, 0, .25)), (0, 1, 0), [(0, -.03), (.2, -.12), (.5, -.14), (.72, -.04), (.8, 0), (.72, .04), (.5, .14), (.2, .12)], .016); tube("50683a matte", [pp[i], pp[i] + V((q * .4, 0, .09))], .012, 4)
    for a in (0, 1, 2, 3): tube("darkbark", [pp[0], pp[0] + V((math.cos(a) * .3, math.sin(a) * .3 + .1, -.02))], .02, 5, .4)
    s2 = V((-.75, -.2, .65)) + sh * .5; worm("4f6a34 matte", [pp[12], (-.4, .2, .22), (-.7, .1, .4), s2], lambda t: .05 - .015 * t, 8); [ball("darkbark", pp[0] + V((R.uniform(-.1, .1), R.uniform(-.1, .1), .0)), .05, 6) for _ in range(3)]
    def bloom(b, d, op, s):
        b = V(b); d = V(d).normalized(); sx = d.cross(V((0, 0, 1))).normalized(); ball("leaf", b, .1 * s, 10); ball("blood", b + d * .12 * s, (.1 * s, .1 * s, .08 * s), 8); ball("ember", b + d * .22 * s, .035 * s, 6)
        for sg in (1, -1):
            dj = M3(sg * op, sx) @ d; inw = (M3(-sg * op, sx) @ d - dj).normalized()
            for k in range(5):
                dr = (dj + sx * (k - 2) * .24).normalized(); o = b + sx * (k - 2) * .06 * s; pts_ = [(a * s, c * s) for a, c in ((0, -.05), (.2, -.11), (.45, -.1), (.64, -.05), (.74, 0), (.64, .05), (.45, .1), (.2, .11), (0, .05))]
                slab("7a2e44 matte" if sg < 0 else "9a4a5a matte", o, dr, sx, pts_, .03 * s); slab("4a1a2a matte", o + inw * .018, dr, sx, [(a * .93, c * .8) for a, c in pts_], .02 * s); spike("bone", o + dr * .5 * s + inw * .02, o + dr * .5 * s + inw * .12 * s, .016, 4)
    bloom(hb, (-.1, -1, .25), p(24, idle2=28, windup=50, slam=3, hurt=36, exposed=62), 1.5); bloom(s2, (-.5, -1, .3), p(30, idle2=26, windup=46, slam=14, hurt=34, exposed=58), 1.0)


@foe("Rotwood Wyrm", "relentless")
def rotwood(p):                                                     # a hollow log that moves like a serpent, fungus for fins
    CUR[0] = T((-.4, .35, 0)) @ Ro(35, "Z") @ Sc(.85)
    off = V((0, -.4, 0)); H = off + {"windup": V((-.2, -.1, 1.7)), "slam": V((-.8, -1.55, .5)), "hurt": V((.1, -.3, 1.0)), "exposed": V((-.3, -1.0, .45))}.get(p.fr, V((-.4, -.9, 1.3 + (.05 if p.fr == "idle2" else 0)))); jaw = p(10, windup=32, slam=3, hurt=40, exposed=48)
    b = [V(q) + off for q in ((.6, 1.6, .14), (.9, 1.2, .3), (.5, .8, .2), (0, .6, .4), (-.4, .2, .22), (-.8, -.2, .4))]; nk = (V((-.9, -.5, .7)) + off).lerp(H, .5) + V((0, 0, .1)); pts = b + [nk, H]; pp = path(pts, 6); N = len(pp) - 1
    rad = lambda s: .07 + .1 * min(1, s * 2.2) - .02 * s
    for g in range(9):
        i0, i1 = int(g * N / 9) + 1, int((g + 1) * N / 9); seg = [(pp[i], rad(i / N) * (1 + .06 * math.sin(i * 1.7)), rad(i / N) * .96) for i in range(i0, i1 + 1)]
        loft("darkwood" if g % 2 else "bark", seg, 12, (0, 0, 1), lambda t, v: 1 + .07 * math.sin(t * 7 + g) + .04 * math.sin(t * 17)); d = (pp[i0 + 1] - pp[i0]).normalized(); ball("wood", pp[i0] + d * .01, (rad(i0 / N) * .9,) * 3, 8) if g else 0
        ball("green", pp[i1] + (pp[i1] - pp[i1 - 1]).normalized() * .03, rad(i1 / N) * .6, 8)
        for i in range(i0 + 1, i1, 2):
            n = (pp[i + 1] - pp[i - 1]).normalized(); sd = V((n.y, -n.x, 0)).normalized(); r_ = rad(i / N); h = .14 + .14 * min(1, i / N * 2)
            if g < 8: slab(("8a3a30 matte", "b0a68c matte", "6a4a6a matte")[(i + g) % 3], pp[i] + V((0, 0, r_ * .85)), V((0, 0, 1)), n, [(0, -.5 * h), (.3 * h, -.6 * h), (.7 * h, -.45 * h), (h, 0), (.7 * h, .45 * h), (.3 * h, .6 * h), (0, .5 * h)], .025)
            if (i + g) % 3 == 0: ball("b0a68c matte" if g % 2 else "6a4a6a matte", pp[i] + sd * r_ * (1 if g % 2 else -1) * 1.0, (.12, .12, .03), 8)
    tufts("50683a matte", lambda: ((lambda i: (here(pp[i] + V((R.uniform(-.1, .1), 0, rad(i / N) * .95))), V((0, 0, 1))))(R.randrange(2, N - 6))), (0, 0, 1), .12, .02, 24, .3)
    f = (H - pp[-4]).normalized(); Mx = V((0, -1, 0)).rotation_difference(f).to_matrix().to_4x4()
    with at(T(H) @ Mx @ Sc(1.25)):
        loft("bark", [((0, .1, 0), .17, .15), ((0, -.2, .0), .19, .17), ((0, -.5, -.02), .12, .1), ((0, -.68, -.04), .07, .06)], 12, (1, 0, 0), lambda t, v: 1 + .06 * math.sin(t * 9)); ball("void", (0, -.45, -.06), (.1, .12, .06), 8)
        with at(T((0, -.02, -.1)) @ Ro(-jaw, "X")): loft("darkwood", [((0, 0, 0), .14, .06), ((0, -.35, -.02), .1, .05), ((0, -.58, -.02), .06, .04)], 10, (1, 0, 0)); [spike("oldbone", (q * .08, -.08 - .1 * i, .03), (q * .08, -.09 - .1 * i, .16), .02, 4) for q in (-1, 1) for i in range(4)]
        [spike("oldbone", (q * .09, -.2 - .09 * i, -.07), (q * .09, -.21 - .09 * i, -.2), .02, 4) for q in (-1, 1) for i in range(4)]
        for q in (-1, 1): ball("green", (q * .15, -.2, .09), (.04, .03, .04), 8); spike("darkbark", (q * .1, .1, .12), (q * .3, .35, .35), .035, 5, (0, .06, 0)); spike("darkbark", (q * .1, .1, .1), (q * .38, .28, .12), .025, 4)


@foe("Elder Oak", "gate")
def elderoak(p):                                                    # a fallen oak that has stood up, an old house still caught in its branches
    lean = p(0, idle2=1.2, windup=-12, slam=15, hurt=-9, exposed=20)
    ah = {"windup": V((-.95, .65, 2.35)), "slam": V((-1.0, -1.25, .35)), "hurt": V((-.85, .2, 1.3)), "exposed": V((-.8, -.1, .5))}.get(p.fr, V((-.9, -.3, .95 + (.06 if p.fr == "idle2" else 0)))); bh = V({"windup": (1.0, -.1, 1.9), "slam": (.95, -.5, 1.3), "hurt": (.9, 0, 1.4), "exposed": (.8, 0, .9)}.get(p.fr, (.95, -.15, 1.55)))
    with at(Sc(.92) @ Ro(lean, "X")):
        loft("bark", [((0, 0, .7), .66, .58), ((0, 0, 1.2), .52, .47), ((0, 0, 1.9), .48, .44), ((0, .02, 2.3), .54, .5)], 22, mod=lambda t, v: 1 + .1 * math.sin(t * 7 + v * 3) + .06 * math.sin(t * 19))
        for k in range(7):
            for i in range(10): a = tau * (i + .5 * (k % 2)) / 10; i * k % 7 == 2 or chunk("bark" if (i + k) % 3 else "darkbark", (math.cos(a) * (.56 - .02 * k), math.sin(a) * (.52 - .02 * k), .8 + .22 * k), (.12, .1, .14), 7, .3)
        for q in (-1, 1):
            hp = V((q * .38, 0, .85)); kn = V((q * .8, -.2 + (.12 if q > 0 else 0), .55)); ft = V((q * .9, -.3 + (.3 if q > 0 else 0), 0)); worm("darkbark", [hp, kn, ft + V((0, 0, .06))], lambda t: .26 - .12 * t, 10, 4, lambda t, v: 1 + .15 * math.sin(t * 6))
            for a in (-1.1, -.55, 0, .55, 1.1): worm("darkbark", [ft + V((0, 0, .08)), ft + V((q * .14 * math.cos(a) + .02, -.2 * math.cos(a) - .1, .04)), ft + V((q * .3 * math.sin(a) + q * .12, -.42 * math.cos(a) - .1, -.0))], lambda t: .06 * (1 - .8 * t), 6, 3)
        ball("void", (0, -.5, 1.7), (.24, .08, .32), 10); [ball("ember", (q * .1, -.57, 1.8), (.04, .02, .03), 8) for q in (-1, 1)]; [spike("darkbark", (q * .15, -.52, 1.55 + .06 * i), (q * .15, -.6, 1.58 + .06 * i), .018, 4) for q in (-1, 1) for i in range(4)]
        [slab("darkbark", (q * .12, -.54, 1.98), (q * 1, 0, -.35), (0, 1, 0), [(0, -.04), (.2, -.07), (.2, .03), (0, .04)], .04) for q in (-1, 1)]
        sd = V((-.5, -.05, 1.95)); worm("darkbark", [sd, (-.8, -.1, 1.6), (ah.x, ah.y * .5, (ah.z + 1.5) / 2 - .1), ah], lambda t: .2 - .08 * t, 10, 4, lambda t, v: 1 + .12 * math.sin(t * 9))
        for a in (-1.2, -.6, 0, .6, 1.2): worm("darkbark", [ah, ah + V((.1 * a, -.15, -.12)), ah + V((.18 * a, -.35, -.28))], lambda t: .045 * (1 - .8 * t), 6, 3)
        sd2 = V((.5, 0, 1.95)); worm("darkbark", [sd2, (.85, -.05, 1.7), (bh.x + .05, bh.y * .5, (bh.z + 1.7) / 2), bh], lambda t: .16 - .07 * t, 10, 4)
        for a in (-1.2, -.6, 0, .6, 1.2): worm("darkbark", [bh, bh + V((.08 * a, -.14, -.1)), bh + V((.15 * a, -.34, -.26))], lambda t: .04 * (1 - .8 * t), 6, 3)
        for a, b_, r_ in (((.4, 0, 2.15), (1.2, .1, 2.8), .13), ((-.3, .1, 2.25), (-1.1, .2, 2.9), .12), ((.1, .05, 2.3), (.1, .1, 3.2), .1), ((.3, -.1, 2.25), (1.5, -.3, 2.55), .08), ((-.3, 0, 2.2), (-1.5, -.1, 2.5), .08)):
            worm("darkbark", [a, V(a).lerp(b_, .5) + V((.05, 0, .05)), b_], lambda t, r_=r_: r_ * (1 - .75 * t), 8, 3); [spike("darkbark", V(a).lerp(b_, .6 + .1 * i), V(a).lerp(b_, .6 + .1 * i) + V((.15 * (i - 1), .05, .3)), .018, 4) for i in range(3)]
        for c in ((1.2, .1, 2.8), (-1.1, .2, 2.9), (.1, .1, 3.0), (.8, 0, 2.6), (-.4, .15, 2.85), (1.5, -.3, 2.55)): [chunk(("4e6a2c matte", "3e5226 matte", "50683a matte")[k % 3], V(c) + V((R.uniform(-.3, .3), R.uniform(-.25, .25), R.uniform(-.12, .18))), (.17, .14, .1), 7, .5) for k in range(7)]
        with at(T((-.85, -.12, 2.15)) @ Ro(24, "Y") @ Ro(-10, "X") @ Sc(.8)):
            loft("cloth_w", [((0, 0, 0), .56, .42), ((0, 0, .5), .56, .42)], 4, (.7071, .7071, 0), sub=0); loft("8a4a36 matte", [((0, 0, .5), .72, .58), ((0, 0, .95), .02, .02)], 4, (.7071, .7071, 0), sub=0)
            [ball("yellow", (x, -.4, .28), (.08, .03, .1), 8) for x in (-.18, .18)]; slab("black", (.0, -.415, 0), (0, 0, 1), (1, 0, 0), [(0, -.09), (.3, -.09), (.3, .09), (0, .09)], .02); chunk("stone", (.25, .15, 1.0), (.07, .07, .16), 6)
        for a, b_ in (((-1.4, .1, 2.4), (-.5, -.5, 2.0)), ((-1.3, -.3, 2.0), (-.4, -.3, 2.7)), ((-.6, -.4, 2.6), (-1.5, -.2, 2.75))): tube("darkbark", [a, V(a).lerp(b_, .5) + V((0, -.1, 0)), b_], .06, 6, .5)
