"""The Ashlands: cinders, kilns and a burnt-out mountain."""
from foekit import *
NAME = "The Ashlands"


@foe("Kiln Brute", "relentless")
def kiln(p):                                                        # a brick kiln on iron legs, mouth full of fire, pots strapped on its back
    y = p(0, windup=.22, slam=-.38, hurt=.22, exposed=.05); dz = p(0, idle2=.03, windup=.06, slam=-.08, exposed=-.2); fl = p(.28, windup=.08, slam=1.1, hurt=.14, exposed=0.); tilt = p(0, windup=-8, slam=9, hurt=-7, exposed=6)
    with at(T((0, y, 0))):
        for q in (-1, 1):
            for k, yy in enumerate((-.4, .45)):
                st = (.05 if (k + (q > 0)) % 2 else -.05) * p(0, windup=1, slam=-1, idle2=0)
                tube("black", [(q * .5, yy, .95 + dz), (q * .7, yy - .1, .66), (q * .62, yy + st, .34), (q * .66, yy + st - .03, .06)], .13, 7, .5); [spike("black", (q * .66, yy + st - .03, .05), (q * .66 + q * j * .07, yy + st - .36, .015), .04, 4) for j in (-1, 0, 1)]
        with at(T((0, 0, dz)) @ Ro(tilt, "X")):
            loft("6e3e30 matte", [((0, 0, .62), .72, .7), ((0, 0, 1.0), .86, .84), ((0, 0, 1.45), .7, .68), ((0, 0, 1.78), .38, .36), ((0, 0, 1.82), .3, .28)], 18, (1, 0, 0))
            for i in range(46):
                z = R.uniform(.8, 1.7); a = R.uniform(.5, 2.7) * pi if i % 3 else R.uniform(0, tau); r = (.82 * (1 - ((z - 1.0) / 1.0) ** 2 * .55)) * .98; chunk("874c38 matte" if i % 3 else "4a302a matte", (math.cos(a) * r, math.sin(a) * r * .97, z), (.11, .11, .035), 5, .1)
            [tube("black", [V((math.cos(a) * r, math.sin(a) * r, z)) for a in [tau * i / 20 for i in range(21)]], .03, 5) for z, r in ((.85, .8), (1.25, .79), (1.62, .56))]
            tube("brick", [(0, .2, 1.8), (0, .2, 2.15)], .17, 8, .8) if False else loft("5c3a30 matte", [((.05, .25, 1.75), .2, .2), ((.05, .25, 2.15), .15, .15)], 10); tube("black", [V((.05 + math.cos(a) * .19, .25 + math.sin(a) * .19, 2.15)) for a in [tau * i / 12 for i in range(13)]], .03, 4); ball("ember", (.05, .25, 2.12), (.12, .12, .03), 8)
            with at(T((0, -.78, 1.0))):
                ball("void", (0, .0, 0), (.46, .16, .44), 12); ball("fire", (0, .08, -.04), (.4, .1, .36), 10); tube("black", [V((math.cos(a) * .42, -.04, math.sin(a) * .42)) for a in [pi * i / 10 for i in range(11)]], .06, 5)
                [spike("black", (k * .1, -.06, .38 - .02 * abs(k)), (k * .1, -.12, .14), .035, 4) for k in (-2, -1, 0, 1, 2)]; [spike("black", (k * .11, -.06, -.34), (k * .11, -.1, -.1), .03, 4) for k in (-2, -1, 1, 2)]
                for i in range(6): x = (i - 2.5) * .12; spike("fire" if i % 2 else "ember", (x, -.1, -.1 + .05 * (i % 3)), (x * 1.5, -.1 - fl * (.5 + .3 * (i % 3) / 2), .12 + .1 * (i % 2) + fl * .08), .13, 5, (0, 0, .06))
            for k, (a, z, s) in enumerate(((2.3, 1.55, 1), (3.5, 1.45, .8), (3.0, 1.2, 1.1), (2.6, 1.05, .7))):
                with at(T((math.cos(a) * .55, .15 + math.sin(a) * .45 * -1, z)) @ Ro(R.uniform(-20, 20), "Y")):
                    loft("cloth_y" if k % 2 else "copper", [((0, 0, 0), .05 * s, .05 * s), ((0, 0, .05 * s), .22 * s, .22 * s), ((0, 0, .22 * s), .3 * s, .3 * s), ((0, 0, .38 * s), .16 * s, .16 * s), ((0, 0, .46 * s), .13 * s, .13 * s)], 12); tube("rust", [V((math.cos(b) * .14 * s, math.sin(b) * .14 * s, .46 * s)) for b in [tau * j / 10 for j in range(11)]], .018, 4)
            [ball("ash", (.05 + R.uniform(-.1, .1), .25 + R.uniform(-.1, .1), 2.3 + .2 * i), .06 + .03 * i, 6) for i in range(4)]


