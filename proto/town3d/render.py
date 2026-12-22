"""python render.py LEVEL PX_PER_M OUT [SAMPLES]: renders one level twice, the building alone and its shadow on the ground.
Every building has the same camera angle and the same sun. The picture is drawn 3 times larger than the pixel art."""
import sys, math, json, os
import bpy
from mathutils import Vector as V
from smithy import LEVELS

lv, ppm, out = int(sys.argv[1]), float(sys.argv[2]), sys.argv[3]; samples = int(sys.argv[4]) if len(sys.argv) > 4 else 40
OVER, AZ, EL = 3, math.radians(30), math.radians(float(os.environ.get('EL', 24)))                # from the front right, slightly above
bpy.ops.wm.read_factory_settings(use_empty=True); sc = bpy.context.scene


def material(name):
    if name in bpy.data.materials: return bpy.data.materials[name]
    m = bpy.data.materials.new(name); m.use_nodes = True; t = m.node_tree; b = t.nodes["Principled BSDF"]; n = t.nodes.new; ln = t.links.new
    b.inputs["Roughness"].default_value = .9; b.inputs["Specular IOR Level"].default_value = .15
    glow = {"coal": ((1, .15, .01), 1.5), "lit": ((1, .50, .13), .95), "flame": ((1, .22, .015), 1.25), "flamehot": ((1, .66, .12), 2.4)}
    if name in glow: b.inputs["Base Color"].default_value = (.1, .03, .01, 1); b.inputs["Emission Color"].default_value = (*glow[name][0], 1); b.inputs["Emission Strength"].default_value = glow[name][1]; return m
    if name == "glass": b.inputs["Base Color"].default_value = (.06, .13, .17, 1); b.inputs["Roughness"].default_value = .15; b.inputs["Specular IOR Level"].default_value = .8; return m
    if name == "soot": b.inputs["Base Color"].default_value = (.03, .025, .025, 1); return m
    c = n("ShaderNodeVertexColor"); c.layer_name = "tint"; col = c.outputs[0]
    # tints are given as they look on screen
    g = n("ShaderNodeGamma"); g.inputs[1].default_value = 1.6; ln(col, g.inputs[0]); col = g.outputs[0]
    tex = {"wood": "planks", "stone": "stone", "plaster": "plaster", "mortar": "stone"}.get(name)
    if tex:
        i = n("ShaderNodeTexImage"); i.image = bpy.data.images.load(f"/work/tex/{tex}.png", check_existing=True)
        gain = {"wood": 3.4, "stone": 1.3, "plaster": 1.25, "mortar": 1.0}[name]
        h = n("ShaderNodeHueSaturation"); h.inputs["Saturation"].default_value = .42 if name == "wood" else .5 if name in ("stone", "mortar") else .8; h.inputs["Value"].default_value = gain; ln(i.outputs[0], h.inputs["Color"])
        x = n("ShaderNodeMix"); x.data_type = "RGBA"; x.blend_type = "MULTIPLY"; x.inputs[0].default_value = 1; ln(h.outputs[0], x.inputs[6]); ln(col, x.inputs[7]); col = x.outputs[2]
        bu = n("ShaderNodeBump"); bu.inputs["Strength"].default_value = .5; bu.inputs["Distance"].default_value = .03; ln(i.outputs[0], bu.inputs["Height"]); ln(bu.outputs[0], b.inputs["Normal"])
    ao = n("ShaderNodeAmbientOcclusion"); ao.samples = 4; ao.inputs["Distance"].default_value = .35; ln(col, ao.inputs["Color"])
    p = n("ShaderNodeMix"); p.data_type = "RGBA"; p.blend_type = "MULTIPLY"; p.inputs[0].default_value = .6; ln(col, p.inputs[6]); ln(ao.outputs["Color"], p.inputs[7]); k = n("ShaderNodeMix"); k.data_type = "RGBA"; k.inputs[0].default_value = .55
    ln(col, k.inputs[6]); r = n("ShaderNodeMix"); r.data_type = "RGBA"; r.blend_type = "MULTIPLY"; r.inputs[0].default_value = 1; ln(col, r.inputs[6]); ln(ao.outputs["AO"], r.inputs[7]); ln(r.outputs[2], k.inputs[7]); ln(k.outputs[2], b.inputs["Base Color"])
    if name in ("iron", "gold"): b.inputs["Roughness"].default_value = .42; b.inputs["Specular IOR Level"].default_value = .7; b.inputs["Metallic"].default_value = .3
    return m


