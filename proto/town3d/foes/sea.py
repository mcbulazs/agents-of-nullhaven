"""The Sunken Coast: what the tide left, and what it kept."""
from foekit import *
NAME = "The Sunken Coast"
BARN, WEED = "a9a493 matte", "3d4f2c matte"


@foe("The Drowned Diver", "relentless")
def diver(p):                                                       # a hunched canvas diving suit gone green, a fish glowing in the porthole, a ship's anchor on a chain
    y = p(0, windup=.2, slam=-.45, hurt=.2); lean = p(18, idle2=20, windup=-4, slam=24, hurt=2, exposed=40)
    hnd = p(V((-.62, -.6, .95)), windup=V((-.6, .2, 1.75)), slam=V((-.55, -.9, 1.3)), hurt=V((-.62, -.3, .9))); aa = p(-8, windup=150, slam=-55, hurt=40, exposed=10)
    with at(T((0, y, 0)) @ Ro(lean, "X")):
        for s in (-1, 1):
            sx = s * .2; tube("6a6a48 matte", [(sx, .1, .95), (sx * 1.1, .12, .55), (sx, -.0, .22)], .16, 9, .7); ball("5a5a3c matte", (sx * 1.1, .0, .6), (.16, .12, .13), 8)
            loft("3a3e40 metal", [((sx, .2, .03), .16, .16), ((sx, .0, .1), .18, .24), ((sx, -.2, .09), .16, .22), ((sx, -.36, .05), .12, .12)], 10); slab("3a3e40 metal", (sx, -.08, 0), (1, 0, 0), (0, 1, 0), [(-.2, -.28), (.2, -.28), (.2, .28), (-.2, .28)], .04)
        loft("6a6a48 matte", [((0, .15, .85), .33, .27), ((0, .08, 1.15), .4, .3), ((0, -.04, 1.4), .44, .32), ((0, -.1, 1.52), .32, .22)], 16, mod=lambda t, s: 1 + .07 * math.sin(t * 9 + s * 12))
        for i in range(14): a = R.uniform(.7, 2.4); z = R.uniform(.9, 1.5); slab("8a7a50 matte", (math.cos(a) * .4 * 1.05, math.sin(a) * .3 - .02, z) if False else (-.4 * math.cos(a * .6), -.2 + R.uniform(-.1, .2), z), (0, 1, 0), (0, 0, 1), [(-.07, -.06), (.07, -.06), (.07, .06), (-.07, .06)], .02)
        for k, z in enumerate((.95, 1.2, 1.45)): tube("5a4a34 matte", [V((math.cos(a) * (.4 + .02 * k), math.sin(a) * (.3 + .02 * k) - .03, z)) for a in [tau * i / 16 for i in range(17)]], .03, 5, close=True)
        tube("3a3e40 metal", [V((math.cos(a) * .46, math.sin(a) * .34 - .06, 1.04 + .08 * math.sin(a * 2))) for a in [tau * i / 14 for i in range(15)]], .03, 6, close=True)
        for i in range(10): a = tau * i / 14; ball("3a3e40 metal", (math.cos(a) * .46, math.sin(a) * .34 - .06, .96 - .1 * (i % 2) - .1 * i / 10), .05, 6)
        hd = V((0, -.17, 1.78)); ball("6f8a62 metal", hd, (.3, .3, .28), 16); tube("5f7a54 metal", [hd + V((math.cos(a) * .3, 0, math.sin(a) * .3 - .05)) for a in [tau * i / 16 for i in range(17)]], .03, 5, close=True) if False else None
        ball("10181a glass", hd + V((0, -.24, .0)), (.17, .08, .17), 12); tube("5a6e4c metal", [hd + V((math.cos(a) * .19, -.24, math.sin(a) * .19)) for a in [tau * i / 14 for i in range(15)]], .035, 6, close=True)
        ball("fishskin", hd + V((.02, -.3, -.02)), (.07, .02, .035), 8); slab("fishskin", hd + V((.09, -.3, -.02)), (1, 0, 0), (0, 0, 1), [(0, -.005), (.06, .035), (.06, -.035)], .01); ball("9fe8c8 glow", hd + V((-.03, -.32, -.01)), .014, 5)
        [ball("6f8a62 metal", hd + V((s * .26, 0, .03)), (.05, .1, .1), 8) for s in (-1, 1)]; tube("5a6e4c metal", [hd + V((0, 0, .27)), hd + V((0, 0, .36))], .05, 6)
        for i in range(16): a = R.uniform(0, tau); chunk(BARN, hd + V((math.cos(a) * .27, math.sin(a) * .27 * .5 + .05, R.uniform(-.08, .26))), (.035, .035, .025), 5)
        worm("1c1a18 matte", [hd + V((0, .26, -.05)), (0, .6, 1.4), (.2, .75, .85), (.3, .55, .3)], lambda t: .045, 7)
        for i in range(14): ball("5a5648 metal", (-.46 + .0 * i, -.06 + .04 * math.sin(i), 1.0 - .045 * i), .035, 5)
        for i in range(12): a = R.uniform(0, tau); worm(WEED, [(math.cos(a) * .35, .1, R.uniform(.5, 1.5)), (math.cos(a) * .4, .15 + .02, R.uniform(.2, .8)), (math.cos(a) * .4, .2, R.uniform(.0, .4))], lambda t: .025, 5, 3)
        for i in range(8): ball("4a90b8 glass", (R.uniform(-.3, .3), R.uniform(-.1, .1), R.uniform(.05, .9)), .02, 5)
        sh = V((-.5, .0, 1.38)); worm("6a6a48 matte", [sh, V((-.62, -.2, 1.1)), hnd], lambda t: .13 - .04 * t, 9); ball("5a6e4c metal", sh, .16, 8); ball("6f8a62 metal", hnd, .11, 8)
        with at(T(hnd) @ Ro(aa, "X") @ Sc(1.35)):                   # the anchor hangs from his fist along -z; the angle swings it behind, above, or forward
            tube("2a2c2e metal", [(0, 0, .1), (0, 0, -.9)], .055, 7); tube("2a2c2e metal", [(-.3, 0, -.17), (.3, 0, -.17)], .05, 7); [ball("2a2c2e metal", (s * .3, 0, -.17), .07, 6) for s in (-1, 1)]; tube("2a2c2e metal", [V((0, 0, .17)) + V((math.cos(a) * .1, 0, math.sin(a) * .1)) for a in [tau * i / 10 for i in range(11)]], .03, 5)
            tube("2a2c2e metal", [V((math.cos(a) * .44, 0, -.84 + math.sin(a) * .3)) for a in [pi + pi * i / 9 for i in range(10)]], .065, 7); [spike("5a4a40 metal", (s * .44, 0, -.84), (s * .55, 0, -.64), .11, 5) for s in (-1, 1)]
            for i in range(10): chunk(BARN, (R.uniform(-.1, .1), R.uniform(-.06, .06), R.uniform(-.8, -.2)), (.04, .04, .03), 5)
            worm(WEED, [(0, 0, -.4), (.06, .05, -.6), (.04, .1, -.9)], lambda t: .03, 5, 3)
