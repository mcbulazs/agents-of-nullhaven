# Bakes the small pictures on the trees' nodes into one strip: 24 pixels a picture in a cell of 32,
# and the buildings' into another (cells of 96). The room around them is for centring lopsided ones:
#   python3 -I proto/nodeart/bake.py [PREVIEW.png]        (Pillow, numpy)
# src/ holds the paintings (FLUX, on magenta; the last seven come from the image stock). Prints the names in the
# strip's order: that is ICONS in internal/guildui/static/nodeart.js.
import json, pathlib, sys
import numpy as np
from PIL import Image, ImageDraw, ImageEnhance
HERE = pathlib.Path(__file__).parent
OUT = HERE / "../../internal/guildui/static/art/nodes.png"
SIZE, CELL, COLOURS, INK = 24, 32, 12, (22, 14, 14)
HOUSES, HOUSE = ["hall", "smithy", "weapons", "scouts", "infirmary", "tower"], 96  # HOUSES in nodeart.js
# the part of a painting to keep (0-1: left, top, right, bottom), and pictures cut out as an ellipse
CROP = {"eye": (.36, .34, .64, .64), "bowl": (0, .3, 1, .97), "banner": (.3, .13, .7, .5), "blood": (.2, .08, .8, .81), "bell": (0, 0, 1, .81), "boots": (0, 0, 1, .765), "anvil": (0, 0, 1, .765), "flame": (.38, .2, .66, .66), "wolf": (.08, .1, .72, .86), "feather": (0, 0, 1, .82), "candle": (.25, .1, .75, .86)}
ROUND = {"eye": (.02, .12, .98, .88), "target": (.17, .17, .83, .83)}
PURPLE = {"lotus", "eye"}  # these may keep their magenta; anywhere else it is spilled background
TINT = {"blood": (1.5, .35, .35), "chain": (1.05, 1.1, 1.2), "cloak": (.4, .72, .38), "anvil": (.8, .9, 1.1), "trap": (.9, .95, 1.05)}

def cut(im, name):
    """Magenta away: a pixel is background when it is the edge's colour, lighter or darker (shadows)."""
    im = im.convert("RGB"); w, h = im.size
    box = CROP.get(name)
    a = np.asarray(im).astype(float)
    edge = np.concatenate([a[:4].reshape(-1, 3), a[:, :4].reshape(-1, 3), a[:, -4:].reshape(-1, 3)]); bg = np.median(edge, 0)
    s = (a @ bg) / (bg @ bg); off = np.linalg.norm(a - s[..., None] * bg, axis=-1)
    back = (off < 34 * np.clip(s, .45, 1.2)) & (s > .16)
    m = Image.fromarray(np.where(back, 0, 255).astype("uint8"))
    if name in ROUND:
        m = Image.new("L", (w, h), 0)
    if box: b = [round(v * (w, h)[i % 2]) for i, v in enumerate(box)]; im, m = im.crop(b), m.crop(b)
    if name in ROUND:
        W, H = im.size; r = ROUND[name]; ImageDraw.Draw(m).ellipse((r[0] * W, r[1] * H, r[2] * W, r[3] * H), fill=255)
        if name == "target": q = np.asarray(im).copy(); q[..., 2] = q[..., 1]; im = Image.fromarray(q)
    mask, rgb = biggest(np.asarray(m) > 0), np.asarray(im).astype(float)
    if name not in PURPLE:
        spill = np.clip(np.minimum(rgb[..., 0], rgb[..., 2]) - rgb[..., 1], 0, None)[..., None]; rgb = rgb - spill * (1, 0, 1)
    return np.dstack([rgb, np.where(mask, 255, 0)])

def biggest(m):
    """Keeps the pieces that matter: specks smaller than a tenth of the biggest go."""
    seen = np.zeros(m.shape, int); sizes = [0]; H, W = m.shape
    for y, x in zip(*np.nonzero(m)):
        if seen[y, x]: continue
        n = len(sizes); todo = [(y, x)]; seen[y, x] = n; c = 0
        while todo:
            i, j = todo.pop(); c += 1
            for k, l in ((i+1, j), (i-1, j), (i, j+1), (i, j-1)):
                if 0 <= k < H and 0 <= l < W and m[k, l] and not seen[k, l]: seen[k, l] = n; todo.append((k, l))
        sizes.append(c)
    return m & (np.array(sizes)[seen] > max(sizes) / 10)

