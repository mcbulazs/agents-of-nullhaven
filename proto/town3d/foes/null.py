"""Null's Edge: the end of the world, violet and teal, where things are unmade."""
from foekit import *
NAME = "Null's Edge"


@foe("Sundered Knight", "cruel")
def knight(p):                                                      # plate armour cut through in six clean slices, each slid aside, violet light in the cuts
    y = p(0, windup=.18, slam=-.3, hurt=.2); lean = p(0, windup=-8, slam=14, hurt=-12, exposed=20); gap = p(.07, idle2=.085, windup=.1, slam=.05, hurt=.14, exposed=.18); sl = p(1, windup=1.3, slam=.8, hurt=1.5, exposed=1.8)
    hand = V(p((-.52, -.35, 1.2), windup=(-.55, .4, 1.7), slam=(-.5, -.55, 1.05), hurt=(-.5, .1, 1.3), exposed=(-.45, -.15, .75))); bd = V(p((0, -.55, .6), windup=(0, .85, .55), slam=(0, -1, -.1), hurt=(0, -.2, .8), exposed=(0, -.2, -1))).normalized()
    ED = [(.04, .5), (.5, 1.0), (1.0, 1.28), (1.28, 1.78), (1.78, 1.94), (1.94, 2.16)]; OF = [.05, -.07, .06, -.05, .07, -.04]
    def glow(o, z, w, d): loft("violet", [((o, 0, z - gap * .55), w * .8, d * .8), ((o, 0, z - gap * .45), w * .8, d * .8)], 10, sub=0)
    def limb(m, a, b, r, n):
        a, b = V(a), V(b)
        for i in range(n): tube(m, [a.lerp(b, i / n), a.lerp(b, (i + 1) / n - .03)], r * (1 - .25 * i / n), 9)
    with at(T((0, y, .9)) @ Ro(lean, "X") @ T((0, 0, -.9))):
        for k, (z0, z1) in enumerate(ED):
            o = OF[k] * sl; zt = z1 - gap; m = "black" if k % 2 else "iron"
            if k < 2:                                               # greaves and cuisses: two columns
                for lx in (-.15, .15):
                    w0, w1 = (.11, .12) if k == 0 else (.13, .15); loft(m, [((lx + o, 0, z0), w0, w0 * .85), ((lx + o, 0, zt), w1, w1 * .85)], 10, sub=0); glow(lx + o, z1, w1, w1)
                    k == 1 and ball("steel", (lx + o, -.11, .98), (.1, .06, .06), 8)
                    k == 0 and ball("black", (lx + o, -.1, .05), (.11, .2, .06), 8)
            elif k == 2: loft("black", [((o, 0, z0), .27, .2), ((o, 0, zt), .3, .22)], 12, sub=0); glow(o, z1, .3, .22); tube("brass", [(o - .28, -.2, z0 + .1), (o + .28, -.2, z0 + .1)], .025)
            elif k == 3:
                loft("iron", [((o, 0, z0), .28, .21), ((o, 0, (z0 + zt) / 2), .36, .25), ((o, 0, zt), .4, .22)], 14, sub=0); glow(o, z1, .4, .22); tube("steel", [(o, -.2, z0 + .05), (o, -.27, zt - .12)], .035, 6)
                [ball("steel", (o + sx * .17, -.24, z0 + .14 + .1 * j), .018, 5) for sx in (-1, 1) for j in range(4)]
            elif k == 4:
                loft("black", [((o, 0, z0), .22, .18), ((o, 0, zt), .17, .15)], 10, sub=0); glow(o, z1, .2, .16)
                for sx in (-1, 1): [ball("iron" if j % 2 else "black", (o + sx * (.46 + .02 * j), 0, zt - .03 - .08 * j), (.21 - .02 * j, .18, .08), 10) for j in range(3)]
            else:
                loft("iron", [((o, 0, z0), .15, .17), ((o, 0, z0 + .17), .16, .18), ((o, 0, zt), .1, .12)], 12, sub=0); slab("violet", (o, -.18, z0 + .12), (1, 0, 0), (0, 0, 1), [(-.09, 0), (.09, 0), (.09, .03), (-.09, .03)], .02); slab("void", (o, -.175, z0 + .12), (1, 0, 0), (0, 0, 1), [(-.1, -.03), (.1, -.03), (.1, .06), (-.1, .06)], .02)
                slab("nullcloth", (o, .1, zt - .02), (0, .9, .5), (1, 0, 0), [(0, -.03), (.4, -.05), (.34, 0), (.5, .03), (0, .03)], .03)
        rag("nullcloth", (0, .2, 1.85), (.4, .2), (0, .5, .45), (.6, .45), folds=7, tear=.6, seed=3, arc=(0, .5))
        S = V((-.5, 0, 1.6)); E = bend(S, hand, .42, .42, (-1, .2, -.5)); limb("black", S, E, .1, 2); limb("iron", E, hand, .085, 2); ball("steel", E, .09, 8); ball("black", hand, .11, 9)
        S2 = V((.5, 0, 1.6)); H2 = V((.42, p(-.35, windup=.0, slam=.1), p(1.0, windup=1.5))); E2 = bend(S2, H2, .42, .42, (1, 0, -.4)); limb("black", S2, E2, .095, 2); limb("iron", E2, H2, .08, 2); ball("black", H2, .1, 9)
        for i, (a0, a1) in enumerate(((.1, .45), (.5, .9), (.95, 1.3), (1.35, 1.65))):   # the greatsword is cut too
            o = V((.045 * (-1) ** i, 0, 0)); slab("steel", hand + bd * a0 + o, bd, V((1, 0, 0)), [(0, -.075), (a1 - a0, -.065), (a1 - a0 + (.14 if a1 > 1.6 else 0), 0), (a1 - a0, .065), (0, .075)], .035)
            i and slab("violet", hand + bd * (a0 - .04), bd, V((1, 0, 0)), [(0, -.05), (.03, -.05), (.03, .05), (0, .05)], .02)
        tube("brass", [hand + V((-.15, 0, 0)), hand + V((.15, 0, 0))], .03); ball("brass", hand - bd * .08, .05, 8)