@foe("Lamp Hermit", "hide")
def hermit(p):                                                      # a dark armoured crab wearing a toppled lighthouse, its lamp-room glass broken, a glow turning inside
    y = p(0, windup=.2, slam=-.5, hurt=.22); cl = p(0, idle2=.03, windup=.5, slam=-.75, hurt=.25); lampr = p(0, idle2=30, windup=80, slam=210, hurt=120); op = p(.3, windup=.9, slam=.05, hurt=.7); dip = p(0, exposed=-.12)
    SH, SH2 = "4a2e2c wet", "6a3e34 wet"
    with at(T((0, y, dip))):
        ball(SH, (0, -.1, .32), (.62, .7, .24), 16)
        for i in range(44): a = R.uniform(0, tau); r = R.uniform(.2, .6); chunk(SH2 if i % 3 else "2a1e20 wet", (math.cos(a) * r * .95, -.1 + math.sin(a) * r * 1.05, .36 + (.6 - r) * .25), (.1, .1, .05), 6, .3)
        for s in (-1, 1):
            for j in range(3):
                f = V((s * (.85 + .1 * j), -.3 + .34 * j, 0)); tube(SH, [V((s * .45, -.0 + .27 * j, .4)), V((s * (.68 + .06 * j), -.1 + .3 * j, .8)), f + V((0, 0, .02))], .055, 6, .4); ball(SH2, V((s * (.68 + .06 * j), -.1 + .3 * j, .8)), .07, 6)
            ball("e8e0c0 glow", (s * .2, -.66, .5), .03, 6); tube(SH, [(s * .17, -.58, .4), (s * .2, -.7, .55)], .02, 5)
        for s in (-1, 1):
            base = V((s * .55, -.45, .4)); big = 1.0 if s < 0 else .7; c = V((s * (.85 if s < 0 else .5), -.95 + (cl if s < 0 else cl * .3), .35 + (.35 * (cl > 0) if s < 0 else 0)))
            worm(SH, [base, base.lerp(c, .5) + V((s * .1, 0, .12)), c], lambda t: .14 - .04 * t, 8)
            with at(T(c)):
                ball(SH, (0, -.14 * big, 0), (.2 * big, .24 * big, .16 * big), 10)
                for i in range(7): chunk(SH2, (R.uniform(-.1, .1) * big, -.1 * big - .05 * i * big, .12 * big), (.07 * big, .07 * big, .04), 5, .3)
                for q, sgn in ((0, 1), (1, -1)):
                    spike("2a1e20 wet" if q else SH2, (0, -.3 * big, sgn * .04), (-s * .02, -.78 * big, sgn * (.04 + .2 * op * big)), .13 * big, 6, (0, 0, -sgn * .1))
                    for k in range(3): spike("c8bfa0 matte", (0, -.45 * big - .08 * k, sgn * (.05 + .03 * k)), (0, -.5 * big - .08 * k, sgn * (.1 * op * big + .0)), .02, 4)
        with at(T((0, .12, .44)) @ Ro(-12, "Y")):
            for k in range(7):
                r = .46 - .036 * k; n = 12 - k // 2
                for i in range(n): a = tau * (i + .5 * (k % 2)) / n; chunk("c9c4b2 matte" if (i * 5 + k) % 3 else "a3a090 matte", (math.cos(a) * r, math.sin(a) * r, .08 + .15 * k), (.12 - .006 * k, .12 - .006 * k, .09), 7, .17) if not ((k in (1, 4)) and i % 3) else chunk("86665a matte", (math.cos(a) * r, math.sin(a) * r, .08 + .15 * k), (.12 - .006 * k, .12 - .006 * k, .09), 7, .17)
            loft("6a6a62 matte", [((0, 0, .02), .4, .4), ((0, 0, 1.0), .26, .26)], 12)
            tube("2c2a2c metal", [V((math.cos(a) * .3, math.sin(a) * .3, 1.12)) for a in [tau * i / 14 for i in range(15)]], .03, 6, close=True)
            for i in range(6): a = tau * i / 6 + .4; i == 2 or tube("2c2a2c metal", [(math.cos(a) * .22, math.sin(a) * .22, 1.12), (math.cos(a) * .2, math.sin(a) * .2, 1.4)], .025, 5); i in (0, 4) and slab("c4d4d0 glass", (math.cos(a + .5) * .2, math.sin(a + .5) * .2, 1.27), (-math.sin(a + .5), math.cos(a + .5), 0), (0, 0, 1), [(-.07, -.1), (.04, -.12), (.07, .08), (-.05, .1)], .01)
            with at(Ro(lampr, "Z")): ball("ffe8a0 glow", (.09, 0, 1.27), (.09, .07, .09), 8)
            ball("ffe8a0 glow", (0, 0, 1.25), .06, 6)
            for k in range(2): loft("3a3a40 matte", [((0, 0, 1.4 + .1 * k), .3 - .07 * k, .3 - .07 * k), ((0, 0, 1.5 + .12 * k), .24 - .09 * k, .24 - .09 * k)], 12, sub=0)
            loft("3a3a40 matte", [((0, 0, 1.4), .32, .32), ((0, 0, 1.52), .2, .2), ((0, 0, 1.7), .01, .01)], 12, sub=0)
            for i in range(22): a = R.uniform(0, tau); chunk(BARN, (math.cos(a) * .42, math.sin(a) * .42, R.uniform(.05, .5)), (.04, .04, .03), 5)
            for i in range(10): a = R.uniform(0, tau); worm(WEED, [(math.cos(a) * .4, math.sin(a) * .4, R.uniform(.3, .9)), (math.cos(a) * .44, math.sin(a) * .44, R.uniform(.1, .5)), (math.cos(a) * .44, math.sin(a) * .44, R.uniform(-.1, .2))], lambda t: .03, 5, 3)
