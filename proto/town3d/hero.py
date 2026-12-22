"""python hero.py OUT PIXELS_HIGH [SAMPLES]: an armoured adventurer built from code only (a test, like the smithy)."""
import sys
from figure import *
out, high = sys.argv[1], int(sys.argv[2]); samples = int(sys.argv[3]) if len(sys.argv) > 3 else 24

# --- legs -------------------------------------------------------------------------------------------------------
for s, foot, yaw in ((-1, V((-.17, .10, .09)), .45), (1, V((.13, -.10, .09)), -.18)):
    hip = V((s * .095, 0, .94)); knee = bend(hip, foot, .435, .43, (s * .22, -1, 0)); sh = foot - knee; side = V((1, 0, 0))
    loft("blue", along(hip, knee, (-.05, .098, .105), (.25, .095, .1), (.6, .08, .085), (1.02, .06, .063)), 18, side)
    loft("steel", along(hip, knee, (.38, .098, .1), (.42, .1, .103), (.7, .085, .088), (.9, .073, .076)), 20, side, thick=.004)
    loft("steel", along(knee, foot, (.1, .062, .066), (.16, .066, .07), (.35, .068, .076), (.6, .057, .06), (.88, .046, .05), (1.0, .053, .058)), 20, side, thick=.004, mod=lambda t, i: 1 + .07 * max(0, math.cos(t + pi / 2)) ** 6)
    ball("steel", knee + V((0, -.022, .005)), (.068, .06, .07), 18); tube("brass", [knee + V((.071 * math.cos(t), -.022 - .05 * abs(math.sin(t)) - .008, .005 + .0 + .03 * math.sin(t * 2) * 0)) for t in [pi * i / 8 for i in range(9)]], .005)
    for q in (-.055, .06): loft("dark", along(knee, knee + V((0, 0, 1)) * .001 + (hip - knee if q > 0 else foot - knee).normalized() * abs(q), (.75, .073, .077), (1.25, .069, .074)), 18, side, thick=.004)
    for t, w in ((.17, .069), (.99, .055)): tube("brass", [knee.lerp(foot, t) + V((w * math.cos(a), w * 1.08 * math.sin(a), 0)) for a in [tau * i / 14 for i in range(14)]], .005, close=True)
    f = V((math.sin(yaw) * -s * -1 if s < 0 else math.sin(yaw) * -1, -math.cos(yaw), 0)); f = V((s * abs(math.sin(yaw)), -math.cos(yaw), 0)); w = V((-f.y, f.x, 0)); g = lambda y, z: V((foot.x, foot.y, 0)) + f * y + V((0, 0, z))
    loft("leather", [(g(-.075, .05), .03, .036), (g(-.055, .05), .042, .048), (g(0, .06), .046, .058), (g(.07, .045), .05, .043), (g(.13, .034), .048, .032), (g(.175, .026), .032, .022), (g(.195, .024), .014, .012)], 16, w)
    for y, wd, h, z in ((.0, .05, .064, .062), (.04, .052, .054, .055), (.08, .054, .045, .047), (.12, .052, .037, .04), (.155, .044, .03, .033)): loft("steel", [(g(y, z), wd, h), (g(y + .045, z - .008), wd * .95, h * .85)], 18, w, thick=.003)
    ball("steel", g(.196, .027), (.036, .03, .024), 14); ball("steel", g(-.052, .058), (.044, .044, .05), 14)

# --- skirt, body --------------------------------------------------------------------------------------------------
fold = lambda t, i: 1 + i ** 2.5 * (.10 + .15 * math.sin(11 * t + 1 + math.sin(2 * t)) + .06 * math.sin(5 * t + 2.2) + .04 * math.sin(19 * t))
loft("red", [((0, 0, 1.1), .14, .115), ((0, 0, 1.0), .16, .135), ((0, 0, .88), .19, .162), ((0, .005, .75), .21, .19), ((0, .01, .62), .232, .215), ((0, .012, .565), .24, .222)], 72, mod=fold, thick=.006)
tube("brass", [V((.24 * 1.03 * fold(-t, 1) * math.cos(t), .012 + .222 * 1.03 * fold(-t, 1) * math.sin(t), .575)) for t in [tau * i / 90 for i in range(90)]], .0065, 6, close=True)
for z, a, b in ((1.085, .158, .128), (1.03, .172, .143), (.975, .186, .157)):
    loft("steel", [((0, 0, z + .03), a - .012, b - .012), ((0, 0, z), a, b), ((0, 0, z - .032), a + .008, b + .008)], 36, thick=.004)
    tube("brass", [V(((a + .011) * math.cos(t), (b + .011) * math.sin(t), z - .032)) for t in [tau * i / 32 for i in range(32)]], .0042, 6, close=True)
    for t in range(12): t = tau * (t + .5) / 12; ball("brass", ((a + .005) * math.cos(t), (b + .005) * math.sin(t), z + .002), .006, 8)
