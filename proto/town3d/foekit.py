"""The workshop for enemies: materials, small shapes, light and camera. Every enemy is a sculpture of its own in foes/THEME.py.
Metres. A foe faces -y, stands on z 0 around the origin, and its right side (-x) is towards the camera. The picture is mirrored
at the end, so it faces left on the lane. python foekit.py THEME[:FOE,FOE] renders; use foes.sh, not this."""
import importlib.util, os, sys, zlib
import figure
from figure import *
from mathutils import noise
DRAFT = bool(os.environ.get("DRAFT")); OVER, PPM, FW, FH = 2 if DRAFT else 3, 72, 300, 274; MID = V((0, -.1, FH / PPM / 2 - .16 - 24 / PPM)); FRAMES = ["idle", "idle2", "windup", "slam", "hurt", "exposed"]
only = os.environ["FRAMES"].split(",") if os.environ.get("FRAMES") else FRAMES
E = Matrix.Identity(4); T = Matrix.Translation; Sc = lambda k: Matrix.Diagonal((k, k, k, 1)); Ro = lambda d, a: Matrix.Rotation(math.radians(d), 4, a)

class Pose:
    """p.fr is the frame. p(idle, windup=.., slam=.., hurt=.., exposed=.., idle2=..) picks this frame's value; what isn't given is idle's."""
    def __init__(self, fr): self.fr = fr
    def __call__(self, idle, **k): return k.get(self.fr, idle)
class at:
    """with at(T(..) @ Ro(..)): everything made inside is moved and turned by that, on top of what is already set."""
    def __init__(self, m): self.m = m
    def __enter__(self): self.keep = CUR[0]; CUR[0] = self.keep @ self.m
    def __exit__(self, *a): CUR[0] = self.keep
HERE = {}
ZOOM = {"ash-ogre": 1.08, "manor-house": 1.3, "grove-elderoak": 1.1, "frost-drifthag": 1.12}     # too big for the picture: the camera steps back this much
def foe(title, trait):                                              # trait: hide, relentless, cruel or gate (a gatekeeper)
    def d(f): HERE[f.__name__] = (title, trait, f); return f
    return d