@foe("The Torn Figurehead", "cruel")
def figurehead(p):                                                  # a carved woman wrenched from her prow, hair streaming back into the broken stem, pulling herself on timber arms
    y = p(0, windup=.25, slam=-.5, hurt=.2); rise = p(0, idle2=.03, windup=.3, slam=-.15, hurt=.05, exposed=-.3); arm = p(0, idle2=.03, windup=.55, slam=-.7, hurt=.2)
    W, D, P = "8a6a46 matte", "4a3626 matte", "5f7e78 matte"
    with at(T((0, y, 0))):
        pts = [(0, 1.05, .06), (0, 1.1, .5), (0, .95, 1.0), (0, .6, 1.45), (0, .2, 1.7)]
        worm(D, pts, lambda t: .16 - .08 * t, 8)                    # the broken stem behind her, curving up
        for i in range(10): t = i / 9; q = path(pts, 4)[int(t * 15)]; slab(D, q + V((-.12, 0, 0)), (1, 0, 0), (0, 0, 1), [(0, -.2), (.1, -.2), (.1, .2), (0, .2)], .03) if False else slab("5a4430 matte", q + V((-.1, .0, 0)), (1, 0, 0), (0, 1, 0), [(-.05, -.18), (.18, -.2), (.2, .2), (-.05, .18)], .035)
        for k, (x, yy, a) in enumerate(((0, .75, 0), (.18, .5, 6), (-.2, .35, -4), (.05, .1, 3), (-.35, -.05, 5), (.34, .0, -5), (-.1, 1.0, 2))): slab(D if k % 2 else "5a4430 matte", (x, yy, .05 + .02 * k), (1, 0, 0), (0, 1, 0), [(-.2, -.34 + .03 * a), (.2, -.36), (.17, .35), (-.2, .3)], .08)
        for i in range(14): spike(D, (R.uniform(-.3, .3), R.uniform(.8, 1.1), .1), (R.uniform(-.5, .5), R.uniform(1.0, 1.5), R.uniform(.1, .6)), .03, 5)
        loft(W, [((0, .75, .12), .2, .2), ((0, .45, .24), .3, .26), ((0, .2, .42 + rise * .3), .34, .3)], 14, mod=lambda t, s: 1 + .05 * math.sin(t * 14))
        tr = V((0, -.02, 1.08 + rise * .5)); loft(W, [(tr + V((0, .3, -.4)), .35, .3), (tr + V((0, .12, -.15)), .35, .3), (tr, .32, .27), (tr + V((0, -.02, .25)), .22, .2)], 16, mod=lambda t, s: 1 + .06 * math.sin(t * 10 + s * 5))
        rag("5a6a4a matte", tr + V((0, .06, .22)), (.4, .36), tr + V((0, .3, -.6)), (.58, .52), 9, .35, .02, .12, 1, arc=(.2, .8))
        for i in range(24): a = R.uniform(0, tau); slab(P if i % 2 else "b89860 matte", tr + V((math.cos(a) * .33, math.sin(a) * .29, R.uniform(-.2, .2))), (-math.sin(a), math.cos(a), 0), (0, 0, 1), [(-.04, -.03), (.04, -.04), (.05, .03), (-.03, .04)], .01)
        hd = tr + V((0, -.12, .38)); ball(W, hd, (.17, .19, .23), 14); ball(W, hd + V((0, -.12, .08)), (.1, .08, .1), 8); spike(W, hd + V((0, -.17, .05)), hd + V((0, -.3, -.04)), .03, 5)
        for s in (-1, 1): ball("2a1e18 matte", hd + V((s * .08, -.16, .1)), (.06, .03, .04), 7); ball("8fe8d8 glow", hd + V((s * .08, -.185, .1)), .02, 5); tube(D, [hd + V((s * .03, -.17, -.07)), hd + V((s * .03, -.18, -.13))], .025, 4)
        ball("void", hd + V((0, -.17, -.1)), (.05, .03, .04), 7)
        for i in range(11): a = (i - 5) / 5; worm("3a2a20 matte" if i % 2 else "5a4430 matte", [hd + V((a * .1, -.05, .2)), hd + V((a * .2, .2, .15)), hd + V((a * .3, .55, .1 + .2 * math.sin(i))), V((a * .3, 1.0 + .1 * (i % 3), .5 + .2 * math.cos(i * 2)))], lambda t: .045 * (1 - t) + .015, 6, 4)
        for s in (-1, 1):
            sh = tr + V((s * .34, 0, .12)); hnd = V((s * .55, -.7 + arm * (1 if s < 0 else .2), .1 + .4 * (arm > 0) * (s < 0))); el = sh.lerp(hnd, .5) + V((s * .12, 0, .05))
            for a, b, r in ((sh, el, .1), (el, hnd, .08)): tube(W, [a, b], r, 7, .7); [slab(D, a.lerp(b, t), (b - a), (0, 0, 1), [(-.03, -.1), (.03, -.1), (.03, .1), (-.03, .1)], .02) for t in (.2, .6)]
            ball(D, el, .09, 7)
            for k in (-.05, 0, .05): spike(D, hnd + V((k, -.02, 0)), hnd + V((k * 1.8, -.27, -.07)), .02, 4)