@foe("The Hollow Door", "relentless")
def door(p):                                                        # a doorway with nothing behind it, walking on hands that reach out of the dark
    y = p(0, windup=.2, slam=-.4, hurt=.18); dz = p(0, idle2=.03, windup=.1, slam=-.05, exposed=-.18); step = p(0, windup=.12, slam=-.3, hurt=.1); op = p(62, idle2=66, windup=112, slam=18, hurt=80, exposed=45)
    with at(T((0, y, .38 + dz))):
        for sx in (-1, 1):
            for k in range(5): chunk("stone" if (k + sx) % 3 else "darkstone", (sx * .52, 0, .1 + k * .2), (.13, .15, .11), 8, .15)
        for i in range(9): a = pi * i / 8; chunk("mossy" if i % 4 == 2 else "stone", (math.cos(a) * .52, 0, 1.1 + math.sin(a) * .52), (.12, .15, .12), 8, .15)
        slab("void", (0, .1, 0), (1, 0, 0), (0, 0, 1), [(-.5, 0), (.5, 0), (.5, 1.1), (.36, 1.45), (0, 1.62), (-.36, 1.45), (-.5, 1.1)], .04)
        [ball(("teal", "violet", "white")[i % 3], (R.uniform(-.4, .4), .06, R.uniform(.1, 1.3)), .028, 6) for i in range(16)]
        with at(T((.52, -.12, 0)) @ Ro(op, "Z")):                   # the leaf, hung wide open and slammed shut
            slab("wood", (0, 0, .08), (-1, 0, 0), (0, 0, 1), [(0, 0), (1.0, 0), (1.0, 1.1), (.7, 1.4), (0, 1.4)], .08)
            for z in (.3, .85): slab("iron", (0, -.05, z), (-1, 0, 0), (0, 0, 1), [(0, 0), (.95, 0), (.95, .08), (0, .08)], .03)
            ball("brass", (-.82, -.07, .7), .045, 8); ball("iron", (-.5, -.06, .5), (.04, .02, .04), 6)
    for sx in (-1, 1):
        hy = (-.62 + step) if sx < 0 else (-.3 - step * .7); hx = sx * .5; oy = y - .02 + (0 if sx < 0 else .1); worm("pale", [(sx * .3, oy, .6 + dz), (sx * .7, (oy + hy) / 2 - .05, .45), (hx, hy + .14, .12)], lambda t: .06 - .028 * t, 9)
        ball("pale", (hx, hy + .1, .07), (.12, .13, .05), 10)
        for f in (-.08, -.027, .027, .08): tube("pale", [(hx + f, hy + .0, .07), (hx + f * 1.5, hy - .12, .08), (hx + f * 1.9, hy - .24, .035)], .024, 6); ball("bone", (hx + f * 1.9, hy - .25, .035), .024, 6)
        tube("pale", [(hx - sx * .1, hy + .12, .07), (hx - sx * .2, hy + .02, .08), (hx - sx * .26, hy - .08, .04)], .03, 6)


