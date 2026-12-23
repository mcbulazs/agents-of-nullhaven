# Battle prototype (phase A, step 3, throwaway)

One static page that answers two questions: do the Boss and the Swarm feel different, and do
the choices matter? Nothing here is the real game; it gets thrown away after the verdict
(results in `docs/design/game-loop.md` section 12). Since 2026-12-20 it also carries the art
tests (`ART.md`). The chosen direction is `lane.html`: FLUX paintings, pixelated, on the lane
staging. `painted.html` and `gallery.html` are the rejected takes 3 and 2.

```bash
docker compose --profile proto up -d proto      # http://192.168.0.20:8089
docker compose run --rm protocheck              # headless balance check (exit 1 if a check fails)
docker compose run --rm protocheck node check.js items   # what stances and epics are worth
docker compose run --rm protocheck node check.js tune    # refit the TUNE knobs (~10 min)
```

## Files

- `js/engine.js`: the fight. Pure and seeded (no DOM, no clock): the same seed and the same
  presses give the same fight, so the page and the node check run the same code.
- `js/items.js`: pick 1 of 3 after a win (common, rare, epic: Opener, Second wind, Steady hand).
- `js/ui.js`: the page (setup, cards, canvas side view, loot, a run of 5 cards).
- `js/pixel.js`: the art style test (pixel art): heroes, the Null Warden, null mites, shots, the stage.
- `gallery.html`, `js/gallery.js`: every hero, gear tier and enemy state, animated.
- `lane.html`, `js/lane.js`: the lane test (the chosen art direction): walk, swarm, horde, the
  Warden; impact effects, five scrolling planes, synthesised sound. Simplified rules, not `engine.js`.
- `tools/bake_lane.py`: bakes the pixel sprites in `art/lane/` from the FLUX cutouts in
  `art/painted/` (runs in the ai-image container, command at the top of the file);
  `tools/pixelate.py`: the first take-4 demo renders.
- `painted.html`: take 3, painted stills.
- `art/`: the pixelated backdrop (take 2), `painted/` FLUX cutouts, `lane/` baked sprites.
- `check.js`: the headless check (node).
- `../../tools/shot/proto-battle.mjs`: smoke test in a headless browser (plays one Boss and one
  Swarm, saves screenshots, fails on page errors).
- `../../tools/shot/proto-lane.mjs`: smoke test for `lane.html` (plays every phase to the end,
  saves screenshots to /out).

## How a fight works

- **Hero**: class (Blade, Bow, Spark), stance (Careful, Steady, All-in), 2 potions, and the
  personality (x: Look ↔ Do, y: Deliberate ↔ Quick). A direct hero swings faster and takes a
  little more damage; a patient one swings slower and hits openings harder. A quick hero
  charges faster and drinks earlier; a deliberate one waits for the moment.
- **Boss**: 1–3 blows, then a telegraphed **wind-up** (slam), then **exposed**; sometimes a
  **shield** after that. The player's one choice is when to fire the class ability: into the
  wind-up it interrupts the slam (a 2 s opening, no slam), into the exposed boss it hits ×2.6, into the shield it's
  wasted, otherwise ×0.75. Below 30% the boss enrages.
- **Swarm**: a trickle, an announced pack of 5–7, another trickle, then an announced horde of
  8–11 (the page shows both sizes).
  Only the front 4 can strike. The class ability fires by itself (front three); the player's
  one choice is the single-use **Nova**, which hits everything on the field.
- **Resolve** plays the rest with the hero's own default (its personality): never into a
  shield, waits 1.5 s (quick) to 6 s (deliberate) for the exposed boss; Nova at a group of 6
  (quick) to 8 (deliberate), so an impatient hero may spend it on the pack.

## Balance

