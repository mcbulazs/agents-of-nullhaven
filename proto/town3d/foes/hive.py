"""The Hollow Hive: a drowned, dead apiary where something still keeps the swarm."""
from foekit import *
NAME = "The Hollow Hive"
MATERIALS.update({k: tuple(v.split()) for k, v in {"honey": "c8962c glass", "comb": "a8823a matte", "comb2": "4e3a22 matte", "dirtgold": "8a6c30 wet", "husk": "2a2830 wet", "gl_r": "a83a3a glass", "gl_g": "3a8a5a glass", "gl_y": "c8a040 glass", "gl_b": "4a78a8 glass", "gl_v": "7a52a8 glass", "grubby": "8a7c5c wet", "mantis": "7a7448 wet", "mband": "3a3626 wet", "honey_g": "f0a830 glow", "lead": "2c2a32 metal"}.items()})


@foe("Veiled Mantis", "cruel")
def mantis(p):                                                      # a praying mantis in a tattered bridal veil
    y = p(0, windup=.22, slam=-.35, hurt=.2, exposed=.12); rise = p(1., idle2=.98, windup=1.12, slam=.8, hurt=.9, exposed=.7); hz = 1.0 + .85 * rise
    el = {"idle": (.24, -.5, 1.8), "windup": (.3, -.05, 2.25), "slam": (.24, -.85, 1.6), "hurt": (.24, -.1, 1.5), "exposed": (.24, -.5, 1.2)}.get(p.fr, (.24, -.5, 1.8))
    ha = {"idle": (.2, -.28, 1.25), "windup": (.24, .3, 1.7), "slam": (.12, -1.5, .9), "hurt": (.22, .1, 1.1), "exposed": (.22, -.45, .55)}.get(p.fr, (.2, -.28, 1.25))
    with at(T((0, y, 0)) @ Sc(1.2)):
        loft("mantis", [((0, .1, .9), .08, .08), ((0, .35, .95), .18, .2), ((0, .72, .9), .22, .24), ((0, 1.05, .72), .13, .14), ((0, 1.3, .55), .03, .03)], 16)
        for k in range(5): c = V((0, .3 + .17 * k, .98 - .05 * k * k * .25)); tube("mband", [c + V((-.2, 0, .0)), c + V((.0, -.02, .24)), c + V((.2, 0, .0))], .035, 5)
        worm("mantis", [(0, .12, .85), (0, -.02, 1.15), (0, -.12, 1.4), (0, -.26, hz - .08)], lambda t: .11 - .04 * t, 12)
        for k in range(4): c = V((0, .0 - .04 * k, 1.0 + .12 * k)); tube("mband", [c + V((-.12, 0, 0)), c + V((0, -.12, .03)), c + V((.12, 0, 0))], .02, 4)
        hd = V((0, -.3, hz)); ball("mantis", hd + V((0, .02, 0)), (.11, .1, .12), 12); ball("mband", hd + V((0, -.06, -.1)), (.075, .08, .08), 10)
        for q in (-1, 1):
            ball("a8651e glow", hd + V((q * .1, -.05, .04)), (.04, .05, .065), 8); ball("2a1a12 matte", hd + V((q * .108, -.085, .045)), .02, 6); tube("mband", [hd + V((q * .03, -.1, .06)), hd + V((q * .15, -.3, .5 + .05 * q)), hd + V((q * .3, -.4, .5))], .012, 4)
            spike("bone", hd + V((q * .04, -.12, -.15)), hd + V((q * .08, -.14, -.28)), .02, 4); sh = V((q * .1, -.12, hz - .45))
            for i, (a, b) in enumerate(((.16, .0), (.19, .3), (.2, .55))):
                hp = V((q * .1, a * 1.3 - .05 + b * .4, .78)); kn = hp + V((q * .4, 0, .24 + .03 * i)); ft = V((q * (.62 + .08 * i), kn.y - .12 + .1 * i, 0)); worm("mantis", [hp, kn, ft], lambda t: .06 - .035 * t, 7, 4); ball("mband", kn, .06, 7); spike("bone", ft, ft + V((q * .04, -.1, -.0)), .025, 4)
            e, h = V(el), V(ha); e.x *= q; h.x *= q; worm("mantis", [sh, e], lambda t: .07 - .015 * t, 8, 3); ball("mband", e, .09, 8); worm("mantis", [e, h], lambda t: .095 - .06 * t, 8, 4); d = (h - e).normalized()
            for t in (.12, .27, .42, .57, .72, .87): b = e.lerp(h, t); spike("bone", b, b + V((-q * .18, -.05, -.07)), .026, 4, (0, -.02, 0))
            spike("bone", h, h + d * .3, .045, 5, (0, -.05, 0)); spike("bone", e, e + (e - sh).normalized() * .14 + V((0, 0, .1)), .035, 4)
        for i in range(9): a = tau * i / 9; c = hd + V((math.cos(a) * .13, math.sin(a) * .1, .1)); ball("8a7a6a matte", c, .03, 5); spike("darkbark", c, c + V((math.cos(a) * .06, math.sin(a) * .04, -.1)), .014, 3)
        for k, (r0, seed, arc, f) in enumerate((((.45, .65), 1, (0, .5), 9), ((.3, .5), 2, (.03, .47), 7), ((.55, .75), 3, (.0, .52), 12))): rag("cloth_w" if k != 1 else "b8ac94 matte", (0, -.12, hz + .04), (.13, .13), (0, .5 + .1 * k, .06 + .1 * k), r0, f, .35, .007, .16, seed, arc)
        tufts("cloth_w", lambda: (V((R.uniform(-.4, .4), R.uniform(.5, 1.1), R.uniform(.1, .3))), V((0, 0, -1))), (0, 0, -1), .12, .012, 16, .2)


