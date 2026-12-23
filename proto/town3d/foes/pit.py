"""The Red Pit: iron, ember and old contracts."""
from foekit import *
NAME = "The Red Pit"


@foe("Caged Fiend", "cruel")
def cagefiend(p):                                                   # a horned fiend whose chest is an iron cage around a burning heart
    lean = p(0, idle2=1.5, windup=-14, slam=14, hurt=-12, exposed=18); y = p(0, windup=.2, slam=-.35, hurt=.15); beat = p(1., idle2=1.12, windup=1.3, slam=.8, exposed=.5); arm = p(0, windup=1, slam=-1, hurt=.3, exposed=-.6)
    with at(T((0, y, 0))):
        for q in (-1, 1):                                                       # goat legs
            k = V((q * .27, -.22, .6)); a = V((q * .22, .0, 1.0)); f = V((q * .3, -.12 + .1 * q * 0, .06)); worm("74403a matte", [a, k, V((q * .28, .1, .35)), f], lambda t: .15 - .08 * t, 10); ball("74403a matte", k, .13, 9); spike("black", f + V((0, -.02, .0)), f + V((0, -.3, -.04)), .08, 5); [spike("black", f + V((s * .05, -.04, 0)), f + V((s * .08, -.28, -.04)), .03, 4) for s in (-1, 1)]
        with at(T((0, 0, 1.0)) @ Ro(lean, "X")):
            loft("3a2828 matte", [((0, 0, -.05), .3, .22), ((0, 0, .15), .34, .24)], 14); tube("iron", [V((math.cos(a) * .35, math.sin(a) * .25, .12)) for a in [tau * i / 16 for i in range(17)]], .035, 5, close=True)
            ball("magma", (0, -.02, .6), (.2 * beat, .17 * beat, .22 * beat), 12); ball("fire", (0, -.12, .62), (.1 * beat, .06, .1 * beat), 9)
            for i in range(11):
                a = tau * i / 11; X, Yy = math.cos(a), math.sin(a); tube("black", [V((X * .3, Yy * .24, .15)), V((X * .45, Yy * .3, .6)), V((X * .34, Yy * .24, 1.0))], .028, 5)
            for z, r in ((.3, .38), (.6, .46), (.9, .38)): tube("iron", [V((math.cos(a) * r, math.sin(a) * r * .65, z)) for a in [tau * i / 18 for i in range(19)]], .03, 5, close=True)
            ball("74403a matte", (0, 0, 1.1), (.38, .25, .12), 12); tube("iron", [(-.3, -.22, .05), (-.1, -.3, .4), (-.35, -.3, .9)], .02, 4)
            for q in (-1, 1):
                sh = V((q * .5, 0, 1.08)); h = V((q * (.78 - .2 * arm * (q < 0)), -.55 - .5 * arm, .55 + .5 * arm + .2 * (q > 0))); e = bend(sh, h, .5, .55, (q, .2, -1)); worm("74403a matte", [sh, e, h], lambda t: .13 - .05 * t, 10); ball("74403a matte", sh, .17, 9); [chunk("black", sh.lerp(e, t) + V((0, -.08, .06)), (.07, .06, .05), 6, .3) for t in (.2, .5, .8)]; [chunk("iron", e.lerp(h, t) + V((0, -.05, .05)), (.06, .05, .04), 6, .3) for t in (.2, .5, .8)]; [spike("black", e + V((0, 0, .08)), e + V((q * .08, .2, .2)), .035, 4)]; [spike("bone", h + V((q * .03 * k, -.02, 0)), h + V((q * .06 * k, -.2, -.1)), .022, 4, (0, 0, -.05)) for k in (-1, 0, 1)]
            [spike("black", V((q * .55, 0, 1.15)), V((q * .7, .0, 1.45)), .05, 5) for q in (-1, 1)]; [spike("bone", V((q * .6, -.05, 1.12 - .0)), V((q * .72, -.15, 1.3)), .03, 4) for q in (-1, 1)]
            hd = V((0, -.08, 1.38)); ball("74403a matte", hd, (.17, .19, .18), 12); loft("74403a matte", [(hd + V((0, -.1, -.04)), .1, .08), (hd + V((0, -.27, -.07)), .08, .06)], 9); [ball("fire", hd + V((q * .08, -.17, .05)), .035, 7) for q in (-1, 1)]
            for q in (-1, 1): worm("bone", [hd + V((q * .1, .0, .12)), hd + V((q * .3, .0, .25)), hd + V((q * .36, -.2, .5)), hd + V((q * .22, -.4, .62))], lambda t: .055 * (1 - t) + .012, 8)
            tube("iron", [hd + V((0, -.12, -.12)), hd + V((0, -.12, -.05)), hd + V((.1, -.2, -.14))], .012, 4)