@foe("Deepmaw", "cruel")
def angler(p):                                                      # an anglerfish crawled ashore on four gnarled fin-bone legs: black-green, mostly jaw
    y = p(0, windup=.3, slam=-.95, hurt=.2); jaw = p(.3, idle2=.35, windup=.7, slam=1.35, hurt=.5, exposed=.6); up = p(0, windup=.15, slam=-.1, exposed=-.12); pitch = p(0, windup=10, slam=-14, hurt=8); H, H2 = "2a2c24 wet", "3a3a2a wet"
    with at(T((0, y, 0)) @ Ro(pitch, "X")):
        ball(H, (0, .15, .9 + up), (.58, .8, .6), 16); ball("4a4a34 matte", (0, -.15, .55 + up), (.42, .55, .3), 12)
        for i in range(40): a = R.uniform(0, tau); z = math.sin(a); chunk(H2 if i % 3 else "46462f wet", (math.cos(a) * .56, .1 + R.uniform(-.4, .6), .9 + up + z * .56), (.07, .08, .05), 5, .4)
        for i in range(5): spike("1c1e18 matte", (0, .55 - .14 * i, 1.42 + up - .03 * i), (0, .85 - .14 * i, 1.78 + up - .03 * i - .1 * (i % 2)), .045, 4)
        slab("1c1e18 matte", (0, .9, .95 + up), (0, 1, 0), (0, 0, 1), [(0, 0), (.3, .35), (.45, .1), (.6, .3), (.65, -.1), (.5, -.2), (.3, -.35)], .03)
        for s in (-1, 1): slab("1c1e18 matte", (s * .56, .0, .75 + up), (s * .5, 0, 0), (0, 1, 0), [(0, -.1), (.5, .05), (.4, .15), (.55, .3), (0, .3)], .02) if False else slab("1c1e18 matte", (s * .52, 0, .75 + up), (s, 0, -.3), (0, 1, 0), [(0, -.1), (.4, -.25), (.35, -.05), (.5, .1), (.3, .2), (0, .3)], .02)
        with at(T((0, -.5, .65 + up))):
            with at(Ro(-40 * jaw, "X")):
                loft(H, [((0, .25, -.14), .4, .12), ((0, -.2, -.16), .4, .12), ((0, -.6, -.12), .3, .1), ((0, -.95, -.04), .12, .07)], 12)
                for k in range(11): t = k / 10; s = -1 if k % 2 else 1; spike("c8bfa0 matte", (s * (.34 - .2 * t), .1 - .1 * k, -.1), (s * (.3 - .2 * t), .08 - .1 * k, .12 + .2 * ((k * 5) % 3) / 2 + .1 * (k > 5)), .028, 4)
            loft(H, [((0, .4, .28), .5, .1), ((0, -.1, .3), .45, .1), ((0, -.6, .24), .3, .1), ((0, -.95, .12), .1, .06)], 12)
            for k in range(11): t = k / 10; s = -1 if k % 2 else 1; spike("c8bfa0 matte", (s * (.4 - .3 * t), .2 - .12 * k, .26), (s * (.36 - .3 * t), .19 - .12 * k, -.0 - .2 * ((k * 7) % 3) / 2), .028, 4)
            if jaw > .6: ball("5a2024 matte", (0, -.3, .06), (.25, .45, .04), 8)
        for s in (-1, 1): ball("dfe8d0 glow", (s * .32, -.35, 1.3 + up), .03, 5); ball("1c1e18 matte", (s * .32, -.32, 1.3 + up), (.08, .05, .07), 6)
        worm("2a2c24 matte", [(0, -.3, 1.45 + up), (0, -.4, 1.9 + up), (0, -.95 - .1 * jaw, 2.0 + up), (0, -1.1, 1.6 + up - .15 * jaw)], lambda t: .03 - .012 * t, 7); ball("9fdcc0 glow", (0, -1.1, 1.52 + up - .15 * jaw), .07, 8)
        for sx in (-1, 1):
            for sy in (-.3, .5):
                kn = V((sx * .62, sy - .05, .5)); ft = V((sx * .55, sy - .2, .02)); tube(H2, [(sx * .4, sy, .65 + up), kn, ft + V((0, 0, .03))], .075, 6, .35); ball(H2, kn, .08, 6)
                for k in range(3): spike("1c1e18 matte", kn, kn + V((sx * .2, .1 * (k - 1) + .05, .05 - .1 * k)), .025, 4)
                [spike("c8bfa0 matte", ft + V((0, 0, .02)), ft + V((.12 * (k - 1), -.2, 0)), .018, 4) for k in range(3)]
