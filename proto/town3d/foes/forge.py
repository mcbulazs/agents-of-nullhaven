"""The Forsaken Foundry: iron, brass and cold furnaces."""
from foekit import *
NAME = "The Forsaken Foundry"


@foe("Stand-Bound Sentinel", "relentless")
def sentinel(p):                                                    # hollow plate armour with an ember inside, a wooden cross through its back, dragging it
    y = p(0, windup=.2, slam=-.35, hurt=.22, exposed=.05); lean = p(10, windup=-8, slam=22, hurt=-8, exposed=26); sag = p(0, exposed=-.1)
    def shell(m, pts, a, b, n=10): loft(m, [(c, a + (b - a) * i / (len(pts) - 1), a + (b - a) * i / (len(pts) - 1)) for i, c in enumerate(pts)], n, thick=.018, sub=0, cap=False)
    for q in (-1, 1):                                               # the legs are gone: greaves just hang from straps and trail their toes
        hip = V((q * .17, y * .6, .95 + sag)); kn = hip + V((q * .02, .1 + .1 * (q > 0), -.45)); ft = V((q * .2, .3 + .2 * (q > 0) + y * .5, .05))
        tube("leather", [hip, hip + V((0, 0, -.1))], .03, 4); shell("iron", [hip + V((0, 0, -.1)), kn], .13, .1); ball("black", kn, (.12, .1, .1), 8); shell("black", [kn + V((0, .0, -.04)), ft + V((0, 0, .1))], .1, .08)
        ball("void", kn + V((0, 0, -.2)), (.07, .07, .14), 6); loft("iron", [(ft + V((0, .04, .08)), .09, .07), (ft + V((0, -.1, 0)), .1, .05), (ft + V((0, -.28, -.01)), .05, .03)], 8, sub=0)
    W = lambda v: CUR[0].inverted() @ V(v)
    with at(T((0, y, .95 + sag)) @ Ro(lean, "X") @ T((0, 0, -.95))):
        loft("void", [((0, 0, .85), .26, .17), ((0, 0, 1.5), .33, .2), ((0, 0, 1.62), .2, .14)], 12); ball("ember", (0, -.04, 1.2), (.16, .08, .16), 8); ball("fire", (0, -.06, 1.2), (.07, .04, .07), 6)
        for k in range(6): z = .9 + .115 * k; w = .27 + .06 * math.sin(k * .6); shell("iron" if k % 2 else "black", [V((0, 0, z)), V((0, 0, z + .09))], w * (1 + .03 * k), w * (1.12 + .03 * k), 12)
        for k in range(3): slab("iron" if k % 2 else "black", (0, -.2, .86 - .01 * k), (0, -.25, -1), (1, 0, 0), [(-.12 - .04 * k, 0), (.12 + .04 * k, 0), (.1, .34 - .03 * k), (-.1, .34 - .03 * k)], .02)
        for q in (-1, 1):
            sh = V((q * .42, 0, 1.5)); [ball("iron" if k % 2 else "black", sh + V((q * (.08 + .04 * k), 0, .1 - .06 * k)), (.2 - .01 * k, .17, .045), 8) for k in range(4)]
        d = p(V((-.1, -.5, .85)), windup=V((0, .6, .8)), slam=V((0, -.9, -.25)), hurt=V((0, .3, .9)), exposed=V((0, -.5, .2))).normalized(); g = V((-.38, p(-.45, windup=.0, slam=-.7, hurt=-.3), p(1.0, windup=1.5, slam=1.4, hurt=1.1, exposed=.6)))
        for q, hd_ in ((-1, g), (1, g - d * .4)):
            sh = V((q * .45, 0, 1.45)); el = bend(sh, hd_, .36, .36, V((q, .3, -.4)))
            for a_, b_, r_ in ((sh, el, .1), (el, hd_, .08)): shell("iron" if q < 0 else "black", [a_ + (b_ - a_) * .1, b_ - (b_ - a_) * .1], r_, r_ * .8, 8)
            tube("void", [sh, el, hd_], .05, 6); ball("black", el, .08, 6); ball("iron", hd_, .09, 8)
        tube("darkwood", [g - d * .6, g + d * 1.1], .035, 6); c = g + d * 1.15; A = perp(d); loft("iron", [(c - A * .3, .15, .15), (c + A * .3, .15, .15)], 4, d, sub=0); loft("black", [(c - A * .34, .17, .17), (c - A * .3, .17, .17)], 4, d, sub=0); loft("black", [(c + A * .3, .17, .17), (c + A * .34, .17, .17)], 4, d, sub=0); spike("steel", c + d * .1, c + d * .35, .05, 4)
        hd = V((0, -.0, 1.82)); shell("iron", [hd + V((0, 0, -.14)), hd + V((0, 0, .16))], .16, .13, 12); ball("void", hd + V((0, -.03, 0)), (.13, .13, .15), 8); slab("black", hd + V((0, -.16, .02)), (1, 0, 0), (0, 0, 1), [(-.12, -.03), (.12, -.03), (.12, .02), (-.12, .02)], .02); ball("ember", hd + V((-.05, -.13, .0)), .024, 6); ball("ember", hd + V((.05, -.13, .0)), .024, 6); slab("iron", hd + V((0, 0, .1)), (0, 1, .5), (1, 0, 0), [(-.015, 0), (.015, 0), (.02, .3), (-.02, .3)], .03)
        base = W((0, 1.25 + y * .5, .05)); post = path([base, W((0, .9, .6)) if False else V((0, .6, .5)), V((0, .22, 1.2)), V((0, .1, 2.0))], 4); tube("darkwood", post, .075, 6)
        tube("darkwood", [V((-.62, .12, 1.62)), V((.62, .12, 1.62))], .04, 6); [ball("black", V((x, .12, 1.62)), .05, 5) for x in (-.62, .62)]
        slab("darkwood", base, (1, 0, 0), (0, 1, 0), [(-.45, -.1), (.45, -.1), (.45, .1), (-.45, .1)], .07) if False else tube("darkwood", [base + V((-.45, 0, 0)), base + V((.45, 0, 0))], .05, 5)
        chp = [V((0, .17, .95)), V((-.1, .5, .8)), V((0, .85, .5)), base + V((0, 0, .06))]
        for i, c in enumerate(path(chp, 3)): ball("rust", c, (.03, .02, .04) if i % 2 else (.02, .04, .03), 5)