@foe("Chain Hound", "relentless")
def chainhound(p):                                                  # a starved hellhound with no eyes, a flickering tongue and its own chain
    y = p(0, windup=.3, slam=-.4, hurt=.25); dip = p(0, windup=-.1, slam=.02, hurt=.0, exposed=-.28); tg = p(.35, idle2=.45, windup=.15, slam=1.0, hurt=.1, exposed=.12); heave = p(0, idle2=.02, windup=.1, exposed=-.06)
    with at(T((0, y, dip))):
        loft("3a2828 matte", [((0, .8, .75), .17, .22), ((0, .3, .85), .28, .3), ((0, -.2, .93), .3, .34), ((0, -.5, .92), .2, .26)], 16)
        for i in range(7): tube("bone", [V((.0, .7 - .17 * i, 1.0)), V((-.27 + .03 * i * 0, .7 - .17 * i, .7)), V((-.31, .7 - .17 * i, .55))], .014, 4) if False else tube("bone", [V((-.2, .65 - .15 * i, .85 + heave)), V((-.31 + .01 * i, .65 - .15 * i - .02, .6))], .017, 4, taper=.5)
        for i in range(9): spike("black", (0, .8 - .15 * i, .9 + .22 * (1 - abs(i - 3) / 6) + .04 * (i < 3) * 0), (0, .85 - .15 * i, 1.08 + .1 * (1 - abs(i - 3) / 6)), .035, 4)
        for q, o in ((-1, .55), (1, .55)):                                      # hind
            h = V((q * .26, .72, .6)); k = V((q * .3, .85, .3)); f = V((q * .27, .72, .02)); worm("74403a matte", [h, k, f], lambda t: .15 - .08 * t, 9); ball("74403a matte", h, (.2, .25, .24), 9); ball("74403a matte", f + V((0, -.08, 0)), (.08, .14, .05), 7); [spike("bone", f + V((q * .03 * k2, -.2, .0)), f + V((q * .03 * k2, -.3, -.01)), .018, 4) for k2 in (-1, 1)]
        for q in (-1, 1):                                                       # fore
            s = V((q * .27, -.35, .75)); f = V((q * .27, -.75 - (.3 * tg if q < 0 else 0), .03 + (.3 * tg if q < 0 else 0))); worm("74403a matte", [s, (s + f) / 2 + V((0, .1, .0)), f], lambda t: .16 - .07 * t, 9); ball("74403a matte", f + V((0, -.08, 0)), (.1, .14, .06), 8); [spike("bone", f + V((q * .04 * k2, -.18, .0)), f + V((q * .04 * k2, -.3, -.01)), .02, 4) for k2 in (-1, 1)]
        hd = V((0, -.68, 1.0 + heave))
        with at(T(hd) @ Ro(p(0, windup=10, slam=-14, exposed=24), "X")):
            ball("74403a matte", (0, 0, 0), (.22, .22, .2), 12); loft("74403a matte", [((0, -.1, -.02), .15, .12), ((0, -.35, -.04), .11, .08)], 10); ball("void", (0, -.3, -.06), (.07, .06, .02), 8)
            ball("3a2828 matte", (0, -.08, .1), (.12, .12, .06), 7)                          # a smooth brow where eyes should be
            for q in (-1, 1): slab("3a2828 matte", (q * .13, .05, .12), (q * .3, .2, 1), (0, 1, 0), [(0, -.08), (.28, 0), (.0, .1)], .04)
            lo = V((0, -.2, -.18)); loft("black", [(lo, .1, .06), (lo + V((0, -.2, -.02)), .07, .04)], 8); [spike("bone", V((q * .08, -.32, -.01)), V((q * .08, -.32, -.11)), .015, 4) for q in (-1, -.3, .3, 1)]
            worm("red", [V((0, -.28, -.12)), V((0, -.5 - .4 * tg, -.2)), V((.04 * tg, -.8 - .9 * tg, -.3 - .15 * tg))], lambda t: .04 - .02 * t, 8); worm("red", [V((0, -.3, -.12)), V((0, -.4, -.3 - .1 * tg)), V((0, -.55, -.6 + .1 * tg))], lambda t: .03, 6) if False else None
            tube("iron", [V((math.cos(a) * .2, .05 + math.sin(a) * .2, -.1)) for a in [tau * i / 12 for i in range(13)]], .025, 5, close=True)
        pts = [V((0, -.55, .9)), V((-.1, .0, .95 + heave)), V((-.25, .7, 1.0))]; ch = path([V((-.05, -.8, .85 + heave)), V((-.3, -.8, .55)), V((-.65, -.6, .2)), V((-.9, -.2, .08)), V((-.8, .4, .05)), V((-.85, .8, .06))], 6)
        for i, c in enumerate(ch):                                                  # the leash dragging
            if i % 2 == 0: ball("iron", c, (.07, .09, .05) if i % 4 else (.04, .04, .09), 7)
    ball("black", (-.9, y + .9, .08), (.1, .1, .08), 8)


