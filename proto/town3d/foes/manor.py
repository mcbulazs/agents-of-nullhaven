"""The Haunted Manor: the furniture remembers, and it is hungry."""
from foekit import *
NAME = "The Haunted Manor"
MATERIALS.update({k: tuple(v.split()) for k, v in {"lead": "2c2a32 metal", "tarn": "8a7038 metal", "ebony": "2e2220 matte", "mahogany": "6a3326 matte", "slate": "2a2e40 matte", "wall": "4a4048 matte", "plank": "8a7058 matte", "silver": "c8d0d8 metal"}.items()})


def box(m, c, s):                                                   # a plain box: centre and half sizes
    c = V(c); vs = [c + V((a * s[0], b * s[1], d * s[2])) for a in (-1, 1) for b in (-1, 1) for d in (-1, 1)]
    return flat(obj(m, vs, [[0, 1, 3, 2], [4, 6, 7, 5], [0, 4, 5, 1], [2, 3, 7, 6], [0, 2, 6, 4], [1, 5, 7, 3]], sub=0))


@foe("Tolling Elder", "relentless")
def clock(p):                                                       # a grandfather clock on spindly legs, its pendulum an axe
    y = p(0, windup=.2, slam=-.35, hurt=.18, exposed=.05); lean = p(0, windup=-9, slam=12, hurt=-10, exposed=14); sw = p(0, idle2=4, windup=115, slam=-62, hurt=40, exposed=18)
    with at(T((0, y, 0))):
        for q in (-1, 1):
            hp = V((q * .18, 0, .8)); kn = V((q * .3, -.32, .45)); an = V((q * .22, -.1, .12)); tube("brass", [hp, kn], .035, 6, .8); tube("brass", [kn, an], .03, 6, .6); ball("gold", kn, .05, 8); ball("brass", an, .04, 7)
            for k in (-1, 0, 1): spike("brass", an, an + V((k * .06 + q * .02, -.2, -.1)), .022, 4)
            spike("brass", an, an + V((0, .12, -.1)), .022, 4)
        with at(T((0, 0, .8)) @ Ro(lean, "X")):
            box("mahogany", (0, 0, .46), (.31, .2, .46)); box("darkwood", (0, -.02, .04), (.36, .24, .05)); box("mahogany", (0, 0, 1.12), (.25, .17, .22)); box("darkwood", (0, 0, 1.38), (.31, .22, .04))
            slab("mahogany", (0, -.22, 1.4), (1, 0, 0), (0, 0, 1), [(-.3, 0), (.3, 0), (.15, .12), (0, .22), (-.15, .12)], .04); ball("gold", (0, -.22, 1.68), .035, 7)
            [box("darkwood", (q * .3, -.02, 1.12), (.04, .2, .22)) for q in (-1, 1)]
            ball("cloth_w", (0, -.18, 1.12), (.18, .03, .18), 14); tube("gold", [V((math.cos(a) * .19, -.2, 1.12 + math.sin(a) * .19)) for a in [tau * i / 20 for i in range(20)]], .012, 5, close=True)
            for i in range(12): a = tau * i / 12; box("black", (math.sin(a) * .15, -.215, 1.12 + math.cos(a) * .15), (.012, .012, .02 if i % 3 == 0 else .01))
            slab("black", (0, -.215, 1.12), (0, 0, 1), (1, 0, 0), [(0, -.012), (.12, -.006), (.12, .006), (0, .012)], .01); slab("black", (0, -.215, 1.12), (.3, 0, .9), (1, 0, 0), [(0, -.01), (.09, -.005), (.09, .005), (0, .01)], .01)
            for q in (-1, 1): ball("red", (q * .07, -.215, 1.19), .03, 6)
            box("void", (0, -.2, .5), (.17, .01, .34)); [spike("bone", (x, -.215, .83), (x, -.235, .72), .022, 4) for x in (-.12, -.04, .04, .12)]; [spike("bone", (x, -.215, .17), (x, -.235, .28), .022, 4) for x in (-.08, 0, .08)]
            ball("brass", (0, -.1, .45), (.1, .02, .1), 9)
            with at(T((-.38, -.02, .8)) @ Ro(sw, "X")):                # the pendulum is an axe
                tube("brass", [(0, 0, 0), (0, 0, -1.35)], .028, 6); ball("brass", (0, 0, 0), .05, 7)
                slab("steel", (0, 0, -.95), (0, 0, -1), (0, 1, 0), [(0, .03), (.0, -.06), (.12, -.26), (.3, -.44), (.55, -.32), (.62, 0), (.5, .04)], .035); slab("black", (0, 0, -.93), (0, 0, -1), (0, 1, 0), [(0, .05), (0, -.03), (.2, -.03), (.22, .05)], .06); ball("gold", (0, 0, -1.4), .06, 8)