@foe("Honeyrot Golem", "relentless")
def honeygolem(p):                                                  # a lumbering mass of old honeycomb, dripping, with drowned bees in its cells
    y = p(0, windup=.22, slam=-.3, hurt=.15, exposed=.08); lean = p(0, windup=-11, slam=15, hurt=-12, exposed=20)
    hand = {"windup": (.62, .5, 1.5), "slam": (.5, -1.05, -.05), "hurt": (.75, .1, .3), "exposed": (.7, -.2, -.3)}.get(p.fr, (.78, -.3, .1))
    def cell(c, d, r, lit):                                         # one hexagonal cell facing d: a rim, a dark or glowing hole
        d = V(d).normalized(); loft("comb", [(c - d * .02, r, r), (c + d * .04, r * .94, r * .94)], 6, perp(d)); ball("honey_g" if lit else "void", c + d * .03, (r * .66,) * 3, 6)
        if lit: spike("honey", c + d * .02 + V((0, 0, -r * .6)), c + V((0, 0, -r * .6 - .25)), .03, 5)
    with at(T((0, y, 0))):
        for q in (-1, 1):
            for j in range(4):
                c = V((q * (.27 + .03 * (j % 2)), -.02 * j, .16 + .24 * j)); loft("comb2" if j % 2 else "comb", [(c, .24 - .01 * j, .21), (c + V((0, 0, .26)), .22, .2)], 6, (1, 0, 0), thick=0); cell(c + V((0, -.2, .1)), (0, -1, .1), .09, j == 1)
            chunk("comb", (q * .3, -.12, .06), (.24, .3, .07), 8, .3); ball("honey", (q * .3, -.28, .02), (.26, .22, .035), 9); [spike("honey", (q * .3 + R.uniform(-.2, .2), -.15, .6 - .25 * R.random()), (q * .3 + R.uniform(-.2, .2), -.2, .1), .035, 5) for _ in range(2)]
        with at(T((0, 0, 1.0)) @ Ro(lean, "X")):
            ball("comb2", (0, 0, .5), (.5, .38, .54), 12); ball("comb2", (0, .1, .2), (.42, .38, .25), 10)
            for r in range(6):
                for k in range(6):
                    x = (k - 2.5 + .5 * (r % 2)) * .2; z = .12 + r * .17; w = 1 - (x / .5) ** 2 - ((z - .5) / .54) ** 2
                    if w < .12: continue
                    c = V((x, -.38 * math.sqrt(w), z)); cell(c, V((x / .25, c.y / .144, (z - .5) / .29)), .1, (r * 5 + k * 3) % 5 == 0)
            for q in (-1, 1):
                for i in range(6): a = tau * i / 6; c = V((q * .55, 0, .88)) + V((q * .02, math.cos(a) * .17, math.sin(a) * .17)) + V((q * .17, 0, 0)); cell(c, V((q * 1.2, math.cos(a), math.sin(a))), .075, i == 2)
                s = V((q * .55, 0, .85)); h = V(hand); h.x *= q; e = s.lerp(h, .5) + V((q * .22, 0, -.05)); worm("comb2", [s, e, h], lambda t: .2 - .04 * t, 10)
                for t in (.25, .45, .65): c = V(path([s, e, h], 6)[int(t * 12)]); cell(c + V((0, -.15, .06)), (0, -1, .35), .08, t == .45); cell(c + V((q * .14, .0, .12)), (q, 0, .5), .08, False)
                chunk("comb", h, (.24, .24, .22), 9, .35); [spike("honey", h + V((R.uniform(-.1, .1), R.uniform(-.1, .1), -.18)), h + V((R.uniform(-.1, .1), R.uniform(-.1, .1), -.18 - R.uniform(.3, .55))), .032, 5) for _ in range(3)]
            for i in range(9): c = V((R.uniform(-.4, .4), R.uniform(-.38, -.1), R.uniform(.2, .85))); ball("chitin_y", c, (.032, .05, .032), 7); ball("chitin_k", c + V((0, -.012, 0)), (.034, .018, .034), 6)
            chunk("comb", (0, -.12, 1.07), (.19, .2, .17), 9, .3); ball("void", (0, -.3, 1.0), (.09, .04, .08), 8); [ball("fire", (q * .09, -.28, 1.12), .032, 7) for q in (-1, 1)]
            for i in range(5): c = V((R.uniform(-.35, .35), R.uniform(.1, .38), R.uniform(.25, .9))); chunk("comb2", c, .12, 7, .4)


