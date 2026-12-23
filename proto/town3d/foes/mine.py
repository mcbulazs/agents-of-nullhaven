"""The Deep Mines: what grew in the dark under the hill."""
from foekit import *
NAME = "The Deep Mines"


@foe("The Mole King", "hide")
def mole(p):                                                        # a blind mole in a ragged red cloak, spade claws, a crown of candles
    y = p(0, windup=.22, slam=-.38, hurt=.2, exposed=.1); lean = p(0, windup=-12, slam=16, hurt=-14, exposed=22); arm = p(0, idle2=.03, windup=.34, slam=-.55, hurt=.2, exposed=.22); up = p(0, windup=.3, slam=-.1, exposed=-.2)
    with at(T((0, y, 0)) @ Ro(lean, "X")):
        ball("furdark", (0, .12, .72), (.52, .62, .62), 18); ball("furbrown", (0, -.05, .55), (.38, .4, .4), 14)
        for s in (-1, 1): worm("furdark", [(s * .3, .3, .5), (s * .36, .35, .2), (s * .3, .25, .03)], lambda t: .17 - .06 * t, 10); ball("furdark", (s * .3, .2, .03), (.17, .27, .05), 10)
        hd = V((0, -.55, 1.0 - .1 * up)); ball("furdark", hd, (.3, .34, .28), 16); worm("furtan", [hd + V((0, -.2, -.02)), hd + V((0, -.42, -.07)), hd + V((0, -.55, -.12))], lambda t: .15 - .08 * t, 10); ball("pink", hd + V((0, -.57, -.12)), .05, 8)
        for s in (-1, 1): ball("void", hd + V((s * .15, -.28, .08)), .03, 6); ball("furdark", hd + V((s * .26, .0, .2)), (.07, .06, .1), 8)
        tufts("furdark", lambda: (V((R.uniform(-.4, .4), R.uniform(-.2, .6), R.uniform(.7, 1.2))), V((R.uniform(-1, 1), 0, 1))), (0, .4, .2), .13, .012, 70, .6)
        tube("gold", [hd + V((math.cos(a) * .22, math.sin(a) * .2 + .02, .27)) for a in [tau * i / 14 for i in range(14)]], .02, 6, close=True)
        for i in range(5):
            a = tau * (i + .5) / 5 + 1.2; c = hd + V((math.cos(a) * .22, math.sin(a) * .2 + .02, .27)); tube("wax", [c, c + V((0, 0, .15 + .03 * (i % 2)))], .028, 7); ball("fire", c + V((0, 0, .2 + .03 * (i % 2))), (.03, .03, .05), 7); spike("gold", c + V((0, 0, .02)), c + V((0, 0, .09)), .04, 5)
        rag("cloth_r", (0, .3, 1.28), (.42, .4), (0, .35, .1), (.62, .55), 9, .3, arc=(.15, .85), seed=3)
        for s in (-1, 1):
            sh = V((s * .5, -.05, .95)); cl = V((s * (.62 + .1 * (s < 0) * arm), -.55 + (arm if s < 0 else arm * .4), .55 + .3 * up * (s < 0)))
            worm("furdark", [sh, sh.lerp(cl, .5) + V((s * .1, 0, .05)), cl], lambda t: .17 - .06 * t, 10)
            with at(T(cl) @ Ro(-20 * (s < 0) * (1 if arm > 0 else .5), "X")):
                slab("steel", (0, -.12, 0), (0, -1, 0), (0, 0, 1), [(0, -.11), (.2, -.2), (.34, -.12), (.38, 0), (.34, .12), (.2, .2), (0, .11)], .035); ball("furdark", (0, 0, 0), .11, 8)
                for k in (-.14, -.07, 0, .07, .14): spike("bone", (0, -.3 + .1 * abs(k), k * .9), (0, -.5 + .2 * abs(k), k * 1.3 - .02), .02, 5)