@foe("The Walking Banquet", "cruel")
def banquet(p):                                                     # a long dinner table that walks, set for a feast of knives
    y = p(0, windup=.15, slam=-.35, hurt=.12); lean = p(0, windup=-13, slam=9, hurt=-9, exposed=7); tilt = p(.12, windup=.55, slam=-.5, hurt=.4, exposed=.9); jaw = p(8, windup=-26, slam=14, hurt=-10, exposed=30); snap = p(0, slam=.3, windup=-.15)
    with at(T((0, y + .85, 0)) @ Ro(lean, "X") @ T((0, -.85, 0))):
        box("cloth_w", (0, 0, .9), (.56, 1.06, .035)); rag("cloth_w", (0, 0, .9), (.56, 1.06), (0, 0, .38), (.64, 1.14), 12, .3, .008, .08, 3, sub=1); [ball("blood", (R.uniform(-.4, .4), R.uniform(-.8, .6), .94), (R.uniform(.05, .1), R.uniform(.05, .1), .008), 7) for _ in range(5)]
        for sx in (-1, 1):
            for sy in (-1, 1):
                x, yy = sx * .42, sy * .86; loft("darkwood", [((x, yy, .84), .08, .08), ((x, yy, .62), .045, .045), ((x, yy, .45), .09, .09), ((x, yy, .25), .045, .045), ((x, yy + sy * .02, .08), .07, .07)], 10)
                for k in (-1, 0, 1): spike("bone", (x, yy, .06), (x + sx * .14 + k * .03, yy - .14 * (1 if yy < 0 else .3) + k * .1, .0), .03, 4)
        box("darkwood", (0, -1.03, .74), (.4, .04, .1)); box("void", (0, -1.08, .6), (.34, .05, .06))
        with at(T((0, -1.06, .66)) @ Ro(jaw, "X")):
            box("mahogany", (0, -.12, 0), (.36, .13, .025))
            for x in (-.3, -.2, -.1, 0, .1, .2, .3): spike("silver", (x, -.2, .02), (x, -.28, .2 if int(x * 10) % 2 else .14), .02, 4)
        [spike("silver", (x, -1.07, .8), (x, -1.12, .68), .02, 4) for x in (-.3, -.2, -.1, 0, .1, .2, .3)]
        for q in (-1, 1): ball("red", (q * .16, -1.075, .86), .035, 6)
        for i, (yy, n) in enumerate(((-.55, 3), (0, 3), (.55, 2))):
            tube("brass", [(0, yy, .93), (0, yy, 1.25)], .022, 6); ball("brass", (0, yy, 1.26), .045, 7); tube("brass", [(-.2, yy, 1.4), (-.14, yy, 1.3), (0, yy, 1.27), (.14, yy, 1.3), (.2, yy, 1.4)], .018, 5)
            for x in ((-.2, 0, .2) if n == 3 else (-.1, .1)): tube("wax", [(x, yy, 1.38 if x else 1.5), (x, yy, 1.62 if x else 1.78)], .03, 6); ball("fire", (x, yy, 1.66 if x else 1.84), (.025, .025, .055), 6)
        for i in range(7):
            x = -.42 + .14 * i; yy = -.9 + .25 * i + .1 * (i % 2); ang = tilt * (1 if i % 2 else .6); d = V((.05 * math.sin(i), -math.sin(ang), math.cos(ang))); b = V((x, yy, .93))
            slab("steel", b + d * .12, d, (1, 0, 0), [(0, -.025), (.4, -.03), (.5, 0), (.4, .03), (0, .03)], .012); tube("bone", [b, b + d * .14], .02, 5)
        ball("silver", (-.25, .15, 1.0), (.17, .17, .11), 12); tube("silver", [(-.25, .15, 1.09), (-.25, .15, 1.15)], .02, 5)
        for q in (-1, 1):
            x = q * (.95 - snap); cy = -.35; box("mahogany", (x, cy, .52), (.2, .2, .03)); [box("darkwood", (x + a * .17, cy + b * .17, .26), (.025, .025, .26)) for a in (-1, 1) for b in (-1, 1)]
            [box("darkwood", (x + q * .19, cy + o, .88), (.02, .02, .36)) for o in (-.16, -.05, .06, .16)]; box("mahogany", (x + q * .19, cy, 1.2), (.03, .2, .05)); spike("bone", (x - q * .12, cy - .2, .56), (x - q * .12, cy - .38, .62), .02, 4)