@foe("Cathedral Beetle", "hide")
def beetle(p):                                                      # a beetle whose shell is a cathedral window
    y = p(0, windup=.2, slam=-.3, hurt=.15, exposed=.05); rear = p(0, windup=-11, slam=9, hurt=-6, exposed=10); hy = p(0, windup=.1, slam=-.4, hurt=.2)
    with at(T((0, y, .55)) @ Ro(rear, "X")):
        C = V((0, .1, .07)); ball("lead", C, (.62, .98, .6), 18)

        for a in (8, 30, 55, 80, 100, 125, 150, 172):
            ca, sa = math.cos(math.radians(a)), math.sin(math.radians(a)); tube("brass", [(C.x + .64 * math.sin(pi * s) * ca, C.y + .99 * math.cos(pi * s), C.z + .61 * math.sin(pi * s) * sa) for s in [i / 14 for i in range(1, 14)]], .022, 5)
        for yy in (-.7, -.4, -.1, .2, .5, .8): r = math.sqrt(max(.02, 1 - (yy / .98) ** 2)); tube("brass", [(C.x + .64 * r * math.cos(math.radians(a)), C.y + yy, C.z + .61 * r * math.sin(math.radians(a))) for a in range(5, 176, 12)], .02, 5)
        for i in range(40): th = R.uniform(0, tau); ph = R.uniform(0, 1.3); chunk("darkstone" if i % 2 else "black", (C.x + math.cos(th) * math.cos(ph) * .6, C.y + math.sin(th) * math.cos(ph) * .96, C.z + math.sin(ph) * .58), (.12, .15, .08), 6, .3)
        for yy, zz, m in [(-.62 + .3 * i, .1, ["gl_r", "gl_g", "gl_y", "gl_b", "gl_v"][i % 5]) for i in range(7)] + [(-.45 + .3 * i, .36, ["gl_y", "gl_r", "gl_g", "gl_v", "gl_b"][i % 5]) for i in range(5)]:

            ex = .62 * math.sqrt(max(.06, 1 - ((yy) / .98) ** 2 - ((zz + .0) / .6) ** 2)) + .02 if zz < .2 else .62 * math.sqrt(max(.06, 1 - (yy / .98) ** 2 - (zz / .6) ** 2)) + .02
            h = .3 if zz < .2 else .2; pts = [(-.09, -h), (.09, -h), (.09, h * .45), (0, h * 1.05), (-.09, h * .45)]
            slab("brass", V((-ex + .012, yy + .1, zz + .07 - h * .0)), (0, 1, 0), (0, 0, 1), [(a * 1.35, b * 1.15) for a, b in pts], .03); slab(m, V((-ex - .006, yy + .1, zz + .07)), (0, 1, 0), (0, 0, 1), pts, .04)
        ball("brass", (0, -.82, .22), (.25, .06, .25), 12); ball("gl_r", (0, -.87, .22), (.2, .05, .2), 12); [spike("brass", (math.cos(a) * .24, -.85, .22 + math.sin(a) * .24), (math.cos(a) * .36, -.85, .22 + math.sin(a) * .36), .014, 4) for a in [tau * i / 10 for i in range(10)]]
        for i, yy in enumerate((-.55, -.2, .15, .5, .85)): z = .6 * math.sqrt(max(.02, 1 - ((yy) / .98) ** 2)) + .07; spike("brass", (0, yy + .1, z - .05), (0, yy + .1, z + .26 - .04 * abs(i - 2)), .034, 5)
        for q in (-1, 1): spike("brass", (q * .3, -.2, .55), (q * .32, -.2, .74), .02, 4); spike("brass", (q * .45, .4, .4), (q * .5, .4, .58), .02, 4)
        for i, yy in enumerate((-.45, .05, .55)):
            for q in (-1, 1):
                hp = V((q * .5, yy, -.15)); kn = V((q * (.92 + .05 * i), yy - .1, .12)); ft = V((q * (1.05 + .06 * i), yy - .15 + .15 * (i - 1) * -1, -.55)); tube("lead", [hp, kn], .1, 7, .8); tube("chitin_k", [kn, ft], .085, 7, .5); ball("lead", kn, .11, 8); ball("lead", hp, .12, 8); [spike("bone", ft, ft + V((q * .04 * k, -.16, .0)), .03, 4) for k in (-1, 0, 1)]
        ball("chitin_k", (0, -.95 + hy, .0), (.3, .3, .22), 12)
        for q in (-1, 1): ball("red", (q * .16, -1.2 + hy, .08), .04, 6); spike("oldbone", (q * .2, -1.1 + hy, -.1), (q * .12, -1.55 + hy, -.18), .05, 6, (q * .1, 0, .05))
        spike("oldbone", (0, -1.1 + hy, .12), (0, -1.9 + hy, .22), .07, 7, (0, 0, .25)); spike("oldbone", (0, -1.7 + hy, .24), (0, -2.0 + hy, .05), .03, 5)