@foe("Mine-cart Mimic", "cruel")
def cart(p):                                                        # an ore cart on rail legs, heaped with gems, a lid of teeth
    y = p(0, windup=.3, slam=-.5, hurt=.25, exposed=.05); lid = p(14, idle2=17, windup=62, slam=-4, hurt=30, exposed=40); dip = p(0, exposed=-.18, slam=-.05); tilt = p(0, windup=10, slam=-14, hurt=12)
    with at(T((0, y, dip)) @ Ro(tilt, "X")):
        for (O, A, B, pts) in (((-.55, 0, .95), (0, 1, 0), (0, 0, 1), [(-.7, -.3), (.7, -.3), (.8, .35), (-.8, .35)]), ((.55, 0, .95), (0, 1, 0), (0, 0, 1), [(-.7, -.3), (.7, -.3), (.8, .35), (-.8, .35)]), ((0, .7, .95), (1, 0, 0), (0, 0, 1), [(-.55, -.3), (.55, -.3), (.6, .35), (-.6, .35)]), ((0, -.7, .95), (1, 0, 0), (0, 0, 1), [(-.55, -.3), (.55, -.3), (.6, .35), (-.6, .35)]), ((0, 0, .66), (1, 0, 0), (0, 1, 0), [(-.55, -.7), (.55, -.7), (.55, .7), (-.55, .7)])):
            slab("rust", O, A, B, pts, .05)
        for z in (.72, 1.1):
            for s in (-1, 1): tube("black", [(s * .575, -.78, z), (s * .575, .78, z)], .025, 6)
        for i in range(9): ball("brass", (-.575, -.62 + .155 * i, .72), .028, 6); ball("brass", (-.575, -.62 + .155 * i, 1.1), .028, 6)
        for i in range(16): a = R.uniform(0, tau); r = R.uniform(0, .38); crystal(R.choice(["ruby", "emerald", "amethyst", "citrine", "ice"]), (math.cos(a) * r * .8, -.1 + math.sin(a) * r * 1.4, 1.0), (math.cos(a) * r * .9 + R.uniform(-.08, .08), -.1 + math.sin(a) * r * 1.6, 1.3 + R.uniform(.04, .35)), .09, 5)
        for i in range(8): ball("gold", (R.uniform(-.4, .4), R.uniform(-.55, .55), 1.22), .08, 7)
        for k in range(8): x = -.48 + .137 * k; spike("bone", (x, -.68, 1.16), (x, -.68, .82), .035, 5); spike("bone", (x, .68, 1.16), (x, .68, .86), .03, 5)
        with at(T((0, .7, 1.25)) @ Ro(-lid, "X")):                  # the lid, hinged at the back: iron slab, teeth hanging from its front edge
            slab("rust", (0, -.7, .02), (1, 0, 0), (0, 1, 0), [(-.62, -.62), (.62, -.62), (.62, .62), (-.62, .62)], .05)
            for k in range(8): x = -.5 + .143 * k; spike("bone", (x, -1.3, 0), (x, -1.3, -.3 - .05 * (k % 2)), .04, 5)
            ball("yellow", (-.3, -.95, .08), .05, 6); ball("yellow", (.3, -.95, .08), .05, 6)
        for sx in (-1, 1):
            for sy in (-1, 1):
                f = V((sx * .8, sy * .6 - (.3 if sy < 0 else 0) * (y < -.2), 0)); tube("iron", [(sx * .55, sy * .5, .68), (sx * .72, sy * .56, .4), f + V((0, 0, .06))], .055, 6, .7)
                slab("black", f + V((0, 0, .03)), (1, 0, 0), (0, 1, 0), [(-.1, -.16), (.1, -.16), (.12, .16), (-.1, .16)], .06); ball("brass", (sx * .6, sy * .5, .68), .06, 6)