@foe("Cinder Stag", "hide")
def stag(p):                                                        # a charred deer skeleton in scraps of burnt hide, embers in its ribs, charcoal antlers tipped with flame
    y = p(0, windup=.3, slam=-.3, hurt=.3, exposed=.1); rear = p(0, windup=-10, slam=7, hurt=-8, exposed=4); hd = p(V((0, -.78, 1.75)), idle2=V((0, -.78, 1.72)), windup=V((0, -.55, 1.85)), slam=V((0, -.85, .98)), hurt=V((0, -.5, 1.9)), exposed=V((0, -.8, .98)))
    with at(T((0, y, 0)) @ Ro(rear, "X")):
        for q in (-1, 1):
            for k, (yy, f) in enumerate(((-.5, 1), (.55, .85))):
                st = p(0, windup=.06 * q, slam=-.12 * q * (1 if k else -1)); kn = V((q * .17, yy + .1 * f, .8)); hk = V((q * .16, yy - .12 * f + st, .45)); ft = V((q * .15, yy - .06 + st, .08))
                tube("ashrock", [(q * .13, yy, 1.2), kn], .075, 6, .75); tube("ash", [kn, hk], .055, 6, .8); tube("ashrock", [hk, ft], .045, 6, .9); [ball("ash", c, r, 7) for c, r in ((kn, .07), (hk, .06))]; spike("coal", ft + V((0, .02, 0)), ft + V((0, -.09, -.08)), .05, 5); ball("ember", ft + V((0, -.03, -.06)), (.03, .04, .02), 6)
        tube("ashrock", [(0, .75, 1.25), (0, .3, 1.38), (0, -.2, 1.42), (0, -.55, 1.5)], .06, 6); [chunk("ash", (0, .65 - .22 * i, 1.33 + .03 * i + (.12 if i > 2 else .09)), (.05, .04, .05), 5, .2) for i in range(6)]
        for i in range(8):
            yy = -.4 + .13 * i; w = .26 - .012 * abs(i - 3)
            for q in (-1, 1): tube("ash" if i % 2 else "oldbone", [(0, yy, 1.4), (q * w * .9, yy, 1.28), (q * w, yy - .02, 1.0), (q * w * .5, yy - .03, .78)], .026, 5, .6)
        ball("fire", (0, 0, 1.08), (.13, .3, .13), 10); ball("ember", (0, .12, 1.0), (.1, .15, .1), 8); slab("ashrock", (0, .65, 1.2), (0, 0, 1), (1, 0, 0), [(-.25, -.15), (.25, -.15), (.2, .1), (-.2, .1)], .06); tube("ashrock", [(0, .75, 1.25), (-.06, 1.0, 1.1), (-.1, 1.2, .8)], .035, 5, .5)
        tufts("furblack", lambda: (here((R.uniform(-.1, .1), R.uniform(-.45, .75), 1.42)), V((0, 0, 1))), (0, 0, -1), .3, .02, 40, .5); tufts("furdark", lambda: (here((R.uniform(-.1, .1), R.uniform(.3, .75), 1.28)), V((0, 0, 1))), (0, 0, -1), .28, .02, 14, .3)
        rag("furblack", (0, .45, 1.4), (.2, .22), (0, .55, .92), (.28, .26), 7, .6, .01, .18, 3, (0, .5)); rag("furdark", (0, -.2, 1.42), (.14, .14), (0, -.2, 1.1), (.2, .2), 6, .6, .01, .18, 5, (.5, 1))
        s = V((0, -.5, 1.5)); worm("ashrock", [s, s.lerp(hd, .5) + V((0, -.02, .1)), hd], lambda t: .08 - .025 * t, 10); [chunk("ash", q + V((0, 0, .05)), (.06, .05, .05), 5, .2) for q in path([s, s.lerp(hd, .5) + V((0, -.02, .1)), hd], 3)[::2]]; [spike("ash", s.lerp(hd, t) + V((0, .02, .05)), s.lerp(hd, t) + V((0, .06, .15)), .02, 4) for t in (.2, .4, .6)]
        with at(T(hd) @ Ro(p(20, windup=-12, slam=48, hurt=-14, exposed=60), "X")):
            loft("ash", [((0, .12, 0), .08, .09), ((0, -.1, -.02), .085, .09), ((0, -.3, -.05), .05, .055), ((0, -.42, -.08), .03, .035)], 10); loft("oldbone", [((0, -.05, -.08), .035, .03), ((0, -.3, -.1), .03, .025)], 6); [ball("ember", (q * .06, -.14, .02), .024, 8) for q in (-1, 1)]; ball("ember", (0, -.2, -.1), (.03, .05, .015), 6)
            for q in (-1, 1):
                pts = [V((q * .05, .08, .08)), V((q * .14, .12, .28)), V((q * .26, .02, .55)), V((q * .3, -.14, .75))]; tube("coal", pts, .036, 6, .4)
                for t, (a, b, c) in enumerate(((.12, .1, .12), (.22, .0, .2), (.3, -.1, .22))): s0 = pts[t + 1]; e = s0 + V((q * a, -b, c * 1.3)); spike("coal", s0, e, .026, 4, (0, 0, .04)); ball("ember", e, .02, 5); spike("fire", e, e + V((0, 0, .1)), .015, 4)
                [(ball("ember", pts[3] + V((q * .03 * k, -.04 * k, .04)), .022, 5), spike("fire", pts[3] + V((q * .03 * k, -.04 * k, .04)), pts[3] + V((q * .04 * k, -.05 * k, .16)), .015, 4)) for k in (-1, 0, 1)]
        [ball("ember", (R.uniform(-.7, .7), R.uniform(-.6, .8), R.uniform(.4, 2.1)), R.uniform(.014, .03), 5) for _ in range(12)]


