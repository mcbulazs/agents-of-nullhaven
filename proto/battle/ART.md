# Art style test (draft, 2026-12-20)

Take 2: **pixel art**. Take 1 (smooth vector paper puppets on a painted backdrop) was tried the
same day and the user didn't like it at all; it is gone (never committed).

It lives in the throwaway battle prototype (`js/pixel.js`, `gallery.html`) to judge it in
motion; nothing here is final.

## How it works

- Characters are still **rigs**: parts on joints (legs, torso, head, arms, weapon), posed by
  angles. Each part is rasterised onto a coarse grid, **1 art pixel = 4 screen pixels**, gets its
  own 1-pixel ink outline, and is laid over the sprite. Fixed bits (heads, headgear, torso, mites,
  the Warden's helm) are hand-made grids of characters, one per palette colour.
- So no animation frame is drawn by hand, and 3 classes × 4 personalities × gear cost nothing
  extra: gear recolours a trim or swaps a part.
- Motion is stepped (idle bobs 1 pixel, 2–7 steps a second), like real pixel animation.
- The backdrop is the FLUX painting, box-downscaled to 240×120 and quantised to 20 colours
  (`art/region-causeway-px.png`), drawn with smoothing off.

## Rules

- **Grid:** the stage is 240×120 art pixels (960×480 screen), ground at y = 95 (380 on screen).
  Heroes are ~26 art pixels tall plus headgear, the Warden ~54, mites 7.
- **Outline:** ink `#14101e`, one art pixel, around every part. Null creatures get a broken
  outline (a fixed pattern of gaps).
- **Shading:** two tones per part, the shadow on the back side. No gradients, no anti-aliasing.
- **Class = colour and silhouette:** Blade blue `#4f7fd0` (helmet, sword, round shield), Bow
  green `#4fae62` (hood, bow, arrows), Spark violet `#9a6ae0` (pointed hat, staff, bolts).
- **Personality = pose and rhythm:** direct heroes lean 1 pixel in with the weapon forward;
  deliberate ones raise their guard and bob slowly; quick ones bob fast.
- **Rarity = trim, then sparkle:** common adds nothing, rare `#4fa8ff`, epic `#c07cff` plus
  blinking pixels. A class ability is gold `#ffc53a`.
- **Null creatures:** void purple (`#3a2563`), cyan wire `#6ff0f0` eyes and cracks that pulse.
  Enraged turns them magenta `#f04ae0`; an opening (weak spot) is yellow `#ffe066`.
- **Stage:** the region dims 20% and, at the right edge, dithers (Bayer 4×4) into the void with a
  faint wire grid: the null, where enemies come from. Text over the art gets an ink outline or a
  dark plate.

## Open

- Does it feel right in motion, and does a personality read without the labels?
- A pixel font for damage numbers and labels (they are still the system font).
- Hand-drawn key poses (attack, hurt) could replace the rasterised limbs where they look stiff.

## Take 3: painted stills (2026-12-20)

The user didn't like the pixel take either (it looks unpolished: code-placed pixels and rotated
limbs top out at programmer art) and won't pay an artist. Take 3 follows Shakes & Fidget: still
painted figures generated with FLUX (`generate-image` skill), cut out of a magenta background,
on a FLUX backdrop. Fights move only whole pictures: a lunge, a white hit flash, a shake and a
damage number. Page `painted.html`, images in `art/painted/` (`*-cut.png` are the cutouts).
Style line used for every prompt: "hand-painted cartoon fantasy game illustration, thick dark
ink outlines, warm saturated colours, slightly exaggerated chunky proportions, soft cel shading,
no text, no letters". Five FLUX images so far (one retry for Spark). Verdict pending.

## Take 4 idea: FLUX, then pixelate (2026-12-20, the user's idea)

Generate a painted image with FLUX, then pixelate it: area-average downscale, hard alpha, one
shared palette (median cut), a 1-pixel ink outline. To animate, pose the *big* image (squash,
lean, recoil, later limbs cut out at full size) and pixelate each frame, so nothing is ever
rotated at pixel size (what made take 2 look stiff). Script `tools/pixelate.py` (runs in the
ai-image container); results `art/painted/px-*.png`, `px-anim.gif`. Hero 96 px tall on a 480×270
stage looks best. Seen so far: a shared scene palette shifts colours (the Blade's blue went
teal) and the purple Warden melts into the purple sky. Verdict pending.

### Lane test (2026-12-20)