@foe("Bladed Wheel", "relentless")
def wheel(p):                                                       # an upright wheel of knives and open eyes that rolls through the pit
    x = p(0, windup=.55, slam=-.55, hurt=.3, exposed=.1); spin = p(0, idle2=7, windup=40, slam=-90, hurt=35, exposed=-10); sag = p(0, exposed=-.35); tilt = p(0, windup=-10, slam=8, hurt=-7, exposed=18)
    with at(T((0, x, .95 + sag)) @ Ro(tilt, "X")):
        loft("black", [((-.3, 0, 0), .18, .18), ((-.2, 0, 0), .26, .26), ((.2, 0, 0), .26, .26), ((.3, 0, 0), .18, .18)], 14, (0, 1, 0)); ball("void", (-.32, 0, 0), (.04, .1, .1), 10); ball("red", (-.35, 0, 0), (.02, .035, .035), 7)
        with at(Ro(spin, "X")):
            for z in (-1, 1): tube("iron", [V((z * .17, math.cos(a) * .78, math.sin(a) * .78)) for a in [tau * i / 30 for i in range(31)]], .055, 6, close=True)
            tube("black", [V((0, math.cos(a) * .8, math.sin(a) * .8)) for a in [tau * i / 30 for i in range(31)]], .08, 6, close=True)
            for i in range(10): a = tau * i / 10; d = V((0, math.cos(a), math.sin(a))); tube("black", [d * .2, d * .78], .035, 5)
            for i in range(12): a = tau * (i + .5) / 12; d = V((0, math.cos(a), math.sin(a))); n = V((1, 0, 0)); slab("steel" if i % 2 else "iron", d * .85, d, n, [(0, -.07), (.14, -.1), (.42, -.01), (.5 + .1 * (i % 3), .0), (.3, .06), (.0, .07)], .025); slab("steel", d * .85 + n * .12, d, V((0, -d.z, d.y)), [(0, -.04), (.2, -.03), (.3, 0), (.2, .03), (0, .04)], .02)
            for i in range(5):
                a = tau * (i + .3) / 5; d = V((0, math.cos(a), math.sin(a))); c = d * .78 + V((-.2, 0, 0)); ball("void", c, (.05, .09, .09), 9); ball("red", c + V((-.03, 0, 0)), (.025, .04, .04), 7)
            ball("magma", (-.1, 0, 0), (.1, .2, .2), 10)


