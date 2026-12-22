"""What every coded figure shares: materials, bent surfaces, simulated cloth, light and camera.
Metres; a figure faces -y, its right hand is at -x."""
import math, os, random
import bpy
from mathutils import Vector as V, Matrix, noise
R = random.Random(5); tau, pi = math.tau, math.pi
bpy.ops.wm.read_factory_settings(use_empty=True); sc = bpy.context.scene
MATS = {}; CUR = [Matrix.Identity(4)]                            # CUR: where the pieces being made go (a leaning body, a turned head)


def mat(name):
    if name in MATS: return MATS[name]
    col, metal, rough, scale, bump = {"steel": ((.31, .33, .37), .85, .36, 9, .22), "dark": ((.24, .25, .28), .8, .42, 14, .15), "brass": ((.80, .53, .20), .85, .32, 14, .1), "red": ((.21, .016, .018), 0, 1, 26, .5), "plume": ((.34, .02, .018), 0, .8, 40, .2),
        "blue": ((.05, .10, .17), 0, .9, 30, .35), "leather": ((.17, .075, .03), 0, .6, 22, .5), "grip": ((.09, .04, .02), 0, .6, 60, .5), "void": ((.004, .004, .005), 0, 1, 1, 0), "blade": ((.68, .71, .76), .9, .22, 5, .04), "teal": ((.022, .085, .092), 0, 1, 30, .5), "tealin": ((.012, .04, .045), 0, 1, 30, .5), "cream": ((.50, .39, .24), 0, 1, 34, .5), "brown": ((.10, .055, .03), 0, .95, 30, .5), "hair": ((.34, .16, .05), 0, .55, 60, .1), "eye": ((.75, .72, .68), 0, .25, 1, 0), "iris": ((.05, .16, .14), 0, .2, 1, 0), "wood": ((.16, .085, .035), 0, .7, 30, .6),
        "skin": ((1, 1, 1), 0, .55, 90, .06), "crystal": ((.1, .5, .55), 0, .15, 1, 0), "mail": ((.27, .28, .31), .75, .45, 110, .9)}[name]
    if name == "teal" and os.environ.get("CAPE"): col = tuple(float(x) for x in os.environ["CAPE"].split(","))        # CAPE=r,g,b: another cape
    m = MATS[name] = bpy.data.materials.new(name); m.use_nodes = True; t = m.node_tree; n = t.nodes.new; ln = t.links.new; b = t.nodes["Principled BSDF"]; b.inputs["Metallic"].default_value = metal; b.inputs["Specular IOR Level"].default_value = 0 if name in ("red", "blue", "plume", "teal", "tealin", "cream", "brown") else .3
    c = n("ShaderNodeTexCoord"); x = n("ShaderNodeTexNoise"); x.inputs["Scale"].default_value = scale; x.inputs["Detail"].default_value = 5; ln(c.outputs["Object"], x.inputs["Vector"])
    big = n("ShaderNodeTexNoise"); big.inputs["Scale"].default_value = 5; big.inputs["Detail"].default_value = 3; ln(c.outputs["Object"], big.inputs["Vector"])
    r = n("ShaderNodeMapRange"); r.inputs[1].default_value = .3; r.inputs[2].default_value = .7; r.inputs[3].default_value = .42; r.inputs[4].default_value = 1.25; ln(big.outputs[0], r.inputs[0])
    ao = n("ShaderNodeAmbientOcclusion"); ao.samples = 6; ao.inputs["Distance"].default_value = .13 if name in ("red", "blue", "teal", "tealin", "cream") else .012 if name == "skin" else .07; mu = n("ShaderNodeMath"); mu.operation = "MULTIPLY"; ln(ao.outputs["AO"], mu.inputs[0]); ln(r.outputs[0], mu.inputs[1])
    s = n("ShaderNodeVectorMath"); s.operation = "SCALE"; s.inputs[0].default_value = col; ln(mu.outputs[0], s.inputs["Scale"]); ln(s.outputs[0], b.inputs["Base Color"])
    q = n("ShaderNodeMapRange"); q.inputs[3].default_value = rough * .75; q.inputs[4].default_value = min(1, rough * 1.4); ln(x.outputs[0], q.inputs[0]); ln(q.outputs[0], b.inputs["Roughness"])
    if name == "skin":                                              # the colour is painted on the points; light goes in a little
        for l in list(b.inputs["Base Color"].links): t.links.remove(l)
        vc = n("ShaderNodeVertexColor"); vc.layer_name = "col"; ln(vc.outputs[0], b.inputs["Base Color"]); b.inputs["Subsurface Weight"].default_value = .25; b.inputs["Subsurface Radius"].default_value = (.012, .004, .002)
    if name == "crystal": b.inputs["Emission Color"].default_value = (.12, .85, .9, 1); b.inputs["Emission Strength"].default_value = 1.1
    if bump:
        bu = n("ShaderNodeBump"); bu.inputs["Strength"].default_value = bump; bu.inputs["Distance"].default_value = .006
        if name == "mail": w = n("ShaderNodeTexVoronoi"); w.inputs["Scale"].default_value = scale; ln(c.outputs["Object"], w.inputs["Vector"]); ln(w.outputs[0], bu.inputs["Height"])
        else: ln(x.outputs[0], bu.inputs["Height"])
        ln(bu.outputs[0], b.inputs["Normal"])
    return m


