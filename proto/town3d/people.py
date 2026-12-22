"""python people.py CLASS LAYER [FRAMES]: one layer of the adventurer generator, drawn in every frame of the lane's animation.
A layer is a body in an outfit, a head, something on the back, a weapon, or something in the left hand. Each is rendered alone
as three facts per pixel: which part it is, how bright, how far away. The browser stacks layers by distance and colours the parts."""
import os, sys, zlib
import figure
from figure import *
from mathutils import noise
klass, layer = sys.argv[1:3]; kind, _, name = layer.partition("-"); FRAMES = ["idle", "idle2", "windup", "strike", "follow", "hurt", "recoil"]
only = sys.argv[3].split(",") if len(sys.argv) > 3 else FRAMES
OVER, PPM, FW, FH, MID = 3, 72, 176, 176, V((0, -.10, 1.15))                # 72 art pixels per metre, like the painted adventurers

# --- clay: every material is the same grey, so brightness is only light; the part's number says what it is -----------------------
PART = {"teal": 1, "cream": 2, "brown": 3, "leather": 4, "hair": 5, "skin": 6, "steel": 7, "blade": 7, "mail": 7, "dark": 7, "brass": 8, "wood": 9, "eye": 10, "void": 11, "iris": 11, "crystal": 12, "red": 13, "plume": 13, "grip": 14, "fur": 15}
CLAY = {}
def clay(m_):
    if m_ in CLAY: return CLAY[m_]
    m = CLAY[m_] = bpy.data.materials.new(m_); m.use_nodes = True; t = m.node_tree; n = t.nodes.new; ln = t.links.new; b = t.nodes["Principled BSDF"]; metal = m_ in ("steel", "blade", "brass", "dark")
    g = {"steel": .42, "blade": .62, "mail": .17, "dark": .22, "brass": .5, "skin": .40, "eye": .7, "void": .01, "iris": .05, "grip": .2, "hair": .27, "fur": .30}.get(m_, .30)
    b.inputs["Metallic"].default_value = .8 if metal else 0; b.inputs["Roughness"].default_value = .36 if metal else .9; b.inputs["Specular IOR Level"].default_value = .3 if metal or m_ in ("leather", "hair") else 0
    c = n("ShaderNodeTexCoord"); big = n("ShaderNodeTexNoise"); big.inputs["Scale"].default_value = 90 if m_ == "mail" else 7; big.inputs["Detail"].default_value = 4; ln(c.outputs["Object"], big.inputs["Vector"])
    r = n("ShaderNodeMapRange"); r.inputs[1].default_value = .3; r.inputs[2].default_value = .7; r.inputs[3].default_value = (.4 if m_ == "mail" else .72) * g if m_ != "skin" else g; r.inputs[4].default_value = (1.7 if m_ == "mail" else 1.2) * g if m_ != "skin" else g; ln(big.outputs[0], r.inputs[0])
    ao = n("ShaderNodeAmbientOcclusion"); ao.samples = 6; ao.inputs["Distance"].default_value = .012 if m_ == "skin" else .08; mu = n("ShaderNodeMath"); mu.operation = "MULTIPLY"; ln(ao.outputs["AO"], mu.inputs[0]); ln(r.outputs[0], mu.inputs[1]); last = mu
    if m_ == "skin":
        v = n("ShaderNodeVertexColor"); v.layer_name = "col"; bw = n("ShaderNodeRGBToBW"); ln(v.outputs[0], bw.inputs[0]); d = n("ShaderNodeMath"); d.operation = "MULTIPLY"; d.inputs[1].default_value = 1 / (.2126 * SKIN[0] + .7152 * SKIN[1] + .0722 * SKIN[2]); ln(bw.outputs[0], d.inputs[0]); last = n("ShaderNodeMath"); last.operation = "MULTIPLY"; ln(mu.outputs[0], last.inputs[0]); ln(d.outputs[0], last.inputs[1])
        ln(last.outputs[0], b.inputs["Emission Color"]); b.inputs["Emission Strength"].default_value = .55          # faces stay readable in a hood's shade
    if m_ == "crystal": b.inputs["Emission Color"].default_value = (1, 1, 1, 1); b.inputs["Emission Strength"].default_value = .55
    ln(last.outputs[0], b.inputs["Base Color"]); return m
figure.mat = clay

# --- poses ------------------------------------------------------------------------------------------------------------------------
I = dict(hip=(0, .01, .925), feet=((-.13, .09, .09), (.12, -.10, .09)), yaw=(.5, -.12), lean=2, turn=2, head=(-2, -14), hands=((-.33, -.25, 1.17), (.27, -.13, .92)), axis=(-.24, .17, .955), pole=(.6, .55, -.7), up=0, wind=(.4, 1.6, 0), hairw=.02)
POSES = {"idle": I, "idle2": {**I, "hip": (0, .01, .915), "lean": 3, "head": (-1, -14), "hands": ((-.33, -.25, 1.165), (.272, -.13, .908)), "hairw": .028, "wind": (.4, 2.4, 0)},
    "windup": dict(hip=(0, .09, .875), feet=((-.14, .22, .09), (.12, -.14, .09)), yaw=(.55, -.1), lean=-6, turn=-20, head=(4, 4), hands=((-.36, .10, 1.56), (.20, -.36, 1.16)), axis=(-.05, .60, .80), pole=(.6, .4, -.6), up=0, wind=(.4, -1, 0), hairw=-.01),
    "strike": dict(hip=(0, -.02, .84), feet=((-.14, .38, .10), (.12, -.42, .09)), yaw=(.55, -.08), lean=15, turn=24, head=(4, -30), hands=((-.10, -.57, 1.25), (.36, -.12, 1.12)), axis=(0, -.97, .20), pole=(.4, .5, -.6), up=1., wind=(-1.5, 12, 3), hairw=.15),
    "follow": dict(hip=(0, -.03, .82), feet=((-.14, .38, .10), (.12, -.42, .09)), yaw=(.55, -.08), lean=20, turn=32, head=(0, -36), hands=((.02, -.55, .98), (.37, -.08, 1.10)), axis=(.12, -.86, -.42), pole=(.4, .5, -.6), up=1., wind=(-1, 7, 1), hairw=.09),
    "hurt": dict(hip=(0, .09, .90), feet=((-.14, .20, .09), (.12, -.12, .09)), yaw=(.5, -.12), lean=-11, turn=-8, head=(-14, -4), hands=((-.37, -.16, 1.18), (.31, -.27, 1.16)), axis=(-.22, .05, .95), pole=(.6, .4, -.6), up=0, wind=(0, -2, 0), hairw=-.05),
    "recoil": dict(hip=(0, .17, .86), feet=((-.15, .30, .09), (.13, -.10, .09)), yaw=(.55, -.12), lean=-20, turn=-14, head=(-16, 2), hands=((-.42, .02, 1.12), (.38, -.22, 1.20)), axis=(-.35, .10, .92), pole=(.7, .3, -.5), up=0, wind=(0, -2.5, 0), hairw=-.07)}
# The archer holds the bow in the left hand and stands sideways; the mage lifts the staff and pushes the spell out with both hands.
SIDE = dict(hip=(0, .02, .89), feet=((-.06, .26, .09), (.04, -.26, .09)), yaw=(1.2, -.25), lean=0, up=0, hairw=.01)
CLASSES = {"fighter": POSES,
  "archer": {"idle": {**I, "turn": -14, "head": (-2, 0), "hands": ((-.27, -.06, .93), (.17, -.38, 1.08)), "axis": (.10, -.22, .97), "pole": (.5, .4, -.7)}, "idle2": {**I, "turn": -14, "hip": (0, .01, .915), "lean": 3, "head": (-1, 0), "hands": ((-.272, -.06, .918), (.17, -.38, 1.07)), "axis": (.10, -.23, .97), "pole": (.5, .4, -.7), "hairw": .028, "wind": (.4, 2.4, 0)},
    "windup": {**SIDE, "turn": -66, "head": (0, 52), "hands": ((-.06, -.075, 1.475), (.02, -.65, 1.42)), "axis": (-.05, 0, 1), "pole": (.3, .2, -1), "rpole": (-.5, 1, .25), "wind": (.3, 1.5, 0), "draw": 1},
    "strike": {**SIDE, "turn": -68, "head": (0, 54), "hands": ((-.17, .13, 1.47), (.02, -.655, 1.43)), "axis": (-.05, -.10, 1), "pole": (.3, .2, -1), "rpole": (-.5, 1, .1), "wind": (.3, 6, 1), "hairw": .06},
    "follow": {**SIDE, "turn": -50, "head": (0, 38), "hands": ((-.29, .03, 1.25), (.06, -.60, 1.28)), "axis": (0, -.28, .96), "pole": (.3, .2, -1), "rpole": (-.5, 1, -.2), "wind": (.3, 3, 0), "hairw": .03},
    "hurt": {**POSES["hurt"], "hands": ((-.37, -.12, 1.15), (.27, -.34, 1.18)), "axis": (.25, .05, .95)}, "recoil": {**POSES["recoil"], "hands": ((-.42, .04, 1.18), (.34, -.26, 1.22)), "axis": (.40, .10, .9)}},
  "mage": {**POSES, "windup": dict(hip=(0, .06, .915), feet=((-.13, .16, .09), (.12, -.12, .09)), yaw=(.5, -.12), lean=-7, turn=-4, head=(-8, -6), hands=((-.27, -.26, 1.54), (.27, -.30, 1.52)), axis=(.02, -.10, 1), pole=(.7, .3, -.5), up=0, wind=(.4, 3, 4), hairw=.03),
    "strike": dict(hip=(0, -.03, .87), feet=((-.14, .20, .10), (.12, -.17, .09)), yaw=(.55, -.08), lean=9, turn=6, head=(2, -12), hands=((-.17, -.52, 1.34), (.13, -.55, 1.40)), axis=(0, -.50, .87), pole=(.5, .3, -.8), up=.8, wind=(-1, 13, 5), hairw=.16),
    "follow": dict(hip=(0, -.02, .89), feet=((-.14, .20, .10), (.12, -.17, .09)), yaw=(.55, -.08), lean=6, turn=4, head=(0, -12), hands=((-.24, -.45, 1.22), (.20, -.46, 1.20)), axis=(0, -.22, .97), pole=(.5, .3, -.8), up=.8, wind=(-.5, 7, 1), hairw=.09)}}