`lane.html` + `js/lane.js` (http://192.168.0.20:8089/lane.html): the lane staging in take-4 art.
The hero hops toward the null on a scrolling far layer (FLUX, tiled with `ai-image tile`,
pixelated) over a code-drawn ground strip; a pack of mites, then a horde, render in out of the
null (cyan wire edge, then a Bayer dither fill) and dissolve back into it, their shards pulled
toward the edge; then the Warden walks in and shows its telegraph (hammer icon + filling bar,
red edge, shake near the end), slams, and stays open (yellow edge + "!"). Shield bash / Arc
bolt, Nova and Resolve work; rules are simplified, not engine.js. Sprites are baked by
`tools/bake_lane.py` into `art/lane/` (per-sprite palettes, premultiplied shrink, cyan outline
for null creatures so they never melt into a dark sky). Costs: 2 more FLUX images (mite,
meadow). Verdict pending.
Rule learned: FLUX ignores "facing right" about half the time (the Blade came out facing left
and looked unsettling walking backwards). Check every figure's facing and set `mirror` in
`bake_lane.py`; heroes face right, enemies face left. Smoke test: `tools/shot/proto-lane.mjs`.

### Impact, depth, sound (2026-12-20)

The user: "best so far but something is missing" → picked impact, depth and sound (not
atmosphere, for now).
- **Impact:** hit-stop (the world holds 55 ms, 120 ms on a crit), knockback, spark bursts, a
  pixel sword arc on every Blade swing, bigger damage numbers that pop, a white screen flash on
  crits, the slam cracks the ground, throws dirt and shakes harder.
- **Depth:** three more planes: FLUX props (tree, fence, ruin, grass; never two of a kind side
  by side) at 0.6× scroll, the ground at 1×, dark foreground grass passing in front at 1.5×.
  `bake_lane.py` drops pixel islands under 12 px (seed heads that came apart when shrinking).
- **Sound:** a tiny WebAudio synth in `lane.js`, no files: steps, swoosh, hit, crit, mite pop,
  bolt, hurt, the slam, a rising wind-up tone, interrupt, nova, emerge, victory and defeat
  jingles. Starts after the first click or key (browser rule); "Sound: on/off" button.
4 more FLUX images (props).

### Real poses, a 4th scenery layer (2026-12-20)

The user found rotate-and-squish animation "funky". The Blade now uses **separate FLUX
paintings per pose** (strike, hurt, walk; the idle is the old one), baked by `bake_poses()`:
each is scaled so helmet-to-boots is 66 px (the helmet is found as the topmost blue), lined up
on the feet, one shared palette. Pixelation hides most differences between the paintings, but
not all: the helmet and the face change a bit from pose to pose. The windup painting lost its
steel sword in the cutout (white background), so the windup is still a crouched idle. Spark,
Warden and mites still use rotate-and-squish.
**Next idea:** FLUX.2 [klein] on this Cloudflare account can *edit* an image ("same character,
now swinging the sword" from the idle as reference), which should keep the character far more
consistent. `ai-image` has no edit command yet.
4th layer: a hazy row of distant trees and ruins (the props shrunk, 10 colours, washed toward
the sky) at 0.42× scroll, between the backdrop (0.3×) and the middle props (0.6×).
**Verdict on the per-pose paintings: rejected** ("it's off"): the character visibly changes
between poses. Back to the one idle painting posed by squash and lean; `bake_poses()` removed
(the pose paintings stay in `art/painted/blade-{windup,strike,hurt,walk}*.png`). The 4th layer
stays. Don't retry separate generations per pose; FLUX.2 [klein] editing was offered and declined.
**4th layer, take 2:** the shrunken prop copies looked "off" and floaty. Now one seamless
treeline band (its own FLUX painting: a row of round trees on one ground line, cropped, tiled,
magenta keyed by colour because `ai-image cutout` left it half-transparent), 12 colours,
lightly hazed, drawn with its base tucked behind the ground strip so it can't float.
Rule: distant layers are continuous bands standing on a hidden base, never loose sprites.

## Files

`art/painted/` keeps only what the pages and bake scripts read: the cutouts (`*-cut.png`),
`lane-far-tile.png`, `treeline-cut.png`, `backdrop.png` (take 3) and the take-4 demo renders
(`px-*`). The raw FLUX generations and the rejected pose paintings live outside git, in
`~/claude-sync/aon/art-raw/` (synced between the laptop and the PC).