@foe("Bellows Lizard", "cruel")
def bellows(p):                                                     # a smith's bellows for a throat: it drinks air, then squeezes flat and breathes a jet of fire
    y = p(0, windup=.2, slam=.1, hurt=.25, exposed=.1); inf = p(1.3, idle2=1.4, windup=1.9, slam=.3, hurt=.8, exposed=.6); fl = p(0., slam=1.2); hh = p(.55, windup=.7, slam=.46, hurt=.5, exposed=.28)
    ys = (1.0, .7, .1, -.4, -.62); ws = (.05, .22, .36, .33, .2); hs = (.05, .2, .3, .3, .2); zs = (.35, .42, .52, .55, .56)
    def prof(yy, arr):
        for i in range(4):
            if ys[i + 1] <= yy <= ys[i]: t = (ys[i] - yy) / (ys[i] - ys[i + 1]); return arr[i] + (arr[i + 1] - arr[i]) * t
        return arr[0]
    with at(T((0, y, 0))):
        loft("2f2e3a wet", [((0, ys[i], zs[i]), ws[i], hs[i]) for i in range(5)], 16)
        for i in range(15):                                          # scales in rows, a ridge of ember spikes
            yy = .95 - .11 * i * 1.0; yy2 = max(-.6, yy)
            for j in range(-3, 4):
                th = j * .42; w, h, z = prof(yy2, ws), prof(yy2, hs), prof(yy2, zs); chunk("3d3a4a wet" if (i + j) % 2 else "26252f wet", (math.sin(th) * w * 1.0, yy2 + .03 * (j % 2), z + math.cos(th) * h * 1.0 + .01), (.055, .075, .025), 5, .1)
            z = prof(yy2, zs) + prof(yy2, hs); spike("black", (0, yy2, z), (0, yy2 + .02, z + .17), .035, 4); ball("ember", (0, yy2 + .02, z + .17), .025, 5)
        tube("2f2e3a wet", [(0, .7, .45), (.25, 1.3, .3), (-.2, 1.9, .14), (.05, 2.3, .04)], .17, 10, .12); [spike("black", (.1 * math.sin(i), .8 + .2 * i, .6 - .04 * i), (.1 * math.sin(i), .8 + .2 * i, .76 - .04 * i), .03, 4) for i in range(7)]
        for q in (-1, 1):
            for yy in (-.25, .65): tube("2f2e3a wet", [(q * .25, yy, .5), (q * .62, yy - .05, .36), (q * .66, yy - .3, .05)], .09, 7, .6); [spike("bone", (q * .66, yy - .3, .03), (q * .66 + q * j * .06, yy - .5, .01), .03, 4) for j in (-1, 0, 1)]
        hp = V((0, -.62, .56)); hd = V((0, -1.05, hh)); worm("2f2e3a wet", [hp, hp + V((0, -.2, .02)), hd + V((0, .25, -.02)), hd], lambda t: .2 - .06 * t, 12)
        loft("2f2e3a wet", [(hd + V((0, .15, 0)), .15, .11), (hd + V((0, -.1, -.01)), .13, .09), (hd + V((0, -.45, -.03)), .09, .06), (hd + V((0, -.8, -.04)), .07, .05), (hd + V((0, -.9, -.04)), .06, .04)], 10)
        loft("26252f wet", [(hd + V((0, -.05, -.1)), .12, .04), (hd + V((0, -.45, -.1)), .08, .03), (hd + V((0, -.85, -.08)), .06, .025)], 8); [spike("bone", hd + V((q * .06, -.3 - .1 * k, -.07)), hd + V((q * .06, -.3 - .1 * k, -.14)), .014, 3) for q in (-1, 1) for k in range(5)]
        [ball("ember", hd + V((q * .1, -.02, .09)), .022, 6) for q in (-1, 1)]; [spike("black", hd + V((q * .08, .05, .1)), hd + V((q * .16, .25, .2)), .03, 4, (0, 0, .05)) for q in (-1, 1)]
        a = hp + V((0, -.02, -.2)); b = hd + V((0, -.05, -.2)); n = 11; d = (b - a).normalized(); X = V((1, 0, 0)); Y = d.cross(X); R_ = []
        for i in range(n):
            t = i / (n - 1); pk = i % 2; r = (.1 + .17 * math.sin(pi * t) ** .7) * (.5 + (inf - .3) * .5 * pk + .25 * (1 - pk)) * (1 if inf < 1.2 else 1)
            R_.append((a.lerp(b, t) + V((0, 0, -.015 * math.sin(pi * t))), r * 1.2, r * 1.0 * min(inf, 1.9) * .75 + .02))
        loft("5a3e2e matte", R_, 16, (1, 0, 0))
        for i in range(1, n - 1, 2):
            c, wx, wy = R_[i]; tube("black", [c + X * wx * 1.02 * math.cos(th) + Y * wy * 1.02 * math.sin(th) for th in [tau * j / 16 for j in range(17)]], .018, 4); [ball("brass", c + X * wx * 1.04 * math.cos(th) + Y * wy * 1.04 * math.sin(th), .02, 5) for th in (3.4, 3.9, 4.4, 5.0, 5.5)]
        slab("darkwood", a, (0, -1, .1), (1, 0, 0), [(0, -.18), (.12, -.22), (.12, .22), (0, .18)], .04); [tube("brass", [a + V((q * .2, -.02, -.01)), a.lerp(b, .5) + V((q * .26 * inf ** .5, 0, -.08)), b + V((q * .1, 0, -.02))], .016, 4) for q in (-1, 1)]
        tip = hd + V((0, -.92, -.04)); spike("iron", hd + V((0, -.75, -.04)), tip, .045, 6); ball("black", tip, .035, 6)
        if fl > 0:
            for k, (m, r, L) in enumerate((("magma", .12, 1.0), ("ember", .09, .85), ("fire", .06, .6), ("white", .03, .4))): spike(m, tip, tip + V((0, -fl * L * .85, .02 * k)), r, 6, (0, 0, .05))
        [ball("ash", (R.uniform(-.7, .7), R.uniform(-1.2, 1.5), R.uniform(.5, 1.4)), R.uniform(.012, .025), 5) for _ in range(8)]