@foe("Brass Swan", "cruel")
def swan(p):                                                        # a clockwork swan: ringed neck, blade feathers over gears, knife wings
    sy = p(0, windup=.2, slam=-.1, hurt=.3); hx = p(0, windup=.3, slam=-.95, hurt=.5, exposed=.25); hz = p(1.45, windup=1.65, slam=.6, hurt=1.15, exposed=.3, idle2=1.48); wing = p(0, idle2=4, windup=-18, slam=25, hurt=12, exposed=-35)
    tarn = "8a7a3e metal"; grn = "5f7a58 metal"; brz = "9a7a42 metal"
    def gear(c, r, n, m):
        tube(m, [c + V((0, math.cos(a) * r, math.sin(a) * r)) for a in [tau * i / 24 for i in range(24)]], .02, 5, close=True)
        for i in range(n): a = tau * i / n; slab(m, c + V((0, math.cos(a) * r, math.sin(a) * r)), V((0, math.cos(a), math.sin(a))), (1, 0, 0), [(0, -.035), (.06, -.025), (.06, .025), (0, .035)], .03)
        for i in range(4): a = tau * i / 4 + .3; tube(m, [c, c + V((0, math.cos(a) * r, math.sin(a) * r))], .012, 4)
        ball(m, c, .04, 6)
    with at(T((0, sy, 0))):
        ball("void", (0, 0, .62), (.36, .56, .26), 12); gear(V((-.34, .0, .62)), .24, 12, tarn); gear(V((-.36, -.3, .5)), .14, 8, grn); gear(V((-.32, .3, .5)), .12, 8, brz)
        tube(brz, [V((-.2 + .06 * math.sin(i * .9), .25 + .045 * i, .8 + .02 * math.cos(i * .9))) for i in range(12)], .012, 4) if False else tube(brz, [V((-.36 + .04 * math.cos(i), .35 + .03 * i - .15 * 0, .84 + .05 * math.sin(i))) for i in range(10)], .012, 4)
        for r in range(7):                                         # blade feathers laid in rows, like shingles
            yy = -.48 + .15 * r; Wd = .42 * math.sin(pi * (.12 + .78 * r / 6)) + .04; Hd = .3 * math.sin(pi * (.12 + .78 * r / 6)) + .04
            for i in range(13):
                a = tau * (i + .5 * (r % 2)) / 13
                if 1 <= r <= 4 and abs(a - pi) < .75: continue
                n_ = V((math.cos(a) * Wd, 0, math.sin(a) * Hd)); T_ = V((-math.sin(a), 0, math.cos(a)))
                slab([tarn, grn, brz][(i + r) % 3], V((0, yy, .62)) + n_, V((n_.x * .6, 1, n_.z * .6)), T_, [(0, -.07), (.26, -.085), (.42, -.04), (.52, 0), (.42, .035), (.26, .06), (0, .06)], .014)
        neck = [V((0, -.4, .78)), V((0, -.62, .98)), V((0, -.5, 1.22)), V((0, -.28 + hx * .4, hz * .86)), V((0, -.42 + hx, hz))]; nk = path(neck, 4)
        for i, c in enumerate(nk): d = (nk[min(i + 1, len(nk) - 1)] - nk[max(i - 1, 0)]).normalized(); w = .1 - .03 * i / len(nk); loft(tarn if i % 2 else brz, [(c - d * .02, w, w), (c + d * .022, w, w)], 10, sub=0)
        with at(T(neck[-1]) @ Ro(p(0, slam=30, windup=-15, exposed=30), "X")):
            ball(brz, (0, -.05, .0), (.09, .17, .085), 10); loft("copper", [((0, -.2, -.02), .055, .03), ((0, -.34, -.03), .05, .025), ((0, -.46, -.02), .03, .014)], 8); ball("black", (0, -.2, .03), (.035, .04, .035), 6)
            for q in (-1, 1): ball("red", (q * .075, -.1, .04), .02, 6)
        for q in (-1, 1): tube(brz, [(q * .12, .1, .5), (q * .14, .15, .22), (q * .14, .05, .03)], .025, 6); slab("copper", (q * .14, .0, .02), (q, 0, 0), (0, 1, 0), [(0, .0), (.05, -.22), (.0, -.3), (-.05, -.22)], .015)
        for q in (-1, 1):
            with at(T((q * .3, .05, .85)) @ Ro(-q * (10 - wing * .5), "Y")):
                tube(brz, [(0, 0, 0), (q * .3, .1, .15), (q * .6, .2, .1)], .035, 6, .5)
                for i in range(11): f = i / 10; ph = math.radians(8 + f * 70); slab("steel" if i % 3 else "b4bcc8 metal", V((q * (.05 + f * .5), .1 + f * .1, .1)), V((q * math.cos(ph), .1 + .25 * f, math.sin(ph))), (0, 1, 0), [(0, -.03), (.8, -.045), (1.1 + .1 * (1 - f), .01), (.8, .02), (0, .03)], .012)
        for i in range(9): a = (i - 4) * .22; slab([tarn, grn][i % 2], V((0, .5, .75)), V((math.sin(a) * .7, .6, .9)), (1, 0, 0), [(0, -.05), (.5, -.07), (.7, 0), (.5, .07), (0, .05)], .014)
        tube(brz, [(0, .05, .8), (0, .05, 1.1)], .022, 5); tube(brz, [V((math.sin(a) * .1 + .0, .05, 1.2 + math.cos(a) * .1)) for a in [tau * i / 10 for i in range(10)]], .02, 4, close=True); tube(brz, [(0, .05, 1.3), (0, .05, 1.35)], .035, 5)


