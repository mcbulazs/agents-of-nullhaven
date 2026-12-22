"""The town's kit of parts. Everything is laid piece by piece (stones, boards, shingles), each a little off,
and the finished building is bent slightly as a whole, so nothing is straight. Metres; the front faces -y."""
import math, os, random
import numpy as np
from mathutils import Vector as V
import bpy

BOARDS = [(.1, .18), (.195, .265), (.29, .37), (.4, .52), (.63, .7), (.73, .82)]          # single boards in planks.png
STONES = [(.33, .395, .44, .46), (.33, .31, .5, .385), (.47, .395, .59, .46), (.605, .395, .72, .46),
          (.61, .53, .74, .6), (.465, .54, .59, .6), (.13, .475, .21, .525)]              # single stones in stone.png
OAK, DARK, GREY = (.62, .47, .36), (.36, .25, .19), (.78, .70, .62)
ROOF = [(.56, .37, .25), (.60, .40, .27), (.51, .34, .24), (.55, .40, .27), (.46, .32, .24), (.50, .41, .27)]
OLDROOF = [(.62, .50, .35), (.56, .45, .32), (.66, .54, .38), (.52, .43, .31), (.54, .50, .31)]
STONE = [(.74, .70, .66), (.63, .61, .61), (.80, .73, .64), (.55, .55, .57), (.70, .62, .53), (.60, .58, .49)]


# Poly Haven's materials (polyhaven.py), with MAT=ph: metres one picture covers, depth of its relief in metres, the part of its height used
PH = os.environ.get("MAT") == "ph"
TINT = {"reed_roof_04": (1.0, .88, .62), "roof_slates_02": (.98, .76, .58)}; RIDGE = {"reed_roof_04": (.72, .58, .36), "roof_slates_02": (.50, .37, .28), "clay_roof_tiles_03": (.60, .34, .26), "roof_slates_03": (.34, .38, .46)}
SKIN = {"reed_roof_04": (1.7, .13, (.06, .90)), "roof_slates_02": (5.0, .10, (0, 1)), "clay_roof_tiles_03": (2.9, .11, (0, 1)), "roof_slates_03": (5.0, .06, (.04, .96)), "medieval_blocks_05": (2.9, .09, (0, 1)), "castle_wall_slates": (3.4, .11, (0, 1))}
_high = {}
def height(name, u, v):
    if name not in _high:
        im = bpy.data.images.load(f"/work/tex/ph/{name}-high.jpg", check_existing=True); im.colorspace_settings.name = "Non-Color"; w, h = im.size; a = np.empty(w * h * 4, "f"); im.pixels.foreach_get(a); a = a.reshape(h, w, 4)[..., 0]
        lo, hi = np.percentile(a, (3, 97)); _high[name] = ((a - lo) / (hi - lo)).clip(0, 1)
    a = _high[name]; return float(a[int(v * a.shape[0]) % a.shape[0], int(u * a.shape[1]) % a.shape[1]])