@foe("Star Eater", "relentless")
def whale(p):                                                       # a scarred whale of the dark between worlds, a night sky for a belly
    y = p(0, windup=.1, slam=-.4, hurt=.2, exposed=.1); z0 = p(1.15, idle2=1.2, windup=1.3, slam=1.05, hurt=1.2, exposed=.7); pitch = p(0, windup=-10, slam=10, hurt=-14, exposed=14); gape = p(14, idle2=10, windup=42, slam=64, hurt=2, exposed=22)
    Y = lambda s: -1.15 + 2.5 * s; Zc = lambda s: .35 * s ** 2 + .1 * math.sin(pi * s); Wd = lambda s: .07 + .5 * math.sin(pi * s ** .45) ** .9 * (1 - .3 * s); Ht = lambda s: .07 + .46 * math.sin(pi * s ** .45) ** .9 * (1 - .3 * s)
    sur = lambda s, a, k=1: V((math.cos(a) * Wd(s) * k, Y(s), Zc(s) + math.sin(a) * Ht(s) * k)); ax = lambda s: V((0, Y(s), Zc(s)))
    with at(T((0, y, z0)) @ Ro(pitch, "X")):
        grid("34345e matte", lambda u, v: sur(v, u * tau), 28, 26, True); grid("0a0c26 matte", lambda u, v: sur(v, u * tau, 1.012), 28, 26, True, sub=0, skip=lambda u, v: u < .5)
        ball("34345e matte", sur(1, 0), .09, 8); ball("34345e matte", sur(0, 0), .09, 8)
        for i in range(70): ball(("white", "ice_g", "violet")[i % 3], sur(R.uniform(.1, .88), R.uniform(pi * 1.02, pi * 1.85), 1.025), R.choice((.02, .022, .03, .04)), 6)
        for i in range(6): ball("4a2a7a ghost", sur(R.uniform(.2, .75), R.uniform(pi * 1.1, pi * 1.7), 1.03), (.15, .03, .12), 8)
        for i in range(7): a = pi * (1.12 + .1 * i); tube("04051a matte", [sur(.07 + .07 * j, a, 1.03) for j in range(8)], .02, 5)
        for i in range(12): a = R.uniform(.15, .95) * pi; s = R.uniform(.2, .8); tube("5c5a8a matte", [sur(s, a, 1.015), sur(s + R.uniform(.03, .08), a + R.uniform(-.2, .2), 1.015)], .014, 4)
        for i in range(14): s = .2 + .045 * i; spike("46467a matte", sur(s, pi * .5, 1), sur(s, pi * .5, 1) + V((0, .05, .12 + .05 * (i % 3))), .035, 5)
        for i in range(22): a = R.uniform(.25, 1.0) * pi; s = R.uniform(.15, .85); b = sur(s, a, 1.0); n = (b - ax(s)).normalized(); crystal("nullshard", b, b + n * R.uniform(.1, .22), .04)
        with at(T((0, -.55, -.05)) @ Ro(gape, "X") @ T((0, .55, .05))):
            loft("0a0c26 matte", [((0, -1.28, -.12), .16, .1), ((0, -.9, -.24), .4, .2), ((0, -.35, -.22), .45, .22)], 14)
            for i in range(11): x = -.36 + i * .072; spike("oldbone", (x, -1.0 + abs(x) * .6, -.08), (x, -1.0 + abs(x) * .6 - .04, .1), .022, 5)
        ball("violet", (0, -.85, -.02), (.26, .32, .08), 10)
        for i in range(11): x = -.34 + i * .068; spike("oldbone", (x, -1.0 + abs(x) * .6, .02), (x, -1.0 + abs(x) * .6, -.16), .022, 5)
        e = sur(.17, pi * .87); ball("void", e, (.05, .05, .04), 8); ball("teal", e + V((-.03, -.015, 0)), .03, 6)
        def ragged(O, A, B, pts, n=6): slab("34345e matte", O, A, B, pts, .05); [spike("nullshard", V(O) + V(A).normalized() * pts[i][0] + V(B).normalized() * pts[i][1], V(O) + V(A).normalized() * (pts[i][0] + .2) + V(B).normalized() * (pts[i][1] + R.uniform(-.1, .1)), .03, 4) for i in range(1, len(pts) - 1, 2)]
        ragged(sur(1, 0), (0, 1, .2), (1, 0, 0), [(0, -.05), (.15, -.5), (.38, -.68), (.3, -.4), (.36, -.2), (.3, 0), (.36, .2), (.3, .4), (.38, .68), (.15, .5), (0, .05)])
        ragged(sur(.3, pi * 1.1) + V((0, 0, .05)), (-.6, .4, -.7), (0, 1, .2), [(0, -.12), (.6, -.1), (.7, .0), (.85, .12), (.35, .16), (0, .12)])
    with at(T((0, y - 1.3 + (.2 if gape < 20 else .5), z0 - .1))): ball("yellow", (-.1, -.3, .1 + p(0, idle2=.03)), .06, 8); [spike("white", (-.1, -.3, .1), (-.1 + math.cos(a) * .16, -.3, .1 + math.sin(a) * .16), .02, 4) for a in (0, 1.57, 3.14, 4.71)]