POSES = CLASSES[klass]; GRIP = 1 if klass == "archer" else -1              # which hand is closed around the weapon
BUILD = {"s": dict(sh=.150, tx=.90, ty=.94, hx=1.03, l=.90, bust=.055), "b": dict(sh=.186, tx=1.13, ty=1.08, hx=1.02, l=1.13, bust=0)}
hip0 = V((0, 0, .95)); E = Matrix.Identity(4); T = Matrix.Translation; Ro = lambda d, a: Matrix.Rotation(math.radians(d), 4, a); G = lambda x, c, s: math.exp(-((x - c) / s) ** 2)

STR = {}
def strand(m, pts, r, taper=.35):                                   # a hair: a thin three-sided tube; thousands share one mesh
    vs, fs = STR.setdefault(m, ([], [])); pts = [V(p) for p in pts]; n0 = len(vs); N = len(pts)
    for i, p in enumerate(pts):
        d = (pts[min(i + 1, N - 1)] - pts[max(i - 1, 0)]).normalized(); x = d.cross(V((.3, .2, 1))); x = x.normalized() if x.length > .01 else V((1, 0, 0)); y = d.cross(x); q = r * (1 + (taper - 1) * i / (N - 1))
        for k in range(3): a = k * tau / 3; vs.append(p + x * q * math.cos(a) + y * q * math.sin(a))
    fs += [[n0 + i * 3 + k, n0 + i * 3 + (k + 1) % 3, n0 + i * 3 + 3 + (k + 1) % 3, n0 + i * 3 + 3 + k] for i in range(N - 1) for k in range(3)]
def flush():
    for m, (vs, fs) in STR.items(): obj(m, vs, fs, sub=0)
    STR.clear()
def ghost(o): o = solid(o); o.hide_render = kind == "body"; o.visible_camera = False; return o      # stops cloth and casts shadow, but isn't seen

def setup(p, b):
    global P, B, HIP, UP, HEAD, ARMS, S0, SD
    P, B = p, BUILD[b]; HIP = V(p["hip"]); UP = T(HIP) @ Ro(p["turn"], "Z") @ Ro(p["lean"], "X") @ T(-hip0); HEAD = UP @ T(V((0, -.012, 1.52))) @ Ro(p["head"][1], "Z") @ Ro(p["head"][0], "X"); S0, SD = V(p["hands"][0 if GRIP < 0 else 1]), V(p["axis"]).normalized(); ARMS = []
    for s, hd in zip((-1, 1), p["hands"]): sh = UP @ V((s * B["sh"], .008, 1.4)); h = V(hd); ARMS.append((s, sh, bend(sh, h, .28, .255, p.get("rpole", (s * .6, .55, -.7)) if s < 0 else p["pole"]), h))
def leg(s, foot): foot = V(foot); hip = HIP + V((s * .085 * B["hx"], 0, -.02)); return foot, hip, bend(hip, foot, .43, .42, (s * .15, -1, 0))
def ghosts():
    CUR[0] = E
    for s, f in zip((-1, 1), P["feet"]): foot, hip, knee = leg(s, f); ghost(loft("void", along(hip, knee, (-.1, .085, .095), (.5, .078, .085), (1, .06, .066)) + along(knee, foot, (.3, .064, .07), (.9, .05, .056)), 14, sub=0))
    for s, sh, el, h in ARMS: sd = V((0, 0, 1)) if abs((h - el).normalized().z) < .8 else V((0, 1, 0)); ghost(loft("void", along(sh, el, (0, .056, .056), (1, .046, .046)) + along(el, h, (.5, .036, .036), (1.0, .022, .022)), 12, sd, sub=0))
    CUR[0] = UP; k = B["tx"]; ghost(loft("void", [((0, 0, .86), .145, .115), ((0, 0, 1.0), .14, .11), ((0, 0, 1.15), .12 * k, .092), ((0, -.01, 1.32), .15 * k, .108), ((0, 0, 1.42), .14 * k, .085), ((0, .01, 1.48), .045, .045)], 18, sub=0))
    CUR[0] = HEAD; ghost(ball("void", (0, .01, .115), (.066, .084, .10), 12)); CUR[0] = E

# --- bodies -------------------------------------------------------------------------------------------------------------------------
def boots(plate=False, tall=True):
    CUR[0] = E; K = B["l"]
    for s, f0, yaw in zip((-1, 1), P["feet"], P["yaw"]):
        foot, hip, knee = leg(s, f0); side = V((1, 0, 0)); sc_ = lambda a, *rs: along(*a, *[(t, w * K, h * K) for t, w, h in rs])
        shin = tall is not None
        wr = lambda t, i: 1 + .035 * math.sin(26 * i + 2 * math.sin(t) + 1) * (.4 + .6 * abs(math.sin(t)))
        if shin: loft("brown", sc_((hip, knee), (-.05, .088, .098), (.2, .087, .096), (.5, .074, .08), (.8, .062, .068), (1, .056, .062)) + sc_((knee, foot), (.15, .056, .062), (.5, .05, .056), (.95, .04, .046)), 20, side, mod=wr)
        yf = V((s * abs(math.sin(yaw)), -math.cos(yaw), 0)); w = V((-yf.y, yf.x, 0)); lift = .035 * P["up"] if s < 0 else 0
        g = lambda y, z: V((foot.x, foot.y, foot.z - .09)) + yf * y + V((0, 0, z + (lift if y < .06 else lift * max(0, 1 - (y - .06) / .06))))
        if plate:
            loft("steel", sc_((hip, knee), (.3, .098, .104), (.36, .1, .106), (.7, .085, .09), (.92, .073, .077)), 20, side, thick=.004); loft("steel", sc_((knee, foot), (.1, .063, .068), (.16, .067, .073), (.35, .069, .078), (.6, .058, .063), (.9, .047, .052), (1, .053, .058)), 20, side, thick=.004)
            ball("steel", knee + V((0, -.022, .005)), (.068 * K, .06 * K, .07), 16); tube("brass", [knee + V((.070 * K * math.cos(a), -.03 - .05 * K * abs(math.sin(a)), .0)) for a in [pi * i / 8 for i in range(9)]], .006)
            for t, q in ((.14, .072), (.97, .056)): tube("brass", [knee.lerp(foot, t) + V((q * K * math.cos(a), q * K * 1.08 * math.sin(a), 0)) for a in [tau * i / 14 for i in range(14)]], .0055, 6, close=True)
        elif not shin: loft("leather", sc_((knee, foot), (.55, .054, .062), (.75, .046, .054), (.88, .042, .05), (1.02, .046, .056)), 18, side, thick=.004)
        elif tall:
            loft("leather", sc_((knee, foot), (.24, .066, .072), (.3, .062, .069), (.5, .057, .066), (.7, .047, .055), (.88, .042, .05), (1.02, .046, .056)), 20, side, mod=lambda t, i: 1 + .03 * math.sin(30 * i + 3 * math.cos(t)) * i, thick=.004); loft("leather", sc_((knee, foot), (.20, .074, .08), (.24, .079, .086), (.33, .076, .083), (.36, .068, .075)), 20, side, thick=.004)
            for q in (.55, .82): k = .054 if q < .7 else .046; loft("grip", sc_((knee, foot), (q, k + .005, k + .014), (q + .045, k + .003, k + .012)), 18, side, thick=.004)
        else:
            for i in range(6): q = .30 + i * .11; k = .060 - .004 * i; loft("grip", sc_((knee, foot), (q, k, k + .008), (q + .05, k - .002, k + .006)), 16, side, thick=.004)
            loft("leather", sc_((knee, foot), (.80, .05, .058), (.9, .046, .055), (1.02, .048, .058)), 18, side, thick=.004)
        m = "steel" if plate else "leather"
        loft(m, [(g(-.078, .045), .026, .03), (g(-.06, .05), .038, .045), (g(-.01, .062), .042, .058), (g(.06, .046), .044, .042), (g(.12, .034), .045, .031), (g(.165, .028), .035, .024), (g(.188, .025), .014, .012)], 18, w)
        loft("grip", [(g(-.08, .01), .026, .01), (g(-.05, .008), .042, .01), (g(.05, .008), .048, .01), (g(.13, .008), .049, .01), (g(.19, .009), .02, .009)], 12, w)
        if plate:
            for y, wd, h, z in ((.0, .05, .064, .062), (.04, .052, .054, .055), (.08, .054, .045, .047), (.12, .052, .037, .04)): loft("steel", [(g(y, z), wd, h), (g(y + .045, z - .008), wd * .95, h * .85)], 18, w, thick=.004)

