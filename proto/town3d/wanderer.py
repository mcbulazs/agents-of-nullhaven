"""python wanderer.py OUT PIXELS_HIGH SAMPLES POSE [face]: a hooded adventurer with a bare face, loose hair and simulated cloth.
POSE: idle, back, cast, or anim0 to anim7 (the attack, frame by frame). `face` renders the head only."""
import os, sys
from figure import *
out, high, samples, pose = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]), sys.argv[4]; close = "face" in sys.argv
# A pose is only numbers, so two poses can be blended into the frames between them.
POSES = {
    "idle": dict(hip=(0, .01, .925), feet=((-.13, .07, .09), (.12, -.09, .09)), yaw=(.5, -.12), lean=2, turn=4, head=(-3, -8), hands=((-.33, -.25, 1.17), (.262, -.075, .885)), staff=(0, 0, 1), grip=1.17, pole=(.6, .55, -.7), up=.0, wind=(.4, 1.2, 0), hairw=.02, curl=.34, glow=0),
    "back": dict(hip=(0, .10, .875), feet=((-.14, .22, .09), (.12, -.14, .09)), yaw=(.55, -.10), lean=-7, turn=-16, head=(3, 10), hands=((-.31, .03, 1.27), (.20, -.38, 1.20)), staff=(-.06, .42, .90), grip=1.0, pole=(.5, .5, -.65), up=.0, wind=(.4, -1.5, 0), hairw=-.01, curl=.2, glow=3),
    "cast": dict(hip=(0, .02, .84), feet=((-.14, .40, .10), (.12, -.40, .09)), yaw=(.55, -.08), lean=15, turn=22, head=(6, -24), hands=((-.10, -.56, 1.27), (.40, .30, 1.20)), staff=(0, -.80, .55), grip=.95, pole=(.3, .5, -.6), up=1., wind=(-1.5, 13, 3.5), hairw=.16, curl=.16, glow=9)}
ATTACK = [("idle", "idle", 0, {}), ("idle", "back", .55, {}), ("back", "back", 0, {}), ("back", "cast", .55, dict(step=.06, wind=(-1, 9, 2))), ("cast", "cast", 0, dict(glow=16)), ("cast", "cast", 0, dict(wind=(-1, 8, 1.2), hairw=.09)), ("cast", "idle", .5, dict(wind=(0, 4, 0), step=.03)), ("cast", "idle", .85, dict(wind=(.3, -.5, 0)))]
def blend(a, b, t): return tuple(blend(x, y, t) for x, y in zip(a, b)) if isinstance(a, tuple) else a + (b - a) * t
def frame(a, b, t, more): p = {k: blend(POSES[a][k], POSES[b][k], t) for k in POSES[a]}; p["step"] = 0; p.update(more); return p
anim = pose.startswith("anim"); P = frame(*ATTACK[int(pose[4:])]) if anim else frame(pose, pose, 0, {})
LOOK = os.environ.get("LOOK", "hood cloak staff").split()              # parts it wears: hood, cloak, beard, staff or sword
hip0 = V((0, 0, .95)); HIP = V(P["hip"])
UP = Matrix.Translation(HIP) @ Matrix.Rotation(math.radians(P["turn"]), 4, "Z") @ Matrix.Rotation(math.radians(P["lean"]), 4, "X") @ Matrix.Translation(-hip0)
LOW = Matrix.Translation(HIP - hip0); I4 = Matrix.Identity(4)