@foe("Jelly Bishop", "hide")
def bishop(p):                                                      # a drowned prelate: a grey-teal bell for a mitre, torn veils over trailing tentacles, a faint light inside
    y = p(0, windup=.2, slam=-.5, hurt=.2); bob = p(0, idle2=.06, windup=.14, slam=-.05, hurt=-.05, exposed=-.3); sw = p(0, idle2=.03, windup=.7, slam=-.9, hurt=.2); bell = p(1., windup=1.1, slam=.92, exposed=.8); TL = "7fa0a0 glass"
    with at(T((0, y, .4 + bob))):
        rag("23383a matte", (0, 0, 1.0), (.3, .26), (0, 0, .0), (.58, .48), 11, .3, .012, .11, 2)
        rag("b8ae90 matte", (0, 0, .95), (.26, .22), (0, 0, .25), (.5, .42), 8, .45, .01, .1, 7, arc=(.1, .75))
        rag("2f4a4c matte", (0, 0, .85), (.34, .3), (0, 0, .1), (.6, .5), 9, .4, .01, .12, 4)
        for i in range(14): a = tau * i / 14; q = V((math.cos(a) * .5, math.sin(a) * .42, .02)); worm(TL, [q + V((0, 0, .15)), q + V((math.cos(a) * .08 + .05 * math.sin(i), math.sin(a) * .07, -.2)), q + V((math.cos(a) * .16 + .1 * math.sin(i * 2), math.sin(a) * .12 + .1 * math.cos(i), -.4 - .12 * (i % 3)))], lambda t: .03 * (1 - t) + .01, 6, 3)
        tube("8a7a3a metal", [V((math.cos(a) * .29, math.sin(a) * .26, 1.02)) for a in [tau * i / 16 for i in range(17)]], .04, 6, close=True); [ball("8a7a3a metal", (math.cos(a) * .29, math.sin(a) * .26, 1.02), .05, 5) for a in [tau * i / 8 for i in range(8)]]
        loft(TL, [((0, 0, 1.03), .28, .25), ((0, 0, 1.28), .34 * bell, .3 * bell), ((0, 0, 1.65), .26, .23), ((0, 0, 1.95), .1, .09), ((0, 0, 2.08), .005, .005)], 18, mod=lambda t, s: 1 + .07 * math.cos(t * 6) * (1 - s) + .03 * math.sin(s * 30))
        for z in (1.5, 1.75): tube("8a7a3a metal", [V((math.cos(a) * (.3 - .13 * (z - 1.5)), math.sin(a) * (.27 - .12 * (z - 1.5)), z)) for a in [tau * i / 16 for i in range(17)]], .02, 5, close=True)
        slab("8a7a3a metal", (0, -.3, 1.42), (1, 0, 0), (0, 0, 1), [(-.025, -.25), (.025, -.25), (.025, .25), (-.025, .25)], .015); slab("8a7a3a metal", (0, -.3, 1.48), (1, 0, 0), (0, 0, 1), [(-.14, -.03), (.14, -.03), (.14, .03), (-.14, .03)], .015)
        ball("8fd0c0 glow", (0, -.02, 1.3), (.08, .07, .1), 8); worm("5a7a78 matte", [(0, 0, 1.1), (.03, 0, 1.3), (0, .04, 1.55)], lambda t: .02, 5, 3)
        for s in (-1, 1):
            sh = V((s * .32, -.05, .95)); t0 = sh + V((s * .25, -.15, -.1))
            if s < 0: hnd = V((-.65, -.4 + sw * .35, .85 + .35 * max(0, sw)))
            else: hnd = t0
            worm(TL, [sh, sh.lerp(hnd, .5) + V((s * .05, 0, -.12)), hnd], lambda t: .09 - .05 * t, 8)
        for k in range(4):                                          # four whips from under the veils
            b = V(((-.3, .3, -.15, .15)[k], -.2, .8)); tip = V(((-.7, .7, -.35, .35)[k], -.3 - .8 * (sw < 0) * -sw - .15 + (.5 * sw if sw > 0 else 0), .3 + (.9 * sw if sw > 0 else .0) * (1 if k < 2 else .3)))
            worm(TL, [b, b.lerp(tip, .4) + V((0, -.1, .2 * (sw > 0))), b.lerp(tip, .75) + V((.1 * math.sin(k), 0, -.05)), tip], lambda t: .035 * (1 - t) + .008, 7, 4)
        with at(T(V((-.65, -.4 + sw * .35, .85 + .35 * max(0, sw)))) @ Ro(-35 * sw, "X")):
            tube("8a7a3a metal", [(0, 0, -.7), (0, 0, 1.0)], .025, 6); tube("8a7a3a metal", [V((math.cos(a) * .12, 0, 1.0 + math.sin(a) * .12)) for a in [pi * .5 + tau * i / 10 for i in range(8)]], .025, 6); ball("8fd0c0 glow", (0, 0, 1.2), .04, 6)