def hand(s, el, h, m):
    CUR[0] = E; d = (h - el).normalized()
    if s == GRIP:                                                   # closed around the weapon
        X = el - S0; X = (X - SD * X.dot(SD)).normalized(); Y = SD.cross(X); c = S0
        loft(m, [(h - d * .01, .026, .022), (h + X * .022 + d * .012, .042, .018), (c + X * .026, .042, .013)], 14, SD)
        for k in range(4): z = SD * (.034 - k * .0225); r0 = .0265; tube(m, [c + z + X * r0 * math.cos(a) + Y * r0 * math.sin(a) for a in [.35 + i * .43 for i in range(10)]], .0115, 8, .82)
        tube(m, [c + X * .03 + SD * .03, c + Y * -.028 + SD * .052 + X * .012, c + Y * -.026 + SD * .06 - X * .014], .012, 8, .8)
    else:                                                           # a loose fist, so that anything can be held
        ax = d.cross(V((0, 0, 1)) if abs(d.z) < .8 else V((0, 1, 0))).normalized(); n_ = ax.cross(d); loft(m, [(h - d * .01, .026, .02), (h + d * .03, .037, .019), (h + d * .065, .036, .017)], 14, ax)
        for k in range(4):
            q = h + d * .06 + ax * (.026 - .0175 * k); v = V(d); pts = [q]
            for l in (.032, .026, .02): v = Matrix.Rotation(.95, 3, ax) @ v; pts.append(pts[-1] + v * l)
            tube(m, pts, .0105, 8, .8)
        tube(m, [h + d * .015 + ax * .03, h + d * .045 + ax * .042, h + d * .065 + ax * .03], .011, 8, .8)

def sleeves(up, low=None, cuff=None, wide=False, glove=None):
    K = B["l"]
    for s, sh, el, h in ARMS:
        CUR[0] = E; d = (h - el).normalized(); side = V((0, 0, 1)) if abs(d.z) < .8 else V((0, 1, 0)); sc_ = lambda a, *rs: along(*a, *[(t, w * K, q * K) for t, w, q in rs])
        cr = lambda t, i: 1 + .07 * math.sin(20 * i + 2.5 * math.sin(t + s)) * (.25 + .75 * i) + .03 * math.sin(3 * t + 9 * i); A = (sh, el); F = (el, h)
        if wide: loft(up, sc_(A, (-.16, .05, .05), (0, .068, .072), (.4, .066, .07), (.8, .064, .068)) + sc_(F, (.1, .066, .07), (.45, .076, .084), (.75, .092, .108), (.8, .09, .106)), 26, side, mod=cr, thick=.004); loft("red", sc_(F, (.735, .095, .111), (.80, .0965, .112)), 26, side, thick=.004); loft("cream", sc_(F, (.3, .04, .04), (.92, .034, .034)), 14, side)
        elif low is None: loft(up, sc_(A, (-.16, .05, .05), (0, .067, .071), (.35, .064, .067), (.62, .06, .063), (.7, .058, .06)), 24, side, mod=cr, thick=.004); loft("skin", sc_(A, (.5, .042, .044), (.8, .04, .042), (1, .038, .04)) + sc_(F, (.2, .042, .044), (.6, .033, .035), (.9, .025, .028)), 16, side)
        else: loft(up, sc_(A, (-.16, .05, .05), (0, .067, .071), (.3, .064, .066), (.6, .058, .06), (.85, .055, .058), (1, .054, .056)) + sc_(F, (.15, .054, .056), (.3, .054, .056), (.42, .048, .05)), 24, side, mod=cr if up != "mail" else None); loft(low, sc_(F, (.36, .05, .051), (.4, .048, .049), (.7, .039, .04), (.88, .032, .034)), 20, side, thick=.004)
        if cuff:
            for q in (.42, .60, .78): k = (.0505 - (q - .4) * .036) * K; loft(cuff, along(el, h, (q, k, k + .001), (q + .04, k - .001, k)), 18, side, thick=.004)
        if low == "steel": ball("steel", el, (.058 * K,) * 3, 14); loft("steel", sc_(A, (.38, .068, .069), (.5, .067, .068), (.85, .058, .059)), 20, side, thick=.004); loft("steel", sc_(F, (.6, .062, .064), (.64, .06, .062), (.78, .044, .046), (.9, .036, .04)), 20, side, thick=.004)
        if not glove: loft("skin", along(el, h, (.8, .026, .026), (.95, .023, .026), (1.02, .026, .03)), 14, side)
        hand(s, el, h, glove or "skin")

def ringed(z, a, b): return ((0, 0, z), a, b)
def chest(m, thick=0, top=1.485, grow=0., mod=None, lo=.95):
    x, y, bu = B["tx"], B["ty"], B["bust"]; bust = lambda t, i: (1 + bu * 2.6 * G(i, .62, .16) * max(0, math.cos(t + pi / 2)) ** 1.5 * (1 + .25 * math.cos(2 * (t + pi / 2) + pi))) * (mod(t, i) if mod else 1)
    R_ = [((0, 0, .95), .142 * B["hx"], .112), ((0, 0, 1.08), .124 * x, .096 * y), ((0, -.005, 1.2), .14 * x, .108 * y), ((0, -.01, 1.3), .158 * x, .122 * y), ((0, 0, 1.39), .158 * x, .1 * y), ((0, .008, 1.44), .12 * x, .08 * y), ((0, .012, 1.485), .062, .062)]
    return loft(m, [(c, a + grow, b + grow) for c, a, b in R_ if lo - .001 <= c[2] <= top + .001], 32, mod=bust, thick=thick)
def belt(z=1.035, m="grip"): loft(m, [ringed(z - .02, .150 * B["hx"], .122), ringed(z + .022, .144 * max(1, B["tx"] * .97), .117)], 32, thick=.007); tube("brass", [(-.026, -.132, z - .024), (.026, -.132, z - .024), (.026, -.130, z + .024), (-.026, -.130, z + .024)], .006, 6, close=True)
def pouch(x, y, w=.037, h=.052): loft("leather", [((x, y, 1.0), w, .024), ((x * 1.05, y * 1.04, 1.0 - h * .5), w * 1.12, .032), ((x * 1.05, y * 1.04, 1.0 - h * 1.3), w, .028)], 14, (.3 * (1 if x > 0 else -1), 1, 0)); ball("brass", (x * 1.27, y * 1.1, .968), .008, 8)
def strap(): tube("grip", [V((-.155 + .3 * t, -.114 * B["ty"] - .036 * math.sin(pi * t), 1.0 + .40 * t)) for t in [i / 12 for i in range(13)]], .013, 8)
def skirt(m, z1, flare, trim=None, z0=1.0, nv=20, wave=.10, blow=.35):
    CUR[0] = UP; f = lambda u, v: (lambda t, r: ((.150 * B["hx"] * r) * math.cos(t), (.121 * r) * math.sin(t), z0 - (z0 - z1) * v))(u * tau, 1 + v * (flare + wave * math.sin(9 * u * tau) + wave * .6 * math.sin(16 * u * tau + 1)))
    k = cloth(m, f, 72, nv, True, pin=2, wind=tuple(x * blow for x in P["wind"]), frames=20)
    if trim: raw(trim, k[-1], .008, 6, True); raw(trim, k[-2], .006, 6, True)
def shoulders():                                                    # layered plates
    for s in (-1, 1):
        CUR[0] = UP; ax = V((s * .75, -.05, .55)).normalized(); X = ax.cross(V((0, 1, 0))).normalized(); Y = ax.cross(X); pc = V((s * B["sh"], .008, 1.405))
        for k, (r0, z0, m0, m1) in enumerate(((.108, 0, .02, 1.42), (.10, -.03, .95, 1.62), (.092, -.06, 1.05, 1.75))):
            q = pc + V((s * .012 * k, 0, z0)); fn = lambda u, v, e=0: q + (ax * math.cos(m0 + (m1 - m0) * v) + (X * math.cos(u * tau) + Y * 1.06 * math.sin(u * tau)) * math.sin(m0 + (m1 - m0) * v)) * (r0 + e)
            grid("steel", fn, 28, 8, True, .004); tube("brass", [fn(i / 28, 1, .004) for i in range(28)], .006, 6, close=True)