@foe("Crucible Crab", "hide")
def crab(p):                                                        # a crab that wears a cauldron of molten iron
    y = p(0, windup=.15, slam=-.35, hurt=.2); tilt = p(0, windup=-8, slam=22, hurt=-10, exposed=-6); claw = p(0, windup=1, slam=-1, hurt=.3, exposed=-.4); sag = p(0, exposed=-.15)
    with at(T((0, y, sag))):
        ball("chitin_r", (0, 0, .38), (.58, .5, .24), 18)
        for i in range(14): a = tau * i / 14; spike("chitin_k", (math.cos(a) * .56, math.sin(a) * .48, .42), (math.cos(a) * .7, math.sin(a) * .6, .5), .035, 4)
        for q in (-1, 1):
            for k in range(3):
                a = V((q * .5, .15 - .2 * k, .35)); f = V((q * (.95 + .1 * (k == 1)), .05 - .3 * k + .1, 0)) + V((0, 0, -sag)); kn = bend(a, f, .6, .55, V((q * .4, 0, 1))); worm("chitin_r", [a, kn, f], lambda t: .06 * (1 - t) + .02, 8); spike("chitin_k", kn, kn + V((q * .1, 0, .12)), .03, 4)
            s = V((q * .45, -.38, .4)); h = V((q * (.55 if q > 0 else .7), -.95 + (claw * -.3 if q < 0 else 0), .5 + (claw * .35 if q < 0 else .0) + (.0 if q < 0 else .0))); k = bend(s, h, .5, .4, V((q, -.3, .6))); worm("chitin_r", [s, k, h], lambda t: .09 - .03 * t, 9)
            sz = 1.3 if q < 0 else .8
            with at(T(h) @ Ro(p(0, windup=-25 * (q < 0), slam=30 * (q < 0)), "X")):
                ball("chitin_r", (0, -.1, 0), (.14 * sz, .2 * sz, .12 * sz), 10); slab("chitin_k", (0, -.15 * sz, .0), (0, -1, 0), (0, 0, 1), [(.0, .12 * sz), (.28 * sz, .06 * sz), (.3 * sz, .0), (0, .02)], .08 * sz); slab("chitin_k", (0, -.15 * sz, .0), (0, -1, 0), (0, 0, 1), [(.0, -.12 * sz), (.24 * sz, -.05 * sz), (.3 * sz, 0), (0, -.02)], .08 * sz)
            ball("void", (q * .15, -.55, .62), .01, 4); tube("chitin_k", [(q * .12, -.5, .6), (q * .15, -.6, .75)], .015, 4); ball("yellow", (q * .15, -.6, .77), .035, 6)
        with at(T((0, .12, .55)) @ Ro(tilt, "X")):                    # the cauldron: riveted iron, brimming
            loft("black", [((0, 0, .0), .3, .3), ((0, 0, .18), .5, .5), ((0, 0, .5), .5, .5), ((0, 0, .6), .44, .44)], 20, thick=.025, cap=False); loft("iron", [((0, 0, .08), .4, .4), ((0, 0, .15), .5, .5)], 20, sub=0)
            ball("magma", (0, 0, .5), (.44, .44, .03), 18); ball("fire", (.1, -.1, .53), (.2, .2, .02), 12)
            for i in range(14): a = tau * i / 14; ball("iron", (math.cos(a) * .5, math.sin(a) * .5, .3), .022, 4)
            tube("black", [(.55, 0, .45), (.62, 0, .65), (.4, 0, .75)], .025, 5); tube("black", [(-.55, 0, .45), (-.62, 0, .65), (-.4, 0, .75)], .025, 5)
            tube("magma", [(-.4, -.1, .52), (-.52, -.2, .45), (-.55, -.25, .2), (-.52, -.27, .05)], .03, 5) if p.fr in ("slam", "hurt") else tube("magma", [(-.46, -.1, .56), (-.5, -.12, .52)], .03, 4)