# --- legs and boots ---------------------------------------------------------------------------------------------------
for s, (foot, yaw) in zip((-1, 1), zip(P["feet"], P["yaw"])):
    foot = V(foot) + V((0, 0, P["step"] if s > 0 else 0)); hip = HIP + V((s * .085, 0, -.02)); knee = bend(hip, foot, .43, .42, (s * .15, -1, 0)); side = V((1, 0, 0)); wr = lambda t, i: 1 + .035 * math.sin(26 * i + 2 * math.sin(t) + 1) * (.4 + .6 * abs(math.sin(t)))
    loft("brown", along(hip, knee, (-.05, .085, .095), (.2, .085, .095), (.5, .074, .08), (.8, .062, .068), (1, .056, .062)) + along(knee, foot, (.15, .056, .062), (.3, .058, .064)), 20, side, mod=wr)
    solid(loft("void", along(hip, knee, (-.1, .085, .095), (.5, .08, .085), (1, .064, .07)) + along(knee, foot, (.3, .066, .072), (.9, .055, .06)), 16, side, sub=0))
    loft("leather", along(knee, foot, (.24, .066, .072), (.3, .062, .069), (.5, .057, .066), (.7, .047, .055), (.88, .042, .05), (1.02, .046, .056)), 20, side, mod=lambda t, i: 1 + .03 * math.sin(30 * i + 3 * math.cos(t)) * i, thick=.004)
    loft("leather", along(knee, foot, (.20, .074, .08), (.24, .079, .086), (.33, .076, .083), (.36, .068, .075)), 20, side, thick=.004)          # the folded cuff
    for q in (.55, .82): k = .054 if q < .7 else .046; loft("grip", along(knee, foot, (q, k + .005, k + .014), (q + .045, k + .003, k + .012)), 18, side, thick=.004); ball("brass", knee.lerp(foot, q + .02) + V((s * (k + .008), -.02, 0)), .009, 8)
    f = V((s * abs(math.sin(yaw)), -math.cos(yaw), 0)); w = V((-f.y, f.x, 0)); lift = .035 * P["up"] if s < 0 else 0
    g = lambda y, z: V((foot.x, foot.y, foot.z - .09)) + f * y + V((0, 0, z + (lift if y < .06 else lift * max(0, 1 - (y - .06) / .06))))
    loft("leather", [(g(-.078, .045), .026, .03), (g(-.06, .05), .038, .045), (g(-.01, .062), .042, .058), (g(.06, .046), .044, .042), (g(.12, .034), .045, .031), (g(.165, .028), .035, .024), (g(.188, .025), .014, .012)], 18, w)
    loft("grip", [(g(-.08, .01), .026, .01), (g(-.05, .008), .042, .01), (g(.05, .008), .048, .01), (g(.13, .008), .049, .01), (g(.19, .009), .02, .009)], 12, w)

# --- body ---------------------------------------------------------------------------------------------------------------
CUR[0] = UP
solid(loft("void", [((0, 0, .86), .15, .12), ((0, 0, 1.0), .145, .115), ((0, 0, 1.15), .13, .1), ((0, 0, 1.32), .165, .12), ((0, .01, 1.42), .165, .1), ((0, .02, 1.5), .07, .07)], 20, sub=0))
wr = lambda t, i: 1 + .02 * math.sin(9 * i + 3 * t) + .015 * math.sin(7 * t + 4 * i)
loft("cream", [((0, 0, .95), .142, .112), ((0, 0, 1.08), .122, .095), ((0, -.005, 1.2), .14, .108), ((0, -.01, 1.3), .158, .122), ((0, 0, 1.39), .158, .1), ((0, .008, 1.44), .12, .08), ((0, .012, 1.485), .062, .062)], 28, mod=wr)
loft("leather", [((0, 0, .985), .152, .122), ((0, 0, 1.07), .132, .106), ((0, -.004, 1.15), .136, .11), ((0, -.01, 1.24), .155, .124), ((0, -.012, 1.31), .163, .128)], 32, thick=.005, mod=lambda t, i: 1 + .008 * math.sin(14 * i + 2 * t))   # a laced jerkin
for i in range(6):
    z = 1.075 + i * .042; y = -.118 - .022 * min(1, i / 4); tube("cream", [(-.022, y, z), (0, y - .006, z + .012), (.022, y, z + .024)], .0035, 6); tube("cream", [(.022, y, z), (0, y - .007, z + .012), (-.022, y, z + .024)], .0035, 6)
    for s in (-1, 1): ball("brass", (s * .024, y + .001, z), .005, 8)