`check.js` plays every class × personality corner (Steady stance, first region) with three
policies: **good** (interrupts wind-ups, saves the Nova for the horde), **Resolve** (the
hero's default) and **careless** (presses the move the moment it lights up). It checks:

1. good > Resolve > careless in every cell, both kinds;
2. Boss vs Swarm win rate on Resolve within ±5 points in every cell.

It plays other seeds than the tuner. It also prints Boss vs Swarm with good play and warns
past ±10: today the Boss's choice adds about 19 points over Resolve and the Swarm's about 6,
so a player who plays well gets more out of Boss cards (open; see game-loop.md 12).

The `TUNE` table in `engine.js` makes 2 hold: per kind a difficulty, and per class a damage
factor plus three personality knobs (direct, quick, centre) that even out how much each
temperament gets from each kind. `node check.js tune` refits them by bisection (Resolve at
65% in every cell; it runs on seeds 1…, the check on 1000001…). Re-run it after any change to the fight rules.

Lessons from tuning (they apply to the real game):
- Outcomes were cliffs at first (a cell at 0% or 100%). Three things made win rates smooth:
  one per-fight roll of enemy strength (±20%), timers that carry their remainder (resetting
  to the full interval rounded 0.7 s up to 8 ticks for some heroes: a 14% damage jump from a
  0.1 slider move), and abilities that wait for a group instead of firing on a fixed beat
  (which made results depend on the charge time like a beat frequency).
- Each personality axis pays off differently per kind (patient heroes love the boss's
  openings; quick heroes waste the single Nova). Parity per class × personality needs a small
  calibration table per kind. The real game will need the same, refit whenever content
  changes.

## The endless map test (2026-12-22)

`worldmap.html`, `js/worldgen.js` (the generator, pure), `js/worldmap.js` (the page): the map of
`docs/design/guild.md` 4.1 and 4.2. Check: `docker compose run --rm protocheck node worldcheck.js`.
Fonts in `art/ui/` are OFL (`fonts-OFL.txt`).

## The live fight test (2026-12-22)

`live.html`: one adventurer against one enemy, moved by the real Claude sessions on this laptop
(`docs/design/guild.md` 10.1). `js/pushes.js` (rules, pure), `js/live.js` (page), `js/stage.js` (the
rule-free half of `lane.js`, copied), `live/server.js` (receiver, runs the fight; state in the gitignored
`data/live/`), `live/live-hook.sh` (sends the action's type and whether it worked, nothing else).

```bash
docker compose --profile proto up -d proto live            # http://192.168.0.20:8089/live.html
docker compose run --rm protocheck node livecheck.js       # the rules' balance
```

`tools/shot/proto-live.mjs` is the page's smoke test. It plays made-up turns, so run it against a
throwaway copy of the receiver (`BASE`, `INGEST`), never the real one.

**The hooks** are four entries in `~/.claude/settings.json` (UserPromptSubmit, PostToolUse,
PostToolUseFailure, Stop) that run `live-hook.sh`, async. To end the test, take out only those, then
stop the receiver:

```bash
cd ~/.claude && cp settings.json settings.json.bak-live-end && jq '.hooks |= (map_values(map(select(any(.hooks[]; .command | endswith("/live-hook.sh")) | not))) | with_entries(select(.value != [])))' settings.json.bak-live-end > settings.json
cd ~/Projects/agents-of-nullhaven && docker compose --profile proto rm -sf live
```

## The trees (since 2026-12-23 the game's own)

`js/trees.js` (334 nodes: the town hall and five houses in four rings), `js/guildfight.js` (the
fight they change, and the made-up Claudes) and `js/treesearch.js` (growing guilds) are what the
game's trees are made, checked and tuned with; the game has a byte copy of `trees.js` and a Go port
of the fight. Design in `docs/design/guild.md` 3.4. `trees.html` is the first test's page; it still
opens, but look at the trees in the game (`tools/guilddemo`), which has rings, zoom and search.

```bash
docker compose run --rm protocheck node treecheck.js              # are they any good (~10 min; BUDGETS=25 PAIRS=0 is quicker)
docker compose run --rm protocheck node treetune.mjs              # what every node is worth (ROUNDS=6 also tunes: tuned.json)
docker compose run --rm protocheck node failcheck.mjs             # failing never pays, one enemy at a time (~1 min)
docker compose run --rm protocheck node housetune.mjs             # balances whole buildings (~5 min; prints scales)
docker compose run --rm protocheck node gatecheck.mjs             # the Shut Gate asks for another guild, and failing doesn't pay there (~1 min)
docker compose run --rm protocheck node fairtune.mjs              # no points: every Claude within 10 points (seconds)
# after changing trees.js or guildfight.js:
cp proto/battle/js/trees.js internal/guildui/static/trees.js
docker compose run --rm protocheck sh -c 'node ../../internal/guild/gen-trees.mjs && node ../../internal/guild/testdata/gen-fight.mjs'
```