for s in (-1, 1):                                                   # plates over the thighs
    c = V((s * .115, -.135, .93)); grid("steel", lambda u, v: c + V(((u - .5) * (.15 - .05 * v * v), -.045 * math.sin(pi * u) - .03 * v - .012, -.22 * v - .02 * math.sin(pi * u) * v)), 10, 8, thick=.004); e = lambda u, v: c + V(((u - .5) * (.15 - .05 * v * v), -.045 * math.sin(pi * u) - .03 * v - .016, -.22 * v - .02 * math.sin(pi * u) * v))
    tube("brass", [e(0, i / 6) for i in range(7)] + [e(i / 8, 1) for i in range(1, 9)] + [e(1, 1 - i / 6) for i in range(1, 7)], .0045, 6)
keel = lambda t, i: 1 + .09 * max(0, math.cos(t + pi / 2)) ** 10 * math.sin(pi * min(1, i * 1.2))
loft("mail", [((0, 0, 1.05), .13, .1), ((0, 0, 1.2), .15, .115), ((0, 0, 1.36), .175, .12), ((0, .005, 1.46), .15, .095), ((0, .01, 1.52), .07, .07)], 24)
loft("steel", [((0, -.002, 1.095), .148, .118), ((0, -.004, 1.13), .143, .116), ((0, -.012, 1.2), .158, .13), ((0, -.018, 1.29), .182, .15), ((0, -.014, 1.37), .186, .146), ((0, -.004, 1.43), .165, .12), ((0, .002, 1.465), .135, .1)], 40, mod=keel, thick=.005)
for s in (-1, 1):
    for k in range(3): p = .35 + k * .28; tube("dark", [V((s * (.03 + .13 * q), -.004 - .158 * math.sqrt(max(0, 1 - ((.03 + .13 * q) / .2) ** 2)) * (1.0 - .1 * q), 1.17 + q * (.05 + .075 * k) + .0 * p)) for q in [i / 8 for i in range(9)]], .003, 6)
loft("leather", [((0, 0, 1.125), .152, .124), ((0, 0, 1.145), .154, .126), ((0, 0, 1.165), .153, .125)], 32, thick=.006); tube("brass", [(-.03, -.137, 1.12), (.03, -.137, 1.12), (.03, -.137, 1.17), (-.03, -.137, 1.17)], .006, 6, close=True)
for x, y, w in ((-.15, -.075, .038), (-.172, .005, .03)): loft("leather", [((x, y, 1.12), w, .028), ((x * 1.05, y * 1.05, 1.09), w * 1.1, .034), ((x * 1.06, y * 1.06, 1.045), w, .032)], 12, (0.3, 1, 0)); ball("brass", (x * 1.05 - .034, y - .01, 1.09), .007, 8)