@foe("Lady of the Frame", "hide")
def lady(p):                                                        # a portrait with a pale woman leaning far out of it
    y = p(0, windup=.12, slam=-.2, hurt=.1); sh = V({"windup": (0, -.02, 1.75), "slam": (0, -.72, 1.0), "hurt": (0, .0, 1.55), "exposed": (0, -.5, .8)}.get(p.fr, (0, -.35, 1.35)))
    hand = {"windup": (.5, -.05, 2.15), "slam": (.22, -1.55, .12), "hurt": (.42, -.4, 1.7), "exposed": (.35, -.95, .1)}.get(p.fr, (.32, -.85, .22)); hd = sh + V((0, -.2, .32)); G = "tarn"
    with at(T((0, y, 0))):
        with at(Ro(3, "Y")):
            box("cloth_k", (0, .03, 1.02), (.54, .02, .88)); [box(G, (q * .62, 0, 1.0), (.09, .07, .97)) for q in (-1, 1)]; [box(G, (0, 0, z), (.62, .07, .09)) for z in (.1, 1.9)]
            slab(G, (0, -.02, 1.96), (1, 0, 0), (0, 0, 1), [(-.5, 0), (.5, 0), (.4, .14), (.2, .12), (.1, .3), (0, .4), (-.1, .3), (-.2, .12), (-.4, .14)], .1)
            for sx in (-1, 1):
                for z in (.1, 1.9): ball(G, (sx * .64, -.03, z), .09, 8)
                tube(G, [(sx * .4, -.05, .08), (sx * .45, -.1, -.0)], .05, 6); [spike("bone", (sx * .42, -.1, .02), (sx * .42 + k * .05, -.26, 0), .025, 4) for k in (-1, 0, 1)]
            for pts in (((-.5, -.075, 1.8), (-.3, -.075, 1.5), (-.35, -.075, 1.2)), ((.55, -.075, 1.95), (.4, -.075, 1.6), (.5, -.075, 1.4), (.3, -.075, 1.1)), ((-.62, -.075, .5), (-.4, -.075, .3), (-.2, -.075, .35))): tube("void", pts, .014, 4)
            tube("void", [(-.35, -.0, .9), (-.1, 0, 1.0), (.3, 0, .85), (.5, 0, 1.1)], .02, 4); tube("void", [(.1, -.03, 1.88), (.0, -.04, 1.7), (.15, -.04, 1.6)], .02, 4)
        B = V((0, .02, .85)); loft("5a2a3a matte", [(B, .2, .12), (B.lerp(sh, .4), .24, .13), (sh + V((0, 0, -.1)), .2, .11), (sh + V((0, -.02, .08)), .17, .1)], 14)
        rag("5a2a3a matte", (0, -.08, .95), (.3, .14), (0, -.45, .06), (.6, .5), 11, .4, .008, .15, 4, (.5, 1.0)); rag("3a2430 matte", (0, -.08, .8), (.25, .12), (0, -.3, .05), (.42, .34), 8, .35, .008, .12, 5, (.55, .95))
        loft("a8a292 matte", [(sh + V((0, 0, .06)), .05, .05), (sh + V((0, -.08, .22)), .04, .04), (hd + V((0, 0, -.06)), .045, .045)], 8); ball("a8a292 matte", hd, (.1, .12, .14), 12)
        for q in (-1, 1): ball("void", hd + V((q * .04, -.1, .02)), (.03, .02, .035), 6); ball("5a8a86 glow", hd + V((q * .04, -.112, .02)), .012, 5)
        ball("void", hd + V((0, -.105, -.07)), (.03, .02, .045), 7)
        tufts("furblack", lambda: (hd + V((R.uniform(-.1, .1), R.uniform(-.05, .1), R.uniform(0, .12))), V((R.uniform(-.2, .2), .2, -1))), (0, .1, -1), 1.0 if p.fr != "windup" else .8, .014, 55, .25)
        for q in (-1, 1):
            s = sh + V((q * .2, 0, -.02)); h = V(hand); h.x *= q; e = s.lerp(h, .5) + V((q * .28, .05, -.12)); worm("a8a292 matte", [s, e, h], lambda t: .034 - .016 * t, 8, 6); ball("a8a292 matte", e, .038, 6)
            d = (h - e).normalized()
            for k in range(5): spike("a8a292 matte", h, h + d * .34 + V((q * (k - 2) * .06, 0, -.05)), .013, 4, (0, 0, -.06))