@foe("Moth-Eaten Courtier", "hide")
def courtier(p):                                                    # a robe of living moths over nothing at all
    lean = p(0, idle2=1, windup=-12, slam=18, hurt=-14, exposed=10); hand = {"windup": (.75, .1, 1.7), "slam": (.28, -1.35, 1.2), "hurt": (.4, .15, 1.2), "exposed": (.3, -.35, .65)}.get(p.fr, (.3, -.25, 1.05))
    cols = ["cloth_grey", "pale", "cloth_v", "cloth_w", "cloth_y", "cloth_grey"]
    def moth(c, d, s, m, B=None):
        d = V(d).normalized(); B = V(B) if B else V((-d.y, d.x, .0001)); B = B.normalized()
        for q in (-1, 1): slab(m, c, d, B * q, [(0, 0), (-.03 * s, .09 * s), (.04 * s, .17 * s), (.15 * s, .13 * s), (.14 * s, .03 * s)], .008)
        ball("furdark", c + d * .06 * s, (.012, .012, .05 * s), 5)
    with at(Ro(lean, "X")):
        loft("void", [((0, 0, .06), .55, .55), ((0, 0, 1.0), .33, .33), ((0, 0, 1.8), .15, .15)], 16)
        for k in range(13):
            z = 1.82 - k * .135; r = .16 + (1.82 - z) * .22; n = max(6, int(r * tau / .14))
            for i in range(n):
                a = tau * (i + .5 * (k % 2)) / n + .1 * k; d = V((math.cos(a), math.sin(a), 0)); o = d * (r + .02) + V((0, 0, z)); (k > 9 and R.random() < .25) or moth(o, d * .35 + V((0, 0, -1)), 1.1 + .02 * k, cols[(i + k) % 6], (-d.y, d.x, 0))
        for i in range(8): a = tau * i / 8 + .3; d = V((math.cos(a), math.sin(a), 0)); moth(d * (.78 + R.random() * .1) + V((0, 0, .15 + R.random() * .3)), d * .6 + V((0, 0, .4)), 1.1, cols[i % 6], (-d.y, d.x, 0))
        hd = V((0, -.04, 1.95)); ball("void", hd, (.17, .18, .21), 12); ball("cloth_k", hd + V((0, .06, .1)), (.2, .18, .17), 10)
        for q in (-1, 1):
            ball("yellow", hd + V((q * .065, -.15, .01)), .035, 7); tube("pale", [hd + V((q * .05, -.05, .2)), hd + V((q * .22, -.1, .55)), hd + V((q * .4, -.1, .7))], .01, 4)
            for t in (.4, .6, .8): b = hd + V((q * (.05 + .35 * t), -.1, .2 + .5 * t)); spike("pale", b, b + V((q * .02, -.1, .08)), .01, 3); spike("pale", b, b + V((q * .02, .08, .06)), .01, 3)
            slab("cloth_v", hd + V((q * .1, .12, -.1)), (q, .25, .35), (0, 0, 1), [(0, 0), (.4, .3), (.75, .2), (.7, -.25), (.3, -.35)], .012); ball("yellow", hd + V((q * .55, .18, -.1)), .045, 6)
            sh = V((q * .22, -.04, 1.6)); h = V(hand); h.x *= q; mid = sh.lerp(h, .5) + V((q * .1, 0, -.12)); pts = path([sh, mid, h], 5)
            for i, c in enumerate(pts): moth(c + V((R.uniform(-.04, .04), R.uniform(-.04, .04), R.uniform(-.04, .04))), (h - sh) + V((0, 0, -.3)), 1.0 + .05 * i, cols[i % 6], (0, 1, 0) if i % 2 else (1, 0, 0))
            tufts("pale", lambda: (h + V((R.uniform(-.06, .06), R.uniform(-.06, .06), R.uniform(-.06, .06))), V((0, -1, 0))), (0, -1, -.1), .2, .012, 5, .2)