# --- arms, sword ----------------------------------------------------------------------------------------------------
SW = V((0, -.36, 0)); lean = lambda z: SW + V((0, .05 * z, z))
for s, hz in ((-1, 1.175), (1, 1.09)):
    sh = V((s * .195, .005, 1.425)); hand = lean(hz) + V((s * .045, .045, .01)); el = bend(sh, hand, .30, .27, (s * 1, .25, -.55)); side = V((0, 0, 1))
    loft("mail", along(sh, el, (-.1, .055, .055), (.2, .066, .066), (.6, .056, .058), (1, .047, .047)), 18, side); loft("steel", along(sh, el, (.42, .066, .067), (.5, .067, .068), (.85, .057, .058)), 20, side, thick=.004)
    ball("steel", el, (.058, .058, .058), 16); d = (hand - el).normalized(); fan = (el - (sh + hand) / 2).normalized()
    grid("steel", lambda u, v: el + fan * (.03 + .055 * math.cos(v * 1.4)) + d.cross(fan) * .075 * math.sin(v * 1.4) * math.cos(u * tau) + d * .06 * math.sin(v * 1.4) * math.sin(u * tau), 18, 5, True, .004)
    loft("steel", along(el, hand, (.14, .05, .052), (.3, .054, .056), (.6, .046, .047), (.72, .038, .039)), 20, side, thick=.004); loft("leather", along(el, hand, (.0, .042, .042), (.8, .032, .034), (1, .028, .032)), 14, side)
    loft("steel", along(el, hand, (.56, .062, .064), (.6, .06, .062), (.74, .044, .046), (.86, .036, .04)), 20, side, thick=.004); tube("brass", [el.lerp(hand, .56) + side.cross(d).normalized() * .064 * math.cos(t) + d.cross(side.cross(d)).normalized() * .066 * math.sin(t) for t in [tau * i / 14 for i in range(14)]], .0045, 6, close=True)
    c = lean(hz); a0 = math.atan2(.045, s * .045); loft("steel", [(hand + d * -.02, .04, .026), (hand + d * .015, .046, .026), (hand + d * .045, .044, .022)], 14, side)
    for k in range(4):                                              # fingers closed around the grip
        z = V((0, 0, .032 - k * .022)); r0 = .034; tube("steel", [c + z + V((r0 * math.cos(a0 - s * (-.55 + 3.6 * q)), r0 * math.sin(a0 - s * (-.55 + 3.6 * q)), 0)) for q in [i / 9 for i in range(10)]], .0125, 8, .85)
        for q in (.18, .5, .78): ball("dark", c + z + V((.042 * math.cos(a0 - s * (-.55 + 3.6 * q)), .042 * math.sin(a0 - s * (-.55 + 3.6 * q)), 0)), .0075, 8)
    tube("steel", [hand + V((-s * .01, -.01, .04)), c + V((s * .02, .03, .055)), c + V((-s * .02, .025, .05))], .013, 8, .8)
    ax = V((s * .75, -.05, .55)).normalized(); X = ax.cross(V((0, 1, 0))).normalized(); Y = ax.cross(X); pc = sh + V((s * .005, 0, .005))   # shoulder plates
    for k, (r0, z0, m0, m1) in enumerate(((.112, -.055, .02, 1.42), (.104, -.085, .95, 1.62), (.096, -.115, 1.05, 1.75))):
        q = pc + V((s * .012 * k, 0, z0 + .055)); fn = lambda u, v, e=0: q + (ax * math.cos(m0 + (m1 - m0) * v) + (X * math.cos(u * tau) + Y * 1.06 * math.sin(u * tau)) * math.sin(m0 + (m1 - m0) * v)) * (r0 + e)
        grid("steel", fn, 28, 8, True, .004); tube("brass", [fn(i / 28, 1, .004) for i in range(28)], .005, 6, close=True)
    ball("brass", pc + ax * .114, .017, 12)
bl = lambda w, t, z: (lean(z), w, t)
loft("blade", [bl(.031, .0055, .965), bl(.029, .0055, .6), bl(.025, .005, .22), bl(.019, .004, .1), bl(.002, .001, .012)], 4, sub=0); loft("dark", [(lean(.95) + V((0, 0, 0)), .008, .0066), (lean(.45), .006, .006)], 8, sub=0)
tube("brass", [lean(.985) + V((x, 0, .02 * abs(x / .13) ** 2 * -1)) for x in [-.135 + .0225 * i for i in range(13)]], .0125, 10)
for s in (-1, 1): ball("brass", lean(.965) + V((s * .138, 0, 0)), .02, 12)
tube("grip", [lean(z) for z in (.99, 1.1, 1.235)], .0165, 12); ball("brass", lean(1.262), (.03, .022, .03), 16); ball("red", lean(1.262) + V((0, -.018, 0)), .013, 10)

# --- cloak ----------------------------------------------------------------------------------------------------------
def cloak(u, v):
    a = (u - .5) * 3.9; w = v ** .8; f = math.sin(a * 6.3 + 1.2 * math.sin(v * 2.4) + .6) * .5 + math.sin(a * 13 + 2 + 2 * v) * .28 + noise.noise(V((a * 2, v * 3, 1))) * .8
    r = 1 + f * .42 * w; rx, ry = .20 + .17 * w, .135 + .20 * w
    return (math.sin(a) * rx * r + .02 * w * math.sin(v * 5), .02 + math.cos(a) * ry * r + .13 * v * v, 1.475 - 1.36 * v + .03 * math.sin(a * 3 + 1) * v + .035 * math.cos(a) * (1 - v))
