"""Pixelate FLUX cutouts and a backdrop into one pixel-art scene (art take 4 test).

Run in the ai-image container (it has Pillow), from proto/battle/art/painted:
  docker run --rm -u 1000:1000 -v "$PWD":/work -w /work --entrypoint python3 ai-image:latest \
    /work/../../tools/pixelate.py
"""
import sys
from PIL import Image, ImageFilter

INK = (20, 16, 30)


def sprite(path, height, mirror=False):
    im = Image.open(path).convert("RGBA")
    im = im.crop(im.getbbox())
    if mirror:
        im = im.transpose(Image.FLIP_LEFT_RIGHT)
    w = round(im.width * height / im.height)
    im = im.resize((w, height), Image.BOX)          # area average: no aliasing noise
    px = im.load()
    for y in range(im.height):                       # hard alpha: pixel art has no half pixels
        for x in range(im.width):
            r, g, b, a = px[x, y]
            px[x, y] = (r, g, b, 255) if a > 110 else (0, 0, 0, 0)
    return im


def quantize(im, palette_img):
    alpha = im.getchannel("A")
    q = im.convert("RGB").quantize(palette=palette_img, dither=Image.Dither.NONE).convert("RGBA")
    q.putalpha(alpha)
    return q


def outline(im):
    """1-pixel ink outline around the opaque shape (pixels outside it)."""
    a = im.getchannel("A")
    grown = a.filter(ImageFilter.MaxFilter(3))
    out = Image.new("RGBA", (im.width + 2, im.height + 2), (0, 0, 0, 0))
    ring = Image.new("RGBA", out.size, INK + (255,))
    mask = Image.new("L", out.size, 0)
    mask.paste(grown, (1, 1))
    out.paste(ring, (0, 0), mask)
    out.alpha_composite(im, (1, 1))
    return out


def palette_from(images, colours):
    """One shared palette for the whole scene, so everything looks like one game."""
    strip_w = sum(i.width for i in images)
    strip = Image.new("RGB", (strip_w, max(i.height for i in images)))
    x = 0
    for i in images:
        strip.paste(i.convert("RGB"), (x, 0))
        x += i.width
    return strip.quantize(colours, method=Image.Quantize.MEDIANCUT)


def scene(stage_w, stage_h, hero_h, colours, scale, name, hero="blade-cut.png"):
    ground = round(stage_h * 0.93)
    bg = Image.open("backdrop.png").convert("RGB")
    crop_h = round(bg.width * stage_h / stage_w)
    top = round((bg.height - crop_h) * 0.55)
    bg = bg.crop((0, top, bg.width, top + crop_h)).resize((stage_w, stage_h), Image.BOX)
    h = sprite(hero, hero_h)
    w = sprite("warden-cut.png", round(hero_h * 1.15), mirror=True)
    pal = palette_from([bg, h, w], colours)
    bg = bg.quantize(palette=pal, dither=Image.Dither.NONE).convert("RGBA")
    h, w = outline(quantize(h, pal)), outline(quantize(w, pal))
    bg.alpha_composite(h, (round(stage_w * 0.12), ground - h.height))
    bg.alpha_composite(w, (round(stage_w * 0.62), ground - w.height))
    bg = bg.resize((stage_w * scale, stage_h * scale), Image.NEAREST)
    bg.save(name)
    print(name, bg.size)


if __name__ == "__main__" and len(sys.argv) == 1:
    scene(320, 180, 56, 32, 3, "px-scene-small.png")
    scene(480, 270, 96, 48, 2, "px-scene-big.png")
    scene(480, 270, 96, 48, 2, "px-scene-big-spark.png", hero="spark-cut.png")


def frames_test():
    """Pose the big image (squash, lean, recoil), then pixelate each frame with one palette."""
    import math
    stage_w, stage_h, hero_h = 160, 120, 96
    big = Image.open("blade-cut.png").convert("RGBA")
    big = big.crop(big.getbbox())
    pal = palette_from([sprite("blade-cut.png", hero_h)], 24)
    poses = [  # (name, squash, lean degrees (+ = forward), dx, flash)
        ("idle1", 1.00, 0, 0, False), ("idle2", 0.97, 0, 0, False),
        ("windup", 0.98, -8, -3, False), ("strike", 1.02, 14, 12, False),
        ("strike2", 1.0, 10, 9, False), ("hurt", 0.98, -10, -6, True),
    ]
    out = []
    for name, sq, lean, dx, flash in poses:
        p = big.resize((big.width, round(big.height * sq)), Image.LANCZOS)
        p = p.rotate(-lean, resample=Image.BICUBIC, expand=True, center=(p.width // 2, p.height))
        p.save("_pose.png")
        s = sprite("_pose.png", round(hero_h * sq * p.height / big.height / sq) if lean else round(hero_h * sq))
        s = outline(quantize(s, pal))
        if flash:
            a = s.getchannel("A")
            s = Image.new("RGBA", s.size, (255, 250, 235, 255))
            s.putalpha(a)
        f = Image.new("RGBA", (stage_w, stage_h), (34, 28, 46, 255))
        f.alpha_composite(s, (40 + dx, stage_h - 6 - s.height))
        out.append(f.resize((stage_w * 4, stage_h * 4), Image.NEAREST))
    import os
    os.remove("_pose.png")
    sheet = Image.new("RGBA", (out[0].width * 3, out[0].height * 2))
    for i, f in enumerate(out):
        sheet.paste(f, ((i % 3) * f.width, (i // 3) * f.height))
    sheet.save("px-frames.png")
    order = [0, 1, 0, 1, 2, 3, 4, 0, 1, 0, 5, 0, 1]
    durs = [350, 350, 350, 350, 300, 90, 160, 350, 350, 350, 220, 350, 350]
    seq = [out[i].convert("P", palette=Image.Palette.ADAPTIVE) for i in order]
    seq[0].save("px-anim.gif", save_all=True, append_images=seq[1:], duration=durs, loop=0)
    print("frames ok")


if len(sys.argv) > 1 and sys.argv[1] == "frames":
    frames_test()
