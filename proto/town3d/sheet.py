# python3 -I sheet.py OUT NAME...: the raw renders side by side on a flat ground, for checking
import sys
from PIL import Image
ims=[Image.open(f"out/{n}.png").convert("RGBA") for n in sys.argv[2:]]; H=max(i.height for i in ims); s=Image.new("RGBA",(sum(i.width for i in ims),H),(188,150,84,255)); x=0
for i in ims: s.alpha_composite(i,(x,H-i.height)); x+=i.width
s.convert("RGB").save(sys.argv[1])
