# All frames go through the pixel step as one picture, so they share one palette and the colours don't flicker.
import os, sys
sys.path.insert(0, os.getcwd())
from compose import *
N, MS = 8, [600, 90, 240, 60, 110, 260, 100, 100]
F = [Image.open(f"out/w-anim{i}.png").convert("RGBA") for i in range(N)]; w, h = F[0].size; sheet = Image.new("RGBA", (w * N, h)); [sheet.paste(f, (i * w, 0)) for i, f in enumerate(F)]
aw, ah = round(w / 3), round(h / 3); s = px(sheet, aw * N, ah, 36, True, sat=1.15, con=1.2); s.save("out/w-attack-sheet.png"); fr = [s.crop((1 + i * aw, 0, 1 + (i + 1) * aw, s.height)) for i in range(N)]
W, H = 340, 190; b2 = Image.open("../painted/battle2.png").convert("RGB"); bg = np.asarray(b2.crop((200, 560, 1000, 1007)).resize((W, H), Image.BOX)).astype(float).copy(); foe = Image.open("../../internal/guildui/static/art/lane/foe-hide.png").convert("RGBA"); foe = foe.crop((0, 0, foe.width // 6, foe.height)); stand(bg, 60, 262, 172); stand(bg, 60, 110, 172)
base = finish(bg); base.alpha_composite(foe, (262 - foe.width // 2, 175 - foe.height)); out = []
foot = max(f.getbbox()[3] for f in fr)
for f in fr: c = base.copy(); c.alpha_composite(f, (110 - aw // 2, 176 - foot)); out.append(c.convert("RGB").resize((W * 3, H * 3), Image.NEAREST))
q = [o.quantize(200, dither=Image.Dither.NONE) for o in out]; q[0].save("out/w-attack.gif", save_all=True, append_images=q[1:], duration=MS, loop=0)
v = Image.new("RGB", (W * 4, H * 2)); [v.paste(o.resize((W, H), Image.NEAREST), (i % 4 * W, i // 4 * H)) for i, o in enumerate(out)]; v.save("out/w-attack-check.png")