@foe("Maw Grand", "cruel")
def piano(p):                                                       # a grand piano that bites with its keyboard
    y = p(0, windup=.18, slam=-.4, hurt=.15); jaw = p(-8, windup=-42, slam=14, hurt=-18, exposed=-30, idle2=-11); lid = p(52, windup=70, slam=30, hurt=64, exposed=18); wh = p(0, idle2=.08, windup=.35, slam=-.5, hurt=.2)
    with at(T((0, y - .1, 0))):
        slab("ebony", (0, 0, .78), (1, 0, 0), (0, 1, 0), [(-.45, -.55), (.45, -.55), (.46, -.1), (.45, .3), (.42, .55), (.34, .8), (.18, 1.0), (-.05, 1.1), (-.25, 1.04), (-.35, .8), (-.4, .55), (-.45, .1)], .5)
        box("ebony", (0, -.6, .6), (.46, .1, .12)); box("darkwood", (0, -.8, .72), (.4, .24, .03)); box("lead", (0, -.74, .76), (.38, .2, .01))
        for i in range(12): x = -.33 + .06 * i; box("bone", (x, -.88, .78), (.026, .17, .03)); i % 7 in (0, 2, 4, 5) or box("black", (x + .03, -.84, .83), (.015, .1, .03)); spike("bone", (x, -1.02, .8), (x, -1.1 - .03 * (i % 3), .9 + .06 * (i % 2)), .03, 4)
        with at(T((0, -.52, .92)) @ Ro(jaw, "X")):
            box("ebony", (0, -.2, 0), (.44, .24, .03)); [spike("bone", (x, -.42, -.02), (x, -.42, -.18 - .04 * (int(x * 10) % 2)), .03, 4) for x in [-.4 + .08 * i for i in range(11)]]; box("brass", (0, .02, .0), (.44, .02, .04))
            for q in (-1, 1): ball("red", (q * .22, -.3, .06), .04, 7)
        for i in range(7): x = -.36 + .12 * i; tube("brass", [(x, .25, 1.02), (x + .1 * math.sin(i), .0 - .2 * wh, 1.35), (x - .15, -.4 - .5 * wh, 1.55 + .1 * (i % 2) - .5 * wh), (x * 1.3, -.85 - .6 * wh, 1.35 - .6 * wh)], .012, 4)
        for i in range(9): x = -.34 + .085 * i; box("darkwood", (x, .1, 1.1), (.015, .025, .1)); ball("cloth_w", (x, .1, 1.21), .025, 5)
        with at(T((-.45, .1, 1.0)) @ Ro(lid, "Y")):
            slab("ebony", (0, 0, 0), (-1, 0, 0.0001), (0, 1, 0), [(0, -.1), (0, .95), (.45, 1.0), (.95, .8), (1.05, .3), (.9, -.12)], .045)
        for x, yy, lx in ((-.38, -.4, -1), (.38, -.4, 1), (0, .85, 0)):
            c = V((x, yy, .55)); loft("ebony", [(c, .12, .12), (c + V((lx * .04, 0, -.1)), .06, .06), (c + V((lx * .06, 0, -.2)), .1, .1), (c + V((lx * .08, 0, -.35)), .05, .05), (c + V((lx * .1, 0, -.5)), .08, .08)], 10); ball("brass", c + V((lx * .06, 0, -.2)), .06, 7); ball("ebony", c + V((lx * .12, 0, -.5)), (.09, .09, .06), 8)
            for k in (-1, 0, 1, 2): f = V((x + lx * .12, yy, .05)); spike("bone", f, f + V((lx * .1 + (k - .5) * .06, -.24 + .04 * abs(k), -.04)), .035, 4, (0, 0, .04))
        tube("brass", [(0, -.5, .45), (0, -.55, .3)], .02, 5); box("brass", (0, -.58, .27), (.1, .04, .02))