for z, a in ((1.03, .151), (1.045, .15)): loft("grip", [((0, 0, z - .02), a, .122), ((0, 0, z + .012), a - .003, .119)], 32, thick=.006)
tube("brass", [(-.026, -.134, 1.012), (.026, -.134, 1.012), (.026, -.132, 1.058), (-.026, -.132, 1.058)], .0055, 6, close=True)
tube("grip", [V((-.155 + .3 * t, -.112 - .034 * math.sin(pi * t), 1.0 + .40 * t)) for t in [i / 12 for i in range(13)]], .013, 8)                # strap across the chest
for x, y, w, h in ((-.155, -.06, .036, .05), (-.158, .03, .04, .06), (.15, -.075, .034, .045)):
    loft("leather", [((x, y, 1.0), w, .024), ((x * 1.05, y * 1.04, 1.0 - h * .5), w * 1.12, .032), ((x * 1.05, y * 1.04, 1.0 - h * 1.3), w, .028)], 14, (.3 * (1 if x > 0 else -1), 1, 0)); loft("grip", [((x * 1.06, y * 1.05, 1.012), w * 1.08, .03), ((x * 1.09, y * 1.08, .985), w * 1.1, .036), ((x * 1.09, y * 1.08, .965), w * .8, .034)], 14, (.3 * (1 if x > 0 else -1), 1, 0)); ball("brass", (x * 1.27, y * 1.1, .968), .007, 8)

# --- arms, hands, staff ------------------------------------------------------------------------------------------------
S0, SD = V(P["hands"][0]), V(P["staff"]).normalized()
def finger(p, d, curl, l, r, ax):                                   # three joints, bending around ax
    pts = [p]; q = V(d)
    for k in (.42, .32, .26): q = Matrix.Rotation(curl, 3, ax) @ q; pts.append(pts[-1] + q * l * k)
    tube("skin", [pts[0], pts[0].lerp(pts[1], .6), pts[1], pts[1].lerp(pts[2], .6), pts[2], pts[3]], r, 8, .72); ball("skin", pts[3], r * .74, 8)
