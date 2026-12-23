# Puts the lane's scenery and enemies into the game (docs/design/guild.md, "The look"). Run here: python3 -I bake_lane.py
# Scenery: places/LAND-NAME-N.jpg (FLUX, the nightly stock) and battle2.png -> art/scenes/, at two sizes; the page takes the
# smallest that covers. Enemies: the sculptures of ../town3d/foes -> art/foes/, a portrait each, and foes.json.
import json, os, shutil
from PIL import Image, ImageEnhance
os.chdir(os.path.dirname(os.path.abspath(__file__)))
ART = "../../internal/guildui/static/art/"; FOES = "../town3d/foes/"
SIGNED = {"ash-forge-2": (0, .955, .16, 1), "ash-village-2": (.9, .96, 1, 1), "marsh-chapel-2": (.84, .955, 1, 1), "marsh-landing-1": (.84, .95, 1, 1),
          "road-bridge-2": (0, .96, .1, 1), "edge-arches-2": (.88, .96, 1, 1), "edge-tower-2": (.88, .96, 1, 1)}   # a scribble in a corner: covered with the ground above it

def scene(path, n):
    im = Image.open(path).convert("RGB"); W, H = im.size
    if n in SIGNED:
        a, b, c, d = SIGNED[n]; x, y, X, Y = int(a * W), int(b * H), int(c * W), int(d * H)
        im.paste(im.crop((x, 2 * y - Y, X, y)).transpose(Image.FLIP_TOP_BOTTOM), (x, y))
    tone = lambda s: ImageEnhance.Contrast(ImageEnhance.Color(im.resize((s, s), Image.BOX)).enhance(1.1)).enhance(1.08)
    pal = tone(200).quantize(40, Image.MEDIANCUT, kmeans=3)                       # 40 colours, found on a small copy (slow on a big one)
    for s in (460, 720): tone(s).quantize(palette=pal, dither=Image.Dither.NONE).save(f"{ART}scenes/{n}-{s}.png", optimize=True)

os.makedirs(ART + "scenes", exist_ok=True); os.makedirs(ART + "foes", exist_ok=True)
for f in os.listdir(ART + "scenes"): os.remove(ART + "scenes/" + f)                  # all of it was written by this script
scene("battle2.png", "margin-orchard-1")
for f in sorted(os.listdir("places")): scene("places/" + f, f[:-4])

# where the face is (its middle, in the picture of the first frame); the portrait is 64 pixels around it
FACE = json.load(open("faces.json"))
S = json.load(open(FOES + "foes.json")); frames = S.pop("_frames"); out = {"_frames": frames}
BACK = {"margin": (116, 130, 104), "road": (128, 120, 104), "marsh": (92, 116, 108), "ash": (120, 88, 70), "edge": (86, 74, 112)}
LANDS = {"margin": ("wild", "grove", "hive"), "road": ("road", "manor", "peak"), "marsh": ("marsh", "sea", "crypt"),
         "ash": ("ash", "forge", "mine", "pit"), "edge": ("null", "frost", "tomb")}
for land, themes in LANDS.items():
    for k, m in S.items():
        if m["theme"] not in themes or k == "pit-gatelord": continue             # Vorrak holds the Shut Gate, in a picture of his own
        shutil.copy(f"{FOES}art/{k}.png", f"{ART}foes/{k}.png")
        im = Image.open(f"{FOES}art/{k}.png").convert("RGBA").crop((0, 0, m["w"], m["h"])); x, y = FACE[k]; bg = Image.new("RGBA", (64, 64), (*BACK[land], 255))
        face = im.crop((x - 32, y - 32, x + 32, y + 32)); bg.alpha_composite(face)
        bg.convert("RGB").resize((34, 34), Image.BOX).quantize(24, dither=Image.Dither.NONE).save(f"{ART}figures/face-{k}.png", optimize=True)
        out[k] = {"name": m["title"], "land": land, "trait": m["trait"], **{a: m[a] for a in ("w", "h", "ax", "ay")}}
# Vorrak was baked by hand from pit-gatelord (stronghold 1): his strip and portrait stay as they are
out["foe-vorrak"] = {"name": "Gate-Lord Vorrak", "land": "", "trait": "gate", "w": 242, "h": 194, "ax": 123.0, "ay": 171}
json.dump(out, open(ART + "foes/foes.json", "w"), separators=(",", ":"))
for d in ("scenes", "foes"): print(d, len(os.listdir(ART + d)), "files", sum(os.path.getsize(ART + d + "/" + f) for f in os.listdir(ART + d)) // 1024, "KB")
