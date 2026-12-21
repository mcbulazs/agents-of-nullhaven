"""Bake the lane test's pixel sprites from the FLUX cutouts (art take 4).

Every pose is made on the full-size painting (squash, lean about the feet) and only then
pixelated, so nothing is rotated at pixel size. Each sprite set gets its own palette taken
from its rest pose, so class colours stay true. Output: art/lane/*.png + art/lane/sheets.json.

Run in the ai-image container (it has Pillow), from proto/battle:
  docker run --rm -u 1000:1000 -v "$PWD":/b -w /b --entrypoint python3 ai-image:latest tools/bake_lane.py
"""
import json
import os
from PIL import Image, ImageFilter

SRC = "art/painted"
OUT = "art/lane"
INK = (20, 16, 30)
WIRE = (63, 200, 208)  # null creatures get a cyan outline, so they never melt into a dark sky


def load(name, mirror=False):
    im = Image.open(f"{SRC}/{name}").convert("RGBA")
    im = im.crop(im.getbbox())
    return im.transpose(Image.FLIP_LEFT_RIGHT) if mirror else im


def pose(big, squash, lean, pad):
    """Squash and lean the painting about its feet, on a fixed padded canvas."""
    w, h = big.size
    p = big.resize((w, round(h * squash)), Image.LANCZOS)
    cw, ch = w + 2 * pad, h + pad
    canvas = Image.new("RGBA", (cw, ch), (0, 0, 0, 0))
    canvas.alpha_composite(p, (pad, ch - p.height))
    return canvas.rotate(-lean, resample=Image.BICUBIC, center=(cw / 2, ch))


def shrink(im, scale):
    """Area-average on premultiplied colour, so see-through pixels don't tint the edges."""
    size = (max(1, round(im.width * scale)), max(1, round(im.height * scale)))
    return im.convert("RGBa").resize(size, Image.BOX).convert("RGBA")


def opaque_palette(im, colours):
    """A palette from the solid pixels only (transparent ones would waste entries)."""
    pts = [p[:3] for p in im.getdata() if p[3] == 255]
    strip = Image.new("RGB", (len(pts), 1))
    strip.putdata(pts)
    return strip.quantize(colours, method=Image.Quantize.MEDIANCUT)


def drop_shadow_key(im):
    """Remove the magenta-tinted ground shadow FLUX paints under some figures."""
    px = im.load()
    for y in range(im.height):
        for x in range(im.width):
            r, g, b, a = px[x, y]
            if a and r > 2 * g and r > 1.2 * b:
                px[x, y] = (0, 0, 0, 0)
    return im.crop(im.getbbox())


def pixelate(im, scale, palette):
    small = shrink(im, scale)
    a = small.getchannel("A").point(lambda v: 255 if v > 110 else 0)
    q = small.convert("RGB").quantize(palette=palette, dither=Image.Dither.NONE).convert("RGBA")
    q.putalpha(a)
    return q


def outline(im, colour):
    a = im.getchannel("A")
    grown = a.filter(ImageFilter.MaxFilter(3))
    out = Image.new("RGBA", im.size, colour + (255,))
    out.putalpha(grown)
    out.alpha_composite(im)
    return out


def white(im):
    w = Image.new("RGBA", im.size, (255, 250, 235, 255))
    w.putalpha(im.getchannel("A"))
    return w


def bake(name, src, height, poses, colours=24, line=INK, mirror=False, key=False, back=False):
    """mirror flips the painting; back=True when "forward" ends up pointing left (enemies)."""
    big = load(src, mirror)
    if key:
        big = drop_shadow_key(big)
    scale = height / big.height
    pad = round(big.height * 0.25)
    rest = shrink(big, scale)
    rest.putalpha(rest.getchannel("A").point(lambda v: 255 if v > 110 else 0))
    palette = opaque_palette(rest, colours)
    frames = []
    for squash, lean, flash in poses:
        lean = -lean if back else lean
        f = outline(pixelate(pose(big, squash, lean, pad), scale, palette), line)
        frames.append(white(f) if flash else f)
    # trim the shared empty margin so cells stay small, keeping every frame the same size
    box = None
    for f in frames:
        b = f.getbbox()
        box = b if box is None else (min(box[0], b[0]), min(box[1], b[1]), max(box[2], b[2]), max(box[3], b[3]))
    frames = [f.crop(box) for f in frames]
    cw, ch = frames[0].size
    sheet = Image.new("RGBA", (cw * len(frames), ch), (0, 0, 0, 0))
    for i, f in enumerate(frames):
        sheet.paste(f, (i * cw, 0))
    sheet.save(f"{OUT}/{name}.png")
    full_w = round((big.width + 2 * pad) * scale)
    # anchor: where the feet's centre sits inside a cell
    return {"w": cw, "h": ch, "n": len(frames), "ax": full_w / 2 - box[0], "ay": ch}