@foe("Pipe-Back Weaver", "cruel")
def weaver(p):                                                      # a spider whose back is an organ, hissing steam
    y = p(0, windup=.2, slam=-.4, hurt=.25); rise = p(0, windup=.2, slam=-.1, exposed=-.35, hurt=.05)
    with at(T((0, y, 0))):
        ball("iron", (0, -.3, .6 + rise), (.26, .32, .22), 12); ball("black", (0, .28, .66 + rise), (.34, .4, .3), 14)
        for q in (-1, 1): ball("red", (q * .1, -.58, .66 + rise), .03, 6); ball("red", (q * .06, -.6, .76 + rise), .02, 5); spike("steel", (q * .06, -.56, .52 + rise), (q * .1, -.7, .38 + rise), .03, 5)
        for q in (-1, 1):
            for k in range(4):
                a = V((q * .2, -.35 + .2 * k, .6 + rise)); reach = (p.fr == "slam" and k == 0) * -.45 + (p.fr == "windup" and k < 2) * .35; f = V((q * (.95 + .1 * (k % 2)), -.7 + .45 * k + reach, 0)); kn = V((q * (.62 + .12 * (k % 2)), -.45 + .32 * k + reach * .5, 1.0 + rise + (p.fr == "windup" and k == 0) * .5 - (p.fr == "exposed") * .5))
                worm("copper" if k % 2 else "brass", [a, kn, f], lambda t: .045 - .02 * t if t > .5 else .045, 7); ball("gold", kn, .05, 6)
        for i in range(9):                                          # pipes, tallest in the middle
            h = .8 - .09 * abs(i - 4) + .1 * (i % 2); x = (i - 4) * .105; c = V((x, .35, .85 + rise))
            loft("brass" if i % 2 else "copper", [(c, .045, .045), (c + V((0, -.02 * (i - 4) * .1, h)), .045, .045)], 8, sub=0); slab("black", c + V((0, -.045, h * .5)), (0, -1, 0), (1, 0, 0), [(-.03, 0), (.03, 0), (.03, .1), (-.03, .1)], .02); ball("gold", c + V((0, 0, h)), .05, 6)
            if p.fr != "exposed": ball("ghostpale", c + V((0, -.02, h + .1 + .06 * (i % 3))), (.08 + .02 * (i % 3), .08, .07), 8)
        for k in range(4): tube("iron", [(-.35, .3, .85 + rise + .03 * k), (.35, .3, .85 + rise + .03 * k)], .012, 4)