for s, hd in zip((-1, 1), P["hands"]):
    sh = UP @ V((s * .165, .008, 1.4)); hand = V(hd); el = bend(sh, hand, .28, .255, (s * .6, .55, -.7) if s < 0 else P["pole"]); CUR[0] = I4; side = V((0, 0, 1)) if abs((hand - el).normalized().z) < .8 else V((0, 1, 0)); d = (hand - el).normalized()
    cr = lambda t, i: 1 + .07 * math.sin(20 * i + 2.5 * math.sin(t + s)) * (.25 + .75 * i) + .03 * math.sin(3 * t + 9 * i)
    solid(loft("void", along(sh, el, (0, .06, .06), (1, .055, .055)) + along(el, hand, (.5, .045, .045)), 12, side, sub=0))
    loft("cream", along(sh, el, (-.16, .05, .05), (0, .066, .07), (.3, .064, .066), (.6, .058, .06), (.85, .055, .058), (1, .054, .056)) + along(el, hand, (.15, .054, .056), (.3, .056, .058), (.42, .048, .05)), 24, side, mod=cr)
    loft("leather", along(el, hand, (.36, .049, .05), (.4, .047, .048), (.7, .038, .039), (.88, .031, .033)), 20, side, thick=.004)
    for q in (.46, .62, .78): k = .049 - (q - .4) * .036; loft("grip", along(el, hand, (q, k, k + .001), (q + .04, k - .001, k)), 18, side, thick=.003)
    loft("skin", along(el, hand, (.8, .026, .026), (.95, .023, .026), (1.02, .026, .03)), 14, side)
    if s < 0:                                                       # closed around the staff
        c = S0 + SD * ((hand - S0).dot(SD)); X = (el - c); X = (X - SD * X.dot(SD)).normalized(); Y = SD.cross(X); c = c + X * 0
        loft("skin", [(hand - d * .01, .026, .022), (hand + X * .022 + d * .012, .042, .018), (c + X * .026, .042, .013)], 14, SD)
        for k in range(4): z = SD * (.034 - k * .0225); r0 = .0265; tube("skin", [c + z + X * r0 * math.cos(a) + Y * r0 * math.sin(a) for a in [.35 + i * .43 for i in range(10)]], .0105, 8, .82)
        tube("skin", [c + X * .03 + SD * .03, c + Y * -.028 + SD * .052 + X * .012, c + Y * -.026 + SD * .06 - X * .014], .0115, 8, .8)
        a, b = S0 - SD * P["grip"], S0 + SD * (1.68 - P["grip"]); L = (b - a).length; st = lambda t: a + (b - a) * t + V((noise.noise(V((t * 5, 1, 1))), noise.noise(V((t * 5, 5, 1))), 0)) * .02 * math.sin(pi * t)
        if "sword" in LOOK:                                         # point on the ground, hand on the grip
            loft("blade", [(S0 - SD * z, w, t) for z, w, t in ((.10, .031, .0055), (.6, .028, .0055), (.95, .021, .005), (1.15, .002, .001))], 4, X, sub=0); tube("brass", [S0 - SD * .09 + X * q for q in (-.12, -.06, 0, .06, .12)], .012, 8); tube("grip", [S0 - SD * .08, S0 + SD * .10], .0155, 10); ball("brass", S0 + SD * .12, .026, 12)
        else:
            tube("wood", [st(i / 24) for i in range(25)], .0145, 10, 1.12)
            for z in (.70, .73, .76): e = st(z - .01); tube("grip", [e + X * .0185 * math.cos(q) + Y * .0185 * math.sin(q) for q in [tau * i / 10 for i in range(10)]], .005, 6, close=True)
            for k in range(4):                                          # the head: four roots holding a crystal
                q = k * tau / 4 + .4; r = X * math.cos(q) + Y * math.sin(q); tube("wood", [b - SD * .05 + r * .008, b + r * .03 + SD * .01, b + r * .052 + SD * .05, b + r * .045 + SD * .095, b + r * (.02 + .012 * (k % 2)) + SD * (.13 + .02 * (k % 3))], .012, 8, .35)
            loft("crystal", [(b + SD * .015, .003, .003), (b + SD * .04, .024, .024), (b + SD * .085, .027, .027), (b + SD * .135, .002, .002)], 6, X, sub=0)
        if P["glow"]: l = bpy.data.lights.new("magic", "POINT"); l.color = (.2, .9, 1); l.energy = P["glow"]; l.shadow_soft_size = .06; o = bpy.data.objects.new("magic", l); o.location = b + SD * .2; sc.collection.objects.link(o)
    else:
        ax = d.cross(V((0, 0, 1)) if abs(d.z) < .8 else V((0, 1, 0))).normalized(); fw = d; w = ax; n_ = w.cross(fw); loft("skin", [(hand - fw * .01, .024, .018), (hand + fw * .03, .036, .016), (hand + fw * .07, .036, .013)], 14, w)
        for k in range(4): finger(hand + fw * .066 + w * (.026 - .0175 * k), fw, P["curl"] + .05 * k, (.07, .078, .073, .058)[k], .0092, w)
        finger(hand + fw * .01 + w * .028, (fw + w * .8).normalized(), .2, .062, .0105, w)

# --- the head: a skull from profiles, features pushed out of or into it ------------------------------------------------------
HEAD = UP @ Matrix.Translation(V((0, -.012, 1.52))) @ Matrix.Rotation(math.radians(P["head"][1]), 4, "Z") @ Matrix.Rotation(math.radians(P["head"][0]), 4, "X"); CUR[0] = UP
loft("skin", [((0, .012, 1.44), .058, .055), ((0, .008, 1.5), .05, .05), ((0, .012, 1.57), .049, .052)], 16); CUR[0] = HEAD
def at(T, z):
    for (a, x), (b, y) in zip(T, T[1:]):
        if z <= b: k = (z - a) / (b - a); k = k * k * (3 - 2 * k) * .5 + k * .5; return x + (y - x) * k
    return T[-1][1]