def drop_specks(im, min_px=12):
    """Remove little islands of pixels (seed heads that came apart when shrinking)."""
    w, h = im.size
    px = im.load()
    seen = set()
    for y0 in range(h):
        for x0 in range(w):
            if px[x0, y0][3] == 0 or (x0, y0) in seen:
                continue
            group, todo = [], [(x0, y0)]
            seen.add((x0, y0))
            while todo:
                x, y = todo.pop()
                group.append((x, y))
                for nx, ny in ((x + 1, y), (x - 1, y), (x, y + 1), (x, y - 1)):
                    if 0 <= nx < w and 0 <= ny < h and (nx, ny) not in seen and px[nx, ny][3]:
                        seen.add((nx, ny))
                        todo.append((nx, ny))
            if len(group) < min_px:
                for x, y in group:
                    px[x, y] = (0, 0, 0, 0)
    return im


def prop(name, src, height, colours=20, dark=0.0, haze=0.0):
    """A still scenery piece. dark > 0 makes a shadowed foreground copy (passes in front)."""
    big = drop_shadow_key(load(src))
    scale = height / big.height
    rest = shrink(big, scale)
    rest.putalpha(rest.getchannel("A").point(lambda v: 255 if v > 110 else 0))
    im = outline(drop_specks(pixelate(big, scale, opaque_palette(rest, colours))), INK)
    if haze:   # far away: washed toward the sky, a softer outline
        alpha = im.getchannel("A")
        im = Image.blend(im, Image.new("RGBA", im.size, (196, 204, 170, 255)), haze)
        im.putalpha(alpha)
    if dark:
        alpha = im.getchannel("A")
        im = Image.blend(im, Image.new("RGBA", im.size, (18, 22, 40, 255)), dark)
        im.putalpha(alpha)
    im.save(f"{OUT}/{name}.png")
    return {"w": im.width, "h": im.height}


def treeline(height):
    """The distant treeline: one seamless strip (cut out of a FLUX painting, tiled), hazy.

    Not cropped to its content: its width must stay the tile's width so it repeats cleanly.
    """
    im = Image.open(f"{SRC}/treeline-cut.png").convert("RGBA")
    box = im.getbbox()
    im = im.crop((0, box[1], im.width, box[3]))
    scale = height / im.height
    sm = shrink(im, scale)
    sm.putalpha(sm.getchannel("A").point(lambda v: 255 if v > 110 else 0))
    q = pixelate(im, scale, opaque_palette(sm, 12))
    canvas = Image.new("RGBA", (q.width, q.height + 1))
    canvas.paste(q, (0, 1))
    q = outline(canvas, (52, 66, 44))
    alpha = q.getchannel("A")
    q = Image.blend(q, Image.new("RGBA", q.size, (196, 204, 170, 255)), 0.32)
    q.putalpha(alpha)
    q.save(f"{OUT}/treeline.png")
    return {"w": q.width, "h": q.height}


def far_layer(height):
    im = Image.open(f"{SRC}/lane-far-tile.png").convert("RGB")
    w = round(im.width * height / im.height)
    im = im.resize((w, height), Image.BOX).quantize(32, method=Image.Quantize.MEDIANCUT, dither=Image.Dither.NONE)
    im.convert("RGB").save(f"{OUT}/far.png")
    return {"w": w, "h": height}


def region_strip(name, src, top):
    """A still backdrop for a region (the fight page doesn't scroll): a band of the painting at
    the far layer's shape (480×200), starting `top` of the way down, pixelated to 32 colours."""
    im = Image.open(f"{SRC}/{src}").convert("RGB")
    h = round(im.width * 200 / 480)
    y = round(im.height * top)
    im = im.crop((0, y, im.width, y + h)).resize((480, 200), Image.BOX)
    im = im.quantize(32, method=Image.Quantize.MEDIANCUT, dither=Image.Dither.NONE)
    im.convert("RGB").save(f"{OUT}/{name}.png")
    return {"w": 480, "h": 200}