@foe("Grubmother's Cradle", "relentless")
def cradle(p):                                                      # a pale grub carried in a basket woven of insect legs
    y = p(0, windup=.2, slam=-.25, hurt=.18, exposed=.05); rock = p(0, windup=-8, slam=7, hurt=-6, exposed=6); head = {"windup": (0, .3, 2.0), "slam": (0, -1.05, 1.05), "hurt": (0, .2, 1.2), "exposed": (0, -.55, .95)}.get(p.fr, (0, -.35, 1.75))
    with at(T((0, y, 0))):
        for i in range(10):
            a = tau * (i + .3) / 10; d = V((math.cos(a), math.sin(a), 0)); hp = d * .32 + V((0, .1, .6)); kn = d * .82 + V((0, .1, .95 + .06 * (i % 3))); ft = d * (1.02 + .1 * (i % 2)) + V((0, .1, 0)) + V((0, .12 * math.sin(a * 2), 0))
            tube("chitin_r", [hp, kn], .055, 6, .8); tube("chitin_k", [kn, ft], .04, 6, .5); ball("chitin_r", kn, .065, 7); spike("bone", ft, ft + d * .08 + V((0, 0, -.05)), .022, 4)
        with at(T((0, .1, 0)) @ Ro(rock, "X")):
            loft("darkwood", [((0, 0, .55), .3, .3), ((0, 0, .8), .52, .5), ((0, 0, 1.05), .62, .6)], 20, thick=.035, cap=False)
            for i in range(20):
                a = tau * i / 20; d = V((math.cos(a), math.sin(a), 0)); b = d * .3 + V((0, 0, .55)); top = d * .64 + V((0, 0, 1.08))
                tube("chitin_r", [b, d * .5 + V((0, 0, .8)), top], .036, 6, .9); ball("chitin_r", d * .5 + V((0, 0, .8)), .05, 6); spike("bone", top, top + d * .1 + V((0, 0, .2 + .08 * (i % 3))), .032, 4, d * -.06)
            for z, r in ((.62, .38), (.72, .46), (.82, .51), (.92, .57), (1.02, .62)): tube("grip", [V((math.cos(a) * (r + .025 * (-1) ** j), math.sin(a) * (r + .025 * (-1) ** j), z + .02 * (-1) ** j)) for j, a in enumerate([tau * j / 40 for j in range(40)])], .026, 5, close=True)
        ball("grubby", (0, .1, 1.0), (.5, .46, .3), 14)
        pts = [(0, .3, 1.0), (0, .15, 1.3), V(head) * .5 + V((0, .2, 1.2)) * .5, V(head)]; worm("grubby", pts, lambda t: (.27 - .09 * t) * (1 + .2 * math.sin(t * 36)), 14, 10)

        gp = path(pts, 8)
        for i in range(0, len(gp), 2): c = gp[i]; rr = (.27 - .09 * i / len(gp)) * 1.0; ball("4a3a28 matte", c + V((-rr * .85, -.05, .03)), (.045, .03, .04), 5); [spike("oldbone", c + V((-rr * .9, 0, .05)), c + V((-rr * 1.3, -.05, .12 + .05 * k)), .016, 3) for k in (-1, 0)]
        hd = V(head); ball("grubby", hd + V((0, -.05, 0)), (.19, .2, .17), 14); ball("void", hd + V((0, -.2, -.02)), (.1, .04, p(.07, slam=.1, windup=.1)), 10)
        for q in (-1, 1): spike("chitin_k", hd + V((q * .08, -.2, .05)), hd + V((q * .03, -.4, -.04)), .03, 5, (q * .06, 0, 0)); ball("red", hd + V((q * .1, -.17, .09)), .03, 6)
        for q in (-1, 1): [spike("chitin_r", V((q * .55, .1 + .15 * k, .9)), V((q * (.75 + .05 * k), .2 + .15 * k, .55)), .03, 4) for k in range(-1, 2)]