SKIN = (.74, .42, .28)


def obj(m, vs, fs, thick=0, sub=1, col=None):
    me = bpy.data.meshes.new(m); me.from_pydata([tuple(CUR[0] @ V(v)) for v in vs], [], fs); me.update(); me.polygons.foreach_set("use_smooth", [True] * len(me.polygons)); me.materials.append(mat(m))
    o = bpy.data.objects.new(m, me); sc.collection.objects.link(o)
    if m == "skin": a = me.color_attributes.new("col", "FLOAT_COLOR", "POINT"); [setattr(a.data[i], "color", (*(col(vs[i]) if col else SKIN), 1)) for i in range(len(vs))]
    if thick: s = o.modifiers.new("t", "SOLIDIFY"); s.thickness = thick; s.offset = 1; s.use_even_offset = False
    if sub: s = o.modifiers.new("s", "SUBSURF"); s.levels = s.render_levels = sub
    return o


def grid(m, f, nu, nv, wrap=False, thick=0, sub=1, skip=None, col=None):
    cu = nu if wrap else nu + 1; vs = [V(f(i / nu, j / nv)) for j in range(nv + 1) for i in range(cu)]
    fs = [[j * cu + i, j * cu + (i + 1) % cu, (j + 1) * cu + (i + 1) % cu, (j + 1) * cu + i] for j in range(nv) for i in range(nu) if not (skip and skip((i + .5) / nu, (j + .5) / nv))]
    return obj(m, vs, fs, thick, sub, col)


def loft(m, rings, n=18, x=(1, 0, 0), mod=None, thick=0, sub=1, cap=True):
    """rings: (centre, half width, half depth). x: the direction of the width."""
    c = [V(r[0]) for r in rings]; vs = []
    for i, (_, a, b) in enumerate(rings):
        d = (c[min(i + 1, len(c) - 1)] - c[max(i - 1, 0)]).normalized(); X = V(x); X = (X - d * X.dot(d)).normalized(); Y = d.cross(X)
        for k in range(n):
            t = k * tau / n; g = mod(t, i / (len(rings) - 1)) if mod else 1; vs.append(c[i] + X * a * g * math.cos(t) + Y * b * g * math.sin(t))
    fs = [[i * n + k, i * n + (k + 1) % n, (i + 1) * n + (k + 1) % n, (i + 1) * n + k] for i in range(len(rings) - 1) for k in range(n)]
    if cap and not thick: fs += [list(range(n))[::-1], [(len(rings) - 1) * n + k for k in range(n)]]
    return obj(m, vs, fs, thick, sub)


def tube(m, pts, r, n=8, taper=1., close=False):
    pts = [V(p) for p in pts] + ([V(pts[0])] if close else []); L = len(pts) - 1; d = pts[1] - pts[0]; x = V((0, 0, 1)) if abs(d.normalized().z) < .8 else V((1, 0, 0))
    return loft(m, [(p, r * (1 + (taper - 1) * i / L), r * (1 + (taper - 1) * i / L)) for i, p in enumerate(pts)], n, x)