@foe("The Wreck Kraken", "gate")
def kraken(p):                                                      # a slate-and-ox-blood kraken wearing a broken ship like a helmet, eight arms below
    y = p(0, windup=.3, slam=-.45, hurt=.3); up = p(0, idle2=.05, windup=.2, slam=-.1, hurt=-.08, exposed=-.3); K, K2 = "3a3c4a matte", "5a2a2e matte"; SK = "b8b09a matte"
    with at(T((0, y, 0)) @ Sc(.88)):
        with at(T((0, .12, .95 + up)) @ Ro(p(0, windup=6, slam=-8, hurt=8), "X")):
            ball(K, (0, 0, 0), (.66, .72, .55), 16)
            for i in range(60): a = R.uniform(0, tau); z = R.uniform(-.45, .5); r = math.sqrt(max(.01, 1 - (z / .55) ** 2)); chunk(K2 if i % 3 == 0 else ("2c2e3a matte" if i % 3 == 1 else "4a4c58 matte"), (math.cos(a) * .66 * r, math.sin(a) * .72 * r, z), (.09, .09, .05), 5, .3)
            for s in (-1, 1): ball("e8d890 glow", (s * .3, -.64, -.05), (.05, .03, .05), 7); ball("1a1a1c matte", (s * .3, -.62, -.05), (.12, .06, .1), 8)
            with at(T((0, -.02, .5)) @ Ro(-8, "Y")):
                for i in range(15): t = i / 14; x = -.62 + 1.24 * t; z = .46 * (1 - (2 * t - 1) ** 2); [slab("5a4430 matte" if (i + j) % 2 else "7a6246 matte", (s * .0, 0, 0) + V((0, 0, 0)), (1, 0, 0), (0, 1, 0), [(0, 0), (0, 0), (0, 0)], .01) for j, s in ()]
                for i in range(7):                                  # hull planks arching over the brow, bow to the front
                    a = pi * (i + .5) / 7; c = V((0, 0, .02))
                    for side in (-1, 1): slab("5a4430 matte" if i % 2 else "7a6246 matte", V((side * math.cos(a) * .66, -.05, math.sin(a) * .5)), V((side * -math.sin(a), 0, math.cos(a))), (0, 1, 0), [(-.12 if i else -.0, -.8), (.14, -.85), (.16, .85), (-.12, .8)], .05) if False else None
                loft("5a4430 matte", [((0, -.95, -.1), .08, .1), ((0, -.55, .05), .5, .3), ((0, .05, .2), .78, .4), ((0, .6, .12), .6, .32), ((0, .95, -.05), .2, .15)], 16, mod=lambda t, s: 1 + .06 * math.sin(s * 30), thick=.0)
                for i in range(18): t = i / 17; z = .35 * math.sin(pi * t); slab("7a6246 matte" if i % 2 else "4a3626 matte", (0, -.9 + 1.8 * t, .22 + .12 * math.sin(pi * t)), (1, 0, 0), (0, 1, 0), [(-.78 * math.sin(pi * (t * .8 + .1)) - .05, -.05), (.0, -.06), (.78 * math.sin(pi * (t * .8 + .1)) + .05, -.05), (.0, .08)], .04) if False else None
                for i in range(7): t = (i + .5) / 7; w = .6 * math.sin(pi * (.1 + .8 * t)) + .12; [tube("4a3626 matte", [(s * w, -.9 + 1.8 * t, .3), (s * (w + .06), -.9 + 1.8 * t, -.15)], .03, 5) for s in (-1, 1)]
                for k in range(6): tube("7a6246 matte", [V((s * (.2 + .13 * k) * 1.0, -.7 + .3 * k, .5)) for s in (-1, 1)] if False else [(-.7 + .1 * k * 0, -.75 + .3 * k, .38), (.7 - .0, -.75 + .3 * k, .38)], .018, 4) if False else None
                for i in range(9): t = i / 8; [slab("6a5438 matte" if i % 2 else "3a2c20 matte", (s * (.12 + .6 * math.sin(pi * (.1 + .8 * t))) * .8, -.8 + 1.6 * t, .3 + .1 * math.sin(pi * t)), (math.sin(0) * 0 + 1, 0, 0) if False else (0, 1, 0), (s * .3, 0, 1), [(-.08, -.0), (.08, 0), (.08, .35 + .1 * (i % 3)), (-.08, .3)], .035) for s in (-1, 1)]
                for i in range(5): spike("5a4430 matte", (R.uniform(-.5, .5), R.uniform(-.7, .7), .5), (R.uniform(-.6, .6), R.uniform(-.8, .8), .75 + R.uniform(0, .2)), .03, 4)
                tube("5a4430 matte", [(.0, -.1, .3), (.05, -.12, 1.1)], .07, 7); spike("7a6246 matte", (.05, -.12, 1.1), (.18, -.1, 1.35), .045, 4); tube("7a6246 matte", [(-.55, -.1, .78), (.45, -.1, .74)], .03, 5) if False else None
                slab("8a8a86 matte", (.0, -.1, .95), (1, 0, 0), (0, 0, 1), [(-.5, -.5), (.0, -.5), (.1, -.2), (.35, -.3), (.45, .3), (.1, .25), (-.1, .35), (-.5, .0)], .012)
                for sx in (-1, 1): tube("2a2018 matte", [(sx * .45, -.1, .75), (sx * .6, -.6, .3), (sx * .55, -.85, .15)], .02, 4)
                tube("2a2018 matte", [(.0, -.1, 1.1), (.0, -.85, .2)], .02, 4)
        tips = (((-.95, -1.35), (-.95, -.25, 1.9), (-.9, -1.1, -.2)), ((.9, -1.35), (.95, -.1, 1.9), (.9, -1.4, .0)), ((-1.3, -.2), None, None), ((1.3, -.2), None, None), ((-1.0, .9), None, None), ((1.0, .9), None, None), ((-.4, -1.6), None, None), ((.35, -1.5), None, None))
        for k, (tp, wd, sl) in enumerate(tips):
            bx = (-.5, .5, -.6, .6, -.45, .45, -.2, .2)[k]; by = (-.3, -.3, .1, .1, .4, .4, -.5, -.5)[k]; tx, ty = tp; tz = .05; tx += .12 * math.sin(k + y * 3)
            if wd and p(0, windup=1): tx, ty, tz = wd
            if sl and p(0, slam=1): tx, ty, tz = sl[0], sl[1], sl[2]
            if k in (6, 7) and p(0, slam=1): ty -= .5
            b = V((bx, by, .85 + up)); tip = V((tx, ty, tz)); raised = tz > .5
            q1 = b.lerp(tip, .3) + V((bx * .35, 0, .12 if not raised else .5)); q2 = b.lerp(tip, .65) + V((0, 0, .1 if not raised else .45)); q3 = tip + V((0, 0, .0)); q4 = tip + V((.18 * (1 if tx > 0 else -1), -.18, .1 if not raised else -.25)); q5 = q4 + V((.05 * (1 if tx > 0 else -1), -.1, .15 if not raised else -.2))
            P = [b, q1, q2, q3, q4, q5]; worm(K, P, lambda t: .2 * (1 - t) ** .9 + .018, 9, 5)
            pp = path(P, 5)
            for i in range(14): t = .12 + .056 * i; q = pp[min(len(pp) - 1, int(t * (len(pp) - 1)))]; [ball(SK, q + V((s * .035, -.02, -.03)) * (1.0), .03 * (1 - t) + .01, 5) for s in (-1, 1)]
        for i in range(10): a = R.uniform(0, tau); r = R.uniform(1.3, 1.8); chunk("4a4a52 matte", (math.cos(a) * r, math.sin(a) * r * .5, .04), (.12, .1, .08), 6)