WID = [(0, .026), (.012, .041), (.035, .0555), (.07, .063), (.10, .067), (.13, .070), (.16, .0725), (.19, .063), (.212, .042), (.226, .006)]
FRO = [(0, .060), (.012, .0745), (.035, .0765), (.07, .0795), (.10, .082), (.13, .087), (.16, .084), (.19, .068), (.212, .042), (.226, .004)]
BAK = [(0, -.03), (.035, .02), (.07, .068), (.10, .088), (.13, .098), (.16, .098), (.19, .08), (.212, .05), (.226, .004)]
G = lambda x, c, s: math.exp(-((x - c) / s) ** 2)
def feat(x, z):
    a = abs(x); k = min(1, max(0, (.128 - z) / .046)); nose = (.005 + .017 * k ** 1.2) * G(x, 0, .0075 + .0045 * k) * (1 / (1 + math.exp(-(z - .0755) / .0016))) * (1 / (1 + math.exp((z - .131) / .004)))
    return nose + .006 * G(a, .0115, .0055) * G(z, .0805, .006) - .012 * G(a, .031, .0165) * G(z, .1165, .0105) + .0045 * G(z, .1345, .007) * G(a, .026, .022) + .0055 * G(a, .044, .016) * G(z, .094, .014) - .003 * G(a, .042, .012) * G(z, .06, .014) \
        + .0045 * G(z, .0545, .0045) * G(a, .006, .016) + .0055 * G(z, .0435, .0048) * G(x, 0, .015) - .0055 * G(z, .0492, .0016) * G(x, 0, .021) - .003 * G(z, .034, .005) * G(x, 0, .016) + .003 * G(z, .018, .014) * G(x, 0, .022) - .002 * G(x, 0, .003) * G(z, .064, .006)
def head(a, z):                                                     # a = 0 is the front
    x, c = math.sin(a) * at(WID, z), math.cos(a); y = -(abs(c) ** .92) * at(FRO, z) if c > 0 else -c * at(BAK, z); return V((x, y - (feat(x, z) if c > 0 else 0), z))
def skin(p):
    x, z, a = p.x, p.z, abs(p.x); b = V(SKIN); f = 1 if p.y < -.03 else 0; mix = lambda c, k: b.lerp(V(c), max(0, min(1, k * f)))
    b = mix((.72, .27, .18), .45 * G(a, .04, .018) * G(z, .085, .016) + .4 * G(x, 0, .012) * G(z, .083, .010)); b = mix((.46, .10, .08), .95 * G(a, 0, .021) * (G(z, .0545, .0042) + G(z, .0435, .005))); b = mix((.16, .04, .03), .9 * G(z, .0492, .0014) * G(x, 0, .02))
    b = mix((.30, .13, .09), .75 * G(a, .031, .018) * G(z, .121, .009)); b = mix((.13, .05, .03), .9 * G(a, .0085, .004) * G(z, .0745, .0022)); return tuple(b)
Z = [.226 * (.5 - .5 * math.cos(pi * (j + .15) / 90.3)) for j in range(91)]
def warp(u): u = 2 * u - 1; return pi * (.42 * u + .58 * u ** 3)              # more points where the face is
grid("skin", lambda u, v: head(warp(u), Z[min(90, round(v * 90))]), 96, 90, sub=1, col=skin)
for s in (-1, 1):
    e = head(math.asin(s * .031 / at(WID, .1165)), .1165) + V((-s * .0015, .0088, 0)); r = .0128; ball("eye", e, r, 20); look = V((s * -.02 - .10, -1, -.03)).normalized()
    ball("iris", e + look * (r - .0033), (.0062, .0042, .0066), 14); ball("void", e + look * (r - .0014), (.0030, .0028, .0032), 10); ball("eye", e + look * (r + .0012) + V((-.002, 0, .0025)), .0009, 6)
    lid = lambda lo, hi: (lambda u, v: (lambda a, b: e + V((math.sin(a) * math.cos(b), -math.cos(a) * math.cos(b), math.sin(b) + .06 * math.sin(a * s) * (1 if lo > 0 else .3))) * (r + .0014))((u - .5) * 2.9, lo * (1 - .55 * (2 * u - 1) ** 2) + (hi - lo * (1 - .55 * (2 * u - 1) ** 2)) * v))
    grid("skin", lid(.36, 1.5), 16, 6, thick=.0012, col=lambda p: (.48, .22, .14)); grid("skin", lid(-.50, -1.5), 16, 6, thick=.0012, col=lambda p: (.56, .28, .18)); lash = lid(.36, 1.5); tube("void", [lash(i / 12, 0) + V((0, -.0008, 0)) for i in range(13)], .0011, 5)
    for i in range(46):                                             # eyebrows, hair by hair
        t = i / 45; x = s * (.013 + .036 * t); z = .1375 + .0065 * math.sin(pi * t * .75) - .004 * t + R.uniform(-.0016, .0016); p = head(math.asin(max(-1, min(1, x / at(WID, z)))), z); tube("hair", [p + V((0, .001, 0)), p + V((s * .004, -.0018, .002 * (1 - 2 * t))), p + V((s * .008, 0, -.001 * t))], .0008, 4, .4)