def body(o):
    if o == "travel":
        boots(); CUR[0] = UP; chest("cream"); chest("leather", .005, 1.30, .008, lo=1.0); belt()
        for i in range(5): z = 1.09 + i * .042; y = (-.122 - .022 * min(1, i / 4)) * B["ty"] - B["bust"] * .06 * i; tube("cream", [(-.02, y, z), (0, y - .007, z + .012), (.02, y, z + .024)], .0045, 6); tube("cream", [(.02, y, z), (0, y - .007, z + .012), (-.02, y, z + .024)], .0045, 6)
        strap(); pouch(-.155, -.06); pouch(-.158, .03, .04, .06); pouch(.15, -.075); sleeves("cream", "leather", "grip"); skirt("cream", .60, .55, "red")
    if o == "plate":
        boots(True); CUR[0] = UP; x, y = B["tx"] * .98, B["ty"]; keel = lambda t, i: 1 + .09 * max(0, math.cos(t + pi / 2)) ** 10 * math.sin(pi * min(1, i * 1.2)) + B["bust"] * 1.6 * G(i, .5, .25) * max(0, math.cos(t + pi / 2)) ** 1.5
        chest("mail"); loft("steel", [((0, -.002, 1.075), .138 * x, .112 * y), ((0, -.004, 1.13), .140 * x, .113 * y), ((0, -.012, 1.2), .156 * x, .128 * y), ((0, -.018, 1.29), .176 * x, .146 * y), ((0, -.014, 1.37), .178 * x, .14 * y), ((0, -.004, 1.43), .155 * x, .115 * y), ((0, .002, 1.462), .12 * x, .095)], 40, mod=keel, thick=.005)
        for z, a, b in ((1.055, .158, .13), (1.0, .172, .145), (.945, .186, .159)): loft("steel", [ringed(z + .03, a - .012, b - .012), ringed(z, a, b), ringed(z - .032, a + .008, b + .008)], 36, thick=.004); tube("brass", [V(((a + .011) * math.cos(t), (b + .011) * math.sin(t), z - .032)) for t in [tau * i / 32 for i in range(32)]], .0055, 6, close=True)
        for s in (-1, 1): e = lambda u, v, w=0: V((s * .115, -.14, .90)) + V(((u - .5) * (.15 - .05 * v * v), -.045 * math.sin(pi * u) - .03 * v - .012 - w, -.2 * v - .02 * math.sin(pi * u) * v)); grid("steel", e, 10, 8, thick=.004); tube("brass", [e(0, i / 6, .004) for i in range(7)] + [e(i / 8, 1, .004) for i in range(1, 9)] + [e(1, 1 - i / 6, .004) for i in range(1, 7)], .0055, 6)
        loft("cream", [((0, .01, 1.50), .10, .092), ((0, .008, 1.475), .118, .102), ((0, .004, 1.445), .125, .105)], 28, mod=lambda t, i: 1 + .05 * math.sin(7 * t + 4 * i)); sleeves("mail", "steel", None, glove="steel"); shoulders(); skirt("cream", .56, .6, "brass", .95)
    if o == "robe":
        boots(tall=None); CUR[0] = UP; chest("cream", grow=.006, mod=lambda t, i: 1 + .02 * math.sin(9 * i + 3 * t))
        for s in (-1, 1): tube("red", [(s * .062, -.045, 1.475), (s * .058, -.115 * B["ty"], 1.40), (s * .035, -.142 * B["ty"] - B["bust"] * .4, 1.29), (s * -.005, -.128 * B["ty"], 1.17), (s * -.03, -.120, 1.06)], .013, 8)
        loft("red", [ringed(.985, .156 * B["hx"], .127), ringed(1.03, .150 * B["hx"], .121), ringed(1.075, .140 * B["tx"], .113)], 32, thick=.006, mod=lambda t, i: 1 + .012 * math.sin(3 * t + 9 * i)); ball("brass", (0, -.133, 1.03), (.024, .01, .024), 12); pouch(-.158, -.02)
        sleeves("cream", wide=True); skirt("cream", .13, 1.0, "red", 1.0, 34, .13, .06); CUR[0] = UP
        for x, l in ((-.03, .46), (.025, .38)): k = cloth("red", lambda u, v: (x + (u - .5) * (.045 + .02 * v), -.150 - .10 * v - .004 * math.cos(u * 9), 1.0 - l * v), 4, 16, pin=1, wind=tuple(q * .35 for q in P["wind"]), frames=14)
    if o == "mail":
        boots(); CUR[0] = UP; chest("mail", grow=.005); belt(1.04); sleeves("mail", "leather", "grip", glove="leather"); skirt("mail", .66, .42, None, 1.0, 14, .05); CUR[0] = UP
        y = lambda z: -(.128 + .022 * G(z, 1.3, .1)) * B["ty"] - B["bust"] * .35 * G(z, 1.3, .08); grid("cream", lambda u, v: (lambda z, w: ((u - .5) * 2 * w, y(z) + .55 * ((u - .5) * 2 * w) ** 2 / .12, z))(1.44 - .40 * v, .088 + .012 * v), 12, 12, thick=.006)
        for a, b in ((0, 1), (.0, .0), (1., 1.)): pass
        k = cloth("cream", lambda u, v: ((u - .5) * (.205 + .06 * v), -.150 - .13 * v + .3 * (u - .5) ** 2 * .3 + .01 * math.sin(u * 14) * v, 1.02 - .46 * v), 16, 18, pin=1, wind=tuple(q * .3 for q in P["wind"]), frames=18); raw("red", k[-1], .009); raw("red", [r[0] for r in k], .007); raw("red", [r[-1] for r in k], .007)
        CUR[0] = UP; q = lambda a: V((.045 * math.cos(a), y(1.27) - .012, 1.27 + .052 * math.sin(a))); tube("red", [q(tau * i / 12) for i in range(12)], .011, 6, close=True); ball("red", (0, y(1.27) - .010, 1.27), (.020, .008, .022), 10)       # a badge
        for s in (-1, 1): ball("leather", (s * (B["sh"] + .004), .005, 1.43), (.076, .08, .055), 14)
    if o == "scout":
        boots(tall=False); CUR[0] = UP; chest("cream"); chest("leather", .006, 1.39, .010); belt(1.03); strap(); pouch(.15, -.07); pouch(-.156, .0)
        for z in (1.10, 1.17, 1.24, 1.31):
            for i in range(9): a = -pi / 2 + (i - 4) * .30; k = 1.09 * (1 + .06 * G(z, 1.28, .08)); ball("brass", (.138 * B["tx"] * k * (1 + .13 * G(z, 1.32, .08)) * math.cos(a), .108 * B["ty"] * k * math.sin(a) * (1 + .13 * G(z, 1.30, .08) + B["bust"] * 1.6 * G(z, 1.29, .05)) - .008, z), .0075, 8)
        for i in range(13):                                          # leather strips around the hips
            a = -pi / 2 + (i - 6) * .47; c = V((.160 * B["hx"] * math.cos(a), .130 * math.sin(a), 1.0)); o_ = V((math.cos(a), math.sin(a), 0)); side = V((-o_.y, o_.x, 0)); grid("leather", lambda u, v: c + side * (u - .5) * .074 + o_ * (.012 + .055 * v + .012 * math.sin(pi * u)) + V((0, 0, -.21 * v - .02 * math.sin(pi * u) * v)), 6, 6, thick=.006); ball("brass", c + o_ * .064 + V((0, 0, -.18)), .008, 8)
        loft("red", [((0, .01, 1.525), .080, .076), ((0, .006, 1.50), .104, .096), ((0, .002, 1.465), .128, .112), ((0, 0, 1.43), .12, .11)], 36, mod=lambda t, i: 1 + .06 * math.sin(5 * t + 5 * i), thick=.006); sleeves("cream", None, None); CUR[0] = E
        for s, sh, el, h in ARMS: d = (h - el).normalized(); loft("leather", along(el, h, (.38, .046 * B["l"], .048 * B["l"]), (.9, .033 * B["l"], .036 * B["l"])), 18, V((0, 0, 1)) if abs(d.z) < .8 else V((0, 1, 0)), thick=.004)
    CUR[0] = UP; loft("skin", [((0, .012, 1.43), .060, .056), ((0, .008, 1.5), .05, .05), ((0, .012, 1.56), .047, .05)], 16)

# --- heads --------------------------------------------------------------------------------------------------------------------------
def table(Tb, z):
    for (a, x), (b, y) in zip(Tb, Tb[1:]):
        if z <= b: k = (z - a) / (b - a); k = k * k * (3 - 2 * k) * .5 + k * .5; return x + (y - x) * k
    return Tb[-1][1]