@foe("Ash Widow", "cruel")
def widow(p):                                                       # a widow of falling ash: bowed under a long lace-edged veil, ember fingers, a hem that flakes away
    sw = p(0, idle2=2, windup=-5, slam=6, hurt=-12, exposed=14); y = p(0, windup=.14, slam=-.3, hurt=.2, exposed=.0); bow = p(22, idle2=25, windup=8, slam=35, hurt=5, exposed=45)
    hand = {q: p(V((q * .34, -.5, 1.15)), idle2=V((q * .34, -.5, 1.18)), windup=V((q * .55, .15, 1.9)), slam=V((q * .22, -1.0, 1.35)), hurt=V((q * .5, .0, 1.5)), exposed=V((q * .25, -.3, .6))) for q in (-1, 1)}
    with at(T((0, y, 0)) @ Ro(sw, "X")):
        rag("ash", (0, 0, 1.25), (.2, .17), (0, .05, .04), (.62, .55), 12, .5, .012, .16, 3); rag("coal", (0, .02, 1.2), (.215, .19), (0, .08, .3), (.5, .5), 9, .6, .012, .12, 7, (0, .6))
        loft("cloth_k", [((0, 0, 1.0), .2, .16), ((0, 0, 1.2), .17, .14), ((0, 0, 1.4), .21, .15), ((0, .01, 1.52), .12, .1)], 12); tube("cloth_grey", [V((math.cos(a) * .21, math.sin(a) * .17, 1.1)) for a in [tau * i / 12 for i in range(13)]], .014, 4)
        [slab("cloth_k", (math.cos(a) * .13, math.sin(a) * .13 + .02, 1.5), (math.cos(a), math.sin(a), .55), (0, 0, 1), [(0, -.04), (.07, -.04), (.07, .22), (.02, .3), (0, .2)], .012) for a in [pi * (.3 + .55 * i / 5) for i in range(5)]]
        with at(T((0, .0, 1.56)) @ Ro(bow, "X")):
            ball("cloth_k", (0, -.02, .18), (.11, .13, .14), 12); ball("9cb4a8 ghost", (0, -.1, .17), (.07, .04, .09), 8); [ball("ember", (q * .035, -.14, .2), .02, 6) for q in (-1, 1)]
            rag("cloth_k", (0, .0, .34), (.13, .14), (0, .12, -.5), (.3, .3), 8, .15, .008, .1, 5, (.05, .95)); rag("cloth_grey", (0, .0, .31), (.14, .15), (0, .12, -.7), (.34, .34), 9, .5, .006, .1, 6, (.05, .95))
        for q in (-1, 1):
            sh = V((q * .2, 0, 1.48)); h = hand[q]; e = sh.lerp(h, .5) + V((q * .14, .1, -.18)); tube("cloth_k", [sh, e, h + (e - h).normalized() * .05], .05, 8, .55)
            rag("cloth_k", sh + V((0, 0, -.02)), (.07, .07), h.lerp(e, .5) + V((q * .02, 0, -.05)), (.15, .15), 6, .4, .01, .12, q); fd = (h - e).normalized(); ball("coal", h, .045, 7); ball("ember", h + fd * .03, (.025, .025, .02), 5)
            for i in range(5): v = fd + V((q * (i - 2) * .22, 0, -.1 * abs(i - 2) + .05)); v.normalize(); k = h + v * .06; tube("coal", [h, k, k + v * .12 + V((0, 0, -.03))], .014, 4); ball("ember", k + v * .13 + V((0, 0, -.03)), .02, 5); ball("ember", k, .014, 4)
        for i in range(40):                                         # ash flaking off the hem and trailing behind her
            z = R.uniform(.0, 1.1) ** 1.1; sp = .35 + .35 * (1 - z); d = V((R.gauss(0, 1), R.gauss(0, 1), R.gauss(0, 1)))
            d.length < .001 or slab("ash" if i % 3 else "cloth_grey", V((R.uniform(-sp, sp), R.uniform(-sp * .5, sp * .5) + .5 * (1 - z), z)), d, V((R.random() + .2, R.random(), R.random())), [(-.05, -.03), (.05, -.03), (.03, .05), (-.04, .03)], .012)