@foe("Pit Bailiff", "cruel")
def bailiff(p):                                                     # a tall horned judge in layered torn robes, a great glowing brand in one hand, scales in the other
    lean = p(0, idle2=1, windup=-11, slam=12, hurt=-9, exposed=13); y = p(0, windup=.15, slam=-.3, hurt=.1); tip = p(0, windup=-.1, slam=1.)
    bh = p(V((-.8, -.45, 1.4)), windup=V((-.65, .15, 2.35)), slam=V((-.7, -1.05, .85)), hurt=V((-.7, -.05, 1.35)), exposed=V((-.7, -.35, .8))); sc = p(V((.75, -.5, 1.45)), windup=V((.8, -.2, 1.8)), slam=V((.8, -.7, 1.7)), hurt=V((.75, -.1, 1.3)), exposed=V((.7, -.3, 1.0)))
    with at(T((0, y, 0))):
        for L, (r, n, ln, c0, off) in enumerate(((.26, 12, 1.2, "5a2a2c matte", 0), (.34, 10, .95, "3a2024 matte", .3), (.4, 9, .6, "6a3a30 matte", .1))):
            for i in range(n):
                a = tau * (i + off) / n; d = V((math.cos(a), math.sin(a), 0)); w = tau * r / n * .75; l = ln * (.85 + .3 * R.random()); slab(c0 if (i + L) % 3 else "2a2428 matte", d * r + V((0, 0, 1.28 - .1 * L)), d * .3 + V((0, 0, -1)), V((-d.y, d.x, 0)), [(0, -w), (0, w), (l * .9, w * 1.15), (l * .7, w * .2), (l, -w * .3), (l * .95, -w * 1.1)], .02)
        tube("gold", [V((math.cos(a) * .3, math.sin(a) * .26, 1.26)) for a in [tau * i / 14 for i in range(15)]], .02, 4, close=True)
        for k in range(4): x = -.2 + .13 * k; tube("black", [V((x, -.3, 1.25)), V((x * 1.1, -.33, .75 - .08 * (k % 2)))], .01, 3); ball("blood", V((x * 1.1, -.33, .74 - .08 * (k % 2))), (.04, .015, .04), 6); slab("parchment", V((x * 1.1, -.34, .92 - .07 * (k % 2))), (1, 0, 0), (0, 0, 1), [(-.03, 0), (.03, 0), (.03, .1), (-.03, .1)], .01)
        with at(T((0, 0, 1.25)) @ Ro(lean, "X")):
            loft("5a2a2c matte", [((0, 0, -.1), .26, .19), ((0, 0, .25), .33, .21), ((0, 0, .5), .3, .2)], 12); loft("black", [((0, -.02, .05), .1, .2), ((0, -.02, .5), .09, .21)], 8)
            ch = path([V((-.28, -.12, .5)), V((-.2, -.24, .25)), V((0, -.27, .15)), V((.2, -.24, .25)), V((.28, -.12, .5))], 5); [ball("gold", c, (.025, .025, .015), 5) for c in ch]; ball("blood", V((0, -.28, .08)), (.06, .03, .06), 7); ball("gold", V((0, -.29, .08)), (.03, .02, .03), 5)
            for q in (-1, 1): ball("black", (q * .36, 0, .48), (.15, .15, .1), 9); [spike("iron", (q * .38 + q * .03 * k, 0, .52), (q * (.52 + .02 * k), 0, .78 + .08 * k), .03, 4) for k in (0, 1, 2)]
            hd = V((0, -.03, .78)); ball("pale", hd, (.11, .13, .15), 10); ball("black", hd + V((0, -.1, .08)), (.12, .06, .06), 8); loft("pale", [(hd + V((0, -.1, -.02)), .035, .03), (hd + V((0, -.18, -.06)), .03, .03)], 6); ball("black", hd + V((0, -.12, -.1)), (.06, .05, .03), 6)
            [ball("fire", hd + V((q * .055, -.11, .04)), .024, 6) for q in (-1, 1)]; ball("black", hd + V((0, .02, .15)), (.17, .15, .08), 9); tube("gold", [hd + V((-.14, -.1, .12)), hd + V((0, -.16, .16)), hd + V((.14, -.1, .12))], .015, 4)
            for q in (-1, 1): worm("oldbone", [hd + V((q * .12, 0, .12)), hd + V((q * .3, .05, .2)), hd + V((q * .44, -.1, .44)), hd + V((q * .32, -.25, .64))], lambda t: .06 * (1 - t) + .012, 8); [tube("oldbone", [hd + V((q * (.2 + .06 * k), 0, .14 + .05 * k)), hd + V((q * (.22 + .06 * k), 0, .1 + .05 * k))], .035, 5) for k in range(3)]
            bs = V((-.33, 0, .45)); hb = V(bh) - V((0, 0, 1.25)); e = bend(bs, hb, .6, .62, (-1, .0, -.6)); worm("5a2a2c matte", [bs, e, hb], lambda t: .1 - .04 * t, 9)
            dd = (hb - e).normalized(); loft("3a2024 matte", [(hb - dd * .2, .09, .09), (hb - dd * .05, .14, .14), (hb + dd * .12, .2, .2)], 10); [spike("3a2024 matte", hb + dd * .1 + V((math.cos(a) * .18, 0, math.sin(a) * .18)), hb + dd * .2 + V((math.cos(a) * .22, 0, math.sin(a) * .22 - .08)), .03, 4) for a in (0, 1.6, 3.2, 4.8)]; ball("pale", hb, .05, 6)
            tube("iron", [hb + V((0, .3, -.1 * (1 - tip))), hb + V((0, -1.0, .15 * (1 + tip)))], .03, 5); hh = hb + V((0, -1.1, .15 * (1 + tip)))
            loft("black", [(hh + V((0, .1, 0)), .08, .08), (hh + V((0, -.12, 0)), .15, .15), (hh + V((0, -.3, 0)), .15, .15)], 8, sub=0); ball("ember", hh + V((0, -.32, 0)), (.14, .05, .14), 9); slab("fire", hh + V((0, -.38, 0)), (1, 0, 0), (0, 0, 1), [(-.09, -.09), (.09, -.09), (.09, .09), (-.09, .09)], .02); slab("white", hh + V((0, -.395, 0)), (1, 0, 0), (0, 0, 1), [(-.04, -.07), (.04, -.07), (.0, .07)], .02)
            ss = V((.33, 0, .45)); hs = V(sc) - V((0, 0, 1.25)); e2 = bend(ss, hs, .6, .62, (1, .0, -.6)); worm("5a2a2c matte", [ss, e2, hs], lambda t: .1 - .04 * t, 9)
            dd = (hs - e2).normalized(); loft("3a2024 matte", [(hs - dd * .2, .09, .09), (hs - dd * .05, .14, .14), (hs + dd * .12, .2, .2)], 10); ball("pale", hs, .05, 6)
            tube("gold", [hs + V((0, 0, .0)), hs + V((0, 0, .55))], .016, 4); tube("gold", [hs + V((-.35, 0, .55)), hs + V((.35, 0, .55 - .02 * (lean / 10)))], .02, 5); ball("gold", hs + V((0, 0, .58)), .04, 6)
            for s in (-1, 1):
                c = hs + V((s * .35, 0, .53)); [tube("gold", [c, c + V((o * .15, o2 * .15, -.3))], .007, 3) for o, o2 in ((1, 0), (-1, 0), (0, 1))]; loft("brass", [(c + V((0, 0, -.32)), .17, .17), (c + V((0, 0, -.36)), .12, .12), (c + V((0, 0, -.4)), .03, .03)], 12); ball("ember" if s > 0 else "oldbone", c + V((0, 0, -.31)), (.12, .12, .03), 8)


