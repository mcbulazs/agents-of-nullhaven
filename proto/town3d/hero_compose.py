# python3 -I hero_compose.py: the coded adventurer beside a painted one, through the same pixel step at the same size
import os, sys
sys.path.insert(0, os.getcwd())
from compose import *
W, H = 640, 360; b2 = Image.open("../painted/battle2.png").convert("RGB"); bg = np.asarray(b2.crop((0, 400, 1024, 976)).resize((W, H), Image.BOX)).astype(float).copy()
r = Image.open("out/hero.png").convert("RGBA"); r = r.crop(r.getchannel("A").point(lambda v: 255 if v > 120 else 0).getbbox()); h = px(r, round(r.width * 138 / r.height), 138, 28, True, sat=1.15, con=1.2); b = adventurer("brida-cut", 126); o = adventurer("ros-cut", 126)
P = [(b, 150, 322), (h, 320, 322), (o, 490, 322)]
for f, x, y in P: stand(bg, f.width * .7, x, y - 3)
c = finish(bg)
for f, x, y in P: c.alpha_composite(f, (x - f.width // 2, y - f.height))
c.convert("RGB").resize((W * 3, H * 3), Image.NEAREST).save("out/hero-battle.png")
big = Image.open("out/hero.png").convert("RGBA"); q = Image.new("RGBA", big.size, (66, 78, 84, 255)); q.alpha_composite(big); q.convert("RGB").save("out/hero-flat.png")