@foe("Lantern Crawler", "relentless")
def crawler(p):                                                     # a centipede of timber and glass, a lantern hung under every segment
    r = p(0, idle2=.03, windup=.3, slam=-.5, hurt=.25, exposed=-.1); h = p(.9, windup=1.35, slam=.35, hurt=.95, exposed=.4)
    pts = [(.15, 1.5, .2), (-.35, 1.0, .25), (.4, .4 + r * .3, .3), (.1, -.2 + r * .6, .35 + .2 * h), (-.3, -.75 + r, .35 + .6 * h), (-.1, -1.0 + r * 1.2, .35 + 1.0 * h)]
    ps = path(pts, 6); N = len(ps) - 1; seg = 22
    for i in range(seg):
        k = i / (seg - 1); q = ps[min(N, int(k * N))]; q2 = ps[min(N, int(k * N) + 1)]; d = (q2 - q).normalized() if q2 != q else V((0, -1, 0)); rr = .24 - .08 * k * .6 + .04 * math.sin(k * pi); side = perp(d)
        if side.x > 0: side = -side
        ball("chitin_r" if i % 2 else "chitin_k", q + V((0, 0, rr * .6)), (rr, rr * .8, rr * .85), 10)
        tube("darkwood", [q + V((-1, 0, 0)) * rr * 1.25 + V((0, 0, rr * .3)), q + V((1, 0, 0)) * rr * 1.25 + V((0, 0, rr * .3))], .028, 6)
        for s in ((-1, 1) if q.z < .6 else ()):
            b = q + V((s * rr * .9, 0, rr * .25)); ft = q + V((s * (rr + .22), .05 * math.sin(i + r * 5), -q.z + .02)) + V((0, 0, q.z * 0)); tube("iron", [b, b + V((s * .18, 0, .05)), V((ft.x, ft.y, 0)) + V((0, 0, .02))], .016, 5)
        if i % 2 == 0 and i > 3:
            lp = q + V((-rr * 1.2, 0, rr * .2)); tube("black", [q + V((-rr, 0, rr * .6)), lp + V((-.03, 0, -.08))], .01, 4); ball("brass", lp + V((-.03, 0, -.14)), (.08, .08, .1), 8); ball("fire", lp + V((-.03, 0, -.14)), (.065, .065, .085), 7)
    hq = ps[-1]; hq2 = ps[-3]; d = (hq - hq2).normalized(); hc = hq + d * .06 + V((0, 0, .08))
    ball("chitin_k", hc, (.27, .3, .22), 14)
    for s in (-1, 1):
        ball("yellow", hc + V((s * .15, -.2, .1)), .045, 8); tube("brass", [hc + V((s * .1, -.25, .0)), hc + V((s * .3, -.55 - .2 * (r < 0), .08)), hc + V((s * .12, -.8 - .2 * (r < 0), -.06))], .035, 6, .4)
        tube("bone", [hc + V((s * .12, -.2, .2)), hc + V((s * .22, -.45, .45 + .2 * (r > 0))), hc + V((s * .3, -.6, .8))], .012, 5, .6)