FRO = [(0, .060), (.012, .0745), (.035, .0765), (.07, .0795), (.10, .082), (.13, .087), (.16, .084), (.19, .068), (.212, .042), (.226, .004)]
BAK = [(0, -.03), (.035, .02), (.07, .068), (.10, .088), (.13, .098), (.16, .098), (.19, .08), (.212, .05), (.226, .004)]
WID = []
def jaw(b): k = .93 if b == "s" else 1.07; WID[:] = [(0, .026 * k), (.012, .041 * k), (.035, .0555 * k), (.07, .063 * (k + 1) / 2), (.10, .067), (.13, .070), (.16, .0725), (.19, .063), (.212, .042), (.226, .006)]
def feat(x, z):
    a = abs(x); k = min(1, max(0, (.128 - z) / .046)); nose = (.006 + .019 * k ** 1.2) * G(x, 0, .0078 + .005 * k) / (1 + math.exp(-(z - .0755) / .0016)) / (1 + math.exp((z - .131) / .004))
    return nose + .006 * G(a, .0115, .0055) * G(z, .0805, .006) - .013 * G(a, .031, .0165) * G(z, .1165, .0105) + .005 * G(z, .1345, .007) * G(a, .026, .022) + .0055 * G(a, .044, .016) * G(z, .094, .014) - .003 * G(a, .042, .012) * G(z, .06, .014) \
        + .0045 * G(z, .0545, .0045) * G(a, .006, .016) + .0055 * G(z, .0435, .0048) * G(x, 0, .015) - .0055 * G(z, .0492, .0016) * G(x, 0, .021) - .003 * G(z, .034, .005) * G(x, 0, .016) + .003 * G(z, .018, .014) * G(x, 0, .022)
def hd(a, z, e=0.):
    x, c = math.sin(a) * table(WID, z), math.cos(a); y = -(abs(c) ** .92) * table(FRO, z) if c > 0 else -c * table(BAK, z); p = V((x, y - (feat(x, z) if c > 0 and e == 0 else 0), z)); return p + V((x, y, (z - .11) * .8)).normalized() * e if e else p
def tone(p):
    z, a = p.z, abs(p.x); f = 1 if p.y < -.03 else 0; d = 1 - f * min(.93, .45 * G(a, 0, .021) * (G(z, .0545, .0042) + G(z, .0435, .005)) + .7 * G(z, .0492, .0018) * G(a, 0, .02) + .45 * G(a, .031, .019) * G(z, .121, .010) + .8 * G(a, .0085, .004) * G(z, .0745, .0022)); return tuple(c * d for c in SKIN)
def face(ears=True):
    Z = [.226 * (.5 - .5 * math.cos(pi * (j + .15) / 70.3)) for j in range(71)]; w = lambda u: pi * (.42 * (2 * u - 1) + .58 * (2 * u - 1) ** 3); grid("skin", lambda u, v: hd(w(u), Z[min(70, round(v * 70))]), 80, 70, col=tone)
    for s in (-1, 1):
        e = hd(math.asin(s * .031 / table(WID, .1165)), .1165) + V((-s * .0015, .0088, 0)); r = .0134; ball("eye", e, r, 16); look = V((s * -.02 - .10, -1, -.03)).normalized(); ball("iris", e + look * (r - .0035), (.0072, .0046, .0080), 12)
        lid = lambda lo, hi: (lambda u, v: (lambda a, b: e + V((math.sin(a) * math.cos(b), -math.cos(a) * math.cos(b), math.sin(b))) * (r + .0014))((u - .5) * 2.9, lo * (1 - .55 * (2 * u - 1) ** 2) + (hi - lo * (1 - .55 * (2 * u - 1) ** 2)) * v))
        grid("skin", lid(.40, 1.5), 14, 5, thick=.0012, col=lambda p: tuple(c * .6 for c in SKIN)); grid("skin", lid(-.55, -1.5), 14, 5, thick=.0012, col=lambda p: tuple(c * .8 for c in SKIN)); ls = lid(.40, 1.5); tube("void", [ls(i / 10, 0) + V((0, -.001, 0)) for i in range(11)], .0019, 5)
        tube("hair", [hd(math.asin(s * x / table(WID, z)), z) + V((0, -.0022, 0)) for x, z in ((.012, .1365), (.022, .1405), (.034, .1415), (.046, .1375))], .0033, 6, .6)
        if ears: ball("skin", (s * .071, .012, .108), (.011, .018, .030), 12); ball("skin", (s * .078, .010, .112), (.006, .012, .020), 10)
zlow = lambda a: .182 - .012 * math.cos(3 * a) if abs(a) < .85 else .182 - (abs(a) - .85) * .22 if abs(a) < 1.25 else max(.03, .094 - (abs(a) - 1.25) * .06)
def cap(e=.007): grid("hair", lambda u, v: (lambda a: hd(a, zlow(a) + (.2255 - zlow(a)) * v, e * min(1, .35 + v * 5)))((u - .5) * tau), 60, 16, True)
hw = lambda: P["hairw"]
def fall(n, lo, hi, amin=1.0, r=.0032):                             # hair from the crown down over the back and the sides
    for i in range(n):
        a = R.uniform(amin, tau - amin); p = [hd(a, .2235, .004)]; e = .008 + R.uniform(0, .007); drop = R.uniform(lo, hi); sw = R.uniform(0, 1)
        for z in (.205, .18, .14, .10, .06): p.append(hd(a, z, e))
        l = p[-1]
        for t in (.33, .66, 1): p.append(l + V((l.x * (.45 * t) + .006 * math.sin(5 * t + sw), (.05 if l.y > 0 else .0) * min(1, t * 1.5) + hw() * t * t * 1.3, -drop * t + abs(hw()) * t * .5)))
        strand("hair", p, r)
def locks(n=260, L0=.20, L1=.27):
    for s in (-1, 1):
        for i in range(n):
            k = R.random(); lk = random.Random(int(k * 8) * 7 + s); b0 = hd(s * (.10 + .95 * k), .200 - .030 * k); j = V((R.gauss(0, .0045), R.gauss(0, .0045), 0)); L = R.uniform(L0, L1) * (.75 + .25 * k); w0 = lk.uniform(0, 3); lx, ly = lk.gauss(0, .009), lk.gauss(0, .01)
            p = [b0, b0 + V((s * .010, -.012, -.008)), V((s * (.066 + .008 * k), -.066 + .03 * k, .135)) + j, V((s * (.076 + .006 * k), -.062 + .03 * k, .075)) + j]
            for q in range(1, 6): t = q / 5; p.append(V((s * (.078 + .010 * math.sin(5 * t + w0) - .012 * t), -.066 + .03 * k - .05 * t + hw() * t * t * 1.3, .075 - L * t + abs(hw()) * t * .5)) + j * (1 + 1.5 * t * (1 - t)) + V((lx, ly, 0)) * t)
            strand("hair", p, .0026)
def fringe(n=160):
    for i in range(n): k = R.random(); b0 = hd(-.5 + 1.1 * k, .190 + .015 * R.random(), .004); e = .05 + .055 * k; strand("hair", [b0, V((-.012 + e * .3, -.094, .186)), V((e * .72, -.096 + .012 * k, .164 + R.gauss(0, .003))), V((e, -.084 + .03 * k, .135 - .02 * k))], .003)
def beard(n=600, L=.045):
    for i in range(n): a = R.uniform(-1.3, 1.3); z = R.uniform(.003, .034 + .055 * abs(a) ** 2 / 1.5); p = hd(a, min(z, .095)); q = V((p.x * .6, -1 if abs(a) < 1 else -.4, -.3)).normalized(); l = R.uniform(.5, 1.15) * L * (1.2 - .5 * abs(a)); strand("hair", [p, p + q * .010 + V((0, 0, -.006)), p + q * .013 + V((-p.x * .25, 0, -l))], .0032)
    for i in range(150): x = R.uniform(-.026, .026); p = hd(math.asin(x / table(WID, .062)), .0635 + R.uniform(-.002, .003)); strand("hair", [p, p + V((x * .25, -.006, -.004)), p + V((x * .6, -.002, -.015))], .0028)
def cowl(m="teal"):
    CUR[0] = UP; f = lambda u, v: (lambda t, k: V((.100 * math.cos(t), .010 + .094 * math.sin(t), 1.505 + .014 * math.sin(t))) + V((math.cos(t), math.sin(t), 0)) * (.036 + noise.noise(V((math.cos(t) * 2, math.sin(t) * 2, v * 3))) * .028) * 1.35 * math.cos(k) + V((0, 0, .8)) * .04 * math.sin(k))(u * tau, v * tau); grid(m, f, 48, 16, True); CUR[0] = HEAD
def helmet():                                                       # an open helmet with a nose guard
    f = lambda u, v, e=0.: (lambda a, z: hd(a, z, .013 + e) + V((0, 0, .012 * v)))((u - .5) * tau, .147 + .0785 * v ** .8); grid("steel", f, 48, 14, True, .004); tube("brass", [f(i / 40, 0, .003) for i in range(40)], .0085, 8, close=True); ball("brass", f(0, 1), .012, 10)
    grid("steel", lambda u, v: hd((u - .5) * .30 * (1 - .3 * v), .150 - .062 * v, .001) + V((0, -.026, 0)), 4, 6, thick=.005)
    for a in (0, .25, .5, .75): tube("brass", [f(a, i / 10, .002) for i in range(11)], .006, 6)
