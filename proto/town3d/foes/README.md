# Enemies, sculpted one by one

Each theme is a file, each enemy a function: a sculpture of its own in code, drawn in six frames for the battle lane.
Tools: `../foekit.py` (read it whole). The bar for quality: `millback` in `wild.py` (read it, look at `../out/foes-wild.png`).
No figure generator: don't write a shared body, head or "humanoid" function that several enemies call. Small helpers inside one enemy are fine.

## Making one
- `from foekit import *`, `NAME = "Theme name"`, then `@foe("Title", "trait")` directly above `def shortname(p):`. No other files.
- Faces -y, stands on z 0, centred on the origin; -x is the side towards the camera, which looks from the front right, a little above.
  So the picture shows its front and its right side; put weapons and interesting things at -x and -y. The picture is mirrored later.
- `p(idle, windup=, slam=, hurt=, exposed=, idle2=)` picks a value per frame. idle2 = a small breath. windup = the clear warning before a blow,
  body drawn back (+y), readable from the silhouette alone. slam = the blow itself, thrown forward (-y) up to 0.6 m. hurt = knocked back.
  exposed = worn out, sagging, open. Move the whole body, not one part, and let the blow suit the creature. `R` is reseeded per frame, so random
  details stay put if you draw the same number of them in every frame.
- Materials: a name from MATERIALS or your own, written `"8a4a36 matte"` (kinds: matte, wet, metal, glass, ghost, glow). `blood`, `red` etc. are in the list.
- Size: ordinary enemies 1.6-2.2 m high (or long, if low), `gate` ones 2.5-2.9 m. The frame is 4.1 m wide and 3.3 m high; the script says when something is cut off.

## What reads at this size (72 pixels per metre, about 28 colours)
- Silhouette first: a stranger should name it from the outline. Exaggerate the one thing it's about. Nothing thinner than 0.02 m; eyes 0.03 m or bigger and glowing.
- 3-4 colours far apart in brightness; never dark on dark. Add texture with many small shapes (shingles, scales, plates, tufts, stones), not with flat colour.
- Grown-up fantasy: strange, weighty, a bit melancholy or menacing. Not cute, not cartoony, no gore for its own sake, no jokes about programming, no nudity.
- Avoid mannequins: no smooth sausage limbs with ball joints. Taper, bend, armour, drape, break up.
- Everything must connect: no floating parts unless it's magic and looks it.

## Checking
`DRAFT=1 ./foes.sh THEME` (from proto/town3d) draws three frames of all your enemies in about 10 s each and makes `out/foes-THEME.png`; `DRAFT=1 ./foes.sh THEME:foe1,foe2`
only some of them (the sheet keeps the rest). Look at the sheet with Read. The bar at the left of each is a person.

## The commonest mistake: toys
The owner refuses "cartoony". Smooth balloon bodies, candy colours, white eyeballs with pupils and sausage limbs look like toys. Go for weathered
and grim: muted dirty colours with one strong accent, surfaces built of many small overlapping pieces, small sunken glowing eyes, limbs that taper and bend.
Check that weapons stay in the hands and point forward in the slam.