@foe("The Hive Queen", "gate")
def queen(p):                                                       # an enormous plated abdomen, a crown of spines, a tall armoured torso with four arms
    lean = p(0, idle2=1.5, windup=-17, slam=20, hurt=-13, exposed=24)
    up = {"windup": (.55, -.05, 1.2), "slam": (.45, -1.4, -.7), "hurt": (.5, -.2, .3), "exposed": (.5, -.55, -.65)}.get(p.fr, (.5, -.85, -.1)); lo = {"windup": (.45, -.3, -.3), "slam": (.35, -.9, -.9), "hurt": (.4, -.2, -.6), "exposed": (.4, -.4, -.9)}.get(p.fr, (.4, -.55, -.65))
    with at(T((0, -.15, 0)) @ Sc(.88)):
        pts = [(0, .25, 1.15), (0, .85, .95), (0, 1.35, 1.15), (0, 1.55, 1.6)]; pp = path(pts, 8); L = len(pp) - 1; rad = lambda t: .6 * math.sin(pi * (.1 + .8 * t)) ** .8 + .03; nb = 8
        for b in range(nb):
            i0, i1 = int(b * L / nb), min(L, int((b + 1) * L / nb) + 1); m = i1 - i0
            loft("dirtgold" if b % 2 == 0 else "husk", [(pp[i], rad(i / L) * (.9 + .14 * (i - i0) / m), rad(i / L) * (.9 + .14 * (i - i0) / m) * 1.05) for i in range(i0, i1 + 1)], 18, mod=lambda t, v: 1 + (.07 * abs(math.sin(t * 7)) if v > .85 else 0), cap=b in (0, nb - 1))
        [spike("husk", pp[k] + V((0, 0, rad(k / L))), pp[k] + V((0, -.05, rad(k / L) + .2)), .035, 4) for k in range(4, L - 2, 3)]
        spike("husk", pp[-1], pp[-1] + V((0, .1, .55)), .06, 6, (0, .06, 0))
        tufts("husk", lambda: (lambda k, a: (pp[k] + V((math.cos(a) * rad(k / L) * .95, 0, math.sin(a) * rad(k / L) * .95)), V((math.cos(a), 0, math.sin(a)))))(R.randrange(3, L - 2), R.uniform(0, tau)), (0, 0, 0), .16, .016, 45, 1.0)
        chunk("husk", (0, 0, 1.28), (.42, .5, .36), 10, .25); chunk("dirtgold", (0, -.05, 1.38), (.3, .36, .26), 8, .2)
        for q in (-1, 1):
            for i, yy in enumerate((-.25, .08, .4)):
                hp = V((q * .25, yy, 1.2)); kn = V((q * 1.0, yy - .05, 1.75 - .05 * i)); mid = V((q * 1.15, yy * 1.2 - .1, .85)); ft = V((q * 1.25, yy * 1.3 - .2 - .08 * i, 0))
                worm("husk", [hp, kn, mid, ft], lambda t: .15 - .1 * t, 8, 6); ball("dirtgold", kn, .12, 8); ball("husk", hp, .15, 8); spike("bone", kn, kn + V((q * .06, 0, .24)), .04, 5); [spike("bone", ft, ft + V((q * .05, -.14 - .05 * k, -.0)), .035, 4) for k in (-1, 0, 1)]
            slab("9aa09a ghost", V((q * .15, .25, 1.6)), (q * .8, .3, .5), (0, 0, 1), [(0, 0), (.5, .25), (1.0, .2), (1.3, 0), (1.0, -.3), (.4, -.28)], .01)
        with at(T((0, -.3, 1.45)) @ Ro(lean, "X")):
            loft("husk", [((0, 0, -.05), .2, .17), ((0, -.01, .25), .3, .2), ((0, -.04, .6), .42, .24), ((0, -.05, .88), .38, .21)], 14)
            for k in range(6): z = .02 + .15 * k; w = [.2, .24, .3, .36, .42, .42][k]; slab("dirtgold", (0, -.2 - .015 * k, z + .08), (1, 0, 0), (0, 0, -1), [(-w, 0), (w, 0), (w * .8, .13), (w * .5, .17), (w * .35, .1), (0, .17), (-w * .3, .1), (-w * .5, .17), (-w * .8, .13)], .035)
            for q in (-1, 1):
                chunk("dirtgold", (q * .42, -.03, .85), (.2, .17, .13), 8, .2); [spike("bone", (q * (.42 + .05 * k), -.03, .9), (q * (.5 + .12 * k), -.05, 1.1 + .1 * k), .035, 5) for k in range(3)]
            hd = V((0, -.1, 1.02)); loft("bone", [((0, .0, 1.3), .1, .1), ((0, -.07, 1.14), .13, .12), ((0, -.15, 1.0), .1, .1), ((0, -.22, .85), .04, .05)], 10); ball("husk", (0, .04, 1.16), (.14, .12, .15), 8)
            for q in (-1, 1): ball("red", (q * .07, -.12, 1.12), .03, 6); ball("red", (q * .045, -.17, 1.02), .03, 6); spike("bone", (q * .04, -.2, .88), (q * .1, -.3, .66), .03, 5, (q * .04, 0, 0))
            for i in range(9): a = (i - 4) * .36; spike("dirtgold", (math.sin(a) * .13, 0 + .03 * abs(i - 4), 1.3), (math.sin(a) * .3, .0 + .04 * abs(i - 4), 1.3 + .5 - .035 * abs(i - 4) ** 1.4), .03, 5)
            for q in (-1, 1):
                for j, (hnd, sh, blade) in enumerate(((up, V((q * .45, -.03, .8)), True), (lo, V((q * .36, -.03, .38)), False))):
                    h = V(hnd); h.x *= q; e = sh.lerp(h, .5) + V((q * .22, -.1, .1 - .3 * j)); d = (h - e).normalized()
                    worm("dirtgold", [sh, e], lambda t: .08 - .015 * t, 8, 3); ball("husk", e, .08, 8); worm("husk", [e, h], lambda t: .08 - .045 * t, 8, 3)
                    if blade: slab("8a8a82 metal", h, d, (0, 0, 1), [(-.08, -.05), (.4, -.14), (.9, -.04), (1.15, .0), (.5, .08), (-.08, .05)], .025); ball("husk", h, .06, 6)
                    else: [spike("bone", h, h + d * .22 + V((k * .06, 0, -.05)), .03, 4) for k in (-1, 0, 1)]
