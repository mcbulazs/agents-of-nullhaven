# The guild: a new core (draft 1, 2026-12-22, being explored, nothing built)

**The user's idea:** Claude sessions are adventurers, the player is the guild master, and loot isn't
worn. It teaches the guild something: "an item is not a helmet, but your blacksmith learns to make
better armour and every agent gets +8% health".

**The test it has to pass (the user's):** if we removed Claude, the game would be different.

If this is agreed it replaces, in `game-loop.md`: the single hero, classes, abilities, potions,
worn items, the four encounter kinds and the personality (3.1, 3.2, 4.1, 5.1, 5.2).

## 1 · In one line

Your Claude sessions go out and fight with what they really do; what they bring home makes the guild
better; you decide what kind of guild it is.

## 2 · Adventurers

- **A session is an adventurer**, with a name and a look. Its first prompt brings it to the guild.
- No class, no buttons, no gear of its own. Its strength is the guild's strength, so a new session is
  as strong as an old one, and opening more sessions gains nothing.
- What really happens to it is remembered as **deeds**: "got back up after three failures", "went
  through a hundred actions in one go". Deeds are its story, not power.
- **Staff:** when a session ends, or any time you like, you can give its adventurer a post as head of
  a house (3). Its best-known deed picks its trait. All traits are equally strong. Everyone else gets
  a line in the guild book.

## 3 · The guild: what you manage

Five houses, each about something Claude really does:

| House | Helps when Claude | Example discoveries |
|---|---|---|
| **Smithy** | does anything (enemies always hit back) | Better plate: +8% health for everyone |
| **Weapon hall** | edits and runs things | Heavier heads: strikes +10% |
| **Scouts' lodge** | reads and searches | Marked weak spots: the strike after a look hits harder |
| **Infirmary** | fails, then recovers | Field bandages: getting back up heals |
| **Quiet tower** | thinks or answers without tools | Gathered strength: the big blow hits harder |

- **Discoveries** are the loot. Finding one again raises its rank.
- **Slots** make it a choice: a house can only practise two discoveries at first, so you'll always
  know more than you can use. Changing them is free, between places.
- **Gold** comes from places and from selling discoveries you don't want. It buys house levels
  (another slot, higher ranks).
- **The ledger** is the page for tuning: over your last places, what hurt your adventurers most, and
  how much each discovery really helped. This is where the micromanagement gets its feedback.

### 3.1 Builds (being explored, 2026-12-22)

The user's worry: a few houses with a few fixed upgrades give everyone the same guild, only a
level apart. **The user's ideas:** each house has its own passive tree like PoE2's, with points
from place rewards; a reward is simply given, never picked from three; and maybe a small city
builder with about 20 buildings, each a different buff. Claude's earlier suggestion (a big pool of
random offers, guild-wide slots, combo builds, keystones) is replaced by this direction; its combo
mechanics (marks, chains, grit, gathering, allies) and keystones can live on as the trees' big nodes.

**Decided (the user, 2026-12-22):**