@foe("Crucible Imps", "hide")
def imps(p):                                                        # three imps on each other's shoulders under one ragged cloak, the top one carrying a crucible of molten metal
    lean = p(0, idle2=1.5, windup=-15, slam=12, hurt=-12, exposed=16); sw = p(0, idle2=.03, windup=.12, slam=-.12, hurt=.14, exposed=.22); tilt = p(0, windup=-14, slam=64, hurt=-12, exposed=10); pour = p(0, slam=1.)
    def imp(z, x, y, s, col, hands):                                # one imp: ribbed body, big head, grin of teeth, glowing eyes, distinct arms
        loft(col, [((x, y, z - .28 * s), .13 * s, .1 * s), ((x, y, z), .2 * s, .13 * s), ((x, y, z + .26 * s), .15 * s, .11 * s)], 10)
        [tube("black", [V((x + q * .05, y - .1 * s, z + .05 + .07 * k)), V((x + q * .19 * s, y - .02, z + .03 + .07 * k))], .01, 3) for q in (-1, 1) for k in range(3)]
        hd = V((x, y - .04, z + .46 * s)); ball(col, hd, (.17 * s, .16 * s, .15 * s), 10); ball("void", hd + V((0, -.12 * s, -.05 * s)), (.11 * s, .05 * s, .06 * s), 8); [spike("bone", hd + V((k * .035 * s, -.15 * s, -.02 * s)), hd + V((k * .035 * s, -.16 * s, -.09 * s)), .014, 4) for k in (-2, -1, 0, 1, 2)]; [spike("bone", hd + V((k * .035 * s, -.15 * s, -.09 * s)), hd + V((k * .035 * s, -.16 * s, -.03 * s)), .012, 4) for k in (-1.5, -.5, .5, 1.5)]
        for q in (-1, 1): ball("black", hd + V((q * .075 * s, -.11 * s, .06 * s)), (.065 * s, .04 * s, .03 * s), 7); ball("fire", hd + V((q * .07 * s, -.125 * s, .045 * s)), .022 * s, 6); worm("bone", [hd + V((q * .1 * s, 0, .1 * s)), hd + V((q * .2 * s, 0, .18 * s)), hd + V((q * .22 * s, -.08, .34 * s))], lambda t: .035 * (1 - t) + .008, 6); slab(col, hd + V((q * .15 * s, .02, .0)), (q * .9, .2, .3), (0, 0, 1), [(0, -.04), (.2, .0), (0, .08)], .02)
        for q, h in zip((-1, 1), hands):
            sh = V((x + q * .2 * s, y, z + .2 * s)); h = V(h); e = bend(sh, h, .3 * s, .32 * s, (q, .3, -1)); worm(col, [sh, e, h], lambda t: .055 - .025 * t, 7); ball(col, h, .035, 6); [spike("black", h, h + (h - e).normalized() * .12 + V((q * .03 * k, 0, -.02)), .012, 4) for k in (-1, 0, 1)]
    with at(T((sw * .3, 0, 0)) @ Ro(lean * .6, "X")):
        for q in (-1, 1): f = V((q * .2, -.05, .05)); worm("74403a matte", [V((q * .14, 0, .6)), V((q * .22, -.1, .35)), V((q * .2, .05, .2)), f], lambda t: .08 - .04 * t, 8); ball("3a2828 matte", f + V((0, -.1, 0)), (.08, .13, .04), 6); [spike("bone", f + V((q * .04 * k, -.18, 0)), f + V((q * .04 * k, -.28, -.01)), .015, 4) for k in (-1, 0, 1)]
        imp(.72, 0, 0, 1.0, "74403a matte", (V((-.45, -.5, .6)), V((.4, -.3, .5))))
        imp(1.28, -.1 + sw * .1, 0, .9, "6a3a34 matte", (V((-.55, -.25, 1.5)), V((.3, -.3, 1.52))))
        imp(1.74, .08 + sw * .2, -.03, .8, "7a4a3a matte", (V((-.22, -.5, 1.9)), V((.28, -.52, 1.9))))
        cp = V((.03, -.55, 1.92))
        with at(T(cp) @ Ro(tilt, "X")):
            loft("iron", [((0, 0, -.14), .07, .07), ((0, 0, -.02), .16, .16), ((0, 0, .1), .2, .2)], 12); tube("black", [V((math.cos(a) * .2, math.sin(a) * .2, .1)) for a in [tau * i / 12 for i in range(13)]], .02, 4, close=True); ball("fire", (0, 0, .09), (.17, .17, .03), 9); ball("ember", (0, 0, .12), (.1, .1, .03), 7)
            [spike("black", V((q * .17, 0, .0)), V((q * .3, 0, -.08)), .02, 4) for q in (-1, 1)]
        if pour: worm("fire", [cp + V((0, -.24, 1.88 * 0 + .0)), cp + V((0, -.55, -.15)), cp + V((0, -.65, -.9)), cp + V((0, -.68, -1.85))], lambda t: .06 - .02 * t, 7); [ball("ember", cp + V((R.uniform(-.1, .1), -.7 + R.uniform(-.1, .2), -1.85 + R.uniform(0, .15))), R.uniform(.02, .04), 5) for _ in range(5)]
        else: [ball("ember", cp + V((R.uniform(-.1, .1), -.7 + R.uniform(-.1, .2), -1.85 + R.uniform(0, .15))), R.uniform(.02, .04), 5) for _ in range(5)]
        rag("cloth_k", (0, .1, .05), (.6, .5), (0, .1, 2.0), (.3, .26), folds=8, tear=.4, seed=5, amp=.16, arc=(.86, 1.62)); rag("2a2630 matte", (0, .1, .1), (.55, .46), (0, .1, 1.7), (.34, .28), folds=11, tear=.55, seed=8, amp=.2, arc=(.05, .5))
        for q in (-1, 1): ball("black", V((q * .2, -.02, 1.92 + .0)), .0, 4)


