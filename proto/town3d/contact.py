"""python3 -I contact.py OUT NAME...: every named building at levels 1, 3 and 5 side by side, for looking them over."""
import os, sys
os.chdir(os.path.dirname(os.path.abspath(__file__))); sys.path.insert(0, "."); sys.dont_write_bytecode = True
import town; from PIL import Image
rows = []
for n in sys.argv[2:]:
    b = n.endswith("b"); s = [n.removesuffix("b") + l + "b" * b for l in "135"]; B = [town.piece(q)[4] for q in s]; h = int(max(q[3] - q[1] for q in B)) + 12; w = int(sum(q[2] - q[0] + 14 for q in B)); im = Image.new("RGBA", (w, h), (122, 112, 58, 255)); x = 7
    for q, v in zip(s, B): town.paste(im, q, x - v[0], h - 5 - v[3]); x += v[2] - v[0] + 14
    rows.append(im)
cols = 2; W = max(r.width for r in rows); R = [rows[i:i + cols] for i in range(0, len(rows), cols)]; c = Image.new("RGB", (W * cols, sum(max(r.height for r in q) for q in R)), (122, 112, 58)); y = 0
for q in R:
    for i, r in enumerate(q): c.paste(r, (i * W, y))
    y += max(r.height for r in q)
c.resize((c.width * 3 // 2, c.height * 3 // 2), Image.NEAREST).save(sys.argv[1]); print(c.size)
