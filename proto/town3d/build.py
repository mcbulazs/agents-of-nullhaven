# python3 -I build.py: the renders go to the game (internal/guildui/static/art/parts), with a copy for the try-out page in gen/. They become strips of seven frames at art-pixel size: red = part, green = light, blue = distance.
import glob, json, os, shutil
import numpy as np
from PIL import Image
F = ["idle", "idle2", "windup", "strike", "follow", "hurt", "recoil"]; W, H, O = 176, 176, 3; GAME = "../../internal/guildui/static/"; os.makedirs(GAME + "art/parts", exist_ok=True); total = 0
def small(base):
    a = np.asarray(Image.open(base + ".facts.png").convert("RGBA")).astype(int); g = np.asarray(Image.open(base + ".shade.png").convert("RGBA")).astype(float); cut = lambda x: x.reshape(H, O, W, O).transpose(0, 2, 1, 3).reshape(H, W, O * O)
    part = np.where(a[..., 3] > 127, np.round(a[..., 0] / 16), 0).astype(int); part, dep, lum = cut(part), cut(a[..., 1]), cut(g[..., :3].mean(-1)); n = np.stack([(part == k).sum(-1) for k in range(16)], -1); n[..., 0] = 0
    best = n.argmax(-1); on = n.sum(-1) >= 4; m = part == best[..., None]; c = np.maximum(m.sum(-1), 1); o = np.zeros((H, W, 4), "uint8"); o[..., 0] = best * 16; o[..., 1] = (lum * m).sum(-1) / c; o[..., 2] = np.where(m, dep, 999).min(-1).clip(0, 255); o[..., 3] = 255; o[~on] = 0; return o
for c, d in json.load(open("parts.json")).items():
    for k, l in d.items():
        for n in l:
            b = f"out/layers/{c}.{k}-{n}."; got = [f for f in F if os.path.exists(b + f + ".facts.png")]
            if not got: continue
            s = np.concatenate([small(b + (f if f in got else got[0])) for f in F], 1); p = f"{GAME}art/parts/{c}.{k}-{n}.png"; Image.fromarray(s).save(p, optimize=True); total += os.path.getsize(p)
shutil.copytree(GAME + "art/parts", "gen/parts", dirs_exist_ok=True); shutil.copy(GAME + "look.js", "gen/look.js")
print(len(glob.glob("gen/parts/*.png")), "strips,", total // 1024, "KB")