@foe("Geode Bear", "cruel")
def geode(p):                                                       # a lean, shaggy bear, its flank split open to a rim of dark stone and violet crystal
    y = p(0, windup=.25, slam=-.55, hurt=.2); rise = p(0, idle2=.02, windup=.3, slam=-.15, hurt=.1, exposed=-.3); lean = p(0, windup=-10, slam=16, hurt=-10, exposed=20); arm = p(0, windup=.35, slam=-.8)
    F, F2 = "5a4634 matte", "3e3228 matte"
    with at(T((0, y, 0)) @ Ro(lean, "X")):
        loft(F, [((0, .85, .8), .3, .32), ((0, .4, .95), .46, .46), ((0, -.1, 1.15 + rise * .4), .5, .5), ((0, -.5, 1.2 + rise * .4), .36, .38)], 16, mod=lambda t, s: 1 + .06 * math.sin(t * 7 + s * 9))
        tufts(F, lambda: (V((R.uniform(-.45, .45), R.uniform(-.4, .9), R.uniform(.9, 1.5) + rise * .3)), V((R.uniform(-1, 1), R.uniform(-.3, .3), 1))), (0, .6, -.3), .2, .02, 150, .55)
        tufts(F2, lambda: (V((R.uniform(-.4, .4), R.uniform(-.4, .9), R.uniform(1., 1.5) + rise * .3)), V((R.uniform(-1, 1), 0, 1))), (0, .7, -.4), .3, .012, 60, .5)
        for i in range(16): a = tau * i / 16; chunk("2c2830 matte", (-.5 + .04 * math.cos(a), .0 + .33 * math.cos(a), 1.08 + rise * .4 + .36 * math.sin(a)), (.1, .12, .11), 6, .4)
        ball("1c1624 matte", (-.5, .0, 1.08 + rise * .4), (.06, .31, .33), 12)
        for i in range(17): a = R.uniform(0, tau); r = R.uniform(0, .22); c = V((-.5, R.uniform(-.25, .25), 1.08 + rise * .4 + R.uniform(-.25, .25))); crystal("7a4fa0 glass" if i % 3 else "a888d0 glass", c, c + V((-R.uniform(.15, .35), R.uniform(-.2, .2), R.uniform(-.1, .3))), .06, 5)
        for i in range(8): c = V((R.uniform(-.25, .3), .55 + R.uniform(-.1, .2), 1.35 + rise * .4)); crystal("7a4fa0 glass", c, c + V((R.uniform(-.1, .1), R.uniform(0, .15), R.uniform(.2, .45))), .05, 5)
        hd = V((0, -.82, 1.2 + rise * .4)); ball(F, hd, (.24, .3, .24), 14); ball("6a5a46 matte", hd + V((0, -.27, -.07)), (.12, .2, .1), 10); ball("100e10 matte", hd + V((0, -.45, -.06)), .04, 6)
        tufts(F, lambda: (hd + V((R.uniform(-.2, .2), R.uniform(-.1, .2), R.uniform(-.05, .2))), V((R.uniform(-1, 1), 0, 1))), (0, .4, -.2), .15, .012, 30, .5)
        for s in (-1, 1): ball(F2, hd + V((s * .17, .08, .2)), .07, 7); ball("c8a0ff glow", hd + V((s * .11, -.22, .08)), .022, 5); chunk("2c2830 matte", hd + V((s * .14, .05, .17)), (.05, .05, .05), 5)
        for s in (-1, 1):
            sh = V((s * .42, -.35, 1.1 + rise * .3)); cl = V((s * .42, -.8 + arm * (1 if s < 0 else .3), .3 + .6 * (arm > 0) * (s < 0)))
            worm(F, [sh, sh.lerp(cl, .5) + V((s * .1, 0, .05)), cl], lambda t: .2 - .1 * t, 9); chunk("2c2830 matte", sh.lerp(cl, .25) + V((s * .1, 0, .08)), (.14, .12, .12), 7)
            tufts(F, lambda: (sh.lerp(cl, R.random()) + V((s * .1, 0, .08)), V((s, 0, .3))), (0, .5, -.6), .2, .012, 22, .5)
            for k in (-.07, 0, .07): spike("c8c0a8 matte", cl + V((k, -.04, 0)), cl + V((k * 1.4, -.27, -.08)), .03, 5)
            tube(F, [(s * .36, .75, .9), (s * .42, .85, .45), (s * .36, .8, .03)], .2, 8, .5); ball(F, (s * .36, .68, .04), (.2, .3, .06), 8)
