# The first stronghold (plan, 2026-12-23)

**Status:** S1–S6 built on the branch `stronghold-1` (2026-12-23). Still open: the user plays it. What was built, and where it
differs from this plan: `docs/design/guild.md` 4.4 and `progression-ideas.md` 5.

**Goal:** find out whether a stronghold with rules makes the user change their guild for it. If it doesn't,
stop here: no relics, no more strongholds, and the fight needs the work instead.
Why and how it was tested on paper: `docs/design/progression-ideas.md` 4 and 5.

**The map is the main screen, the town supports it** (agreed 2026-12-23, "i guess"): everything here is
read and decided on the map; only the relic is set in a tree.

Comes after the branch `progression` is merged. Six tasks, small enough for one session.

- **S1 Losing stops paying.** A lost place gives a fifth of the XP (was half) and no growth to the Smithy. After a loss
  the guild moves on to another open place instead of the same one again.
- **S2 Standing order, on the map.** Safe, even or risky. The server plays a place about 100 times with today's
  guild and a made-up ordinary Claude, and the map shows one word for it: safe, even, risky, hopeless. With no
  place pointed at, the guild follows the order. It never starts a stronghold unless the player says so.
- **S3 The Shut Gate in the fight,** JS and Go with fixtures: ten pushes, twice the health, shell 16 (cracked by a blow
  of 30, both × strength^1.4), mending ×6, growing effects count at most four pushes, wounds and
  barriers clear after five. Add something against long rows: a Claude that edits wins 85% without changing
  anything. Its strength is its own (about ×1.6, for 20 to 25 points), not the distance's. Done when, in `gatecheck.mjs`, no
  usual guild wins over 25% and every kind of Claude has a guild that wins 45%, at 25 points.
- **S4 Read from afar.** The first stronghold of the map's seed becomes the Shut Gate. Its rules and its relic can be
  read as soon as its shape is seen in the fog. Losing it means winning five other places before the next try.
- **S5 In battle.** Gate-Lord Vorrak (`proto/town3d/foes/pit.py`) as its keeper; the shell closing and cracking is shown;
  after a loss one line says why ("the shell took 7 of 10 blows").
- **S6 The relic, the Red Hinge:** the last blow leaves wounds, as strikes do. A node of its own that costs a point
  and is set into the Weapon hall's or the Quiet tower's tree.

Then a review on the most capable model, and the user plays it.

**Passes if** the user changes at least three nodes for it and can say why they lost.
**Fails if** they beat it without touching a tree, or lose twice and don't open the trees.