@foe("Unfinished Cast", "hide")
def mould(p):                                                       # a black-iron warrior breaking out of a split moulding box
    y = p(0, windup=.2, slam=-.38, hurt=.22); lean = p(8, windup=-10, slam=16, hurt=-10, exposed=20)
    for q in (-1, 1):
        hip = V((q * .2, y * .6, .95)); ft = V((q * .25, -.2 * (q < 0) + .05 + y * .5, .08)); kn = bend(hip, ft, .5, .5, V((0, -1, 0)))
        worm("black", [hip, kn, ft], lambda t: .19 - .09 * t, 10); chunk("iron", kn + V((0, -.05, 0)), (.16, .14, .14), 7, .25); chunk("black", ft + V((0, -.08, .0)), (.16, .26, .1), 7, .2); chunk("iron", hip.lerp(kn, .5) + V((0, -.1, 0)), (.14, .08, .2), 6, .3)
    [chunk("7a6e5e matte", (R.uniform(-.7, .7), R.uniform(-.5, .5), .05), (.09, .08, .06), 5, .4) for _ in range(9)]
    with at(T((0, y, .95)) @ Ro(lean, "X")):
        loft("black", [((0, 0, -.05), .32, .23), ((0, 0, .3), .42, .28), ((0, 0, .65), .5, .31), ((0, 0, .85), .3, .22)], 12)
        for _ in range(12): chunk("iron" if _ % 2 else "coal", (R.uniform(-.35, .35), R.uniform(-.28, -.12), R.uniform(0, .8)), (.13, .06, .1), 6, .35)
        for pts in ([(-.3, -.26, .1), (-.1, -.28, .3), (-.2, -.27, .5), (.1, -.27, .7)], [(.25, -.25, .1), (.15, -.28, .35), (.3, -.25, .55)], [(-.4, -.1, .7), (-.2, -.25, .75), (.2, -.26, .8)]): tube("magma", [V(q_) for q_ in pts], .018, 4)
        hd = V((0, -.06, 1.08)); chunk("black", hd, (.2, .2, .22), 9, .12); slab("iron", hd + V((0, -.2, .04)), (1, 0, 0), (0, 0, 1), [(-.14, -.03), (.14, -.03), (.12, .03), (-.12, .03)], .03); ball("magma", hd + V((-.06, -.19, .03)), .028, 6); ball("magma", hd + V((.06, -.19, .03)), .028, 6)
        for sx, sz, hx_ in ((.09, .18, .1), (-.09, .18, -.15)): tube("black", [hd + V((sx * .5, .05, .15)), hd + V((hx_, .1, .1 + sz * .9))], .04, 5); loft("magma", [(hd + V((hx_, .1, .1 + sz * .9)), .035, .035), (hd + V((hx_, .1, .14 + sz * .9)), .08, .08)], 8, sub=0)
        for q in (-1, 1): tube("black", [V((q * .45, 0, .7)), V((q * .55, .02, .98))], .045, 5); loft("magma", [(V((q * .55, .02, .98)), .035, .035), (V((q * .55, .02, 1.04)), .09, .09)], 8, sub=0)
        s = V((.5, 0, .62)); h = V((.62, -.12, -.15)); worm("black", [s, bend(s, h, .42, .4, V((1, .3, 0))), h], lambda t: .15 - .05 * t, 9); chunk("iron", h, (.16, .15, .15), 8, .2); [chunk("black", h + V((-.06 + .04 * k, -.12, .04)), .05, 5, .2) for k in range(4)]; chunk("iron", s, (.2, .18, .12), 7, .2)
        s = V((-.5, 0, .62)); h = V((-.62, p(-.4, windup=.1, slam=-.9), p(.2, windup=1.5, slam=-.05, exposed=-.3, hurt=.5))); e = s + (h - s) * 1.45; loft("2e2326 matte", [(s, .13, .13), (s.lerp(e, .5), .17, .17), (e, .26, .24)], 10); [tube("magma", [s.lerp(e, .1) + V((math.cos(a) * .12, 0, math.sin(a) * .12)), s.lerp(e, .55) + V((math.cos(a + .5) * .17, 0, math.sin(a + .5) * .17)), e + V((math.cos(a) * .2, 0, math.sin(a) * .2))], .02, 4) for a in (0, 2.1, 4.2)]
        for k in range(12): chunk("coal", s.lerp(e, R.uniform(.1, 1)) + V((R.gauss(0, .1), R.gauss(0, .1), R.gauss(0, .08))), (.1, .08, .08), 5, .4)
    for q in (-1, 1):                                               # the two halves of the box hang open like doors
        O = V((q * .44, .2 + y * .5, .0)); A = V((q * .7, .65, 0)); L = A.length; Ax = A.normalized(); Nx = Ax.cross(V((0, 0, 1)))
        slab("darkwood", O, A, (0, 0, 1), [(0, 0), (1.0, 0), (1.0, 1.5), (.5, 1.58), (0, 1.5)], .06)
        for z in (.4, .8, 1.2): tube("rust", [O + Ax * .02 + V((0, 0, z)) - Nx * .03, O + Ax * .98 + V((0, 0, z)) - Nx * .03], .025, 4)
        for k in range(9): chunk("7a6e5e matte" if k % 3 else "5e5448 matte", O + Ax * R.uniform(.2, .85) + V((0, 0, R.uniform(.1, 1.4))) - Nx * .09 * q * 0 + Nx * .07, (.16, .1, .13), 6, .4)
        for k in range(3): chunk("7a6e5e matte", O + Ax * (.2 + .3 * k) + V((0, 0, .05)) + Nx * .15, (.09, .07, .05), 5, .4)