@foe("The Candle Spider", "hide")
def spider(p):                                                      # a chandelier that crept off its chain
    y = p(0, windup=.15, slam=-.3, hurt=.2); z = p(0, idle2=.03, windup=.12, slam=-.15, hurt=.05, exposed=-.35)
    fy, fz = {"windup": (.25, 1.15), "slam": (-.75, -.05), "hurt": (.1, .5), "exposed": (-.1, 0)}.get(p.fr, (0, 0))
    with at(T((0, y, z))):
        ball("lead", (0, 0, 1.0), (.3, .3, .33), 8)
        for i in range(22): th = R.uniform(0, tau); ph = R.uniform(.1, 2.9); chunk("darkstone" if i % 2 else "black", (math.cos(th) * math.sin(ph) * .3, math.sin(th) * math.sin(ph) * .3, 1.0 + math.cos(ph) * .33), (.13, .13, .07), 6, .3)
        ball("lead", (0, .25, .96), (.25, .35, .24), 8); [chunk("darkstone" if i % 2 else "black", (R.uniform(-.2, .2), .2 + .06 * i, 1.12 - .02 * i), (.14, .1, .08), 6, .3) for i in range(5)]
        for q in (-1, 1): ball("red", (q * .1, -.27, 1.1), .035, 6); ball("red", (q * .17, -.23, 1.02), .03, 6); spike("black", (q * .06, -.28, .9), (q * .1, -.42, .72), .035, 5, (0, -.05, 0))
        tube("lead", [V((math.cos(a) * .56, math.sin(a) * .56, 1.4)) for a in [tau * i / 24 for i in range(24)]], .04, 6, close=True); tube("lead", [V((math.cos(a) * .3, math.sin(a) * .3, 1.78)) for a in [tau * i / 16 for i in range(16)]], .03, 6, close=True)
        for i in range(4): a = tau * (i + .5) / 4; tube("lead", [(math.cos(a) * .56, math.sin(a) * .56, 1.4), (math.cos(a) * .6, math.sin(a) * .6, 1.6), (math.cos(a) * .4, math.sin(a) * .4, 1.74), (math.cos(a) * .3, math.sin(a) * .3, 1.78)], .025, 5)
        tube("lead", [(0, 0, 1.78), (0, 0, 1.3)], .025, 5); tube("grip", [(0, 0, 1.78), (0, .1, 2.1), (.1, .2, 2.4)], .035, 6); spike("grip", (.1, .2, 2.4), (.2, .3, 2.55), .035, 4)
        for i in range(8):
            a = tau * i / 8 + .2; c = V((math.cos(a) * .56, math.sin(a) * .56, 1.42)); tube("wax", [c, c + V((0, 0, .2 + .03 * (i % 3))), ], .03, 6); ball("fire", c + V((0, 0, .25 + .03 * (i % 3))), (.028, .028, .06), 6)
            spike("wax", c + V((0, 0, .15)), c + V((math.cos(a) * .03, math.sin(a) * .03, -.3 - .1 * (i % 3))), .03, 5)
        for i in range(5): a = tau * i / 5; c = V((math.cos(a) * .3, math.sin(a) * .3, 1.8)); tube("wax", [c, c + V((0, 0, .17))], .028, 6); ball("fire", c + V((0, 0, .22)), (.025, .025, .055), 6); spike("wax", c + V((0, 0, .1)), c + V((0, 0, -.22)), .028, 5)
        for i in range(8):
            a = tau * (i + .5) / 8; d = V((math.cos(a), math.sin(a), 0)); front = d.y < -.3; hp = d * .56 + V((0, 0, 1.38)); kn = d * 1.05 + V((0, 0, 1.75)); ft = d * (1.4 + .05 * (i % 2))
            if front: ft = ft + V((0, fy, fz)); kn = kn + V((0, fy * .4, fz * .5))
            md = kn.lerp(ft, .55) + V((d.x * .12, d.y * .12, .12)); worm("lead", [hp, kn, md, ft], lambda t: .075 - .045 * t, 7, 5)
            for t in (.2, .38, .56, .75): c = path([hp, kn, md, ft], 4)[int(t * 12)]; spike("lead", c, c + d * .12 + V((0, 0, .1)), .028, 4)
            tube("lead", [kn + d * .05 + V((0, 0, .05)), kn + d * .16 + V((0, 0, .18)), kn + d * .1 + V((0, 0, .26)), kn + d * .04 + V((0, 0, .2))], .02, 4); ball("brass", kn, .075, 8); spike("brass", ft, ft + d * .06 + V((0, 0, -.06)), .035, 4)
        for i in range(12): a = tau * i / 12 + .1; c = V((math.cos(a) * .56, math.sin(a) * .56, 1.38)); crystal("ice_g", c, c + V((0, 0, -.15 - .08 * (i % 3))), .035, 4)