@foe("Tool Wight", "hide")
def wight(p):                                                       # a man's shape of rusted tools: lantern skull, ribs of pick heads, a great pick and a shovel
    y = p(0, windup=.2, slam=-.5, hurt=.2); sw = p(0, idle2=.04, windup=-.55, slam=.6, hurt=-.3, exposed=.3); sag = p(0, exposed=22, hurt=-12, windup=-12, slam=20); R_, S_ = "7a4a30 metal", "c0c4c8 metal"
    with at(T((0, y, 0)) @ Ro(sag, "X") @ Sc(1.12)):
        for s in (-1, 1):
            tube(S_, [(s * .14, 0, 1.0), (s * .14, -.05, .5), (s * .15, -.02, .08)], .035, 6); slab(R_, (s * .15, -.05, .02), (1, 0, 0), (0, 1, 0), [(-.1, -.12), (.1, -.12), (.1, .12), (-.1, .12)], .04); spike(S_, (s * .15, -.04, .6), (s * .17, -.16, .45), .03, 4)
            [slab(S_, (s * .14, 0, .25 + .3 * k), (1, 0, 0), (0, 1, 0), [(-.04, -.04), (.04, -.04), (.04, .04), (-.04, .04)], .03) for k in range(2)]
        slab(R_, (0, 0, 1.02), (1, 0, 0), (0, 1, 0), [(-.2, -.1), (.2, -.1), (.12, .12), (-.12, .12)], .06); tube(S_, [(0, .04, 1.0), (0, .04, 1.68)], .045, 6)
        for k in range(6):                                          # ribs: crescent pick heads
            z = 1.12 + .09 * k; w = .2 + .09 * math.sin(pi * (k + .6) / 6.5); [slab(S_ if k % 2 else R_, (s * .02, .04, z), (s, -.1, 0), (0, 0, 1), [(0, -.03), (w * .6, -.05), (w, -.1), (w, .1 - .1), (w * .6, -.12), (0, -.06)], .05) for s in (-1, 1)]
            [slab(S_ if k % 2 else R_, (s * .02, .04, z), (s, -.1, 0), (0, 0, 1), [(w * .2, 0), (w, -.1), (w * 1.0, .03), (w * .6, -.06)], .045) for s in ()]
        hd = V((0, -.02, 1.84)); loft(S_, [(hd + V((0, 0, -.18)), .1, .09), (hd + V((0, 0, -.08)), .17, .15), (hd + V((0, 0, .08)), .19, .17), (hd + V((0, 0, .2)), .06, .06)], 12); [ball("ffb050 glow", hd + V((s * .075, -.15, .02)), (.045, .03, .05), 6) for s in (-1, 1)]; slab("2a1c18 matte", hd + V((0, -.16, -.1)), (1, 0, 0), (0, 0, 1), [(-.06, 0), (.06, 0), (.04, -.09), (-.04, -.09)], .01)
        for k in range(5): tube("2a1c18 matte", [hd + V((-.07 + .035 * k, -.16, -.1)), hd + V((-.07 + .035 * k, -.17, -.17))], .012, 4)
        spike(R_, hd + V((0, 0, .2)), hd + V((0, .05, .36)), .035, 5)
        sw0 = max(0, -sw)
        for s in (-1, 1):
            sh = V((s * .26, 0, 1.52)); hnd = V((s * .5, -.35 - .3 * max(sw, 0) * (s < 0) + .5 * sw0 * (s < 0), .85 + (.75 * sw0 if s < 0 else .0)))
            for a, b in ((sh, sh.lerp(hnd, .5) + V((s * .12, 0, -.05))), (sh.lerp(hnd, .5) + V((s * .12, 0, -.05)), hnd)): tube(R_, [a, b], .055, 6, .8); ball(S_, a, .07, 6)
            ball(S_, hnd, .08, 6)
            with at(T(hnd) @ Ro((sw * -55 + 10) if s < 0 else 20, "X")):
                if s < 0:                                           # the great pickaxe: haft down, head crossing at the top
                    tube("5a4430 matte", [(0, 0, .25), (0, 0, -.9)], .045, 6); slab(S_, (0, 0, -.88), (1, 0, 0), (0, 0, 1), [(-.6, .0), (-.3, .12), (0, .16), (.3, .12), (.6, 0), (.3, .04), (0, .0), (-.3, .04)], .07); [spike(S_, (s2 * .6, 0, -.88), (s2 * .8, 0, -.8), .03, 4) for s2 in (-1, 1)]
                else:                                               # the shovel
                    tube("5a4430 matte", [(0, 0, .25), (0, 0, -.7)], .04, 6); slab(R_, (0, 0, -.7), (1, 0, 0), (0, 0, 1), [(-.12, 0), (.12, 0), (.18, -.25), (0, -.4), (-.18, -.25)], .035)
        for i in range(6): ball("6a3a22 matte", (R.uniform(-.2, .2), R.uniform(-.1, .1), R.uniform(.3, 1.6)), .02, 4)