MATERIALS = {k: tuple(v.split()) for k, v in {
    "void": "07060a matte", "grip": "3a2a22 matte", "wood": "7a5534 matte", "darkwood": "4e3828 matte", "bone": "d9cba6 matte", "oldbone": "a8966e matte", "iron": "7d8592 metal", "black": "3c3f4c metal", "steel": "b4bcc8 metal", "rust": "95603c metal", "brass": "cf9d45 metal", "gold": "e8bc50 metal", "copper": "bf7048 metal", "verdigris": "5f9a86 metal",
    "blood": "8e2224 matte", "cloth_b": "5a4634 matte", "cloth_w": "cfc3a8 matte", "cloth_g": "4e6240 matte", "cloth_r": "8a2a26 matte", "cloth_v": "57406f matte", "cloth_n": "34425f matte", "cloth_k": "35313c matte", "cloth_y": "b98a3a matte", "cloth_t": "2f6a6a matte", "cloth_grey": "77757a matte", "leather": "7d5232 matte",
    "teal": "7cf0ea glow", "ember": "ff8a2a glow", "fire": "ffc04a glow", "red": "ff4a38 glow", "violet": "c07aff glow", "green": "a6f25c glow", "ice_g": "b4ecff glow", "yellow": "ffe060 glow", "white": "fff6dc glow", "pink": "ff8ad0 glow",
    "peach": "c98f6c matte", "pale": "b9ab98 matte", "tan": "a87750 matte", "goblin": "7f9a48 matte", "troll": "6b8060 matte", "swamp": "56703e wet", "toad": "7d7a3c wet", "leech": "6a3a44 wet", "rot": "8a9670 matte", "drowned": "7fa09a wet", "scale_g": "3f7a50 wet", "scale_b": "35688c wet", "scale_r": "a03a2c wet", "scale_k": "3d3a4a wet", "scale_s": "b89a5c wet", "belly": "c9b880 matte",
    "furbrown": "7a5434 matte", "furdark": "4a3a34 matte", "furgrey": "85827e matte", "furwhite": "dfe4ea matte", "furred": "a8542c matte", "furblack": "36323c matte", "furtan": "b58e58 matte", "stone": "8b8780 matte", "darkstone": "5c5a64 matte", "sandstone": "c4a068 matte", "mossy": "6c7a4e matte", "ashrock": "56494a matte", "magma": "ff6a1e glow", "coal": "3a3033 matte", "ash": "8d8580 matte", "moss": "6f9038 matte", "leaf": "5c8a36 matte", "bark": "6e4e34 matte", "darkbark": "4a3a34 matte", "blightbark": "625068 matte", "birch": "c9c2b0 matte", "cap_r": "b8362c matte", "cap_v": "7a4a9a matte", "cap_b": "3f7fa8 glass", "petal": "c0447a matte", "petal2": "e08aa8 matte",
    "ice": "9fd0ea glass", "deepice": "5a94c8 glass", "snow": "e6eef6 matte", "frostcloth": "6c88a6 matte", "amethyst": "9a5cd0 glass", "emerald": "3fae78 glass", "ruby": "cc3450 glass", "citrine": "e0a83c glass", "nullskin": "4a3a66 matte", "nullcloth": "3c2f58 matte", "nullshard": "7a58c0 glass", "nullbone": "9d92b8 matte", "ghost": "a8d8d0 ghost", "ghostcloth": "6f9c9c ghost", "ghostpale": "c8d4e4 ghost", "ghostblue": "6c8cc0 ghost",
    "coral": "e0705c matte", "shell_o": "c8643a wet", "jelly": "8a6ad0 glass", "jellyp": "d880b8 glass", "fishskin": "5a8a98 wet", "shark": "76879a wet", "wrap": "c8b48a matte", "lapis": "2f56a8 matte", "carapace": "3a4a3c wet", "chitin_r": "8a3626 wet", "chitin_k": "38323e wet", "chitin_y": "d8a02c wet", "chitin_g": "6a8c38 wet", "chitin_b": "3c5a8c wet", "grub": "d8c090 wet", "film": "c4d4d0 glass", "demon": "a23a30 matte", "demondark": "5e2830 matte", "flayed": "b04a42 wet", "cloud": "8c98b4 matte", "storm": "5a6a94 ghost", "sand": "d4ae6c matte", "slime_g": "6cb848 glass", "slime_b": "4a9ac8 glass", "slime_r": "b83048 glass", "water": "4a90b8 glass", "wax": "e6d8b0 matte", "pumpkin": "d8742a matte", "straw": "d0a84c matte", "parchment": "d8c498 matte"}.items()}