@foe("Headless Rider", "cruel")
def rider(p):                                                       # a rider with no head on a skull-faced horse whose hindquarters have come undone
    y = p(0, windup=.3, slam=-.2, hurt=.25, exposed=.05); rear = p(0, windup=-16, slam=7, hurt=10, exposed=6)
    hand = V(p((.4, -.4, 1.55), windup=(.42, .25, 1.9), slam=(.4, -.55, 1.6), hurt=(.4, -.1, 1.9), exposed=(.4, -.2, 1.3))); bd = V(p((0, -.4, 1), windup=(0, .5, .9), slam=(0, -1, -.15), hurt=(0, -.1, 1), exposed=(0, -.2, -1))).normalized()
    HM, THR = "3a3446 matte", "6a5a8c matte"
    with at(T((0, y + .3, 0)) @ Ro(rear, "X") @ T((0, -.3, 0))):
        loft(HM, [((0, -.55, 1.08), .2, .3), ((0, -.3, 1.1), .28, .34), ((0, .1, 1.05), .27, .33), ((0, .4, .98), .2, .27), ((0, .6, .92), .09, .13)], 16)
        [tube("oldbone", [(sx * .22, -.4 + .12 * i, 1.0), (sx * .3, -.4 + .12 * i, .88), (sx * .2, -.4 + .12 * i, .72)], .02, 5) for i in range(4) for sx in (-1, 1)]
        loft(HM, [((0, -.45, 1.2), .17, .22), ((0, -.55, 1.5), .13, .18), ((0, -.72, 1.78), .1, .14), ((0, -.92, 1.9), .09, .1)], 12)
        loft("b3a274 matte", [((0, -.9, 1.92), .1, .11), ((0, -1.1, 1.8), .1, .1), ((0, -1.4, 1.6), .06, .07), ((0, -1.52, 1.55), .07, .07)], 10)
        for sx in (-1, 1): ball("void", (sx * .085, -1.06, 1.86), (.03, .04, .04), 8); ball("ember", (sx * .085, -1.1, 1.86), .03, 6); ball("void", (sx * .03, -1.52, 1.57), .02, 5)
        [spike("oldbone", (x, -1.5, 1.52), (x, -1.52, 1.46), .014, 4) for x in (-.04, -.02, 0, .02, .04)]
        for i in range(12): q = V((0, -.45 - .045 * i, 1.38 + .04 * i)); worm(THR, [q, q + V((-.06, .1, .12)), q + V((-.12, .2 + .02 * i, -.1 - .015 * i))], lambda t: .024, 6, 3)
        slab("leather", (0, -.1, 1.38), (0, 1, 0), (1, 0, 0), [(-.2, -.25), (.2, -.25), (.2, .25), (-.2, .25)], .05); ball("leather", (0, 0, 1.42), (.22, .26, .06), 8)
        for sx in (-1, 1):
            slab("cloth_v", (sx * .3, -.35, 1.0), (0, 1, 0), (0, 0, -1), [(0, 0), (.95, 0), (.98, .2), (.85, .5), (.72, .3), (.58, .56), (.42, .3), (.3, .6), (.15, .3), (0, .4)], .015)
            H = V((sx * .17, -.45, .9)); Hf = V((sx * .17, -.62 + (.3 if sx < 0 else .15) * (rear < -5), p(.05, windup=.95 if sx < 0 else .65, hurt=.4))); K = bend(H, Hf, .5, .45, (0, -1, .2)); tube(HM, [H, K], .05, 8, .8); tube(HM, [K, Hf], .035, 8); ball("oldbone", K, .06, 7); ball("black", Hf, (.05, .07, .035), 8)
            tube(HM, [(sx * .2, .35, .9), (sx * .2, .45, .55)], .06, 8, .6); ball("oldbone", (sx * .2, .45, .55), .055, 7)
            for i in range(6): dx = R.uniform(-.08, .08) + sx * .03 * i; worm(THR, [(sx * .2, .45, .55), (sx * .2 + dx, .5 + .03 * i, .3), (sx * .2 + dx * 1.5, .55 + .08 * i + p(0, idle2=.02), .03)], lambda t: .022, 6, 3)
        for i in range(8): worm(THR, [(0, .6, .93), (R.uniform(-.2, .2), .85 + .05 * i, .6), (R.uniform(-.3, .3), 1.1 + .1 * i, .04)], lambda t: .022, 6, 3)
        loft("black", [((0, .03, 1.28), .2, .15), ((0, 0, 1.5), .22, .16), ((0, -.02, 1.78), .27, .17)], 12); ball("iron", (0, -.1, 1.62), (.2, .08, .2), 10)
        for sx in (-1, 1): ball("iron", (sx * .33, 0, 1.82), (.15, .13, .1), 10); tube("black", [(sx * .3, 0, 1.2), (sx * .4, -.3, .98), (sx * .3, -.28, .64)], .08, 8, .8); ball("black", (sx * .3, -.33, .6), (.08, .12, .05), 8)
        tube("iron", [(0, -.02, 1.85), (0, -.02, 1.95)], .1, 10); ball("void", (0, -.02, 1.97), (.09, .09, .03), 8); [worm(THR, [(0, -.02, 1.98), (math.cos(a) * .1, math.sin(a) * .07, 2.12), (math.cos(a) * .2, math.sin(a) * .14, 2.25)], lambda t: .022, 6, 3) for a in [tau * i / 6 for i in range(6)]]
        rag("nullcloth", (0, .12, 1.85), (.3, .2), (0, .5, .9), (.5, .6), folds=6, tear=.4, arc=(0, .5))
        S = V((.35, 0, 1.78)); tube("black", [S, bend(S, hand, .35, .35, (1, 0, -.3)), hand], .06, 8, .8); ball("iron", hand, .07, 8)
        slab("steel", hand + bd * .08, bd, V((1, 0, 0)), [(0, -.045), (1.0, -.04), (1.15, 0), (1.0, .04), (0, .045)], .025); tube("brass", [hand + V((-.12, 0, 0)), hand + V((.12, 0, 0))], .026)
        S2 = V((-.35, 0, 1.78)); H2 = V((-.42, -.1, 1.4)); tube("black", [S2, V((-.52, .0, 1.55)), H2], .06, 8, .8)
        ball("iron", H2 + V((-.04, -.05, .1)), (.13, .15, .16), 10); slab("violet", H2 + V((-.04, -.2, .12)), (1, 0, 0), (0, 0, 1), [(-.07, 0), (.07, 0), (.07, .03), (-.07, .03)], .02)