@foe("The Boring Maw", "gate")
def maw(p):                                                         # a drill worm of stone: spiral rings of plates, dark jaws with pale tips bursting from the floor
    op = p(.5, idle2=.55, windup=1., slam=.0, hurt=.7, exposed=.9); y = p(0, windup=.3, slam=-.55, hurt=.35, exposed=.1); hh = p(2.0, windup=2.4, slam=1.5, hurt=1.8, exposed=1.4); tw = p(0, idle2=.15, windup=.5, slam=-1.2, hurt=.3)
    hc = V((0, -.2 + y, hh)); body = path([(0, .85, 0), (0, .75, .7), (0, .35 + y * .4, hh * .55), hc + V((0, .3, -.15))], 6); N = len(body) - 1; rad = lambda s: .6 - .13 * s
    loft("3a363e matte", [(q, rad(i / N), rad(i / N)) for i, q in enumerate(body)], 18)
    for ring in range(20):
        s = ring / 19; i = int(s * (N - 1)); q = body[i]; d = (body[i + 1] - q).normalized(); x = perp(d); yv = d.cross(x); n = 9
        for k in range(n):
            a = tau * (k + .5 * (ring % 2)) / n + ring * .55 + tw * .08; rv = x * math.cos(a) + yv * math.sin(a); tv = x * -math.sin(a) + yv * math.cos(a)
            slab("8b8780 matte" if (k + ring) % 3 else "6a6a70 matte", q + rv * rad(s) * .98, tv + d * .18, rv.cross(tv + d * .18) * 1, [(-.23, -.14), (.23, -.12), (.25, .14), (-.23, .15)], .05) if False else chunk("8b8780 matte" if (k + ring) % 3 else "6a6a70 matte", q + rv * rad(s) * .97, (.24, .24, .09) if False else (.2, .2, .2) if False else (.25 * rad(s) / .6, .25 * rad(s) / .6, .08), 6, .2)
    for i in range(18): a = R.uniform(0, tau); r = R.uniform(.7, 1.4); chunk("6a6a70 matte" if i % 2 else "4a4852 matte", (math.cos(a) * r * 1.3, .5 + math.sin(a) * r * .8, .05), (R.uniform(.1, .3), R.uniform(.1, .25), R.uniform(.08, .2)), 7)
    with at(T(hc) @ Ro(p(-30, windup=-10, slam=-50, hurt=-20, exposed=-45), "X")):
        loft("2a2428 matte", [((0, .2, 0), .5, .5), ((0, -.1, 0), .42, .42), ((0, -.35, 0), .3, .3)], 14); ball("b4501c glow", (0, -.34, 0), .22, 10)
        for ring, (n, rd, ln, t0) in enumerate(((7, .58, 1.1, 0), (6, .36, .8, .5))):
            for i in range(n):
                a = tau * i / n + t0 + tw * .15 * (ring + 1); a2 = a + 1.0 - .5 * ring; o = V((math.cos(a) * rd, .1, math.sin(a) * rd)); k2 = (.15 + .85 * op ** .8) * .8
                tip = V((math.cos(a2) * rd * k2, -ln, math.sin(a2) * rd * k2)); cv = (math.sin(a) * .12, 0, -math.cos(a) * .12); spike("2a2428 matte" if ring else "3a3238 matte", o, tip, .17 - .05 * ring, 6, cv)
                spike("d8cfb0 matte", o + (tip - o) * .8 + V(cv) * .6, tip, .06, 5, V(cv) * .1)
                spike("d8cfb0 matte", o * .8 + (tip - o) * .45, o * .55 + (tip - o) * .85, .03, 5)