# --- materials: a colour as you'd pick it on a screen, and a kind ---------------------------------------------------------------
MADE = {}
def fmat(name):
    if name in MADE: return MADE[name]
    h, kind = MATERIALS[name] if name in MATERIALS else name.split(); lin = lambda c: c / 12.92 if c <= .04045 else ((c + .055) / 1.055) ** 2.4
    col = tuple(lin(int(h[i:i + 2], 16) / 255) for i in (0, 2, 4)); m = MADE[name] = bpy.data.materials.new(name); m.use_nodes = True; t = m.node_tree; n = t.nodes.new; ln = t.links.new; b = t.nodes["Principled BSDF"]
    b.inputs["Metallic"].default_value = .75 if kind == "metal" else 0; b.inputs["Roughness"].default_value = {"metal": .38, "wet": .28, "glass": .16}.get(kind, .9); b.inputs["Specular IOR Level"].default_value = {"metal": .4, "wet": .6, "glass": .7}.get(kind, .1)
    if kind == "glow": b.inputs["Base Color"].default_value = (*col, 1); b.inputs["Emission Color"].default_value = (*col, 1); b.inputs["Emission Strength"].default_value = 1.5; return m
    c = n("ShaderNodeTexCoord"); x = n("ShaderNodeTexNoise"); x.inputs["Scale"].default_value = 8; x.inputs["Detail"].default_value = 4; ln(c.outputs["Object"], x.inputs["Vector"])
    r = n("ShaderNodeMapRange"); r.inputs[1].default_value = .3; r.inputs[2].default_value = .7; r.inputs[3].default_value = .62; r.inputs[4].default_value = 1.3; ln(x.outputs[0], r.inputs[0])
    ao = n("ShaderNodeAmbientOcclusion"); ao.samples = 4; ao.inputs["Distance"].default_value = .1; mu = n("ShaderNodeMath"); mu.operation = "MULTIPLY"; ln(ao.outputs["AO"], mu.inputs[0]); ln(r.outputs[0], mu.inputs[1])
    s = n("ShaderNodeVectorMath"); s.operation = "SCALE"; s.inputs[0].default_value = col; ln(mu.outputs[0], s.inputs["Scale"]); ln(s.outputs[0], b.inputs["Base Color"])
    if kind in ("glass", "ghost"): ln(s.outputs[0], b.inputs["Emission Color"]); b.inputs["Emission Strength"].default_value = .45
    return m
figure.mat = fmat