def ball(m, c, r, n=14):
    r = r if isinstance(r, tuple) else (r,) * 3; return grid(m, lambda u, v: (c[0] + r[0] * math.sin(pi * (v * .98 + .01)) * math.cos(u * tau), c[1] + r[1] * math.sin(pi * (v * .98 + .01)) * math.sin(u * tau), c[2] + r[2] * math.cos(pi * (v * .98 + .01))), n, n // 2, True)


def bend(a, b, l1, l2, pole):                                      # where the elbow or knee is
    a, b = V(a), V(b); d = b - a; L = min(d.length, l1 + l2 - .002); d.normalize(); k = (l1 * l1 - l2 * l2 + L * L) / (2 * L); p = V(pole); p = (p - d * p.dot(d)).normalized(); return a + d * k + p * math.sqrt(max(0, l1 * l1 - k * k))


def along(a, b, *rs): a, b = V(a), V(b); return [(a.lerp(b, t), w, h) for t, w, h in rs]



def solid(o): o.modifiers.new("c", "COLLISION"); o.collision.thickness_outer = .012; o.collision.cloth_friction = 12; o.hide_render = True; return o


def cloth(m, f, nu, nv, wrap=False, thick=.005, pin=1, wind=(0, 0, 0), frames=26, stiff=6., lining=None):
    """A sheet that really falls: gravity (and wind) on it for a second, held at its first rows, stopped by the solid() shapes."""
    o = grid(m, f, nu, nv, wrap, 0, 0); cu = nu if wrap else nu + 1; g = o.vertex_groups.new(name="pin"); g.add(list(range(cu * pin)), 1, "REPLACE")
    c = o.modifiers.new("cloth", "CLOTH"); s = c.settings; s.quality = 6; s.mass = .25; s.tension_stiffness = s.compression_stiffness = 25; s.shear_stiffness = 8; s.bending_stiffness = stiff * .1; s.vertex_group_mass = "pin"; s.air_damping = 2; c.collision_settings.distance_min = .008; c.point_cache.frame_end = frames
    sc.gravity = (wind[0], wind[1], -9.8 + wind[2])
    for i in range(1, frames + 1): sc.frame_set(i)
    me = bpy.data.meshes.new_from_object(o.evaluated_get(bpy.context.evaluated_depsgraph_get())); vs = [v.co.copy() for v in me.vertices]; o.modifiers.clear(); o.data = me; o.vertex_groups.clear()
    s = o.modifiers.new("t", "SOLIDIFY"); s.thickness = thick; s = o.modifiers.new("s", "SUBSURF"); s.levels = s.render_levels = 1
    sc.frame_set(1); return [vs[j * cu:(j + 1) * cu] for j in range(nv + 1)]


def raw(m, pts, r, n=6, close=False): keep = CUR[0]; CUR[0] = Matrix.Identity(4); o = tube(m, pts, r, n, close=close); CUR[0] = keep; return o


def shoot(out, high, samples=24, az=-38, H=2.06, W=1.5, mid=(0, 0, .955)):
    """Sun from the upper left like the paintings, something for steel to reflect, and the picture."""
    AZ, EL = math.radians(az), math.radians(7); back = V((math.sin(AZ) * math.cos(EL), -math.cos(AZ) * math.cos(EL), math.sin(EL))); q = back.to_track_quat("Z", "Y"); X, U = q @ V((1, 0, 0)), q @ V((0, 1, 0))
    def light(d, e, c, ang):
        l = bpy.data.lights.new("s", "SUN"); l.energy = e; l.color = c; l.angle = math.radians(ang); o = bpy.data.objects.new("s", l); o.rotation_euler = V(d).to_track_quat("Z", "Y").to_euler(); sc.collection.objects.link(o)
    light(-X * .75 + back * .55 + V((0, 0, .85)), 4.2, (1, .84, .62), 3); light(X * .9 - back * .5 + V((0, 0, .35)), 1.1, (.55, .72, 1), 12)
    w = bpy.data.worlds.new("w"); sc.world = w; w.use_nodes = True; t = w.node_tree; c = t.nodes.new("ShaderNodeTexCoord"); s = t.nodes.new("ShaderNodeSeparateXYZ"); r = t.nodes.new("ShaderNodeValToRGB"); t.links.new(c.outputs["Generated"], s.inputs[0])
    m = t.nodes.new("ShaderNodeMapRange"); m.inputs[1].default_value = -1; t.links.new(s.outputs[2], m.inputs[0]); t.links.new(m.outputs[0], r.inputs[0]); t.links.new(r.outputs[0], t.nodes["Background"].inputs[0]); t.nodes["Background"].inputs[1].default_value = .8   # warm field below, bright horizon, blue above: steel needs something to reflect
    e = r.color_ramp.elements; e[0].color = (.10, .06, .02, 1); e[1].color = (.20, .36, .62, 1)
    for p, col in ((.46, (.30, .19, .06, 1)), (.51, (1.0, .92, .72, 1)), (.66, (.42, .58, .78, 1))): e.new(p).color = col
    cam = bpy.data.cameras.new("c"); cam.type = "ORTHO"; cam.ortho_scale = max(H, W); co = bpy.data.objects.new("c", cam); sc.collection.objects.link(co); sc.camera = co; co.rotation_euler = q.to_euler(); co.location = V(mid) + back * 10
    sc.render.resolution_y = high; sc.render.resolution_x = round(high * W / H); sc.render.engine = "CYCLES"; cy = sc.cycles; cy.samples = samples; cy.use_denoising = True; cy.max_bounces = 4; sc.render.film_transparent = True; sc.view_settings.view_transform = "Standard"; sc.render.image_settings.color_mode = "RGBA"; sc.render.threads_mode = "FIXED"; sc.render.threads = 2; sc.render.filepath = out; bpy.ops.render.render(write_still=True)
    if os.environ.get("PARTS"):                                     # PARTS=1: also a map of which pixel is which part, to recolour without Blender
        ID = {"teal": (1, 0, 0), "tealin": (1, 0, 0), "cream": (0, 1, 0), "brown": (0, 0, 1), "hair": (1, 1, 0), "skin": (1, 0, 1), "leather": (0, 1, 1)}
        for name, m in MATS.items(): t = m.node_tree; e = t.nodes.new("ShaderNodeEmission"); e.inputs[0].default_value = (*ID.get(name, (1, 1, 1)), 1); t.links.new(e.outputs[0], t.nodes["Material Output"].inputs[0])
        cy.samples = 1; cy.use_denoising = False; cy.pixel_filter_type = "BOX"; cy.filter_width = .01; sc.render.filepath = out.replace(".png", "-parts.png"); bpy.ops.render.render(write_still=True)
    if os.environ.get("BLEND"): bpy.ops.wm.save_as_mainfile(filepath=out.replace(".png", ".blend"), compress=True)      # BLEND=1: also a file to open in Blender