# --- hair: locks out of the hood -------------------------------------------------------------------------------------------------
hw = P["hairw"]
for s in (-1, 1):
    for i in range(420):
        k = R.random(); lock = int(k * 9); LR = random.Random(lock * 7 + s); lx, ly, lp = LR.gauss(0, .009), LR.gauss(0, .010), LR.uniform(0, 3); b0 = head(s * (.10 + .95 * k), .196 - .030 * k); j = V((R.gauss(0, .0042), R.gauss(0, .0042), 0)); L = (R.uniform(.20, .27) + LR.uniform(-.04, .05)) * (.75 + .25 * k); w0 = lp + R.uniform(0, .5)
        pts = [b0 - V((0, 0, .002)), b0 + V((s * .010, -.012, -.008)), V((s * (.066 + .008 * k), -.066 + .03 * k, .135)) + j, V((s * (.076 + .006 * k), -.062 + .03 * k, .075)) + j]
        for q in range(1, 6): t = q / 5; pts.append(V((s * (.078 + .010 * math.sin(5 * t + w0) - .012 * t), -.066 + .03 * k - .05 * t + hw * t * t * 1.3, .075 - L * t + hw * t * .55 + .01 * math.sin(4 * t + w0))) + j * (1 + 2.2 * t * (1 - t) - .5 * t) + V((lx, ly, 0)) * t)
        tube("hair", pts, .0017, 4, .3)
for i in range(170):                                                 # a few across the forehead
    k = R.random(); b0 = head(-.5 + 1.1 * k, .186 + .012 * R.random()); e_ = .05 + .055 * k; tube("hair", [b0, V((-.012 + e_ * .3, -.092, .186)), V((e_ * .72, -.094 + .012 * k, .164)) + V((0, 0, R.gauss(0, .003))), V((e_, -.082 + .03 * k, .135 - .02 * k))], .0017, 4, .4)
grid("hair", lambda u, v: head((u - .5) * tau, .155 + .07 * v) * 1.0 + V((math.sin((u - .5) * tau) * .006, -math.cos((u - .5) * tau) * .003, .005)), 36, 8, True, skip=lambda u, v: abs(u - .5) < .19 and v < .3)

# --- hood, mantle ------------------------------------------------------------------------------------------------------------------
def hood(u, v):
    a = (u - .5) * 5.0; n = noise.noise(V((a * 1.6, v * 3, 2))); q = max(0, 1 - v ** 3.2) ** .5; w = (.102 + .012 * math.sin(pi * v)) * q * (1 + .05 * n * v * 2); h = .132 * q; peak = max(0, math.cos(a))
    return V((math.sin(a) * w * (1 - .10 * max(0, -math.cos(a))), -.078 - .008 * peak * (1 - v) + .035 * (1 - peak) * (1 - v) + .235 * v + .012 * n * v, .108 + math.cos(a) * h - .035 * v * v + .008 * math.sin(a * 5 + 8 * v) * v * (1 - v) * 3))