class Kit:
    def __init__(self, seed=1, roof="clay_roof_tiles_03", wall="medieval_blocks_05"):
        self.skin, self.wall, self.dye = roof, wall, (1, 1, 1); self.r = random.Random(seed); self.m = {}; self.lights = []

    # --- the basics -------------------------------------------------------------------------------------------
    def j(self, a): return self.r.uniform(-a, a)

    def tint(self, c, a=.13):
        k = 1 + self.j(a); return tuple(max(0, x * k * (1 + self.j(.03))) for x in c)

    def mesh(self, mat, verts, faces, uvs, col):
        vs, fs, us, cs = self.m.setdefault(mat, ([], [], [], [])); n = len(vs)
        vs += [tuple(v) for v in verts]; fs += [[i + n for i in f] for f in faces]
        for u in uvs: us += u
        for f in faces: cs += [(*col, 1)] * len(f)

    def beam(self, a, b, w, h, col=OAK, crook=.02, up=None, mat="wood", seg=None, taper=1):
        """A piece of wood from a to b; the grain runs along it."""
        a, b = V(a), V(b); d = b - a; L = d.length; d.normalize()
        up = V(up) if up else (V((0, 0, 1)) if abs(d.z) < .9 else V((0, 1, 0)))
        s = d.cross(up).normalized(); t = s.cross(d); n = seg or max(1, min(5, int(L / .5)))
        (u0, u1), v0 = self.r.choice(BOARDS), self.r.random(); vs = []
        for i in range(n + 1):
            k = i / n; c = a + d * L * k
            if 0 < i < n: c += s * self.j(crook) + t * self.j(crook)
            z = 1 + (taper - 1) * k
            for x, y in ((-1, -1), (1, -1), (1, 1), (-1, 1)):
                vs.append(c + s * (x * w / 2 * z + self.j(w * .05)) + t * (y * h / 2 * z + self.j(h * .05)))
        fs, us = [], []
        for i in range(n):
            for q in range(4):
                p = (q + 1) % 4; fs.append([i * 4 + q, i * 4 + p, i * 4 + 4 + p, i * 4 + 4 + q])
                y0, y1 = v0 + L * i / n / 2.5, v0 + L * (i + 1) / n / 2.5; us.append([(u0, y0), (u1, y0), (u1, y1), (u0, y1)])
        e = n * 4; fs += [[3, 2, 1, 0], [e, e + 1, e + 2, e + 3]]; us += [[(u0, v0), (u1, v0), (u1, v0 + .03), (u0, v0 + .03)]] * 2
        self.mesh(mat, vs, fs, us, self.tint(col))

    def sheet(self, P, nrm, L, H, name, step=.035, lip=0., holes=(), rag=0.):
        """A surface P(u, v), L metres wide and H high, with a Poly Haven material and its relief standing out along nrm."""
        # straw is drawn out down the slope (pull)
        size, deep, (b0, b1) = SKIN[name]; nu, nv = max(2, round(L / step)), max(2, round(H / step)); ou = self.r.random(); ov = 0 if b1 - b0 < 1 else round(self.r.random() * 8) / 8
        fold = lambda y: b0 + (lambda t, s: t if t < s else 2 * s - t)(y % (2 * (b1 - b0)), b1 - b0) if b1 - b0 < 1 else y     # a strip is mirrored rather than repeated
        pull = 2.4 if "reed" in name else 1; uv = lambda i, j: (ou + i / nu * L / size, fold(j / nv * H / size / pull + ov)); vs = []; ph = self.r.random() * 6; N = nrm if callable(nrm) else (lambda u: nrm)      # a round wall gives its own direction at every u
        for j in range(nv + 1):
            for i in range(nu + 1):
                a = uv(i, j); low = rag * (.5 + .5 * math.sin(i / nu * L * 5 + ph) * math.sin(i / nu * L * 2.1)) * max(0, 1 - j / nv * H / .3)
                vs.append(V(P(i / nu, j / nv - low / H)) + N(i / nu) * (.02 + deep * height(name, *a)))
        fs, us = [], []; q = lambda i, j: j * (nu + 1) + i
        for j in range(nv):
            for i in range(nu):
                x, z = (i + .5) / nu * L, (j + .5) / nv * H
                if any(f < x < t and lo < z < hi for f, t, lo, hi in holes): continue
                c = ((i, j), (i + 1, j), (i + 1, j + 1), (i, j + 1)); e = [uv(*k) for k in c]
                fs.append([q(*k) for k in c]); us.append(e if abs(e[0][1] - e[2][1]) < .3 else [e[0]] * 4)
        if lip:                                                     # the thickness one sees at the edges
            for run in ([(i, 0) for i in range(nu + 1)], [(0, j) for j in range(nv + 1)], [(nu, j) for j in range(nv + 1)]):
                n0 = len(vs); vs += [V(vs[q(*k)]) - N(k[0] / nu) * lip for k in run]
                for x in range(len(run) - 1): a, b = uv(*run[x]), uv(*run[x + 1]); fs.append([q(*run[x]), q(*run[x + 1]), n0 + x + 1, n0 + x]); us.append([a, b, (b[0], b[1] + .04), (a[0], a[1] + .04)])
        n = len(vs); us = [list(u) for u in us]; self.mesh("ph:" + name, vs, fs, us, tuple(a * b for a, b in zip(TINT.get(name, (1, 1, 1)), self.dye if name == self.skin else (1, 1, 1))))

    def stone(self, c, right, out, w, h, d, cols=STONE):
        """One rough stone, its back at c, pillowed towards `out`."""
        c, right, out = V(c), V(right), V(out); up = V((0, 0, 1)); g = .003; vs = []
        for y, e in ((0, 0), (d * .55, 0), (d, .045)):
            for x, z in ((-1, -1), (1, -1), (1, 1), (-1, 1)):
                vs.append(c + right * (x * (w / 2 - g - e) + self.j(.018)) + up * (z * (h / 2 - g - e) + self.j(.018)) + out * (y + self.j(.012)))
        fs, us = [], []; x0, y0, x1, y1 = self.r.choice(STONES); y0, y1 = 1 - y1, 1 - y0
        ix, iy = (x1 - x0) * .2, (y1 - y0) * .2
        o = [(x0, y0), (x1, y0), (x1, y1), (x0, y1)]; q = [(x0 + ix, y0 + iy), (x1 - ix, y0 + iy), (x1 - ix, y1 - iy), (x0 + ix, y1 - iy)]
        for i in range(4):
            k = (i + 1) % 4; fs.append([i, k, 4 + k, 4 + i]); us.append([o[i], o[k], o[k], o[i]])
            fs.append([4 + i, 4 + k, 8 + k, 8 + i]); us.append([o[i], o[k], q[k], q[i]])
        fs.append([8, 9, 10, 11]); us.append(q); self.mesh("stone", vs, fs, us, self.tint(self.r.choice(cols), .16))

    def block(self, lo, hi, mat="mortar", col=(.62, .55, .48)):
        (x, y, z), (X, Y, Z) = lo, hi
        vs = [(x, y, z), (X, y, z), (X, Y, z), (x, Y, z), (x, y, Z), (X, y, Z), (X, Y, Z), (x, Y, Z)]
        fs = [[3, 2, 1, 0], [4, 5, 6, 7], [0, 1, 5, 4], [1, 2, 6, 5], [2, 3, 7, 6], [3, 0, 4, 7]]; us = []
        for f in fs:
            n = [max(vs[i][k] for i in f) - min(vs[i][k] for i in f) for k in range(3)]; a = n.index(min(n))
            us.append([tuple(vs[i][k] / 3 for k in range(3) if k != a) for i in f])
        self.mesh(mat, vs, fs, us, col)

    def poly(self, pts, mat, col, scale=3.):
        """A flat piece with any outline."""
        n = (V(pts[1]) - V(pts[0])).cross(V(pts[-1]) - V(pts[0])); a = max(range(3), key=lambda k: abs(n[k]))
        self.mesh(mat, pts, [list(range(len(pts)))], [[tuple(p[k] / scale for k in range(3) if k != a) for p in pts]], col)

    def lathe(self, c, prof, mat="wood", col=OAK, n=12, staves=True):
        c = V(c); vs = [c + V((r * math.cos(i * math.tau / n), r * math.sin(i * math.tau / n), z)) for r, z in prof for i in range(n)]
        for q in range(n):
            k = (q + 1) % n; u0, u1 = self.r.choice(BOARDS); ring = [[i * n + q, i * n + k, i * n + n + k, i * n + n + q] for i in range(len(prof) - 1)]
            ids = sorted({i for f in ring for i in f}); mp = {i: x for x, i in enumerate(ids)}
            us = [[(u0, prof[i][1]), (u1, prof[i][1]), (u1, prof[i + 1][1]), (u0, prof[i + 1][1])] for i in range(len(prof) - 1)]
            self.mesh(mat, [vs[i] for i in ids], [[mp[i] for i in f] for f in ring], us, self.tint(col, .14 if staves else .03))

    # --- parts ------------------------------------------------------------------------------------------------
    def stonewall(self, a, b, z0, z1, out, holes=(), cols=STONE, size=1., thick=.3):
        """Courses of stones from a to b (x, y). holes: (from, to, bottom, top) along the wall."""
        a, b, out = V((*a, 0)), V((*b, 0)), V((*out, 0)); d = b - a; L = d.length; d.normalize(); z = z0
        cuts = sorted([0, L] + [h[0] for h in holes] + [h[1] for h in holes])
        for s, e in zip(cuts, cuts[1:]):                            # the mortar behind the stones
            hs = [h for h in holes if h[0] <= (s + e) / 2 <= h[1]]; zs = [(z0, hs[0][2]), (hs[0][3], z1)] if hs else [(z0, z1)]
            for lo, hi in zs:
                if hi - lo < .02 or e - s < .02: continue
                p = [a + d * s, a + d * e]; q = [x - out * thick for x in p]
                self.block([min(v[k] for v in p + q) for k in (0, 1)] + [lo], [max(v[k] for v in p + q) for k in (0, 1)] + [hi])
        if PH:
            o = out * .0; self.sheet(lambda u, v: a + d * (L * u) + V((0, 0, z0 + (z1 - z0) * v)) + o, out, L, z1 - z0, self.wall, holes=[(f, t, lo - z0, hi - z0) for f, t, lo, hi in holes])
            for x, sg in ((0, 1), (L, -1)):                         # bigger cut stones hold the corners
                q, i = z0, 0
                while q < z1 - .1: h = min(self.r.uniform(.24, .32), z1 - q); w = (.46, .28)[i % 2]; self.stone(a + d * (x + sg * (w / 2 - .06)) + V((0, 0, q + h / 2)) + out * .02, d, out, w, h, .085, [(.80, .70, .56), (.74, .64, .52), (.84, .75, .62)]); q += h; i += 1
            return
        while z < z1 - .06:
            h = min(self.r.uniform(.2, .34) * size, z1 - z); h = z1 - z if z1 - z - h < .12 else h; x = -.03
            while x < L:
                w = self.r.uniform(.26, .62) * size; w = L + .03 - x if L - x - w < .2 else w; x0, x1 = x, x + w; x = x1
                for f, t, lo, hi in holes:                          # stones stop at a door or window
                    if z + h / 2 > lo and z + h / 2 < hi:
                        if x0 < f < x1 and x1 - f > f - x0 * 1 and x1 > t: x1 = f
                        if x0 >= f and x1 <= t: x0 = x1
                        elif x0 < f < x1: x1 = f
                        elif x0 < t < x1: x0 = t
                if x1 - x0 > .07:
                    self.stone(a + d * (x0 + x1) / 2 + V((0, 0, z + h / 2)) - out * .02, d, out, x1 - x0, h, self.r.uniform(.05, .11), cols)
            z += h

    def boardwall(self, a, b, z0, top, out, col=OAK, w=.2, ragged=.05):
        """Upright boards from a to b; top is a height or a function of the distance along the wall."""
        a, b, out = V((*a, 0)), V((*b, 0)), V((*out, 0)); L = (b - a).length; d = (b - a).normalized(); x = 0
        f = top if callable(top) else (lambda _: top)
        while x < L - .03:
            k = min(w * self.r.uniform(.7, 1.3), L - x); m = x + k / 2; o = a + d * m + out * self.j(.012); t = f(m)
            if t > z0 + .05: self.beam(o + V((0, 0, z0 + self.j(ragged))), o + V((0, 0, t + self.j(ragged * .4))), k - .012, .035, col, .006, up=out, seg=2)
            x += k

    def roof(self, e0, e1, r0, r1, sag=.12, cols=ROOF, row=.2, width=.22, rag=.05, holes=0.):
        """One slope: eave e0-e1, ridge r0-r1, shingle by shingle, sinking in the middle."""
        e0, e1, r0, r1 = map(V, (e0, e1, r0, r1)); ph = self.r.random() * 6
        def P(u, v):
            p = (e0.lerp(e1, u)).lerp(r0.lerp(r1, u), v)
            p.z -= sag * 4 * u * (1 - u) * (.35 + .65 * v) + .03 * math.sin(7 * u + ph + 3 * v); return p
        nrm = (e1 - e0).cross(r0 - e0).normalized(); nrm = nrm if nrm.z > 0 else -nrm
        N = 8
        for i in range(N):
            q = [P(i / N, 0), P((i + 1) / N, 0), P((i + 1) / N, 1), P(i / N, 1)]
            self.poly([p - nrm * (.13 if PH else .03) for p in q], "wood", (.13, .09, .07)); self.poly([p - nrm * (.15 if PH else .06) for p in q], "wood", (.2, .14, .1))
        SL = (r0 - e0).length; L = (e1 - e0).length; n = max(3, round(SL / row))
        if PH:
            reed = "reed" in self.skin; flip = (e1 - e0).cross(r0 - e0).z < 0
            self.sheet((lambda u, v: P(1 - u, v)) if flip else P, nrm, L, SL, self.skin, lip=.2 if reed else .09, rag=.10 if reed else .03); return P
        for i in range(n):
            u = -.012 - self.r.random() * .5 * width / L; v0, v1 = i / n, min(1.0, (i + 1.7) / n)
            while u < 1.0:
                w = width * self.r.uniform(.6, 1.35) / L; m = min(max(u + w / 2, 0), 1.01); u += w
                if self.r.random() < holes: continue
                a = P(m, v0 + self.j(rag * .5) / SL - (rag * self.r.random() / SL if i == 0 else 0)) + nrm * (.045 + self.r.random() * .02); b = P(m, v1) + nrm * .005
                side = (e1 - e0).normalized(); tilt = side * self.j(.02)
                self.beam(a + tilt, b - tilt, w * L - .008, .035, self.r.choice(cols), 0, up=nrm, seg=1)
        return P

    def ridge(self, P, col, n=9, w=.2):
        if PH: col = RIDGE.get(self.skin, col); w = .3 if "reed" in self.skin else w
        for i in range(n):
            a, b = P(i / n - .015, 1), P((i + 1) / n + .02, 1)
            for s in (-1, 1):
                up = (V((0, s, 1.1)) if abs((b - a).x) > abs((b - a).y) else V((s, 0, 1.1))).normalized()
                off = V((up.x, up.y, -.55)) * w * .42; self.beam(a + off + V((0, 0, .1 + self.j(.012))), b + off + V((0, 0, .1 + self.j(.012))), w, .04, col, 0, up=up, seg=1)

    def chimney(self, x, y, z0, z1, w=.9, d=.8, taper=.72, step=None):
        """Stones in rings, narrower towards the top, with a lip and two pots."""
        z = z0; step = step or (z0 + z1) / 2
        while z < z1 - .05:
            h = min(self.r.uniform(.19, .28), z1 - z); k = 1 if z < step else taper; W, D = w * k, d * k; lip = .07 if z1 - z - h < .22 else 0; W += lip * 2; D += lip * 2
            self.block((x - W / 2, y - D / 2, z), (x + W / 2, y + D / 2, z + h))
            for c, r, o, l in (((x, y - D / 2), (1, 0, 0), (0, -1, 0), W), ((x + W / 2, y), (0, 1, 0), (1, 0, 0), D), ((x - W / 2, y), (0, -1, 0), (-1, 0, 0), D)):
                n = max(1, round(l / .36)); cut = sorted([-l / 2 - .03, l / 2 + .03] + [-l / 2 + l * (i + 1) / n + self.j(.07) for i in range(n - 1)])
                for s, e in zip(cut, cut[1:]): self.stone(V((*c, z + h / 2)) + V(r) * (s + e) / 2 - V(o) * .02, r, o, e - s, h, self.r.uniform(.05, .09))
            z += h
        for s in (-1, 1): self.lathe((x + s * w * taper * .22, y, z1 - .02), [(.13, 0), (.11, .3), (.14, .32), (.14, .38), (.09, .38), (.08, .1)], "clay", (.70, .36, .22), 9, False)

    def door(self, c, right, out, w=.95, h=1.95, col=(.50, .33, .22)):
        c, r, o = V(c), V(right), V(out); up = V((0, 0, 1)); n = 5
        self.poly([c - r * w / 2 - o * .13, c + r * w / 2 - o * .13, c + r * w / 2 + up * h - o * .13, c - r * w / 2 + up * h - o * .13], "wood", (.08, .05, .04))
        for i in range(n):
            p = c + r * (-w / 2 + w * (i + .5) / n) - o * .06; self.beam(p + up * .03, p + up * h, w / n - .012, .05, col, .004, up=o, seg=2)
        for z in (.4, h - .4): self.beam(c - r * w * .46 - o * .02 + up * z, c + r * w * .3 - o * .02 + up * (z + self.j(.02)), .07, .02, (.17, .16, .17), 0, up=o, mat="iron", seg=1)
        self.lathe(c + r * w * .34 + up * h * .5 + o * 0, [(.05, -.05), (.05, .05)], "iron", (.35, .3, .22), 6, False)
        for s in (-1, 1): self.beam(c + r * s * (w / 2 + .07) - up * .02, c + r * s * (w / 2 + .07) + up * h, .16, .2, DARK, .012, up=o)
        self.beam(c - r * (w / 2 + .22) + up * (h + .1), c + r * (w / 2 + .24) + up * (h + .13), .22, .24, DARK, .012, up=o)

    def window(self, c, right, out, w=.6, h=.75, shutters=True, lit=False, sh=(.23, .36, .38)):
        c, r, o = V(c), V(right), V(out); up = V((0, 0, 1)); q = [c + r * x * w / 2 + up * z * h / 2 - o * .06 for x, z in ((-1, -1), (1, -1), (1, 1), (-1, 1))]
        self.poly(q, "lit" if lit else "glass", (1, 1, 1))
        for x in (-w / 6, w / 6): self.beam(c + r * x - up * h / 2 - o * .03, c + r * x + up * h / 2 - o * .03, .025, .02, (.10, .08, .07), 0, up=o, seg=1)
        for z in (-h / 6, h / 6): self.beam(c - r * w / 2 + up * z - o * .03, c + r * w / 2 + up * z - o * .03, .025, .02, (.10, .08, .07), 0, up=o, seg=1)
        for s in (-1, 1): self.beam(c + r * s * (w / 2 + .04) - up * h / 2, c + r * s * (w / 2 + .04) + up * h / 2, .1, .12, DARK, .006, up=o)
        self.beam(c - r * (w / 2 + .1) + up * (h / 2 + .05), c + r * (w / 2 + .1) + up * (h / 2 + .05), .12, .14, DARK, .008, up=o)
        self.beam(c - r * (w / 2 + .14) - up * (h / 2 + .05) + o * .04, c + r * (w / 2 + .14) - up * (h / 2 + .05) + o * .04, .11, .22, DARK, .008, up=o)
        if shutters:
            for s in (-1, 1):
                for i in range(2):
                    p = c + r * s * (w / 2 + .17 + i * .155) + o * (.05 + self.j(.01)); self.beam(p - up * h / 2 * 1.02, p + up * h / 2 * 1.02, .145, .035, sh, .003, up=o, seg=1)

    def frame(self, a, b, z0, z1, out, posts, braces=(), t=.17, rail=None):
        """Plaster between crooked timbers. posts: distances along the wall; braces: (from, to, +1 up / -1 down)."""
        a, b, o = V((*a, 0)), V((*b, 0)), V((*out, 0)); L = (b - a).length; d = (b - a).normalized(); up = V((0, 0, 1))
        self.poly([a + up * z0, b + up * z0, b + up * z1, a + up * z1], "plaster", (.97, .88, .72)); f = lambda x, z: a + d * x + up * z + o * .03
        self.beam(f(-.06, z0 + .07), f(L + .06, z0 + .07), t * 1.15, t, DARK, .018, up=o); self.beam(f(-.06, z1 - .05), f(L + .06, z1 - .05), t, t, DARK, .018, up=o)
        for x in posts: self.beam(f(x + self.j(.03), z0), f(x + self.j(.03), z1), t, t * .8, DARK, .022, up=o)
        for x, y, s in braces: self.beam(f(x, z0 + .08 if s > 0 else z1 - .08), f(y, z1 - .08 if s > 0 else z0 + .08), t * .8, t * .6, DARK, .03, up=o)
        if rail: self.beam(f(0, rail), f(L, rail), t * .8, t * .6, DARK, .02, up=o)

    def forge(self, x, y, w=1.3, d=1., h=.62, hood=False):
        """The hearth: rough stone, a bed of coals, and its light."""
        X, Y = x + w / 2, y + d / 2; x, y = x - w / 2, y - d / 2
        self.stonewall((x, y), (X, y), 0, h, (0, -1), size=.8, thick=.1); self.stonewall((X, y), (X, Y), 0, h, (1, 0), size=.8, thick=.1); self.block((x + .02, y + .02, 0), (X - .02, Y, h - .06))
        for i in range(70): self.beam(*(lambda p: (p, p + V((self.j(.09), self.j(.09), self.r.uniform(.02, .09)))))(V((self.r.uniform(x + .16, X - .16), self.r.uniform(y + .16, Y - .1), h - .05 + self.r.random() * .1))), .11, .1, (1, 1, 1), 0, mat="coal" if self.r.random() < .72 else "soot", seg=1)
        for p, q in (((x, y), (X, y)), ((X, y), (X, Y)), ((x, y), (x, Y))): self.beam((*p, h + .05), (*q, h + .05), .17, .14, (.62, .60, .60), .012, mat="stone")
        self.lights.append((((x + X) / 2, (y + Y) / 2 - .1, h + .45), (1, .40, .10), 50, .3))
        for i in range(16):                                         # flames, taller in the middle
            fx = self.r.gauss(0, .2); p = V(((x + X) / 2 + fx * w * .9, (y + Y) / 2 + (self.j(.2) if i % 3 else -.24 + self.j(.04)), h)); t = max(.12, .58 - abs(fx) * 1.5) * self.r.uniform(.6, 1.1)
            self.beam(p, p + V((self.j(.12), self.j(.05), t * (1 if i % 3 else .55))), .2 if i % 3 else .13, .1, (1, 1, 1), .06, mat="flame" if i % 3 else "flamehot", seg=4, taper=.08)
        if hood:                                                    # a sooty plank hood, up into the chimney
            z = h + 1.
            for i in range(6): k = (i + .5) / 6; self.beam((x + w * k, y + .02, z), (x + w * (.3 + .4 * k), Y - .1, z + 1.1), w / 6 + .02, .04, (.3, .22, .18), 0, up=(0, -1, .4), seg=1)
            self.beam((x - .05, y, z), (X + .05, y, z), .12, .12, DARK, .01)

    def anvil(self, x, y, s=1.):
        self.lathe((x, y, 0), [(.27 * s, 0), (.25 * s, .25), (.26 * s, .5), (0, .5)], "wood", (.55, .40, .28), 10)
        I = (.50, .52, .58); z = .5; self.block((x - .19, y - .12, z), (x + .19, y + .12, z + .08), "iron", I); self.block((x - .1, y - .07, z + .08), (x + .1, y + .07, z + .2), "iron", I)
        self.block((x - .26, y - .1, z + .2), (x + .24, y + .1, z + .34), "iron", (.66, .68, .74)); self.beam((x - .24, y, z + .28), (x - .55, y, z + .31), .17, .13, (.66, .68, .74), 0, mat="iron", seg=2, taper=.25)

    def barrel(self, x, y, s=1., water=False):
        r, h = .29 * s, .82 * s; self.lathe((x, y, 0), [(r * .85, 0), (r, h * .3), (r * 1.03, h * .5), (r, h * .7), (r * .86, h), (r * .76, h), (r * .76, h * .86), (0, h * .86)], "wood", (.60, .42, .28), 13)
        for z in (.14, .34, .68, .88): k = r * (.85 + .2 * math.sin(math.pi * z)) + .012; self.lathe((x, y, h * z), [(k, -.03), (k, .03)], "iron", (.24, .23, .25), 13, False)
        if water: self.lathe((x, y, h * .9), [(r * .78, 0), (0, 0)], "glass", (1, 1, 1), 13, False)

    def logs(self, x, y, rows=4, l=.5, along=(0, 1)):
        for i in range(rows):
            for k in range(rows - i):
                p = V((x, y, .08 + i * .135)) + V((along[1], -along[0], 0)) * ((k + i / 2) * .155) + V((*along, 0)) * self.j(.05); self.beam(p, p + V((*along, 0)) * l, .14, .13, (.70, .52, .36), .004, seg=1)

    def sign(self, p, out):
        """An iron arm with a board and a small anvil on it."""
        p, o = V(p), V(out); self.beam(p, p + o * .95 + V((0, 0, .06)), .06, .06, (.2, .18, .18), 0, mat="iron"); self.beam(p - V((0, 0, .4)), p + o * .5, .04, .04, (.2, .18, .18), 0, mat="iron")
        c = p + o * .6 - V((0, 0, .42)); s = V((1, 0, 0)) if abs(o.y) > .5 else V((0, 1, 0))
        # the board hangs across the arm so that it reads from the front
        if abs(o.x) > .5: s, o = V((1, 0, 0)), V((0, -1, 0))        # an arm to the side: the board still faces us
        for x in (-.2, .2): self.beam(c + s * x + V((0, 0, .28)), c + s * x + V((0, 0, .5)), .02, .02, (.2, .18, .18), 0, mat="iron", seg=1)
        for i in range(3): self.beam(c + s * -.36 + V((0, 0, -.18 + i * .19)), c + s * .36 + V((0, 0, -.18 + i * .19)), .185, .05, (.30, .42, .42), .004, up=o, seg=1)
        q = c + o * .04 + V((0, 0, -.02)); g = (.95, .70, .28)
        for w, z, h in ((.4, .1, .1), (.16, 0, .12), (.3, -.1, .08)): self.beam(q + s * -w / 2 + V((0, 0, z)), q + s * w / 2 + V((0, 0, z)), h, .03, g, 0, up=o, mat="gold", seg=1)

    def lantern(self, x, y, z):
        self.block((x - .07, y - .07, z - .22), (x + .07, y + .07, z), "lit", (1, 1, 1)); self.block((x - .1, y - .1, z), (x + .1, y + .1, z + .05), "iron", (.2, .18, .18)); self.block((x - .09, y - .09, z - .26), (x + .09, y + .09, z - .22), "iron", (.2, .18, .18))

    # --- into Blender -----------------------------------------------------------------------------------------
    def warp(self, lean=(.012, 0), wob=.075):
        ph = [self.r.random() * 6 for _ in range(6)]
        for vs, *_ in self.m.values():
            for i, (x, y, z) in enumerate(vs):
                k = min(1, max(0, z) / 1.5)
                vs[i] = (x + lean[0] * z * z / 3 + wob * k * math.sin(.9 * z + .8 * y + ph[0]), y + lean[1] * z + wob * k * math.sin(1.1 * z + .7 * x + ph[1]), z + k * wob * .8 * (math.sin(1.1 * x + ph[2]) + .5 * math.sin(1.7 * y + ph[3])))

    def build(self, mats):
        for name, (vs, fs, us, cs) in self.m.items():
            if name in ("wood", "stone", "plaster", "mortar"):      # dirt near the ground, and broad lighter and darker patches
                c = 0
                for f in fs:
                    x, y, z = [sum(vs[i][k] for i in f) / len(f) for k in range(3)]; blot = 1 + .17 * math.sin(1.9 * x + 1.3 * y + 1) * math.sin(2.3 * z + .8 * x) + .07 * math.sin(4.3 * x - 3.1 * z)
                    for i in f: g = blot * (.62 + .38 * min(1, max(0, vs[i][2]) / .8)); r, gg, b, a = cs[c]; cs[c] = (r * g, gg * g * (.98 if g < .9 else 1), b * g * (.94 if g < .9 else 1), a); c += 1
            me = bpy.data.meshes.new(name); me.from_pydata(vs, [], fs); me.update()
            me.uv_layers.new(name="uv").data.foreach_set("uv", [c for u in us for c in u]); me.color_attributes.new("tint", "FLOAT_COLOR", "CORNER").data.foreach_set("color", [c for q in cs for c in q])
            o = bpy.data.objects.new(name, me); bpy.context.collection.objects.link(o); me.materials.append(mats(name))
        for p, c, e, r in self.lights:
            l = bpy.data.lights.new("fire", "POINT"); l.color = c; l.energy = e; l.shadow_soft_size = r; o = bpy.data.objects.new("fire", l); o.location = p; bpy.context.collection.objects.link(o)