def head_(n):
    b, _, st = n.partition("_"); jaw(b if b in "sb" else "b"); CUR[0] = HEAD
    if st != "knight": face(st in ("short", "beard", "bald", "bun", "tail"))
    if st == "long": cap(); fall(900, .16, .28); fringe(); locks(200) if b == "s" else beard(500, .035)
    if st == "tail":
        cap(.009); fringe(90); tie = hd(pi, .185, .018); ball("red", tie, (.018, .016, .018), 10)
        for i in range(700): j = V((R.gauss(0, .010), R.gauss(0, .009), R.gauss(0, .009))); k = R.uniform(.85, 1.1); strand("hair", [tie + j * .5] + [tie + j * (1 + 1.6 * math.sin(pi * t)) + V((-.01 * t, .055 * math.sin(t * 2.2) + hw() * t * t * 1.5, .012 * t - (.30 * k - abs(hw()) * .6) * t * t - .05 * t)) for t in (.2, .4, .6, .8, 1)], .0034, .3)
    if st == "bun":
        cap(.009); fringe(110); c = hd(pi * .97, .205, .036); ball("hair", c, (.040, .036, .038), 14)
        for i in range(160): a, q = R.uniform(0, tau), R.uniform(0, pi); d = V((math.cos(a) * math.sin(q), math.sin(a) * math.sin(q), math.cos(q))); e = V((-d.y, d.x, .3)); strand("hair", [c + d * .038, c + (d + e * .4).normalized() * .043, c + (d + e * .9).normalized() * .040], .0034)
        for s in (-1, 1):
            for i in range(26): p = hd(s * 1.15, .15, .006); strand("hair", [p, p + V((s * .006, -.008, -.04)), p + V((s * .004 + R.gauss(0, .004), -.006 + hw() * .3, -.10 - .02 * R.random()))], .0026)
    if st == "bob": cap(); fall(900, .0, .045, .95, .0036); fringe(260); locks(150, .02, .06)
    if st in ("short", "beard"):
        cap(.010)
        for i in range(900): a = R.uniform(-pi, pi); z = R.uniform(max(.08, zlow(a)), .2235); p = hd(a, z, .008); o_ = V((p.x, p.y, (z - .13) * 1.4)).normalized(); strand("hair", [p, p + o_ * .010 + V((.004, -.006, .002)), p + o_ * .012 + V((.012, -.016 if z > .17 else 0, -.012 if z < .17 else .002)) * (1 + R.random())], .0036)
        if st == "beard": beard()
    if st == "bald": beard(900, .085)
    if st == "hood":
        cap(); fringe(); locks(220) if b == "s" else beard(500, .035)
        def hood(u, v): a = (u - .5) * 5.0; q = max(0, 1 - v ** 3.2) ** .5; pk = max(0, math.cos(a)); nn = noise.noise(V((a * 1.6, v * 3, 2))); w = (.104 + .012 * math.sin(pi * v)) * q * (1 + .1 * nn * v); return V((math.sin(a) * w * (1 - .1 * max(0, -math.cos(a))), -.070 - .004 * pk * (1 - v) + .035 * (1 - pk) * (1 - v) + .23 * v, .110 + math.cos(a) * .134 * q - .035 * v * v))
        grid("teal", hood, 48, 22, thick=.005); tube("teal", [hood(i / 48, 0) for i in range(49)], .009, 8); tube("red", [hood(i / 48, .04) * 1.012 for i in range(49)], .004, 5); cowl()
    if st == "helm": (fall(700, .0 if b == "b" else .10, .05 if b == "b" else .20, 1.05), locks(150, .10, .16)) if b == "s" else (fall(500, 0, .03, 1.2), beard(600, .05)); helmet()
    if st == "hat":
        cap(); (fall(900, .14, .24), locks(200)) if b == "s" else (fall(700, .02, .08), beard(1100, .15))
        brim = lambda u, v: (lambda a: V((math.sin(a) * (.078 + .125 * v), .006 - math.cos(a) * (.092 + .125 * v), .178 + .010 * math.cos(2 * a) * v * 2 - .028 * v * v + .012 * math.sin(3 * a + 1) * v)))(u * tau); grid("teal", brim, 48, 8, True, .007); tube("red", [brim(i / 48, 1) for i in range(48)], .005, 6, close=True)
        loft("teal", [((0, .006, .172), .084, .098), ((0, .008, .21), .076, .088), ((.002, .014, .26), .058, .066), ((.004, .030, .31), .040, .044), ((.004, .058, .35), .026, .028), ((0, .095, .372), .014, .015), ((-.002, .125, .365), .003, .003)], 28, mod=lambda t, i: 1 + .05 * math.sin(3 * t + 14 * i)); loft("red", [((0, .006, .182), .087, .101), ((0, .007, .207), .081, .094)], 28, thick=.004); ball("brass", (0, -.094, .195), (.016, .007, .016), 10)
    if st == "knight":
        HP = [(0, .078), (.12, .083), (.3, .088), (.5, .098), (.65, .101), (.78, .094), (.88, .075), (.95, .048), (1, .008)]
        def hm(u, v, e=0.):
            a = (u - .5) * tau; r = next(x + (y - x) * (v - p) / (q - p) for (p, x), (q, y) in zip(HP, HP[1:]) if v <= q) + e; f = max(0, math.cos(a)); return V((math.sin(a) * r * .93, -math.cos(a) * (r * 1.16 + .012 * f ** 14 * math.sin(pi * min(1, v * 1.05))), -.005 + .27 * v - (.03 * f ** 2 * (1 - v) ** 3) + e * .5))
        grid("steel", hm, 80, 40, True, .005, skip=lambda u, v: (abs(u - .5) < 2.01 / 80 and v < .5) or (abs(u - .5) < 9.01 / 80 and .43 < v < .575 and not (abs(u - .5) < 1 / 80 and v > .5))); ball("void", (0, 0, .115), (.078, .092, .105), 16)
        for s in (-1, 1): tube("brass", [hm(.5 + s * a / 80, v, .006) for a, v in ((2, 0), (2, .22), (2, .43), (5, .435), (9, .445), (9.6, .5), (9, .57), (5, .575), (1, .575))], .0058, 6)
        tube("brass", [hm(i / 40, 0, .004) for i in range(41)], .0075, 6); tube("brass", [hm(.5, .59 + i * .0205, .006) for i in range(20)], .0075, 8)
        for i in range(260):
            k = R.random(); b0 = hm(.5, .80 + .2 * min(1, k * 2)) if k < .5 else hm(0, 1 - .22 * (k - .5) * 2); l = .16 + .14 * k + R.uniform(-.03, .03); j = R.gauss(0, .012); h = .085 * (1 - .5 * k)
            strand("plume", [b0 + V((j * t * 2 + .012 * math.sin(3 * t + i), l * t * (.35 + t * .8) + hw() * t * .8, h * math.sin(t * 2.1) * 1.1 - .11 * k * t * t - .05 * t ** 3)) for t in (0, .2, .4, .6, .8, 1)], .0066, .3)
    flush(); CUR[0] = E