kit = LEVELS[lv](); kit.build(material); things = [o for o in bpy.data.objects if o.type == "MESH"]
gm = bpy.data.meshes.new("ground"); gm.from_pydata([(-40, -40, 0), (40, -40, 0), (40, 40, 0), (-40, 40, 0)], [], [[0, 1, 2, 3]]); ground = bpy.data.objects.new("ground", gm); sc.collection.objects.link(ground)
gmat = bpy.data.materials.new("g"); gmat.use_nodes = True; gmat.node_tree.nodes["Principled BSDF"].inputs["Base Color"].default_value = (.45, .30, .13, 1); gm.materials.append(gmat)
s = bpy.data.lights.new("sun", "SUN"); s.energy = 5.2; s.color = (1, .80, .54); s.angle = math.radians(1.2); so = bpy.data.objects.new("sun", s); so.rotation_euler = V((-.95, -.62, .92)).to_track_quat("Z", "Y").to_euler(); sc.collection.objects.link(so)
w = bpy.data.worlds.new("w"); sc.world = w; w.use_nodes = True; w.node_tree.nodes["Background"].inputs[0].default_value = (.46, .60, .82, 1); w.node_tree.nodes["Background"].inputs[1].default_value = .62

cam = bpy.data.cameras.new("c"); cam.type = "ORTHO"; co = bpy.data.objects.new("c", cam); sc.collection.objects.link(co); sc.camera = co
back = V((math.sin(AZ) * math.cos(EL), -math.cos(AZ) * math.cos(EL), math.sin(EL))); q = back.to_track_quat("Z", "Y"); co.rotation_euler = q.to_euler(); R, U = q @ V((1, 0, 0)), q @ V((0, 1, 0))
xs = [v.co.dot(R) for o in things for v in o.data.vertices]; ys = [v.co.dot(U) for o in things for v in o.data.vertices]; pad = .25
x0, x1, y0, y1 = min(xs) - pad, max(xs) + 3.8, min(ys) - .5, max(ys) + pad                 # room on the right for the shadow
wpx, hpx = round((x1 - x0) * ppm), round((y1 - y0) * ppm); x1, y1 = x0 + wpx / ppm, y0 + hpx / ppm
sc.render.resolution_x, sc.render.resolution_y = wpx * OVER, hpx * OVER; cam.ortho_scale = max(wpx, hpx) / ppm; cam.clip_end = 200
co.location = R * (x0 + x1) / 2 + U * (y0 + y1) / 2 + back * 60
json.dump({"w": wpx, "h": hpx, "ox": -x0 * ppm, "oy": y1 * ppm, "ppm": ppm}, open(out + ".json", "w"))   # where the point (0,0,0) is

sc.render.engine = "CYCLES"; c = sc.cycles; c.device = "CPU"; c.samples = samples; c.use_denoising = True; c.max_bounces = 4; c.use_adaptive_sampling = True; sc.render.film_transparent = True
sc.view_settings.view_transform = "Standard"; sc.view_settings.look = "None"; sc.render.image_settings.color_mode = "RGBA"; sc.render.threads_mode = "FIXED"; sc.render.threads = 3
ground.visible_camera = False; sc.render.filepath = out + ".png"; bpy.ops.render.render(write_still=True)
ground.visible_camera = True; ground.is_shadow_catcher = True; c.samples = 12; sc.render.filepath = out + "-shadow.png"; bpy.ops.render.render(write_still=True)