if "hood" in LOOK: grid("teal", hood, 48, 22, thick=.005); tube("teal", [hood(i / 48, 0) for i in range(49)], .0075, 8); tube("brass", [hood(i / 48, .035) * 1.0 + V((0, 0, 0)) for i in range(49)], .0022, 5)
if "hood" not in LOOK:                                              # hair over the back of the head, and a longer fall behind
    for i in range(700):
        a = R.uniform(1.0, 5.3); p = [head(a, .222 - .002 * R.random())]; e = R.uniform(.0, .006); drop = R.uniform(.05, .13) if "beard" in LOOK else R.uniform(.16, .27)
        for z in (.205, .18, .14, .10, .06): q = head(a, z); p.append(V((q.x * 1.07, q.y * 1.07, z)) + V((q.x, q.y, 0)).normalized() * (.007 + e))
        l = p[-1]; p += [l + V((l.x * .15, .012, -drop * .5)), l + V((l.x * .1, .02, -drop))]; tube("hair", p, .0026, 4, .4)
if "beard" in LOOK:
    for i in range(520):
        a = R.uniform(-1.25, 1.25); z = R.uniform(.004, .036 + .05 * abs(a) ** 2 / 1.5); p = head(a, min(z, .09)); n = V((p.x * .6, -1 if abs(a) < 1 else -.4, -.3)).normalized(); l = R.uniform(.025, .055) * (1.2 - .5 * abs(a)); tube("hair", [p, p + n * .009 + V((0, 0, -.006)), p + n * .012 + V((-p.x * .2, 0, -l))], .0021, 4, .35)
    for i in range(120): x = R.uniform(-.024, .024); p = head(math.asin(x / at(WID, .062)), .0625 + R.uniform(-.002, .003)); tube("hair", [p, p + V((x * .25, -.005, -.004)), p + V((x * .55, -.002, -.013))], .0017, 4, .4)
CUR[0] = UP
CUR[0] = UP @ Matrix.Translation(V((0, -.012, .035)))
for q in range(8): a = q * tau / 8; ball("brass", (.017 * math.cos(a), -.150, 1.425 + .017 * math.sin(a)), .0055, 8)
ball("brass", (0, -.146, 1.425), (.018, .009, .018), 14); ball("crystal", (0, -.154, 1.425), (.009, .006, .009), 10); CUR[0] = UP

def mantle(u, v): t = u * tau; r = 1 + v * (.10 * math.sin(9 * t + 1.3) + .06 * math.sin(14 * t + .4)); w = v ** .7; return ((.088 + .20 * w) * r * math.cos(t), .008 + (.086 + .15 * w) * r * math.sin(t), 1.55 - .06 * min(1, v * 6) - .20 * v ** 1.3)
mk = cloth("teal", mantle, 90, 20, True, pin=3, wind=tuple(x * .12 for x in P["wind"]), frames=22, stiff=2); raw("brass", mk[-1], .004, 6, True)

# --- cloth that falls: the tunic's skirt and the cloak ----------------------------------------------------------------------------------
if not close:
    CUR[0] = UP
    def skirt(u, v): t = u * tau; r = 1 + v * (.55 + .10 * math.sin(9 * t) + .06 * math.sin(16 * t + 1)); return ((.150 * r) * math.cos(t), (.121 * r) * math.sin(t), 1.0 - .40 * v)
    k = cloth("cream", skirt, 84, 22, True, pin=2, wind=tuple(x * .35 for x in P["wind"])); raw("teal", k[-1], .0065, 6, True); raw("teal", k[-2], .0055, 6, True)
    def cloak(u, v): a = (u - .5) * 4.3; r = 1 + v * (.16 * math.sin(a * 6 + .5) + .08 * math.sin(a * 11)); return (math.sin(a) * (.205 + .17 * v) * r, .012 + math.cos(a) * (.140 + .16 * v) * r + .02 * v, 1.42 - 1.27 * v)
    if "cloak" in LOOK: k = cloth("teal", cloak, 80, 46, pin=1, wind=P["wind"], frames=30); raw("brass", k[-1], .0045); raw("brass", [r[0] for r in k], .0045); raw("brass", [r[-1] for r in k], .0045)

if close: shoot(out, high, samples, -30, .46, .46, HEAD @ V((0, 0, .09)))
else: shoot(out, high, samples, -42, 2.06, 1.6 if pose == "idle" else 2.4, (0, 0, .955) if pose == "idle" else (0, -.08, .955))