def middle(m):
    """Where the eye sees a shape's middle: halfway between the middle of its outline and that of its weight."""
    ys, xs = np.nonzero(m)
    return ((xs.min() + xs.max() + 1) / 2 + xs.mean() + .5) / 2, ((ys.min() + ys.max() + 1) / 2 + ys.mean() + .5) / 2

def house(name):
    im = Image.open(HERE / f"../../internal/guildui/static/art/town/{name}1.png").convert("RGBA")
    k = 76 / max(im.size); im = im.resize((round(im.width * k), round(im.height * k)), Image.LANCZOS)
    x, y = middle(np.asarray(im)[..., 3] > 128); out = Image.new("RGBA", (HOUSE, HOUSE)); out.paste(im, (round(HOUSE / 2 - x), round(HOUSE / 2 - y)))
    return out

def bake(path):
    a = cut(Image.open(path), path.stem)
    ys, xs = np.nonzero(a[..., 3] > 128)
    a = a[ys.min():ys.max() + 1, xs.min():xs.max() + 1]
    h, w = a.shape[:2]; k = (SIZE - 2) / max(h, w); W, H = max(1, round(w * k)), max(1, round(h * k))
    a[..., :3] *= a[..., 3:] / 255  # so the cut background doesn't bleed in
    a = np.stack([np.asarray(Image.fromarray(a[..., i].astype("float32")).resize((W, H), Image.BOX)) for i in range(4)], -1)
    rgb = np.clip(a[..., :3] * 255 / np.maximum(a[..., 3:], 1), 0, 255).astype("uint8"); solid = a[..., 3] > 110
    # stretch the light so dark paintings read on a dark node
    lum = rgb[solid].mean(1); lo, hi = np.percentile(lum, 4), np.percentile(lum, 97)
    f = rgb.astype(float); m = f.mean(-1, keepdims=True); t = np.clip((m - lo) / max(hi - lo, 1), 0, 1) * 185 + 45
    f = np.clip(f * (t / np.maximum(m, 1)), 0, 255).astype("uint8")
    if path.stem in TINT: f = np.clip(f.mean(-1, keepdims=True) * TINT[path.stem], 0, 255).astype("uint8")
    pic = ImageEnhance.Color(Image.fromarray(f)).enhance(1.2)
    pal = Image.fromarray(np.asarray(pic)[solid].reshape(1, -1, 3)).quantize(COLOURS, Image.MEDIANCUT, kmeans=3)
    q = np.asarray(pic.quantize(palette=pal, dither=Image.Dither.NONE).convert("RGB"))
    t = np.pad(solid, 1); t[1:] |= t[:-1].copy(); t[:-1] |= t[1:].copy(); t[:, 1:] |= t[:, :-1].copy(); t[:, :-1] |= t[:, 1:].copy()
    cx, cy = middle(t); cx -= 1; cy -= 1  # with the ink edge that is still to come
    out = np.zeros((CELL, CELL, 4), "uint8"); x, y = round(CELL / 2 - cx), round(CELL / 2 - cy)
    s = np.zeros((CELL, CELL), bool); s[y:y + H, x:x + W] = solid
    out[y:y + H, x:x + W, :3] = q; out[..., 3] = s * 255
    e = np.zeros_like(s); e[1:] |= s[:-1]; e[:-1] |= s[1:]; e[:, 1:] |= s[:, :-1]; e[:, :-1] |= s[:, 1:]
    out[e & ~s] = (*INK, 255)
    return Image.fromarray(out)

files = sorted((HERE / "src").glob("*.jpg"))
strip = Image.new("RGBA", (CELL * len(files), CELL))
for i, f in enumerate(files): strip.paste(bake(f), (i * CELL, 0))
strip.save(OUT, optimize=True)
houses = Image.new("RGBA", (HOUSE * len(HOUSES), HOUSE))
for i, n in enumerate(HOUSES): houses.paste(house(n), (i * HOUSE, 0))
houses.save(OUT.with_name("node-houses.png"), optimize=True)
print(json.dumps([f.stem for f in files]))
if len(sys.argv) > 1:
    cols, big = 10, 96
    sheet = Image.new("RGBA", (cols * 140, -(-len(files) // cols) * 110), (13, 44, 54, 255))
    for i in range(len(files)):
        p = strip.crop((i * CELL, 0, (i + 1) * CELL, CELL)); x, y = i % cols * 140, i // cols * 110
        b = p.resize((big, big), Image.NEAREST); sheet.paste(b, (x + 4, y + 7), b); sheet.paste(p, (x + 108, y + 43), p)
    sheet.save(sys.argv[1])