@foe("Coalcart Miner", "relentless")
def miner(p):                                                       # a miner fused into his coal cart, forever pushing it and swinging his pick
    y = p(0, windup=.2, slam=-.35, hurt=.2, exposed=.0); roll = p(0, idle2=8, windup=-20, slam=50, hurt=-15, exposed=0); lean = p(8, windup=-6, slam=22, hurt=-10, exposed=30); hz = p(0, exposed=-.15)
    sh = V((-.28, .4, 1.55)); pa = p(-30, idle2=-28, windup=-110, slam=55, hurt=-60, exposed=10); hand = p(V((-.52, .15, 1.65)), windup=V((-.5, .55, 2.15)), slam=V((-.5, -.5, 1.15)), hurt=V((-.4, .5, 1.9)), exposed=V((-.4, -.1, .9)))
    with at(T((0, y, 0))):
        slab("darkwood", (-.4, -.95, .46), (1, 0, 0), (0, 1, 0), [(0, 0), (.8, 0), (.8, 1.4), (0, 1.4)], .06)
        for s in (-1, 1): slab("darkwood", (s * .4, -.95, .46), (0, 1, 0), (0, 0, 1), [(0, 0), (1.4, 0), (1.4, .5), (0, .55)], .05); [slab("iron", (s * .43, -.95 + k, .44), (0, 1, 0), (0, 0, 1), [(0, 0), (.07, 0), (.07, .62), (0, .62)], .03) for k in (0, .65, 1.33)]
        slab("darkwood", (-.4, -.95, .46), (1, 0, 0), (0, 0.001, 1), [(0, 0), (.8, 0), (.8, .5), (0, .55)], .05)
        [chunk("coal", (R.uniform(-.32, .32), R.uniform(-.85, .1), .98 + R.uniform(0, .12)), (.12, .12, .09), 6, .3) for _ in range(14)]; [chunk("magma", (R.uniform(-.25, .25), R.uniform(-.8, 0), 1.08), (.05, .05, .04), 5) for _ in range(3)]; [chunk("ash", (R.uniform(-.3, .3), R.uniform(-.8, 0), .8 + R.uniform(0, .1)), (.04, .04, .03), 4) for _ in range(3)]
        for yy in (-.7, .1):
            with at(T((-.46, yy, .32)) @ Ro(roll, "X")):
                tube("iron", [V((0, math.cos(a) * .32, math.sin(a) * .32)) for a in [tau * i / 24 for i in range(25)]], .035, 6); [tube("rust", [(0, 0, 0), (0, math.cos(tau * i / 8) * .32, math.sin(tau * i / 8) * .32)], .018, 5) for i in range(8)]; ball("iron", (-.03, 0, 0), .07, 8)
        slab("rust", (-.55, -1.1, .15), (0, 1, 0), (0, 0, 1), [(0, 0), (1.6, 0), (1.6, .03), (0, .03)], .06); slab("rust", (.45, -1.1, .15), (0, 1, 0), (0, 0, 1), [(0, 0), (1.6, 0), (1.6, .03), (0, .03)], .06)
        with at(T((0, .4, .75 + hz)) @ Ro(lean, "X")):
            loft("cloth_b", [((0, .0, 0), .36, .26), ((0, -.02, .35), .3, .22), ((0, -.04, .7), .36, .22), ((0, -.04, .85), .2, .16)], 12); [ball("iron", (-.28, -.15 + .1 * i, .45 + .12 * (i % 2)), .03, 6) for i in range(4)]; [chunk("coal", (R.uniform(-.3, .3), R.uniform(-.2, .0), R.uniform(.0, .3)), (.1, .07, .06), 5) for _ in range(4)]
            ball("pale", (0, -.12, 1.0), (.14, .15, .15), 12); [ball("yellow", (q * .06, -.26, 1.02), .03, 7) for q in (-1, 1)]; loft("iron", [((0, -.1, 1.08), .17, .18), ((0, -.1, 1.22), .13, .14)], 10); ball("yellow", (-.04, -.3, 1.15), .06, 8); spike("pale", (0, -.24, .96), (0, -.28, .78), .06, 5)
        gh = V((.34, -.2, 1.05)); tube("pale", [V((.28, .4, 1.5)), V((.38, .2, 1.3)), gh], .06, 7, .75); ball("coal", gh, .07, 7)
        e = (V(sh) + V(hand)) * .5 + V((-.14, .02, -.15)); tube("pale", [sh, e, hand], .065, 8, .75)
        with at(T(hand) @ Ro(pa, "X")):
            ball("pale", (0, 0, 0), .07, 8); tube("wood", [(0, .35, 0), (0, -.85, 0)], .028, 6)
            spike("iron", (0, -.85, .0), (0, -.82, .42), .05, 6, (0, -.1, 0)); spike("iron", (0, -.85, 0), (0, -.8, -.38), .05, 6, (0, -.1, 0))