if __name__ == "__main__":
    os.makedirs(OUT, exist_ok=True)
    # (squash, lean degrees forward, white flash)
    hero = [(1, 0, 0), (0.97, 0, 0), (0.98, -9, 0), (1.02, 14, 0), (1, 9, 0), (0.98, -10, 1), (1, -4, 0)]
    sheets = {
        "_frames": {"hero": ["idle", "idle2", "windup", "strike", "follow", "hurt", "recoil"],
                    "warden": ["idle", "idle2", "windup", "slam", "hurt", "exposed"],
                    "gate-margin": ["idle", "idle2", "windup", "slam", "hurt", "exposed"],
                    "gate-knight": ["idle", "idle2", "windup", "slam", "hurt", "exposed"],
                    "brute": ["idle", "idle2", "windup", "slam", "hurt", "exposed"],
                    "guardian": ["idle", "idle2", "windup", "slam", "hurt", "exposed"],
                    "mite": ["idle", "idle2", "lunge", "hurt"]},
        "blade": bake("blade", "blade-cut.png", 78, hero, mirror=True),  # FLUX drew him facing left
        "spark": bake("spark", "spark-cut.png", 82, hero),
        "warden": bake("warden", "warden-cut.png", 112,
                       [(1, 0, 0), (0.98, 0, 0), (0.97, -10, 0), (1.02, 16, 0), (1, -5, 1), (0.95, -14, 0)],
                       line=WIRE, mirror=True, back=True),
        # step 7: the Bow, the gatekeepers (painted facing left already) and two region backdrops
        "bow": bake("bow", "bow-cut.png", 80, hero),
        "gate-margin": bake("gate-margin", "gate-margin-cut.png", 116,
                            [(1, 0, 0), (0.98, 0, 0), (0.97, -10, 0), (1.02, 16, 0), (1, -5, 1), (0.95, -14, 0)],
                            line=WIRE, back=True, key=True),
        "gate-knight": bake("gate-knight", "gate-knight-cut.png", 118,
                            [(1, 0, 0), (0.98, 0, 0), (0.97, -10, 0), (1.02, 16, 0), (1, -5, 1), (0.95, -14, 0)],
                            line=WIRE, back=True, ),  # no key: it would eat the rust
        "far-road": region_strip("far-road", "region-road.png", 0.12),
        "far-edge": region_strip("far-edge", "region-edge.png", 0.24),
        # step 8: a Waves brute, the Explore guardian (painted facing right) and two room props
        "brute": bake("brute", "brute-cut.png", 64,
                      [(1, 0, 0), (0.97, 0, 0), (0.96, -10, 0), (1.02, 16, 0), (1, -5, 1), (0.95, -12, 0)],
                      line=WIRE, back=True, key=True),
        "guardian": bake("guardian", "guardian-cut.png", 104,
                         [(1, 0, 0), (0.98, 0, 0), (0.97, -10, 0), (1.02, 16, 0), (1, -5, 1), (0.95, -14, 0)],
                         line=WIRE, mirror=True, back=True, key=True),
        "campfire": prop("campfire", "prop-campfire-cut.png", 30),
        "shrine": prop("shrine", "prop-shrine-cut.png", 58),
        "mite": bake("mite", "mite-cut.png", 24, [(1, 0, 0), (0.9, 0, 0), (1, 12, 0), (1, -8, 1)],
                     colours=12, line=WIRE, key=True),
        "far": far_layer(200),
        "tree": prop("tree", "prop-tree-cut.png", 96),
        "fence": prop("fence", "prop-fence-cut.png", 40),
        "ruin": prop("ruin", "prop-ruin-cut.png", 78),
        "grass": prop("grass", "prop-grass-cut.png", 34),
        "fg": prop("fg", "prop-grass-cut.png", 58, dark=0.62),
        "treeline": treeline(30),
    }
    with open(f"{OUT}/sheets.json", "w") as fh:
        json.dump(sheets, fh, indent=1)
    print(json.dumps({k: v for k, v in sheets.items() if k != "_frames"}))