grid("red", cloak, 96, 40, thick=.007); tube("brass", [V(cloak(i / 120, .992)) for i in range(121)], .007, 6)
for s in (0, 1): tube("brass", [V(cloak(s, i / 40)) for i in range(41)], .0065, 6)
def cowl(u, v):
    t = u * tau; k = v * tau; n = noise.noise(V((math.cos(t) * 2, math.sin(t) * 2, v * 3))) * .03; c = V((.105 * math.cos(t), .012 + .098 * math.sin(t), 1.503 + .02 * math.sin(t))); r = .04 + n + .007 * math.sin(k * 3 + t * 2)
    return c + V((math.cos(t), math.sin(t), 0)) * r * 1.35 * math.cos(k) + V((0, 0, 1)) * r * .8 * math.sin(k)
grid("red", cowl, 48, 16, True)
for s in (-1, 1): ball("brass", (s * .1, -.108, 1.468), (.026, .012, .026), 14); 
tube("brass", [V((.1 * x, -.12 - .018 * (1 - x * x), 1.466 - .035 * (1 - x * x))) for x in [i / 6 - 1 for i in range(13)]], .005, 6)

# --- helmet ---------------------------------------------------------------------------------------------------------
HP = [(0, .078), (.12, .083), (.3, .088), (.5, .098), (.65, .101), (.78, .094), (.88, .075), (.95, .048), (1, .008)]
def prof(v):
    for (a, x), (b, y) in zip(HP, HP[1:]):
        if v <= b: k = (v - a) / (b - a); return x + (y - x) * k
    return HP[-1][1]
def helm(u, v, e=0.):                                               # u .5 is the front
    a = (u - .5) * tau; r = prof(v) + e; front = max(0, math.cos(a)); ridge = .012 * front ** 14 * math.sin(pi * min(1, v * 1.05))
    return V((math.sin(a) * r * .93, -math.cos(a) * (r * 1.16 + ridge) + (.012 if front == 0 else 0), 1.535 + .285 * v - (.03 * front ** 2 * (1 - v) ** 3) + e * .5))
NU, NV = 80, 40
def slot(u, v): a = abs(u - .5); return (a < 2.01 / 80 and v < .5) or (a < 9.01 / 80 and .44 < v < .565 and not (a < 1 / 80 and v > .5))
grid("steel", helm, NU, NV, True, .005, skip=slot); ball("void", (0, 0, 1.655), (.078, .092, .11), 16)
for s in (-1, 1):
    P = [(2 / 80, 0), (2 / 80, .22), (2 / 80, .44), (5 / 80, .445), (9 / 80, .455), (9.6 / 80, .5), (9 / 80, .56), (5 / 80, .565), (1 / 80, .565)]; tube("brass", [helm(.5 + s * a, v, .006) for a, v in P], .0042, 6)
tube("brass", [helm(i / 40, 0, .004) for i in range(41)], .006, 6); tube("brass", [helm(.5, .57 + i * .0215, .006) for i in range(20)], .006, 8); tube("brass", [helm(0, 1 - i * .05, .006) for i in range(1, 16)], .006, 8)
for i in range(18): u = i / 18; (abs(u - .5) > .13) and ball("brass", helm(u, .60, .005), .0055, 8)
for i in range(150):                                                # the crest, hair by hair
    k = R.random(); b = helm(.5, .80 + .2 * min(1, k * 2), 0) if k < .5 else helm(0, 1 - .22 * (k - .5) * 2, 0); l = .16 + .14 * k + R.uniform(-.03, .03); j = R.gauss(0, .011); h = .085 * (1 - .5 * k)
    tube("plume", [b + V((j * t * 2 + .012 * math.sin(3 * t + i), l * t * (.35 + t * .8), h * math.sin(t * 2.1) * 1.1 - .11 * k * t * t - .05 * t ** 3)) for t in (0, .2, .4, .6, .8, 1)], .0062, 5, .25)

shoot(out, high, samples)