@foe("Thread Weaver", "hide")
def weaver(p):                                                      # a crouched long-armed figure that unravels itself into thread
    y = p(0, windup=.22, slam=-.3, hurt=.2, exposed=.05); lean = p(0, windup=-8, slam=22, hurt=-12, exposed=30); k = p(.15, windup=0, slam=1)
    hp = {sx: V(p((sx * .55, -.6, .1), windup=(sx * .55, .45, 1.75), slam=(sx * .35, -1.0, .7), hurt=(sx * .5, .0, .9), exposed=(sx * .5, -.3, .05))) for sx in (-1, 1)}
    fd = V(p((0, -.4, -.3), windup=(0, -.2, .5), slam=(0, -1, 0), exposed=(0, -.3, -.3))).normalized()
    with at(T((0, y, 0)) @ T((0, .2, .4)) @ Ro(lean, "X") @ T((0, -.2, -.4))):
        loft("cloth_v", [((0, .25, .45), .3, .3), ((0, .18, .8), .27, .25), ((0, .05, 1.15), .3, .25), ((0, -.1, 1.33), .18, .18)], 14)
        rag("nullcloth", (0, .15, 1.0), (.3, .26), (0, .1, .0), (.55, .5), folds=7, tear=.6, seed=2)
        ball("nullcloth", (0, -.26, 1.42), (.18, .22, .21), 12); spike("nullcloth", (0, -.15, 1.5), (0, .2, 1.95), .15, 8); ball("void", (0, -.43, 1.4), (.12, .07, .14), 10); [ball("teal", (x, -.49, 1.43), .036, 8) for x in (-.06, .06)]
        for sx in (-1, 1):
            S = V((sx * .3, 0, 1.2)); H = hp[sx]; tube("nullbone", [S, bend(S, H, .62, .62, (sx, .3, .3)), H], .06, 8, .6); ball("nullcloth", S, (.13, .12, .1), 8)
            for j in range(4): tip = H + fd * .32 + V(((j - 1.5) * .07, 0, 0)); tube("nullbone", [H, H + fd * .15 + V(((j - 1.5) * .04, 0, .03)), tip], .02, 6); ball("teal", tip, .02, 5)
        for j, sg in enumerate((.1, .16, .22)):                      # the strands strung between its hands
            pts = [hp[-1].lerp(hp[1], t) + V((0, j * .03, -sg * math.sin(pi * t))) for t in [i / 8 for i in range(9)]]; tube(("teal", "white", "violet")[j], pts, .02, 4)
        for sx in (-1, 1): worm("teal", [hp[sx] + fd * .3, hp[sx] + fd * .3 + V((sx * .1, -.4 * k, -.1)), hp[sx] + fd * .3 + V((sx * .2, -.9 * k, -.15))], lambda t: .022, 6, 3)
        for i in range(14): x, yy, z = R.uniform(-.3, .3), R.uniform(-.1, .3), R.uniform(.5, 1.2); worm(("teal", "violet", "white")[i % 3], [(x, yy, z), (x * 1.5, yy + .3, z * .5), (x * 2.2, yy + .8 + R.random() * .5, .03)], lambda t: .022, 6, 3)