@foe("The Crouching House", "gate")
def house(p):                                                       # the manor itself, crouching on its beams, door for a mouth
    y = p(0, windup=.25, slam=-.3, hurt=.2, exposed=.05); lean = p(0, windup=-6, slam=7, hurt=-7, exposed=9); jaw = p(14, windup=-4, slam=32, hurt=0, exposed=36); fy = p(0, windup=.15, slam=-.35, hurt=.1, exposed=0); lit = p("ember", exposed="red", hurt="red")
    with at(T((0, y, 0))):
        for sx in (-1, 1):
            for sy in (-1, 1):
                f = fy if sy < 0 else 0; hp = V((sx * .6, sy * .5, 1.05)); kn = V((sx * 1.2, sy * .85 + f * .4, 1.3)); ft = V((sx * 1.45, sy * 1.0 + f, .0))
                for k, (ox, oy) in enumerate(((.0, .0), (.08, -.06), (-.07, .07))): o = V((ox, oy, 0)); tube("darkwood" if k else "wood", [hp + o, kn + o * 1.6 + V((0, 0, .05 * k)), ft + o * .5], .055, 6, .8)
                for t in (.3, .6): c = V(path([hp, kn, ft], 6)[int(t * 12)]); tube("rust", [c + V((.12 * math.cos(a), .12 * math.sin(a), 0)) for a in [tau * i / 10 for i in range(10)]], .02, 4, close=True)
                for k in (-1, 0, 1): slab("plank", ft + V((0, 0, .02)), (sx * .3, -.9 + k * .15, 0), (0, 0, 1), [(0, -.04), (.35, -.02 * k - .02), (.32, .02), (0, .05)], .05)
        with at(T((0, 0, 1.0)) @ Ro(lean, "X") @ Ro(3, "Y")):
            box("wall", (0, 0, .5), (.8, .72, .5)); box("darkwood", (0, 0, .02), (.84, .76, .04))
            for q in (-1, 1): [box("darkwood", (q * .81, yy, .5), (.035, .035, .5)) for yy in (-.7, 0, .7)]; [box("darkwood", (q * .81, 0, zz), (.035, .72, .03)) for zz in (.03, .5, .97)]
            for x in (-.78, -.4, .4, .78): box("darkwood", (x, -.73, .5), (.035, .03, .5))
            [box("darkwood", (0, -.73, zz), (.8, .03, .03)) for zz in (.03, .5, .97)]; [tube("darkwood", [(sx * .79, -.74, .05), (sx * .45, -.74, .5)], .03, 4) for sx in (-1, 1)]
            [tube("darkwood", [(-.82, a, .05), (-.82, a + .55, .5)], .03, 4) for a in (-.7, 0)]; [tube("darkwood", [(-.82, a + .55, .5), (-.82, a + .0, .95)], .03, 4) for a in (-.7, 0)]
            vs = [(-.95, -.84, 1.0), (-.95, .84, 1.0), (.95, .84, 1.0), (.95, -.84, 1.0), (0, -.84, 1.78), (0, .84, 1.78)]; flat(obj("slate", vs, [[0, 4, 5, 1], [3, 2, 5, 4], [0, 3, 4], [1, 5, 2], [0, 1, 2, 3]], sub=0))
            dv = V((.95, 0, .78)); dv.normalize()
            for k in range(6):
                for j in range(8): s = .16 + k * .2; (j + 2 * k) % 7 == 3 or R.random() < .22 or slab("2c3248 matte" if (j + k) % 3 else "4a5470 matte", V((-.95, -.74 + j * .21, 1.0)) + dv * (s + .05) + V((-dv.z, 0, dv.x)) * -.02, -dv, (0, 1, 0), [(0, -.12), (.23, -.11), (.25, 0), (.23, .11), (0, .12)], .03)
            for i in range(5): tube("darkwood", [(-.9, -.8 + .4 * i, 1.0), (-.5, -.8 + .4 * i, 1.4)], .025, 4) if False else tube("darkwood", [V((-.93, -.7 + .35 * i, 1.0)) + dv * .02, V((-.93, -.7 + .35 * i, 1.0)) + dv * 1.15], .03, 4)
            box("stone", (.45, .25, 1.75), (.12, .12, .4)); box("darkstone", (.45, .25, 2.17), (.16, .16, .03))
            box("void", (0, -.73, .42), (.27, .03, .38)); ball("void", (0, -.73, .8), (.27, .03, .12), 10)
            [spike("bone", (x, -.76, .83), (x, -.8, .6), .03, 4) for x in (-.2, -.1, 0, .1, .2)]; [spike("bone", (x, -.76, .08), (x, -.8, .3), .03, 4) for x in (-.22, -.11, 0, .11, .22)]
            with at(T((0, -.74, .06)) @ Ro(jaw, "X")):
                box("plank", (0, -.28, 0), (.36, .28, .035)); [spike("bone", (x, -.5, .03), (x, -.52, .22), .03, 4) for x in (-.28, -.14, 0, .14, .28)]; [box("darkwood", (0, -.1 - .1 * k, -.04), (.34 - .02 * k, .03, .02)) for k in range(3)]
            for q in (-1, 1):
                box("lead", (q * .38, -.74, 1.3), (.15, .03, .18)); box(lit, (q * .38, -.76, 1.3), (.12, .02, .15)); box("lead", (q * .38, -.775, 1.3), (.012, .01, .15)); box("lead", (q * .38, -.775, 1.3), (.12, .01, .012))
                slab("darkwood", (q * .38 - q * .2, -.78, 1.52), (q, 0, -.25), (0, 0, 1), [(0, -.03), (.4, -.12), (.4, -.0), (0, .06)], .04); box("darkwood", (q * .38 + q * .21, -.78, 1.3 - (.06 if q < 0 else 0)), (.06, .015, .17)) if q > 0 else box("darkwood", (q * .38 + q * .19, -.8, 1.22), (.05, .015, .16))
            for yy, zz in ((-.3, .72), (.3, .72), (-.3, .25), (.3, .25)):
                box("lead", (-.81, yy, zz), (.02, .13, .17)); box(lit, (-.83, yy, zz), (.02, .1, .14)); box("lead", (-.84, yy, zz), (.01, .01, .17)); box("darkwood", (-.86, yy - .16, zz), (.015, .04, .17)); (yy > 0 and zz > .5) or box("darkwood", (-.86, yy + .16, zz), (.015, .04, .17))
            for vx, vy in ((-.84, -.45), (-.84, .55), (-.4, -.75)):
                pts = [(vx, vy, 0), (vx - .02 * (vx < -.8), vy + .05, .35), (vx - .02 * (vx < -.8), vy - .05, .65), (vx - .02 * (vx < -.8), vy + .03, .98)]; tube("darkbark", pts, .02, 4)
                for k, t in enumerate(path(pts, 3)[1:]): chunk("leaf", V(t) + V((-.03 * (vx < -.8), (0 if vx < -.8 else 0), 0)), (.07, .05, .05), 5, .4)
            tufts("leaf", lambda: (here((-.86, R.uniform(-.7, .7), 1.0)), turn((0, 0, -1))), (0, 0, -1), .4, .016, 14, .1)