# --- backs, weapons, left hand -----------------------------------------------------------------------------------------------------------
def back(n):
    if n in ("cloak", "cape", "fur"):
        if n == "cloak":
            CUR[0] = UP; mk = cloth("teal", lambda u, v: (lambda t, r, w: ((.088 + .21 * w) * r * math.cos(t), .008 + (.086 + .15 * w) * r * math.sin(t), 1.55 - .06 * min(1, v * 6) - .20 * v ** 1.3))(u * tau, 1 + v * (.10 * math.sin(9 * u * tau + 1.3) + .06 * math.sin(14 * u * tau + .4)), v ** .7), 80, 18, True, pin=3, wind=tuple(x * .12 for x in P["wind"]), frames=18, stiff=2); raw("red", mk[-1], .007, 6, True)
        CUR[0] = UP; k = cloth("teal", lambda u, v: (lambda a, r: (math.sin(a) * (.205 + .17 * v) * r, .012 + math.cos(a) * (.140 + .16 * v) * r + .02 * v, 1.42 - (1.27 if n != "cape" else .95) * v))((u - .5) * (4.3 if n != "cape" else 3.6), 1 + v * (.16 * math.sin((u - .5) * 26 + .5) + .08 * math.sin((u - .5) * 47))), 70, 40, pin=1, wind=P["wind"], frames=26); raw("red", k[-1], .007); raw("red", [r[0] for r in k], .006); raw("red", [r[-1] for r in k], .006); CUR[0] = UP
        if n == "cape":
            for s in (-1, 1): ball("brass", (s * .115, -.118, 1.425), (.026, .014, .026), 12)
            tube("brass", [V((.11 * x, -.128 - .024 * (1 - x * x), 1.42 - .035 * (1 - x * x))) for x in [i / 6 - 1 for i in range(13)]], .007, 6)
        if n == "fur":
            for i in range(3800):
                t = R.uniform(0, tau); k = R.uniform(0, 1); c = V((math.cos(t) * (.10 + .125 * k), .006 + math.sin(t) * (.095 + .065 * k), 1.525 - .10 * k ** 1.4 + .012 * math.sin(k * 9))); o_ = V((math.cos(t), math.sin(t), .5 - k)).normalized(); l = R.uniform(.022, .042); strand("fur", [c, c + o_ * l * .6 + V((0, 0, -.006)), c + o_ * l + V((R.gauss(0, .006), R.gauss(0, .006), -.022))], .0045)
            loft("fur", [((0, .006, 1.53), .095, .09), ((0, .006, 1.50), .15, .125), ((0, .006, 1.44), .222, .155), ((0, .006, 1.42), .20, .14)], 30); ball("brass", (0, -.165, 1.445), (.024, .012, .024), 12)
    if n == "pack":
        CUR[0] = UP; loft("leather", [((0, .175, 1.06), .115, .062), ((0, .185, 1.09), .135, .075), ((0, .188, 1.24), .135, .078), ((0, .18, 1.37), .12, .065), ((0, .175, 1.39), .10, .05)], 24, mod=lambda t, i: 1 + .03 * math.sin(6 * t + 5 * i)); loft("leather", [((0, .185, 1.40), .12, .075), ((0, .20, 1.36), .145, .088), ((0, .21, 1.28), .14, .083)], 24, thick=.006)
        loft("teal", [((-.21, .19, 1.45), .05, .05), ((-.19, .19, 1.45), .062, .062), ((.19, .19, 1.45), .062, .062), ((.21, .19, 1.45), .05, .05)], 18, (0, 0, 1), mod=lambda t, i: 1 + .03 * math.sin(4 * t))
        for x in (-.11, .11): loft("grip", [((x - .012, .19, 1.45), .067, .067), ((x + .012, .19, 1.45), .067, .067)], 18, (0, 0, 1), thick=.004); tube("brass", [(x * .5, .285, 1.33), (x * .5, .285, 1.27)], .01, 6)
        for s in (-1, 1): tube("grip", [(s * .10, .13, 1.42), (s * .118, .03, 1.475), (s * .115, -.10, 1.42), (s * .13, -.135, 1.30), (s * .15, -.06, 1.16), (s * .13, .12, 1.10)], .013, 8)
    if n == "quiver":
        CUR[0] = UP; a, b = V((.10, .165, 1.02)), V((-.12, .185, 1.46)); d = (b - a).normalized(); loft("leather", [(a, .045, .045), (a + d * .03, .055, .055), (a + d * .25, .058, .058), (b, .066, .066)], 18, thick=.005); [loft("grip", [(a + d * q, .064, .064), (a + d * (q + .03), .064, .064)], 18, thick=.004) for q in (.08, .33)]; loft("brass", [(b - d * .012, .070, .070), (b, .070, .070)], 18, thick=.004)
        for i in range(8):
            q = i * 2.4; o_ = V((math.cos(q), math.sin(q), 0)) * (.018 + .022 * (i % 3) / 2); e = b + o_ + d * (.12 + .03 * (i % 3)) + o_ * .5; tube("wood", [b - d * .1 + o_, e], .006, 5)
            for w in (0, 1.57): si = V((math.cos(w + q), math.sin(w + q), 0)); grid("red", lambda u, v: e - d * .09 * u + si * (v - .5) * .046 * (.55 + .45 * math.sin(pi * u)), 3, 2, thick=.004)
        tube("grip", [V((.155 - .3 * t, -.120 - .040 * math.sin(pi * t), 1.03 + .41 * t)) for t in [i / 12 for i in range(13)]], .013, 8)
    flush(); CUR[0] = E

def weapon(n):
    CUR[0] = E; X = V((1, 0, 0)); X = (X - SD * X.dot(SD)).normalized(); Y = SD.cross(X); at = lambda t, x=0., y=0.: S0 + SD * t + X * x + Y * y; low = 1.165 if frame.startswith("idle") else .95
    if n in ("staff", "spear", "moon"):
        top = 1.66 - low; tube("wood", [at(-low + (top + low) * i / 24, noise.noise(V((i * .2, 1, 1))) * .02 * (n == "staff"), 0) for i in range(25)], .0155, 10, 1.05)
        for z in (.08, -.12): tube("grip", [at(z, .019 * math.cos(q), .019 * math.sin(q)) for q in [tau * i / 10 for i in range(10)]], .006, 6, close=True)
    if n == "staff":
        for k in range(4): q = k * tau / 4 + .4; c, s = math.cos(q), math.sin(q); tube("wood", [at(top + a, r * c, r * s) for a, r in ((-.05, .008), (.01, .032), (.05, .055), (.095, .047), (.13 + .02 * (k % 3), .02 + .012 * (k % 2)))], .013, 8, .35)
        loft("crystal", [(at(top + a), r, r) for a, r in ((.015, .003), (.04, .027), (.085, .030), (.135, .002))], 6, X, sub=0)
    if n == "moon":
        tube("steel", [at(top + .085 + .085 * math.sin(q), .085 * math.cos(q), 0) for q in [-.9 + i * .29 for i in range(18)]], .013, 8, .45); ball("crystal", at(top + .085), .036, 14); ball("brass", at(top - .02), .026, 12)
    if "bow" in n:
        L = .74 if n == "longbow" else .58; bk = V((0, 1, 0)); bk = (bk - SD * bk.dot(SD)).normalized(); d = P.get("draw", 0); nock = V(P["hands"][0]) + V((0, -.02, .01)) if d else S0 + bk * .17
        bend_ = lambda t: S0 + SD * t * L * (1 - .10 * d) + bk * ((.17 + .15 * d) * abs(t) ** 1.8 - (0 if n == "longbow" else .11 * max(0, abs(t) - .72) / .28)); tube("wood", [bend_(-1 + i / 12) for i in range(25)], .0145, 8); [tube("wood", [bend_(q * t) for t in (.1, .4, .7, 1)], .018, 8, .45) for q in (-1, 1)]; tube("grip", [bend_(-.09), bend_(.09)], .021, 10)
        for q in (-1, 1): tube("eye", [bend_(q), nock], .0115, 5); tube("brass", [bend_(q * .97), bend_(q * 1.0)], .0125, 8); tube("red", [bend_(q * .16), bend_(q * .20)], .0215, 8)
        if d: ar = (S0 + V((-.012, 0, .02)) - nock).normalized(); tip = nock + ar * .74; tube("wood", [nock, tip], .0125, 6); loft("blade", [(tip, .024, .012), (tip + ar * .07, .001, .001)], 6, SD, sub=0); [grid("red", lambda u, v: nock + ar * (.02 + .10 * u) + (SD * math.cos(q) + SD.cross(ar) * math.sin(q)) * (.006 + .024 * v * (1 - u * .5)), 3, 2, thick=.004) for q in (0, 2.1, 4.2)]
    if n == "spear": loft("blade", [(at(top - .02), .016, .012), (at(top + .04), .038, .012), (at(top + .10), .032, .010), (at(top + .26), .002, .002)], 6, Y, sub=0); loft("steel", [(at(top - .10), .020, .020), (at(top), .019, .019)], 12, X); [tube("red", [at(top - .09), at(top - .13, .03 * math.cos(q), .03 * math.sin(q)), at(top - .20, .032 * math.cos(q), .032 * math.sin(q))], .011, 6, .4) for q in (0, 1.2, 2.5, 3.7, 5)]
    if n == "sword": loft("blade", [(at(a), w, t) for a, w, t in ((.085, .032, .007), (.5, .029, .007), (.80, .023, .006), (.95, .002, .001))], 4, Y, sub=0); tube("dark", [at(.10), at(.62)], .0085, 6); tube("brass", [at(.075 + .5 * q * q, 0, q) for q in (-.125, -.06, 0, .06, .125)], .013, 8); tube("grip", [at(-.075), at(.07)], .0155, 10); ball("brass", at(-.095), .025, 12)
    if n in ("axe", "hammer"):
        tube("wood", [at(-.22 + .82 * i / 10) for i in range(11)], .0165, 10); tube("grip", [at(-.10), at(-.05)], .0195, 10); ball("brass", at(-.23), .022, 10)
        if n == "axe":
            bl = lambda u, v: at(.51 + (u - .5) * (.075 + .24 * v ** 1.6), 0, -(.015 + .17 * v) * (1 - .22 * (2 * u - 1) ** 2 * v)); grid("blade", bl, 14, 8, thick=.012); tube("steel", [bl(i / 12, 1) for i in range(13)], .006, 6); loft("steel", [(at(.45), .026, .024), (at(.57), .026, .024)], 10, X); loft("steel", [(at(.51, 0, .01), .022, .018), (at(.51, 0, .10), .004, .004)], 8, X)
        else: loft("steel", [(at(.53, 0, -.12), .040, .040), (at(.53, 0, -.105), .05, .05), (at(.53, 0, -.06), .05, .05), (at(.53, 0, -.045), .038, .038), (at(.53, 0, .045), .038, .038), (at(.53, 0, .06), .05, .05), (at(.53, 0, .105), .05, .05), (at(.53, 0, .12), .04, .04)], 8, X, sub=0); [loft("brass", [(at(.53, 0, y - .008), .054, .054), (at(.53, 0, y + .008), .054, .054)], 8, X, sub=0) for y in (-.055, .055)]; ball("steel", at(.60), .024, 10)