- **Level-ups give skill points** to spend in any tree (the guild's level is its rank, 9.1).
- **You start with one building, the town hall,** with its own tree. Going through it unlocks the
  other buildings.
- **The town grows and holds many buildings, and you pick the plot** for each new one (the user,
  2026-12-22). One big map seen from above that you drag around; the forest gives way to streets
  and plots as the guild levels. Plots come in sizes; the streets are laid out for you, so it isn't
  free placement (Claude's proposal). Try-out: `proto/town3d/grow/`.
  The town must **not look like a grid**, and it needs more buildings (the user, 2026-12-22): streets
  wind, plots sit at uneven spots and face different ways, and a building can be turned. Ten more are
  modelled as a proposal, with no buffs decided yet: tavern, trading post, windmill, stables,
  carpenter, chapel, library, alchemist, treasury, observatory.
  **In the game since 2026-12-22** (`/guild/town`; `internal/guild/town.go`, `townmap.js`, art from
  `proto/town3d/to_game.py`). The user will find the ten buildings' purposes; until then they are free
  to place and say "no use yet". Claude's choices, to be judged: a building with a tree still opens in
  the Town hall's tree and then gets a plot; moving and turning are free; a building's picture grows
  with the points in its tree (hall 5 and 10, houses 3 and 6), the ten others' with the guild's level
  (10 and 20); 48 plots, all open by level 30.
- **Nothing is exclusive.** An all-Smithy guild is allowed; its cost is having nothing in the other
  houses. Scarce points are the trade.
- **Most places give only XP, no loot,** so loot never piles up; only some places carry a reward.
  Because of that the daily place limit can be **higher than the 8** of the draft (phase 1 has no
  limit; set it from measured days).
- **Loot:** rare nodes (keystones and notables a landmark or a loot place opens up) and buildings
  found on the map are in. The user feels something else is needed besides them; not found yet.
- **No hard cap on points; XP per level grows** as the guild levels, so points slow down without
  stopping (the user). The retiring of `game-loop.md` (a new run) doesn't fit a guild; open whether
  something else gives a fresh start. **Seasons refused** (the user: they only work because of
  temporary content that is later removed).
- **Respec is cheap, not free,** and costs **gold**, so the guild has a gold currency. Where gold
  comes from is open (suggestion: a little from every won place, more from loot places).
- **XP** comes mostly from won places, more further out; a lost place gives a fifth (was half until 2026-12-23: far out,
  losing paid better than winning near home).
- **Next: a paper test** of the trees (a throwaway tree page and the balance check with made-up
  Claudes) before planning phase 1.

The best guild is the one that fits *your* Claude. Someone whose Claude mostly talks things through
needs the tower; someone whose Claude edits all day doesn't.

### 3.2 Trees test (2026-12-22; the user: keep the concept)

A throwaway page, `proto/battle/trees.html` (http://192.168.0.20:8089/trees.html): the town hall and
five houses, each a small tree (about 10 nodes, two or three notables, one keystone); a node is one
point; the hall opens the houses. Pick nodes, give them back for gold, and play 300 places with a
made-up Claude. Rules in `js/guildfight.js` (the live test's fight read from the trees), check
`treecheck.js`; how to run them is in `proto/battle/README.md`.

Claude's choices while building, to be judged: the node names and numbers; six made-up Claudes
(measured days, reads a lot, edits and runs, mostly talks, fails and recovers, sends subagents);
an enemy that grows with the guild so the measured days' best build wins about 80%.

What the check found:

- **The live test's fight was decided almost only by surviving:** the enemy can't fall before the
  last blow, so damage barely counted and defence won every build, with a cliff (92% → 0% for 30%
  more enemy). Fixed for the test: a wounded enemy hits weaker, and further out its health grows
  faster than its blows. The real game needs this too.
- **Builds do differ by Claude** once tuned: at 16 to 24 points the reader goes Scouts and Infirmary
  (Patient hunter), the editor the Weapon hall (Berserker, Momentum), the talker the Quiet tower
  (Gathered strength, Storm), the subagent user the Weapon hall with Mercenaries and Shield-brothers.
  A Claude's own build mostly suits it better than the others' builds.
- **Cheap survival creeps into every build:** first the Smithy, after tuning the Infirmary (Hot
  broth, Last stand). Strong small nodes near the start pull everyone the same way.
- **The fight itself isn't fair to every Claude yet:** with no points, a Claude that fails often
  wins 29% and one that mostly talks 38%, against about 52% for the rest. That breaks "never reward
  working differently" before any tree is involved, and has to be fixed in the rules first.
  **Fixed 2026-12-22:** with no points every made-up Claude now wins 48–54% (checked at large N with
  `fairtune.mjs`, an automatic tuner that takes seconds, and in `treecheck.js`, whose check is now
  "within 10 points"). Two causes:
  - *Talkers:* at a turn's end the enemy answered before the last blow landed, at full strength. A
    turn without tools is one big last blow, so it always met an unwounded enemy. Now a blow and its
    answer trade at once, and the answer meets the enemy halfway through the blow, so one big blow
    and many small ones wound it the same.
  - *Failers:* a fall cost far more than getting up gave back. Now a fall costs 5 health (was 9; 15
    against a Cruel enemy), getting up heals 3 and makes the next blow much harder (fury 0.35, was
    0.15). The tuner may not make failing pay: a fall costs at least 5, and getting up gives back
    less health than the fall took; the blow makes up the rest (guild.md 7: a failure costs on
    average what getting back up gives).
  - Also tuned: Thick hide takes 5% off a blow without a weak spot (was 14%; readers won 71% there,
    editors 34%), a weak spot +9% (was 12%).
  - Each trait still leans one way, on purpose: Relentless is the hardest for everyone, Cruel for
    failers (36%), Thick hide the easiest, most for readers. Across the three, every Claude evens out.
- **The fairer fight unbalances the test trees** (tuned by hand against the old fight): at 16–24
  points the talker never picks the Quiet tower and falls to 21–29%, the reader reaches 88–95%. The
  trees need retuning against the new fight, by a tuner, not by hand (phase 1).
- **The page, after the user's first look:** PoE2-style planning (a click plans the chain to a node,
  as far as the points reach; Undo, Cancel, Save; giving back is planned the same way), hover shows
  a node, click only plans. Layout on orbits like PoE2 (the user: curves need a natural flow, not
  random bends): a house is a ring with the keystone in the middle, arcs along an orbit, straight
  spokes between orbits. Then (the user: not everything a circle, only the curves should follow each
  other): nodes placed by hand, each link a curve that leaves a node the way its road already ran,
  circles only now and then (one camp in the Scouts' lodge).
- **In the full game the trees are much bigger** (several hundred nodes in all against about 100
  points a year in), each house several rings and clusters joined by spokes.
- **One house only is weak** in trees this small (best one-house builds are 15 to 60 points behind).
- Hand tuning is slow (a run takes 9 minutes); the real trees need an automatic tuner like the
  battle prototype's `check.js tune`.

### 3.3 Progression, second round (2026-12-23)

**Why:** only XP grew, and it only gave tree points. Shrines, strongholds and a place's house paid
nothing, gold only paid for giving nodes back, and the test trees (74 nodes) run out, after which
all guilds are the same. Buildings that act on the economy (more gold, more XP) were turned away:
they make Claude fuel. A building acts on what adventurers do.

**Decided (the user): buildings grow from what Claude does.** Every turn gives the same total growth,
split by what happened in it. A building's level opens the deeper parts of its tree; points are
still spent anywhere.

| Claude | Grows |
|---|---|
| reads, searches | Scouts' lodge |
| edits, runs things, sends subagents | Weapon hall |
| answers without tools | Quiet tower |
| gets going again after a failure | Infirmary |

**A place won grows the building in its picture** (the user, 2026-12-23: "all to that building"; before, every win grew the
Smithy). So the direction you pick on the map is a choice too, and the Smithy, which grows from nothing else, needs its anvils. A
shrine helps the building that has grown least, and a watchtower or a stronghold the one its card names (Claude's choices). Left to
themselves, guilds feed the Smithy and the Weapon hall about 35% each, the others about 10% (12 maps, 1,160 turns); on a
normal day turns still give about five times as much growth as places. Checked with `treecheck.js`: no Claude is
hopeless, a Claude's own guild suits it as well as before, but the measured days' best 25 points fall from 80% to 50% against the
same enemy, because their Smithy's third ring opens later (67% since falling together wins, 3.3 below). Picking anvils mostly (60%) isn't enough to get that back at 25 points.

**Fitted on real turns (Claude's choices, to be judged):** only a turn without tools grows the tower
(counting every turn's answer gave it over half of everything); a turn with a recovery gives half
its growth to the Infirmary, as recoveries are rare; level n costs 4 × n turns' worth.

**Beating the enemy is a win, even if the guild falls in the same moment** (the user, 2026-12-23: "the enemy that held the region is
no more"). Before, the enemy's answer to the last blow could still take the place. It helps guilds with one big last blow most, so
Cruel was softened from ×2 to ×1.5 to keep every kind of Claude within 10 points without any nodes (Claude's choice). Failing still never pays: for
guilds built on the last blow a failed call can be better than one that worked, but not making it is better still (57% against 52%).

**Rings (OK'd by the user, 2026-12-23):** a building's tree opens its second ring at level 3, the
third at 8, the outer at 15.

**Proposed by Claude, not decided** (rethought in `progression-ideas.md`):

- **Endless:** building levels have no end, and each adds a little to what the building is about, so
  growth goes on after a tree is full.
- **Shrines:** while the guild fights near one it holds, a building of the player's choice grows twice as fast.
- **Strongholds:** each gives a rare node to place in a tree (built for the first one, 4.4); the same one again raises its rank.
- **The long goal is distance:** the furthest stronghold held is the guild's rank.
- **Gold stays small:** respec only.

Later, on top: deeds and staff; landmarks that ask for something.

### 3.4 The real trees (built 2026-12-23 on the branch `progression`, not deployed)

The user: "make good nodes, not just generic ones, give options to cool combos." 334 nodes: the
town hall (30) and five houses of about 60 in four rings, 24 of them keystones with a price. Data and
rules in `proto/battle/js/trees.js` and `guildfight.js`, ported to Go; how to check and tune them
is in `proto/battle/README.md`.

**How they combine:** the fight has a few shared things that one node makes and another spends: weak
spots, the row of strikes, calm, the barrier, wounds, low or full health, allies, the riposte. Some
nodes turn one into another, across buildings:

- *Briar mail* (Smithy): what thorns do stays as a wound → *Where it hurts* (Scouts): a wounded enemy
  starts every push with a weak spot known → *Aimed at the gap* (Weapon hall): strikes on a weak
  spot count double in the row → *Never stand still*: a row of three raises a barrier → *Hedge of
  shields* (Smithy): thorns also answer what a barrier stops.
- *Answer in kind* (Smithy): a blow taken leaves you calm → *Still water*, *Deep breath* (Tower).
- *Death's door* (Infirmary: always counts as below half health) with *The living wall* (Smithy: what
  armour and barriers stop hits the enemy) or *Red feast*.

**What the checks say** (made-up Claudes, not real play):

- At 25 points the six kinds of Claude grow guilds that lean on four different buildings, and each one's best
  wins 63–89%. A guild made for one kind often does badly with another.
- 97 pairs of big nodes do clearly more together than apart, 61 of them across two buildings; 64 of 123
  big nodes have such a partner, fewer than the 74 `treecheck.js` asks for (so on `main` too).
- **Failing never pays,** against any single enemy (`failcheck.mjs`). It did until now, in the live fight
  too: with no nodes, one failed call added to every push took wins against an enemy without a trait from 72%
  to 91%. An average over the traits had hidden it, since Cruel enemies punish falls so hard. Now getting back up in
  anger is worth less than the health the fall costs, and nodes about falling only give back what a fall takes.
- **Idle and parallel sessions give nothing** (`sessions_test.go`). In the first version of these trees a few sessions
  that only sent a prompt made some guilds win nearly always; found in review, before anyone played it.

**Still off:**

- **The Smithy is the easy start and a dead end.** For ordinary days it is the best first 25 points, but a
  guild that puts 48 of 50 there wins 3% against an enemy another guild beats 80% of the time. The page doesn't warn of it.
- A Claude that fails often starts 8 to 10 points of wins behind the others without nodes.
- Past about 80 points the Infirmary's health nodes are in every guild (about a year of play away).

**Claude's choices, to be judged:** growth counts before a building is opened; a turn with only other
tools is split between Scouts and Weapon hall; a stored guild whose nodes no longer fit keeps its Town hall nodes and gets the rest
back, free; a house's picture on the map now follows its level, not its points; health is shown ten times
bigger (1,000) with the rules unchanged; *Far riders* and *Cartographers* really change the map's sight.

**Found on the way:** the fixtures the Go fight was tested against held only empty guilds since
phase 1a, so the port had never been checked with nodes. Fixed, with a test that keeps them full.

**Pictures and search (2026-12-23).** Every node carries a small pixel picture of what it does, and a picture means the
same thing in every tree (a drop is wounds, linked rings a row of strikes); nodes that open a building show the building.
39 pictures, FLUX paintings baked by `proto/nodeart/bake.py`; which effect gets which is in `guildui/static/nodeart.js`.
Trees open closer than before so the pictures can be read; ⌂ shows the whole tree. The search lists what it finds over
all buildings (names, effects, kinds, building names; every word must match), and picking a line goes to the node. `/`
starts it, Enter and the arrows walk the list, Escape clears it.

## 4 · Out there

- You set a route on the map (4.1), and each place shows which house its reward is for.
- **A place is won in the push that beats its enemy** (the user, 2026-12-23: outgrown enemies stood there beaten
  for half the place). The enemy falls to that push's last blow; five pushes is the most a place takes. The Shut
  Gate allows ten.
- **A turn is one push** at that place. **Up to five pushes** from any of your sessions decide it, so one
  long session and five short ones get there equally fast.
- **Live:** the hook sends each action as it happens, and the adventurer does it on the lane.

| Claude | The adventurer |
|---|---|
| gets a prompt | sets out |
| reads, searches | looks for a weak spot |
| edits, runs something | strikes |
| fails a call | is hit hard |
| succeeds after a failure | gets back up |
| starts a subagent | is joined by an ally |
| goes quiet | gathers strength |
| finishes | lands the last blow and comes home |

- **Size doesn't matter:** every push has the same total weight. In a long turn each action counts for
  less than the one before, and the last blow makes up whatever a short turn is missing.
- **Winning** a place gives gold and a pick of one of three discoveries. **Losing** gives a fifth
  of the XP and one gold, and the place stays with the enemy; nothing else is lost.
- **Nobody has to watch.** A won place shows a recap of a few seconds. Watching pays nothing extra.
- **Limit:** 8 places a day for the whole guild; unused ones carry over a little. Turns past that
  still show live, without loot.
- **Claude idle:** you can tune houses, choose staff, spend gold and pick rewards. Nobody goes out.
  That is on purpose: without Claude there is no adventure.

### 4.1 The map: one big, endless land (the user, 2026-12-22: "big like the PoE2 endgame map")

- **Endless and generated,** one per guild, from the guild's own seed. The guild hall is in the middle
  and paths lead out in every direction. You drag and zoom. New land is made as you get near it.
- **Further out is harder and pays better.** This replaces the three regions as a ladder.
- **Lands:** the ground changes as you travel (green margin, old roads, marsh, ash, the null's edge).
  A land sets the look, the enemies and which house's rewards are common there, so a direction is a choice.
- **Fog (the user's picks):** you see **two steps** ahead of your land (one felt too small in the map
  test): the place, its enemy and its reward. Land closed in by paths whose places you all see has no
  fog inside. Everything is always there and the fog only covers it: paths run on into it, and at its
  rim you can tell that a place stands there, not what it is. Landmarks further out show only as a silhouette, so there is always something to head for.
- **Landmarks:**
  - *Watchtower:* taking it clears a real circle around it, whether paths lead there or not (the user,
    after counting steps looked wrong: one long road used up a step). About 30 places at the default
    size. Towers stand about 6–8 steps apart.
  - *Shrine:* a bonus for every place near it.
  - *Stronghold:* rare and far out, ten pushes, a gatekeeper, the best discoveries. The first one has rules of its own (4.4).
- **Enemy traits** are visible before you go: *Thick hide* (needs a weak spot found first),
  *Relentless* (hits more often), *Cruel* (being knocked down hurts more). You change what the houses
  practise, or go around.
- **The route:** you line up places you can see, or point at a silhouette or into the fog, and the
  adventurers work their way there place by place (Claude works while you're away). With no route,
  they follow the standing order (4.4). All sessions work on the same place.
- **Won** land lights up for good. **Lost** places stay with the enemy.
- **Pace:** at 8 places a day a guild takes about 40 in a work week, so landmarks must be close
  enough to reach: the first watchtower within a day, the first stronghold in about a week.

### 4.2 Generating and storing the map

- **It must look scattered, never like a grid** (the user: "somewhat random", like PoE2). Chunks are
  only invisible squares for making and storing land; nothing in them lines up.
- **Places:** random points with a minimum distance between them, denser in some spots and thin in
  others, about 30 to a chunk and usually one watchtower. New points also keep their distance from
  places already made next door.
- **Paths:** each place joins a few of its nearest neighbours, paths never cross, some are dropped so
  there are loops, dead ends and detours. Everything in a chunk stays connected.
- **Across borders (the user's rule):** when a chunk is made, join the nearest places on both sides.
  Two or three pairs per border, not one, or every border becomes a visible bottleneck.
- **When:** the server makes a chunk once held land is in it or in a chunk next to it (the 8 around),
  so a watchtower never clears land that doesn't exist yet. Chunks must be wider than its radius
  (now 800 against 450).
- **Stored once made, never regenerated.** The generator will change with updates, and a stored chunk
  keeps land the player has seen from changing. New rules apply to new land only.
- **Three kinds of data, kept apart:**

| What | Stored | Why |
|---|---|---|
| the land: places with their positions, paths, land type, enemy and trait, reward house | one row per guild and chunk, with the generator version | written once, only read after that |
| progress: pushes, taken | one row per place that was touched | small, changes often |
| fog, enemy strength | not stored | worked out from the taken places, the towers and the distance, so both can be tuned later |

- **The browser gets only what the player may see:** places in sight, plus silhouettes without
  details, plus the bare position and paths of the places right at the fog's rim. What stands there
  never leaves the server. It loads the part on screen, chunk by chunk.

### 4.3 Map test (2026-12-22, done; the user: "insane, it's good, I like it very much")

A throwaway page: `proto/battle/worldmap.html` (generator `js/worldgen.js`, page `js/worldmap.js`), at
http://192.168.0.20:8089/worldmap.html. No fights, no Claude, nothing saved. Checks: `docker compose run
--rm protocheck node worldcheck.js` and `tools/shot/proto-worldmap.mjs`.

Over 40 worlds of 81 chunks made in random order: every place can be reached and no paths cross. A
chunk has about 30 places (6–64), 7% of places are dead ends, towers are about 7 steps apart and clear
about 22 places, the first tower is 1–6 steps from the hall, the first stronghold 13–30.

Added while building (Claude's choices, to be judged): holes in the ground where the null has eaten
it, with nothing in them; one stronghold always placed about 2–3 days' march out.

After the first look the user asked for: no fog inside closed-in land, two steps of sight, places that
are always there under the fog, a round watchtower view (all done), and later more kinds of scenery
than one tree. **Drawing it fast** (it lagged with 300 places taken, 11 frames a second): the fog is
painted once and moved, not repainted every frame; zoomed out, scenery and emblems go, places become
dots in their house's colour, and each chunk's
roads and dots are one cached picture, like the tiles of an online map.

**Lands by distance:** the user found that far out only one land existed (Null's Edge grew with
distance without a limit). Now it levels off at about a third of the land and the other four share the
rest evenly at any distance; `worldcheck.js` checks it.

### 4.4 The first stronghold and the standing order (built 2026-12-23)

Built to find out whether a stronghold with rules makes the player change their guild (`docs/plans/stronghold-1.md`; the rules
and their paper test: `progression-ideas.md` 5). If it doesn't, there will be no more relics or strongholds.

- **The odds in one word.** The server plays an open place 100 times with today's guild and a made-up Claude that works like the guild's own of
  late (about the last 30 turns; an ordinary one until then), since the same guild can win 2% or 100% at the gate depending on who plays it:
  *safe* from 80% won, *even* from 50%, *risky* from 15%, else *hopeless*. The map shows it as a coloured ring and in the card.
- **The standing order:** safe, even or risky, set on the map. With no place pointed at, the guild takes the nearest ground of
  that kind; if it wants even or risky ground and all in reach is safe, the hardest of it (since 2026-12-23), so it
  doesn't linger on enemies it has outgrown. After a loss it steps back to safe ground once, and doesn't go straight back to the same place.
- **A stronghold only starts on the player's word,** and no path the guild picks for itself leads through one.
- **The Shut Gate** is the first stronghold of each guild's land. Its rules, its relic and the odds can be read as soon as its shape shows in
  the fog. Losing it means winning five other places before the next try, and one line says why it was lost. Winning pays
  double, as it takes ten pushes.
- **The Red Hinge,** its relic, is a node that costs a point: the last blow leaves wounds, as strikes do, and wounds are 10% of a
  blow deeper. It has a socket in the Weapon hall's and in the Quiet tower's tree, and sits in one of them at a time.

**Claude's choices, to be judged:** a guild that already held its first stronghold is given the relic; the odds' limits; *even* as the first order; the step back after a loss; double pay for the gate;
the relic's extra wounds (without them it was no better than an ordinary node); the other strongholds have no rules yet, so losing
one doesn't bar it.

## 5 · A busy day, played through

Modelled on a real day of one player (the exact numbers are left out here on purpose).

**What Claude did:** one long session did most of the turns, a handful of others only a few each. Most
turns were tiny (a few actions), a few were very long. Some used no tools at all. Failures were rare,
and almost every time Claude got going again before the turn ended.

**How it would play:**

1. **Morning.** The first adventurer, call them Maren, heads for the Old Mill (reward: Smithy). One
   short push, one without tools (a single gathered blow), one long one, two small ones. Five pushes:
   the mill is taken. You pick *Better plate*: everyone +8% health.
2. **Mid-morning.** Maren goes out for a very long push and is knocked down early, more than once, and
   gets up every time. New deed: "wouldn't stay down". The ledger says most of the damage came from
   ordinary blows, not from those falls.
3. **Noon.** You own three Smithy discoveries and have two slots. Following the ledger, you pick two.
4. **Afternoon.** The guild reaches the limit of 8 places. Later turns still show live, but bring
   nothing.
5. **Evening.** A few more adventurers came by; one went out once and left: a line in the guild book.

## 6 · What real days teach

- **Failures are rare** (a few percent of actions). They can't be the main danger. Enemies have to hit
  back all the time, and a failure is the dramatic moment on top.
- **Most turns are tiny.** One turn as a whole adventure would be over in seconds. That's why five
  pushes make one place.
- **One session can do most of the work,** so on many days there's one star and a few passers-by.
  Opening many sessions must never be the better way to play.
- **The limit needs tuning:** a very busy day passes it by far, a quiet one never reaches it.

## 7 · Rule check

- **Never pay for volume or worse work** (the user, 2026-12-23, loosening "never a reason to work
  differently"): turn size, number of sessions and session age give nothing, and failing on purpose
  never pays. Turns may suit some buildings better than others, and the game may ask for something
  specific. No Claude may be hopeless, but win rates needn't be equal.
- **Zero agent tokens:** background hooks only, nothing in Claude's context.
- **Never a tracker:** the live view, the ledger and the guild book are on the owner's page only.
  Colleagues see houses and staff.
- **More data leaves the machine:** the type, time and success of each action, live. Still never
  prompts, code, file names or commands. The privacy page changes and players are told first.

## 8 · What stays and what goes

| Stays | Changes | Goes |
|---|---|---|
| accounts, server, installer, deploy | hook: live events again (existed before step 1) | classes, ability, Nova, potions |
| paths, fog and taken land as ideas | map: endless and generated, five pushes per place | worn items, passives |
| lane art, region backdrops, hero and enemy sprites, tavern | fight engine: driven by events | the four kinds and their tuning |
| the balance check as a method | item page becomes the houses | personality as a fight modifier, the handmade maps |

The Waves balance problem disappears with Waves.

## 9 · Open

1. Is the daily limit per guild right, and how high? **Phase 1 (the user, 2026-12-22): no limit yet;**
   measure how many places a real day takes, then set it with real numbers.
2. Can the player lose a head of house, or are they there for good?
3. Existing players: what does an old hero become? Suggestion: the guild's first head of house.
   **Phase 1 (the user, 2026-12-22): only the user's account, side by side.** A per-player switch;
   the colleague keeps the hero game and their hook until the core is proven. Old heroes are kept as
   they are; the guild takes them over later (with staff).

### 9.1 Older plans to rethink (from `game-loop.md`)

**Decided** = the user's OK on 2026-12-22; the other rows are Claude's suggestions.

| Plan | Problem now | Suggestion |
|---|---|---|
| Team guild, weekly world, raids (3.4) | the player is the guild now | **Decided:** an alliance of guilds; the raid is a stronghold attacked together |
| Goals and pacing: levels 1-50, regions, paragon (5.0) | no hero to level | **Decided:** guild rank from land held, distance reached and house levels |
| Retiring with a notice period (5.2) | no single hero to retire | **Decided:** abandoned for now (no retiring, farewells or reset) |
| First session (4.2) | first cards from past turns, class pick | the last sessions arrive as the first adventurers; their turns take the first place |
| Personality (3.2) | was a fight modifier | per adventurer, from its deeds; only for its look, story and staff trait |
| Work report and trust (2) | one report per turn, counts only | **Decided:** live events; new privacy text; every player agrees again before their hook changes |
| Fairness between agents (3.1, 8.6) | was calibrated on four shares | calibrate on the mix of live actions, per agent type |
| Base (6) | the houses are the base | drop as a separate mode |
| Dungeons, companion, PvP (6) | built around one hero | dungeons as map landmarks; drop the companion; PvP later or never |
| Public hero page | shows a hero | shows the guild: houses, staff, taken land; no activity |
| Colleague test and stop rule (10) | tests a game that will be replaced | prove the new core on the user first, then restart the test |
| Heroes already made | nothing to carry over directly | the old hero becomes the first head of house |

Unchanged: the setting (hired agents and a guild master fit even better), art style, tone, accounts,
one central server, zero agent tokens, never a tracker.

## 10 · Prove it first

Before the refactor: a throwaway live page on the laptop. One adventurer driven by the real session,
one place of five pushes, two houses with a few discoveries, a recap. A day or two beside normal work,
then three questions: did you look at it without reminding yourself, did a failure feel like it
happened to *your* Claude, and did you want to change the guild afterwards?

### 10.1 Live fight test (built 2026-12-22: passed, build the guild core; kept running during the build)

A throwaway page, `proto/battle/live.html`, at http://192.168.0.20:8089/live.html. Rules in
`js/pushes.js`, receiver in `live/server.js`, hook in `live/live-hook.sh`; how to run and remove it is in
`proto/battle/README.md`. Not on the live site.

Asked for by the user: one adventurer, one enemy, five turns a place; strikes, looks, falls, getting up,
gathering, the last blow; Smithy and Infirmary with limited slots; a recap; only the action's type and
whether it worked leaves the hook.

Claude's choices while building, to be judged:

- **How a push always weighs the same:** each action spends 16% of what's left of the push, a quiet
  spell 8%, and the last blow all the rest. The enemy answers in the same shares. So a turn without
  tools is one big blow and one big answer, and sixty actions are many small ones.
- **All sessions drive the one adventurer.** The hook sends no session id. Every finished turn is one
  push; an interrupted turn goes on with the next prompt.
- **A fall** costs 9 health, getting up gives 3 back and a harder next blow; later falls in the same push
  count half. The check holds falling to within 15 points of not falling.
- **The enemy can't fall before the fifth push** (the live test's rule; the game dropped it on 2026-12-23, section 4). Beaten down early, it stands on its last legs and hits
  40% weaker, so hitting harder still pays. No health left means beaten back at once.
- **Three places in turn,** one per trait (Relentless, Cruel, Thick hide). A lost place stays and is tried
  again. Difficulty doesn't grow.
- **Four discoveries a house, two slots.** All are known from the start: no loot, gold or ranks here.
  Changes count from the next place.
- **Did my choices matter?** The turns of a decided place are played again without the guild ("beaten back
  in push 4"), and changing a house shows how the last place would have gone with it.
- **The fight runs in the receiver, not the page,** so it goes on unwatched. The page plays it from there.
- **Every command counts as a strike,** even one that only reads: telling them apart would mean looking
  at the command.

What the check found, for the real game (`livecheck.js`, made-up days like the measured ones):

- With nothing practised the guild almost never wins; the best choices win 80–95%, the worst 10–20%.
- **The Infirmary's two failure discoveries are weak,** because failures are rare: Hot broth and Bitter
  tonic, which work in any fight, are better almost everywhere. Only against a Cruel enemy do Smelling
  salts match them. The house needs effects that don't wait for a failure.
- Better plate is in nearly every best set. It should be weaker, or cost something.

Real sessions on 2026-12-22: running ones pick the hooks up without a restart, an action shows about
30 ms after it happens, and the hook adds nothing to Claude's context.

First look, 2026-12-22: the user watched a staged failure live and said "looks good to me".

**Verdict, 2026-12-22:**

1. *Looked at it unprompted?* Yes: "I'm watching it right now after every prompt."
2. *A failure felt like your Claude's?* Yes, the earlier staged failure did.
3. *Wanted to change the guild?* Not answered in words, but the state shows it: after the first place
   the user took Bandages out of the Infirmary (Smithy: Better plate, Keen edges; Infirmary: Hot broth).

What the state held (saved as `data/live/state-final-20261222.json`, gitignored): about 20 minutes, 8
turns. Place 1 (Relentless) won on push 5 with 20 health, after one fall and one recovery; played again
without the guild it was lost on push 5, so the houses decided it. Place 2 ended at push 3 (54/112 health,
enemy at 43). Plate helped most in both places (12 each).

Why the verdict came early: a real test needs prompts, and the prompts come from building the game.
The core is judged good enough to build. The live page keeps running while it's built, so the long-run
pull gets tested on those prompts.

Carry into the build (the two findings above):

- **Infirmary:** every discovery works in every place. A failure discovery keeps a small always-on part
  and gets its bigger effect on a failure (e.g. Bandages: +1 health each push, +6 more after a fall).
  Then a failure still feels special, but the slot is never dead on a day without failures.
- **Better plate:** smaller (+12 → about +7 health) and with a cost, e.g. heavy: the first strike of each
  push is weaker. To be fitted with the check, aiming for it to be in at most half the best sets.

## The look (decided 2026-12-22)

After five refused mockups (too cartoony, too modern, too dark, smooth paint, loud wood), the user
approved this one ("right now i like it"). The mockups and the scripts that bake the art are in
`proto/painted/` (`bake_game.py`).

- **A game, not a web page:** the whole window, never scrolling. A menu on the left and one scene
  beside it: **Battle**, **Map**, **Town** (the buildings' trees; called Buildings until then) and
  **Hall** (the chronicle and the adventurers). Phones: who you are on top, the menu as a bar below.
- **The menu** takes its structure from the old Shakes & Fidget one: dark blue-green stained wood, thin gold
  lines, crest, XP and gold on top, slim buttons with a picture each, a green arrow where something
  can be bought, sound and settings at the bottom. There is room for about five more entries.
- **Settings** (`/account`, the gear) is a scene too: the hall behind, its four pages as buttons, one
  parchment page at a time. A player outside the guild test sees it without the menu's scenes and numbers.
- **Art:** every piece is a generated picture turned into pixel art, on one grid (3 screen pixels per
  art pixel on a common screen, always a whole number), with grown-up proportions. No code-drawn
  vector shapes, no smooth paint.
- **Text is never pixelated:** IM Fell English SC for names and titles, Alegreya for the rest.
- **On the lane** the adventurer acting is the one drawn (put together from
  parts in the browser, `look.js`: the session's id and name decide the class, fighter, archer or mage, and the whole
  look, so the same adventurer always looks the same; each class attacks its own way; class and look are only
  looks, they change no number; the parts come from `proto/town3d/people.py`); each place has its own enemy and scenery
  (the user, 2026-12-23: "right now we have only the null walker enemy and the scenery is the same every time"), always the same for the same place and only looks:
  the enemy is one of the 95 sculptures of `proto/town3d/foes` from the place's land, with the place's trait if it has one (a place without
  a trait takes any), a gatekeeper in a stronghold; Vorrak keeps the Shut Gate. Behind it one of 19 paintings, from either side, by day, evening or dusk.
  Which themes and paintings belong to which land: `proto/painted/bake_lane.py` and `internal/guildui/static/foes.js`. The guild no longer walks along a scrolling road: the scene goes dark and opens at the next place.

Undecided: players design their own guild shield (shape, division, colours, symbol), shown in the
menu and the hall.