@foe("Hand of the Hollow Crown", "gate")
def hand(p):                                                        # a crowned giant hand reaching out of a hole in the world, an eye in its palm
    y = p(0, windup=.35, slam=-.3, hurt=.3, exposed=.15); tilt = p(0, windup=-16, slam=78, hurt=-20, exposed=28); cur = p(12, idle2=17, windup=-14, slam=8, hurt=-6, exposed=48); spin = p(0, idle2=.08, windup=.3, slam=-.4, hurt=.6, exposed=.2)
    SK, DK = "6a6478 matte", "2a2430 matte"
    grid("void", lambda u, v: (math.cos(u * tau) * v * 1.0, .1 + math.sin(u * tau) * v * .8, .03), 24, 3, True, sub=0)
    for i in range(14): a = tau * i / 14; chunk("darkstone" if i % 3 else "stone", (math.cos(a) * 1.05, .1 + math.sin(a) * .85, .06), (.2, .18, .12), 8, .2)
    def fin(L, r, c, i=0, nail=True):
        if i == 3: spike(DK, (0, 0, 0), (0, -.05, .09), r * .85, 5); return
        l = L * (.42, .33, .25)[i]; rr = r * (1 - .13 * i)
        loft(SK, [((0, 0, 0), rr, rr * .9), ((0, 0, l), rr * .87, rr * .8)], 8, sub=0); ball(SK, (0, 0, l), rr * .92, 7); [tube(DK, [(-rr * .8, -rr * .9, l * f), (rr * .8, -rr * .9, l * f)], .012, 4) for f in (.82, .9)]
        with at(T((0, 0, l)) @ Ro(c, "X")): fin(L, r, c, i + 1)
    with at(T((0, y, 0)) @ T((0, .3, .4)) @ Ro(tilt, "X") @ T((0, -.3, -.4))):
        loft(SK, [((0, .5, .05), .32, .3), ((0, .32, .4), .26, .26), ((0, .12, .85), .21, .19)], 14); loft(DK, [((0, .2, .7), .26, .24), ((0, .1, .98), .27, .22)], 14)
        [tube(DK, [(sx * .27, .12, .85 + .05 * j), (sx * .15, -.12, .85 + .05 * j)], .02, 4) for j in range(3) for sx in (-1, 1)]
        ball(SK, (0, 0, 1.3), (.35, .13, .38), 14)
        for i in range(16): q = V((R.uniform(-.3, .3), -.12, R.uniform(1.0, 1.6))); tube("7a50d8 glow", [q, q + V((R.gauss(0, .06), 0, R.gauss(0, .07))), q + V((R.gauss(0, .12), 0, R.gauss(0, .12)))], .014, 4)
        ball(DK, (0, -.09, 1.3), (.22, .06, .21), 12); ball("7a50d8 glow", (0, -.125, 1.3), (.15, .05, .12), 12); ball("void", (0, -.17, 1.3), (.018, .02, .11), 8)
        ball(DK, (0, -.11, 1.42), (.2, .05, .05), 10); ball(DK, (0, -.11, 1.18), (.2, .05, .05), 10)
        for j, (x, L) in enumerate(((-.24, .62), (-.08, .8), (.08, .74), (.24, .56))):
            with at(T((x, 0, 1.6))):
                fin(L, .06, cur)
                j in (1, 3) and tube("7a6a3a metal", [(math.cos(a) * .066, math.sin(a) * .066, L * .3) for a in [tau * i / 8 for i in range(8)]], .018, 4, close=True)
        with at(T((-.32, -.02, 1.15)) @ Ro(-55, "Y")): fin(.55, .075, cur * .8)
        ring = [V((math.cos(a) * .26, math.sin(a) * .26, 2.6)) for a in [tau * i / 16 for i in range(16)]]; tube("7a6a3a metal", ring, .035, 6, close=True)
        for i in range(8): a = tau * i / 8; c = V((math.cos(a) * .26, math.sin(a) * .26, 2.6)); spike("7a6a3a metal", c, c + V((0, 0, .22 if i % 2 else .14)), .04, 5); i % 2 or ball("8a2030 glass", c + V((0, 0, .03)), .03, 6)
    for i in range(8): a = tau * i / 8 + spin; r = 1.25 + .2 * (i % 3); chunk("ashrock" if i % 2 else "darkstone", (math.cos(a) * r, .1 + math.sin(a) * r * .55, .7 + (i * .27) % 1.8), (.13 + .04 * (i % 3), .12, .1), 8, .3)