@foe("Volcano Ogre", "gate")
def ogre(p):                                                        # a walking hill of layered basalt slabs, a crater for a head, lava running in cracks, smoke from its brow
    y = p(0, windup=.2, slam=-.4, hurt=.25, exposed=.1); dz = p(0, idle2=.04, windup=.0, slam=-.18, exposed=-.3); gl = p(1., idle2=1.1, windup=1.4, slam=.8, hurt=.7, exposed=.3)
    arm = {q: p(V((q * 1.0, -.45, .95)), idle2=V((q * 1.0, -.45, .98)), windup=V((q * .95, .2, 2.35)), slam=V((q * .55, -1.2, .6)), hurt=V((q * 1.1, .1, 1.3)), exposed=V((q * .9, -.5, .45))) for q in (-1, 1)}
    rr = lambda z: 1.3 - .42 * (z - .4); surf = lambda a, z, k=1.0: V((math.cos(a) * rr(z) * k, math.sin(a) * rr(z) * .8 * k, z))
    with at(T((0, y, 0))):
        for q in (-1, 1): loft("ashrock", [((q * .45, .0, .0), .36, .4), ((q * .48, -.02, .5), .32, .34), ((q * .48, 0, .9), .42, .42)], 10); [chunk("darkstone" if i % 2 else "ashrock", (q * .48 + R.uniform(-.3, .3), R.uniform(-.3, .3), R.uniform(.05, .8)), (.14, .13, .11), 6, .3) for i in range(7)]
        with at(T((0, 0, dz)) @ Ro(p(0, windup=-7, slam=8, hurt=-6, exposed=10), "X")):
            loft("2a2428 matte", [((0, 0, .5), .95, .78), ((0, 0, 1.3), .78, .62), ((0, 0, 2.0), .55, .45), ((0, 0, 2.3), .45, .38)], 16, (1, 0, 0))
            for k in range(9):                                       # courses of basalt slabs, wider towards the foot like a mountain
                z = .45 + .22 * k; n = 14 - k
                for i in range(n): a = tau * (i + .5 * (k % 2)) / n; chunk(("darkstone", "ashrock", "coal")[(i + k) % 3], surf(a, z, 1.0), (.3 - .015 * k, .22, .12), 6, .12)
            for i in range(14): a = tau * i / 14; i == 10 or chunk("darkstone" if i % 2 else "ashrock", (math.cos(a) * .55, math.sin(a) * .5, 2.4 + .05 * (i % 3)), (.17, .15, .13), 6, .3)
            ball("magma", (0, 0, 2.48), (.42, .38, .04 * gl + .02), 12); [ball("fire", (R.uniform(-.25, .25), R.uniform(-.2, .2), 2.5 + .08 * i), (.04 + .02 * i, .04 + .02 * i, .06 * gl), 6) for i in range(3)]
            [ball("ash" if i % 2 else "cloud", (.05 * math.sin(i * 2) + .04 * i, .05 * i, 2.65 + .2 * i), .1 + .05 * i, 7) for i in range(3)]
            for q in (-1, 1): e = V((q * .2, -rr(2.0) * .8 - .2, 2.05)); ball("void", e, (.14, .08, .08), 8); ball("ember", e + V((0, -.05, -.01)), (.07, .015, .012), 6)
            chunk("coal", (0, -rr(2.1) * .8 - .12, 2.24), (.42, .2, .1), 7, .2); ball("void", (0, -rr(1.6) * .8 - .12, 1.65), (.42, .1, .1), 9); ball("magma", (0, -rr(1.6) * .8 - .2, 1.65), (.32, .05, .05), 8)
            [spike("bone", (x, -rr(1.6) * .8 - .22, 1.74), (x, -rr(1.6) * .8 - .24, 1.58), .025, 4) for x in (-.26, -.13, 0, .13, .26)]
            for a0 in (4.3, 4.9, 5.5, 3.7, 1.0):                     # lava as cracks creeping down the surface, branching as they go
                a = a0; z = 2.35
                for st in range(9):
                    a2 = a + R.uniform(-.14, .14); z2 = z - .2; tube("magma", [surf(a, z, 1.12), surf(a2, z2, 1.12)], .026, 4); (st % 3 == 1) and tube("magma", [surf(a, z, 1.12), surf(a + R.choice((-1, 1)) * .2, z - .22, 1.12), surf(a + R.choice((-1, 1)) * .3, z - .4, 1.12)], .018, 4); a, z = a2, z2
            for q in (-1, 1):
                sh = V((q * .95, 0, 1.9)); h = arm[q]; e = sh.lerp(h, .5) + V((q * .3, -.15, .2)); worm("ashrock", [sh, e, h], lambda t: .3 - .1 * t, 10)
                [chunk(("darkstone", "ashrock", "coal")[i % 3], sh.lerp(h, R.uniform(0, 1)) + V((R.uniform(-.2, .2), R.uniform(-.2, .2), R.uniform(.0, .2))), (.22, .17, .1), 6, .2) for i in range(8)]
                [loft("darkstone", [(h + V((q * (k - 2) * .1, -.1 + .05 * (k % 2), .24)), .075, .075), (h + V((q * (k - 2) * .1, -.1 + .05 * (k % 2), -.16 - .04 * (k % 3))), .075, .075)], 6, sub=0) for k in range(5)]
                tube("magma", [sh + V((q * .08, -.1, .12)), e + V((q * .1, -.2, .1)), h + V((0, -.1, .15))], .022, 4)