@foe("Founder of Bells", "gate")
def titan(p):                                                       # a titan whose body is a cracked bell on forged legs, its clapper a flail
    y = p(0, windup=.2, slam=-.4, hurt=.25); sway = p(0, idle2=3, windup=-10, slam=12, hurt=-8, exposed=16); sag = p(0, exposed=-.2)
    prof = [(0, .86), (.15, .82), (.5, .62), (.95, .46), (1.3, .3), (1.45, .12)]
    def rad(z): z = max(0, z); return next(a[1] + (b[1] - a[1]) * (z - a[0]) / (b[0] - a[0]) for a, b in zip(prof, prof[1:]) if a[0] <= z <= b[0]) if z <= 1.45 else .1
    hand = V((-1.05, p(-.5, windup=.45, slam=-.95, hurt=0), p(1.45, windup=2.1, slam=1.05, exposed=.6, hurt=1.2))); ch = V((-1.0, p(-1.3, windup=.85, slam=-1.9, hurt=-.4, exposed=-.9), p(.55, windup=2.45, slam=.4, exposed=.25, hurt=1.3)))
    with at(T((0, y, 0))):
        for q in (-1, 1):                                           # short bent legs of forged beams
            hip = V((q * .5, .05, 1.05 + sag)); kn = V((q * .62, -.28, .62)); ft = V((q * .52, -.1, .08)); loft("black", [(hip, .2, .2), (kn, .17, .17), (ft + V((0, 0, .1)), .15, .15)], 4, sub=0); ball("iron", kn, (.19, .17, .19), 6)
            slab("iron", ft + V((0, -.04, 0)), (0, -1, 0), (1, 0, 0), [(-.18, -.1), (.18, -.1), (.2, .3), (-.2, .3)], .1); [tube("iron", [hip.lerp(kn, t) + V((-.2, 0, 0)), hip.lerp(kn, t) + V((.2, 0, 0))], .018, 4) for t in (.3, .7)]
            for t in (.2, .6): [ball("brass", hip.lerp(kn, t) + V((x, -.17, 0)), .022, 4) for x in (-.1, .1)]
        with at(T((0, 0, 1.0 + sag)) @ Ro(sway, "X")):
            loft("6e5a34 metal", [((0, 0, z), r, r * .94) for z, r in prof], 24, cap=False)
            for z, m in ((.05, brz_ := "9a7a3a metal"), (.5, "9a7a3a metal"), (.95, "9a7a3a metal")): tube(m, [V((math.cos(a) * (rad(z) + .02), math.sin(a) * (rad(z) + .02) * .94, z)) for a in [tau * i / 24 for i in range(24)]], .035, 5, close=True)
            for k in range(8): a = R.uniform(-1.2, 1.2) - pi / 2 + 0; z = R.uniform(.2, 1.1); r_ = rad(z); tube("5a8a78 matte", [V((math.cos(a) * r_ * 1.01, math.sin(a) * r_ * .95, z)), V((math.cos(a) * rad(z - .3) * 1.01, math.sin(a) * rad(z - .3) * .95, z - .3))], .03, 4)
            cr = [(-.3, -.88, .02), (-.18, -.8, .25), (-.34, -.68, .5), (-.22, -.56, .72), (-.32, -.46, .95)]; tube("void", cr, .07, 5); tube("magma", [(x, yy - .045, z) for x, yy, z in cr], .028, 4); tube("void", [(-.18, -.8, .25), (-.55, -.74, .3), (-.66, -.7, .2)], .045, 4); tube("void", [(-.34, -.68, .5), (-.05, -.66, .58)], .04, 4)
            hdc = V((0, -.14, 1.62)); chunk("black", hdc, (.3, .28, .26), 10, .12); chunk("iron", hdc + V((0, -.04, .17)), (.28, .26, .1), 8, .15); slab("black", hdc + V((0, -.27, .0)), (1, 0, 0), (0, 0, 1), [(-.2, -.03), (.2, -.03), (.18, .03), (-.18, .03)], .03); ball("red", hdc + V((-.08, -.26, .0)), .025, 6); ball("red", hdc + V((.08, -.26, .0)), .025, 6)
            loft("darkwood", [(V((-1.05, 0, 1.0)), .17, .15), (V((1.05, 0, 1.0)), .17, .15)], 4, V((0, 0, 1)), sub=0)
            for x in (-.8, -.45, .45, .8): tube("iron", [V((x, -.17, .86)), V((x, -.17, 1.14)), V((x, .17, 1.14)), V((x, .17, .86))], .022, 4)
            for q in (-1, 1): tube("black", [V((q * 1.05, 0, .9)), V((q * 1.05, 0, 1.3))], .06, 5); ball("iron", V((q * 1.05, 0, 1.32)), .09, 6)
            for q, hh in ((-1, hand + V((0, 0, -1.0 - sag))), (1, V((1.1, -.55, .1)))):
                s = V((q * 1.05, 0, .95)); el = bend(s, hh, .62, .62, V((q, .4, -.4)))
                for i, c in enumerate(path([s, el, hh], 4)): ball("iron", c, (.07, .11, .05) if i % 2 else (.11, .05, .07), 6)
                for a_, b_ in ((s, el), (el, hh)): c = a_.lerp(b_, .5); ball("black", c, (.17, .15, .09), 7); [ball("brass", c + V((x, -.1, z)), .02, 4) for x in (-.07, .07) for z in (-.04, .04)]
                ball("iron", hh, .15, 7)
            pts = path([hand + V((0, -.1, -1.0 - sag)), (hand + ch) * .5 + V((0, 0, -.25 - 1.0 - sag)) * 0 + V((0, 0, -.3 - 1.0 * .5 - sag * .5)), ch + V((0, 0, -1.0 - sag))], 3) if False else None
        loft("iron", [(ch, .001, .001), (ch, .001, .001)], 4, sub=0) if False else None
        for i in range(12):                                         # the chain, a real one
            t = (i + 1) / 13; c = hand.lerp(ch, t) + V((0, 0, -.12 * math.sin(pi * t))); a = tau * np_ if False else 0; ax = (V((0, 1, 0)) if i % 2 else V((1, 0, 0))); u = perp(ch - hand)
            tube("iron", [c + (u * math.cos(b) * .06 + (ch - hand).normalized().cross(u) * math.sin(b) * .06 * (1 if i % 2 else -1) + (ch - hand).normalized() * math.cos(b) * .0) + (ch - hand).normalized() * math.sin(b) * .05 for b in [tau * j / 10 for j in range(10)]], .017, 4, close=True)
        ball("black", ch, .27, 12); [spike("iron", ch + d * .24, ch + d * .42, .05, 4) for d in (V((math.cos(a) * math.sin(b), math.sin(a) * math.sin(b), math.cos(b))) for a, b in ((0, 1.2), (1.6, 1.3), (3.2, 1.1), (4.7, 1.4), (.8, 2.2), (2.4, 2.0), (4.0, 2.3), (5.5, 2.1), (0, .1), (0, 3.0)))]
