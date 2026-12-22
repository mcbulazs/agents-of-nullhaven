# python3 -I w-compose.py: the wanderer's two poses at battle size, with a painted adventurer and the painted enemy
import os, sys
sys.path.insert(0, os.getcwd())
from compose import *
W, H = 640, 360; b2 = Image.open("../painted/battle2.png").convert("RGB"); bg = np.asarray(b2.crop((0, 400, 1024, 976)).resize((W, H), Image.BOX)).astype(float).copy()
def coded(n):
    r = Image.open(f"out/{n}.png").convert("RGBA"); k = 72 * (2.06 if n == "w-idle" else 2.4) / max(r.size); r = r.crop(r.getchannel("A").point(lambda v: 255 if v > 120 else 0).getbbox()); return px(r, round(r.width * k), round(r.height * k), 32, True, sat=1.15, con=1.2)
f = Image.open("../../internal/guildui/static/art/lane/foe-hide.png").convert("RGBA"); foe = f.crop((0, 0, f.width // 6, f.height))
P = [(adventurer("brida-cut", 126), 80, 322), (coded("w-idle"), 205, 324), (coded("w-cast"), 385, 324), (foe, 570, 322)]
for i, x, y in P: stand(bg, min(i.width, 80) * .8, x, y - 3)
c = finish(bg)
for i, x, y in P: c.alpha_composite(i, (x - i.width // 2, y - i.height))
c.convert("RGB").resize((W * 3, H * 3), Image.NEAREST).save("out/w-battle.png")