@foe("Gate-Lord Vorrak", "gate")
def gatelord(p):                                                    # a black stone gatehouse that walks: towers for shoulders, a portcullis that lifts to let the fire out
    lean = p(0, idle2=.8, windup=-6, slam=9, hurt=-7, exposed=12); y = p(0, windup=.2, slam=-.3, hurt=.15); lift = p(0, idle2=.03, windup=.75, slam=.85, hurt=.2, exposed=.05); sag = p(0, exposed=-.12)
    hnd = {-1: p(V((-1.3, -.3, .75)), windup=V((-1.35, .25, 2.2)), slam=V((-1.25, -1.1, .4)), hurt=V((-1.3, -.1, .9)), exposed=V((-1.3, -.2, .3))), 1: p(V((1.3, -.3, .75)), windup=V((1.35, .1, 1.95)), slam=V((1.25, -1.0, .5)), hurt=V((1.3, -.1, .9)), exposed=V((1.3, -.2, .3)))}
    S, S2, ED = "2e2c34 matte", "4a4650 matte", "1c1a20 matte"
    def box(m, c, h0, h1, hz):
        c = V(c); vs = [c + V((sx * h[0], sy * h[1], z * hz)) for z, h in ((-1, h0), (1, h1)) for sx, sy in ((-1, -1), (1, -1), (1, 1), (-1, 1))]
        return obj(m, vs, [[0, 3, 2, 1], [4, 5, 6, 7], [0, 1, 5, 4], [1, 2, 6, 5], [2, 3, 7, 6], [3, 0, 4, 7]], sub=0)
    CUR[0] = CUR[0] @ Sc(.76) @ T((0, y, sag))
    for q in (-1, 1):                                               # short pillar legs
        box(S2, (q * .45, -.02, .07), (.4, .42), (.4, .42), .07); box(S, (q * .45, 0, .38), (.3, .3), (.26, .27), .25); box(S2, (q * .45, 0, .66), (.36, .36), (.36, .36), .05); tube("iron", [V((q * .45 + math.cos(a) * .3, math.sin(a) * .3, .33)) for a in [tau * i / 8 for i in range(9)]], .025, 4, close=True)
    with at(T((0, 0, 0)) @ Ro(lean, "X")):
        box(S, (0, 0, 1.3), (.7, .4), (.64, .38), .72)                                  # the gatehouse
        for r in range(7):
            for c in range(2): [box(S2 if (r + c + sd) % 3 else ED, (sd * (.52 + .09 * c * 0) + .0, -.4, .75 + .22 * r), (.13 + .05 * c * 0, .04), (.13, .04), .09) for sd in (-1, 1)] if False else None
        for q in (-1, 1):
            for r in range(6): [chunk(S2 if (r + k) % 3 else ED, (q * (.5 + .12 * k) + .0, -.39, .8 + .24 * r), (.09, .04, .1), 5, .3) for k in range(2)]
        arch = [(-.42, .6), (.42, .6), (.42, 1.25), (.3, 1.7), (0, 2.02), (-.3, 1.7), (-.42, 1.25)]
        slab("void", (0, -.4, 0), (1, 0, 0), (0, 0, 1), arch, .04); slab("ember", (0, -.42, 0), (1, 0, 0), (0, 0, 1), [(a * .92, (b - 1.3) * .93 + 1.3) for a, b in arch], .03); slab("fire", (0, -.435, 0), (1, 0, 0), (0, 0, 1), [(a * .6, (b - 1.3) * .6 + 1.3) for a, b in arch], .02); slab("white", (0, -.45, 0), (1, 0, 0), (0, 0, 1), [(a * .25, (b - 1.3) * .3 + 1.2) for a, b in arch], .02)
        for k in range(14): a = k / 13.; [box(S2 if k % 2 else S, V((sg * (.48 + .1 * math.sin(pi * (a * .5 + .5)) * 0), -.42, 1.25 + 0)) if False else V((sg * (.49 - .1 * a * (a > 0) * 0), -.41, .6 + a * 1.45 * (1 if a < .6 else 1))) if False else V((sg * (.5 - (.5 * ((a - .45) / .55) ** 1.4 if a > .45 else 0)), -.41, .62 + 1.4 * a)), (.08, .05), (.08, .05), .09) for sg in (-1, 1)]
        zb = .65 + lift * 1.0
        for k in range(5): x = -.33 + .165 * k; tube("black", [V((x, -.46, zb)), V((x, -.46, 1.9 - .15 * abs(k - 2) * 1.2))], .028, 5); spike("iron", V((x, -.46, zb)), V((x, -.46, zb - .12)), .03, 4)
        for z in (zb + .25, zb + .6, zb + .95): z < 1.85 and tube("black", [V((-.4, -.46, z)), V((.4, -.46, z))], .026, 5)
        for q in (-1, 1):                                                              # crenellated towers with burning windows
            box(ED, (q * .98, 0, 1.95), (.38, .44), (.4, .46), .65); box(S2, (q * .98, 0, 2.62), (.46, .5), (.46, .5), .06)
            [box(S, (q * (.98 + .27 * s_), -.34 * 1 + .0, 2.8), (.09, .1), (.09, .1), .08) for s_ in (-1, 0, 1)] ; [box(S, (q * (.98 + .27 * s_), .34, 2.8), (.09, .1), (.09, .1), .08) for s_ in (-1, 0, 1)]
            for r_, zz in enumerate((1.7, 2.2)): slab("black", (q * .98 - .12, -.45, zz), (1, 0, 0), (0, 0, 1), [(0, 0), (.24, 0), (.24, .34), (.12, .42), (0, .34)], .03); slab("ember", (q * .98 - .09, -.47, zz + .03), (1, 0, 0), (0, 0, 1), [(0, 0), (.18, 0), (.18, .3), (.09, .36), (0, .3)], .02); slab("white", (q * .98 - .03, -.48, zz + .08), (1, 0, 0), (0, 0, 1), [(0, 0), (.06, 0), (.06, .15), (0, .15)], .02)
            sh = V((q * 1.12, 0, 1.6)); h = V(hnd[q]) - V((0, 0, 0)); e = bend(sh, h, .8, .8, (q * .4, .5, -1))
            for k in range(6):                                                          # arm of chain-bound blocks
                t = k / 5.; c = (sh.lerp(e, t / .5) if t < .5 else e.lerp(h, (t - .5) / .5)); hs = .22 - .04 * t; box(S if k % 2 else S2, c, (hs, hs), (hs, hs), .15); tube("iron", [c + V((math.cos(a) * hs * 1.25, math.sin(a) * hs * 1.25, -.02)) for a in [tau * i / 8 for i in range(9)]], .02, 4, close=True)
            tube("iron", [sh + V((0, -.05, .1)), e + V((0, -.2, .0)), h + V((0, -.15, .15))], .018, 4)
            slab("black", h + V((-.28, -.22, -.4)), (1, 0, 0), (0, 0, 1), [(0, 0), (.56, 0), (.56, .85), (0, .85)], .12); slab("iron", h + V((-.26, -.29, -.36)), (1, 0, 0), (0, 0, 1), [(0, 0), (.52, 0), (.52, .77), (0, .77)], .03)
            [ball("brass", h + V((-.18 + .18 * a_, -.31, -.28 + .2 * b_)), .03, 5) for a_ in range(3) for b_ in range(4)]; tube("brass", [h + V((-.1 * math.cos(a) + .26, -.32, -.0 + .1 * math.sin(a))) for a in [tau * i / 10 for i in range(11)]], .012, 4)
        hd = V((0, -.1, 2.52)); ball("black", hd, (.24, .25, .2), 10); box("iron", hd + V((0, -.1, -.0)), (.2, .13), (.17, .1), .15); slab("ember", hd + V((-.14, -.24, .0)), (1, 0, 0), (0, 0, 1), [(0, 0), (.28, 0), (.28, .05), (0, .05)], .02); [ball("fire", hd + V((q * .08, -.26, .1)), .03, 6) for q in (-1, 1)]
        for q in (-1, 1): worm("oldbone", [hd + V((q * .16, .0, .05)), hd + V((q * .4, 0, .12)), hd + V((q * .55, -.05, .3)), hd + V((q * .42, -.2, .4))], lambda t: .06 * (1 - t) + .014, 8)