def left(n):
    CUR[0] = E; s, sh, el, h = ARMS[1]; d = (h - el).normalized(); face_ = {"strike": V((.35, -1, .1)), "follow": V((.35, -1, .1))}.get(frame, V((.12, -1, .05))).normalized(); c = h + face_ * .06 + V((0, 0, .03)); up = (V((0, 0, 1)) - face_ * face_.z).normalized(); si = up.cross(face_)
    if n == "round":
        f = lambda u, v, e=0.: c + (si * math.cos(u * tau) + up * math.sin(u * tau)) * .27 * v + face_ * (.075 * (1 - v * v) + e); grid("wood", f, 40, 8, True, .012); tube("steel", [f(i / 40, 1) for i in range(40)], .014, 8, close=True); ball("steel", c + face_ * .085, .055, 14)
        grid("red", lambda u, v: f(u, .35 + .28 * v, .014), 40, 3, True, .004)
        for i in range(8): ball("brass", f(i / 8, .80, .016), .012, 8)
    if n == "kite":
        W_ = lambda v: .20 * (1 - max(0, (v - .35) / .65) ** 1.9); f = lambda u, v, e=0.: c + si * (u - .5) * 2 * W_(v) + up * (.24 - .66 * v) + face_ * (.055 * (1 - (2 * u - 1) ** 2) + e); grid("cream", f, 20, 20, thick=.012); tube("steel", [f(0, i / 14) for i in range(15)] + [f(1, 1 - i / 14) for i in range(15)] + [f(1 - i / 8, 0) for i in range(1, 8)], .012, 6, close=True)
        grid("red", lambda u, v: f(.40 + .20 * u, .04 + .86 * v, .014), 4, 14, thick=.004); grid("red", lambda u, v: f(.05 + .9 * u, .24 + .13 * v, .014), 14, 3, thick=.004); ball("brass", f(.5, .305, .02), .03, 12)
    if n == "book":
        for q in (-1, 1): g = lambda u, v, e=0.: h + V((0, -.04, .02)) + si * q * (u * .125) + up * ((v - .5) * .19) + face_ * (-.02 + .03 * math.sin(u * 2.4) + e) ; grid("red", lambda u, v: g(u * 1.05, v * 1.08 - .04, .03), 6, 6, thick=.008); grid("eye", lambda u, v: g(u, v, .0), 8, 6, thick=.02)
        tube("brass", [h + V((0, -.04, .02)) + up * a + face_ * .018 for a in (-.10, .10)], .008, 6)
    if n == "lantern":
        q = h + V((.0, -.02, -.05)); tube("steel", [h + V((-.03, -.02, .0)), h + V((-.045, -.02, -.07)), q + V((-.04, 0, -.07))], .005, 6); tube("steel", [h + V((.03, -.02, .0)), h + V((.045, -.02, -.07)), q + V((.04, 0, -.07))], .005, 6); loft("steel", [(q + V((0, 0, -.045)), .008, .008), (q + V((0, 0, -.07)), .04, .04), (q + V((0, 0, -.082)), .052, .052)], 12, X_ := V((1, 0, 0))); loft("crystal", [(q + V((0, 0, -.085)), .036, .036), (q + V((0, 0, -.13)), .042, .042), (q + V((0, 0, -.175)), .036, .036)], 12, X_); loft("steel", [(q + V((0, 0, -.175)), .05, .05), (q + V((0, 0, -.195)), .05, .05)], 12, X_)
        for a in (.4, 1.97, 3.54, 5.1): tube("brass", [q + V((.046 * math.cos(a), .046 * math.sin(a), z)) for z in (-.085, -.175)], .005, 6)
    flush()

# --- three facts per pixel -----------------------------------------------------------------------------------------------------------------
def shoot():
    AZ, EL = math.radians(-42), math.radians(7); bk = V((math.sin(AZ) * math.cos(EL), -math.cos(AZ) * math.cos(EL), math.sin(EL))); q = bk.to_track_quat("Z", "Y"); X, U = q @ V((1, 0, 0)), q @ V((0, 1, 0))
    def light(d, e, ang): l = bpy.data.lights.new("s", "SUN"); l.energy = e; l.angle = math.radians(ang); o = bpy.data.objects.new("s", l); o.rotation_euler = V(d).to_track_quat("Z", "Y").to_euler(); sc.collection.objects.link(o)
    light(-X * .75 + bk * .55 + V((0, 0, .85)), 3.6, 3); light(X * .9 - bk * .5 + V((0, 0, .35)), .7, 12); sc.world = WORLD
    cam = bpy.data.cameras.new("c"); cam.type = "ORTHO"; cam.ortho_scale = FW / PPM; co = bpy.data.objects.new("c", cam); sc.collection.objects.link(co); sc.camera = co; co.rotation_euler = q.to_euler(); co.location = MID + bk * 10
    sc.render.resolution_x, sc.render.resolution_y = FW * OVER, FH * OVER; sc.render.engine = "CYCLES"; cy = sc.cycles; cy.samples = 8; cy.use_adaptive_sampling = False; cy.use_denoising = False; cy.max_bounces = 3; cy.pixel_filter_type = "BLACKMAN_HARRIS"; cy.filter_width = 1.2; sc.render.film_transparent = True; sc.view_settings.view_transform = "Standard"; sc.render.image_settings.color_mode = "RGBA"; sc.render.threads_mode = "FIXED"; sc.render.threads = 1
    base = f"/work/out/layers/{klass}.{layer}.{frame}"; sc.render.filepath = base + ".shade.png"; bpy.ops.render.render(write_still=True)
    for o in list(sc.collection.objects):
        if o.type == "MESH" and o.visible_camera: o.data.materials[0] = facts(o.data.materials[0].name)
        elif o.type == "MESH": o.hide_render = True
    cy.samples = 1; cy.use_denoising = False; cy.pixel_filter_type = "BOX"; cy.filter_width = .01; sc.view_settings.view_transform = "Raw"; sc.render.filepath = base + ".facts.png"; bpy.ops.render.render(write_still=True)
FACT = {}
def facts(m_):
    if m_ not in FACT:
        m = FACT[m_] = bpy.data.materials.new("fact " + m_); m.use_nodes = True; t = m.node_tree; n = t.nodes.new; e = n("ShaderNodeEmission"); c = n("ShaderNodeCombineColor"); c.inputs[0].default_value = PART[m_] * 16 / 255; cd = n("ShaderNodeCameraData"); r = n("ShaderNodeMapRange"); r.inputs[1].default_value = 9.0; r.inputs[2].default_value = 11.0; t.links.new(cd.outputs["View Z Depth"], r.inputs[0]); t.links.new(r.outputs[0], c.inputs[1]); t.links.new(c.outputs[0], e.inputs[0]); t.links.new(e.outputs[0], t.nodes["Material Output"].inputs[0])
    return FACT[m_]
WORLD = bpy.data.worlds.new("w"); WORLD.use_nodes = True; t = WORLD.node_tree; c = t.nodes.new("ShaderNodeTexCoord"); s = t.nodes.new("ShaderNodeSeparateXYZ"); r = t.nodes.new("ShaderNodeValToRGB"); m = t.nodes.new("ShaderNodeMapRange"); m.inputs[1].default_value = -1
for a, b in ((c.outputs["Generated"], s.inputs[0]), (s.outputs[2], m.inputs[0]), (m.outputs[0], r.inputs[0]), (r.outputs[0], t.nodes["Background"].inputs[0])): t.links.new(a, b)
WORLD.cycles.sampling_method = "MANUAL"; WORLD.cycles.sample_map_resolution = 128; t.nodes["Background"].inputs[1].default_value = .75; e = r.color_ramp.elements; e[0].color = (.05,) * 3 + (1,); e[1].color = (.35,) * 3 + (1,)
for p, col in ((.46, .16), (.51, .95), (.66, .55)): e.new(p).color = (col, col, col, 1)
os.makedirs("/work/out/layers", exist_ok=True)
for frame in only:
    for o in list(bpy.data.objects): bpy.data.objects.remove(o)
    for me in list(bpy.data.meshes): bpy.data.meshes.remove(me)
    R.seed(zlib.crc32(layer.encode())); b, _, o = name.partition("_"); setup(POSES[frame], b if kind == "body" else "b" if kind != "left" else "b"); ghosts()
    {"body": lambda: body(o), "head": lambda: head_(name), "back": lambda: back(name), "gear": lambda: back(name), "weapon": lambda: weapon(name), "left": lambda: left(name)}[kind](); shoot(); print("done", layer, frame, flush=True)