# --- small shapes ---------------------------------------------------------------------------------------------------------------
def flat(o): o.data.polygons.foreach_set("use_smooth", [False] * len(o.data.polygons)); return o
def chunk(m, c, r, n=9, rough=.22):                                 # a broken stone
    c = V(c); r = r if isinstance(r, tuple) else (r,) * 3; q = V((R.random() * 50, R.random() * 50, R.random() * 50))
    def f(u, v): d = V((math.sin(pi * (v * .96 + .02)) * math.cos(u * tau), math.sin(pi * (v * .96 + .02)) * math.sin(u * tau), math.cos(pi * (v * .96 + .02)))); k = 1 + rough * 1.6 * noise.noise(d * 1.7 + q); return c + V((d.x * r[0], d.y * r[1], d.z * r[2])) * k
    return flat(grid(m, f, n, max(4, n // 2 + 1), True, sub=0))
def spike(m, a, b, r, n=6, curve=(0, 0, 0)): a, b, c = V(a), V(b), V(curve); return loft(m, [(a.lerp(b, t) + c * math.sin(pi * t * .9), r * (1 - t) ** .8 + .002, r * (1 - t) ** .8 + .002) for t in (0, .25, .5, .75, 1)], n, perp(b - a), sub=0 if n < 6 else 1)
def perp(d): d = V(d).normalized(); x = d.cross(V((0, 0, 1)) if abs(d.z) < .8 else V((0, 1, 0))); return x.normalized()
def slab(m, O, A, B, pts, th=.02):                                  # a flat outline with some thickness: blades, ears, wings, shields
    O, A, B = V(O), V(A).normalized(), V(B); N = A.cross(B).normalized(); B = N.cross(A).normalized(); k = len(pts); vs = [O + A * a + B * b + N * th * s / 2 for s in (-1, 1) for a, b in pts]
    return flat(obj(m, vs, [list(range(k))[::-1], list(range(k, 2 * k))] + [[i, (i + 1) % k, k + (i + 1) % k, k + i] for i in range(k)], sub=0))
def crystal(m, a, b, r, n=5): a, b = V(a), V(b); return flat(loft(m, [(a, r * .7, r * .7), (a.lerp(b, .15), r, r), (a.lerp(b, .72), r * .8, r * .8), (b, .004, .004)], n, perp(b - a), sub=0))
def path(pts, k=5):                                                 # a smooth line through points
    p = [V(q) for q in pts]; p = [p[0] * 2 - p[1]] + p + [p[-1] * 2 - p[-2]]; o = []
    for i in range(1, len(p) - 2):
        for j in range(k): t = j / k; o.append(((p[i] * 2) + (p[i + 1] - p[i - 1]) * t + (p[i - 1] * 2 - p[i] * 5 + p[i + 1] * 4 - p[i + 2]) * t * t + (p[i] * 3 - p[i - 1] - p[i + 1] * 3 + p[i + 2]) * t ** 3) * .5)
    return o + [p[-2]]
def worm(m, pts, rad, n=14, k=5, mod=None): p = path(pts, k); L = len(p) - 1; return loft(m, [(q, max(.003, rad(i / L)), max(.003, rad(i / L))) for i, q in enumerate(p)], n, perp(p[1] - p[0]) if abs((p[1] - p[0]).normalized().x) > .8 else (1, 0, 0), mod=mod)
def eye(m, c, r): ball(m, c, r, 8)
def tufts(m, base, d, l, r, n, spread=.4):                          # fur, thorns, grass: base() gives a point and its outward direction
    for _ in range(n): p, o = base(); q = (V(d) * (1 - spread) + V(o) * spread + V((R.gauss(0, .16), R.gauss(0, .16), R.gauss(0, .16)))).normalized(); e = l * R.uniform(.6, 1.2); STR.setdefault(m, []).append((p, p + q * e, r))
STR = {}
def flush():
    for m, L in STR.items():
        vs, fs = [], []
        for a, b, r in L:
            d = (b - a).normalized(); x = perp(d); y = d.cross(x); k = len(vs); vs += [a + (x * math.cos(q) + y * math.sin(q)) * r for q in (0, 2.09, 4.19)] + [a.lerp(b, .55) + V((0, 0, -.12 * (b - a).length)) * 0 + (x * math.cos(q) + y * math.sin(q)) * r * .7 for q in (0, 2.09, 4.19)] + [b]
            fs += [[k + i, k + (i + 1) % 3, k + 3 + (i + 1) % 3, k + 3 + i] for i in range(3)] + [[k + 3 + i, k + 3 + (i + 1) % 3, k + 6] for i in range(3)]
        keep = CUR[0]; CUR[0] = E; obj(m, vs, fs, sub=0); CUR[0] = keep
    STR.clear()
here = lambda p: CUR[0] @ V(p)
turn = lambda d: (CUR[0].to_3x3() @ V(d)).normalized()

def rag(m, c0, r0, c1, r1, folds=9, tear=.25, thick=.007, amp=.13, seed=0, arc=(0, 1), sub=1):      # hanging cloth with a torn hem
    c0, c1 = V(c0), V(c1)
    def f(u, v):
        a = (arc[0] + (arc[1] - arc[0]) * u) * tau; q = noise.noise(V((math.cos(a) * 2.6, math.sin(a) * 2.6, seed))); j = abs(math.sin(a * folds * .5 + seed)) * .6 + abs(noise.noise(V((a * 5, seed, 0)))) * .9; w = v * (1 - tear * j * v)
        c = c0.lerp(c1, w); k = w ** .8; g = 1 + amp * k * (math.sin(a * folds + 2 * math.sin(2 * w + seed)) + 1.4 * q); return c + V((math.cos(a) * (r0[0] + (r1[0] - r0[0]) * k) * g, math.sin(a) * (r0[1] + (r1[1] - r0[1]) * k) * g, 0))
    return grid(m, f, 64, 14, arc == (0, 1), thick, 0)


def shoot(out, k=1.):
    AZ, EL = math.radians(-42), math.radians(7); bk = V((math.sin(AZ) * math.cos(EL), -math.cos(AZ) * math.cos(EL), math.sin(EL))); q = bk.to_track_quat("Z", "Y"); X = q @ V((1, 0, 0))
    def light(d, e, c, ang): l = bpy.data.lights.new("s", "SUN"); l.energy = e; l.color = c; l.angle = math.radians(ang); o = bpy.data.objects.new("s", l); o.rotation_euler = V(d).to_track_quat("Z", "Y").to_euler(); sc.collection.objects.link(o)
    light(X * .75 + bk * .6 + V((0, 0, .85)), 4.0, (1, .9, .74), 3); light(-X * .9 - bk * .5 + V((0, 0, .35)), 1.5, (.55, .75, 1), 12); light(-X * .5 + bk + V((0, 0, .1)), .5, (.8, .85, 1), 30); sc.world = WORLD      # mirrored later: the sun ends up on the upper left
    cam = bpy.data.cameras.new("c"); cam.type = "ORTHO"; cam.ortho_scale = FW / PPM * k; co = bpy.data.objects.new("c", cam); sc.collection.objects.link(co); sc.camera = co; co.rotation_euler = q.to_euler(); co.location = V((MID.x, MID.y, MID.z * k)) + bk * 10
    me = bpy.data.meshes.new("floor"); me.from_pydata([(-9, -9, -.04), (9, -9, -.04), (9, 9, -.04), (-9, 9, -.04)], [], [[0, 1, 2, 3]]); fl = bpy.data.objects.new("floor", me); sc.collection.objects.link(fl); fl.is_holdout = True      # hides what goes into the ground
    fl.visible_shadow = fl.visible_diffuse = fl.visible_glossy = fl.visible_transmission = False
    sc.render.resolution_x, sc.render.resolution_y = FW * OVER, FH * OVER; sc.render.engine = "CYCLES"; cy = sc.cycles; cy.samples = 4 if DRAFT else 8; cy.use_adaptive_sampling = False; cy.use_denoising = False; cy.max_bounces = 3; cy.filter_width = 1.2; sc.render.film_transparent = True; sc.view_settings.view_transform = "Standard"; sc.render.image_settings.color_mode = "RGBA"; sc.render.threads_mode = "FIXED"; sc.render.threads = 1; sc.render.filepath = out; bpy.ops.render.render(write_still=True)
WORLD = bpy.data.worlds.new("w"); WORLD.use_nodes = True; t = WORLD.node_tree; c = t.nodes.new("ShaderNodeTexCoord"); s_ = t.nodes.new("ShaderNodeSeparateXYZ"); r_ = t.nodes.new("ShaderNodeValToRGB"); m_ = t.nodes.new("ShaderNodeMapRange"); m_.inputs[1].default_value = -1
for a, b in ((c.outputs["Generated"], s_.inputs[0]), (s_.outputs[2], m_.inputs[0]), (m_.outputs[0], r_.inputs[0]), (r_.outputs[0], t.nodes["Background"].inputs[0])): t.links.new(a, b)
WORLD.cycles.sampling_method = "MANUAL"; WORLD.cycles.sample_map_resolution = 128; t.nodes["Background"].inputs[1].default_value = .8; e = r_.color_ramp.elements; e[0].color = (.07, .06, .08, 1); e[1].color = (.30, .38, .52, 1)
for p_, col in ((.46, (.18, .16, .15, 1)), (.51, (.95, .92, .85, 1)), (.66, (.5, .57, .7, 1))): e.new(p_).color = col


if __name__ == "__main__":
    sys.modules["foekit"] = sys.modules["__main__"]; import traceback; os.makedirs("/work/out/foes", exist_ok=True)
    for a in sys.argv[1:]:
        th, _, some = a.partition(":"); HERE.clear(); sp = importlib.util.spec_from_file_location("theme_" + th, f"/work/foes/{th}.py"); mod = importlib.util.module_from_spec(sp); sp.loader.exec_module(mod)
        for name, (title, trait, f) in list(HERE.items()):
            if some and name not in some.split(","): continue
            try:
                for fr in only:
                    for coll in (bpy.data.objects, bpy.data.meshes, bpy.data.lights, bpy.data.cameras):
                        for o in list(coll): coll.remove(o)
                    R.seed(zlib.crc32(name.encode())); CUR[0] = E; STR.clear(); f(Pose(fr)); flush(); shoot(f"/work/out/foes/{th}-{name}.{fr}.png", ZOOM.get(f"{th}-{name}", 1.))
                print("done", name, flush=True)
            except Exception: print("FAILED", name, flush=True); traceback.print_exc(file=sys.stdout)
