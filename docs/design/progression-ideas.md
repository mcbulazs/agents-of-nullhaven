# Progression: ideas from the night of 2026-12-23

Nothing here is decided. Claude's own ideas first (written before reading anyone else's), then what
four other viewpoints found, then one proposal.

## 1 · What is wrong underneath

**The map never asks a question the trees answer.** An enemy is one number and, half of the time, a
mild trait. Hundreds of nodes are hundreds of answers to "be stronger".

**And it never says what is ahead.** Worked out from the code:

- *Never pointing anywhere:* the guild takes the nearest place each time, land grows as a circle, and
  by the time it has 37 points the enemies at the front are only ×1.27 while such a guild beats
  roughly ×1.8. Nothing pushes back.
- *Marching straight out:* it meets enemies it can't beat within days, with no warning on the map.

(Claude first wrote that nothing ever pushes back; a reviewer pointed out the second half.)

**Losing can pay better than winning.** Simulated with the first enemy strengths: a guild that wins
everything at danger 5 gets 2.8 XP a turn; at danger 15 it wins nothing and gets 3.9, because losing is
over sooner and pays half of a bigger reward. A lost place also feeds the Smithy in full. Land held
limits how far out a guild can fight, so it is milder in play, but it is the wrong way round.

## 2 · Claude's own ideas

1. **The front pushes back.** Enemy strength follows distance steeply enough that land near home is
   safe, the front is a fair fight and two steps past it is a gamble. The map shows, before you go,
   how a place looks for this guild: easy, fair, hard, hopeless.
2. **Strongholds ask one question each,** seen from far away ("only the last blow hurts it", "every
   look is punished", "it heals between pushes"). You have days of marching to prepare. That is what
   respec and gold are for. It gives a **relic**: a node of its own that can be set into an empty
   socket in a tree, always something no normal node does.
3. **Shrines point at a building.** While the front is near a held shrine, the building it belongs to
   grows twice as fast. A route becomes a decision about the guild, not only about the next place.
4. **Mastery after the last ring.** Every building level past 15 gives one mark of mastery, spent on a
   big node already held in that building: 10% stronger, without end but each mark on the same node
   costs one more. Growth never stops and it deepens the build you chose.
5. **Deeds become staff.** What really happened to an adventurer picks the trait of the head of a
   building. One head per building, so a new deed is a decision, not a collection.
6. **The guild's rank is its furthest stronghold.** One number to chase, about distance and never
   about how much Claude worked.

## 3 · What four other viewpoints said

Four agents thought about it separately, without seeing the ideas above: an action-RPG endgame
designer, a guild-management designer, one who looked only at what Claude's signal can carry, and a
sceptic. Nothing they proposed was simulated.

**Found independently more than once** (the strongest hint that something is right):

| Idea | Who |
|---|---|
| Nothing pushes back; the map never says safe or risky | Claude, sceptic |
| Strongholds with a rule you can read from afar and prepare for | Claude, endgame, sceptic; the signal one as "it fights like your Claude" |
| Its prize changes a rule, not a number, and has few slots | all but the signal one |
| Past level 15, deepen a node you choose | Claude, endgame, sceptic; the signal one as two variants |
| One head per building, from a real deed | all but the sceptic (names and stories first) |
| Most of the ten buildings should not get a buff | endgame, management, sceptic |

**A real flaw the sceptic found:** a loss pays half, more further out, and is over sooner. Checked by
playing it: a guild that wins everything at danger 5 gets 2.8 XP a turn there, and 3.9 a turn at
danger 15 without ever winning. Land held limits how far out it can fight, so it isn't as bad as that
in practice, but losing must never be the better way.

**The best single ideas:**

- **Customs** (signal): the guild watches *how* Claude works, not how much: does a turn open with a look or a
  strike, what follows a failure, does it look back before it ends. What it usually does becomes a
  named custom ("Looks back before leaving"), which you can support, or you support the exception. More
  turns fill nothing up, they only make the portrait truer.
- **The mirror at the gate** (signal): a gatekeeper that fights the way your Claude recently did.
- **Relics that change the nodes near them** (endgame): where you set one matters.
- **Held land helps** (management): places joined to the one being fought send help of their house's
  kind, three at most. "Straight at it, or take two useful neighbours first?" many times a week.
- **The one that got away** (signal), **the hunted beast** (endgame): what beat you gets a name and roams.
- **A building as a stronghold's prize** (sceptic): "Tavern, won at Cinder Stronghold; Maren struck the
  last blow." The ten buildings become the guild's memory instead of ten invented buffs.

**Thrown away, with good reasons:** wounds and tiredness (punish a bad day, reward more sessions); a
day and night that follow Claude (shows working hours); paying to make places harder for more reward
(fuel again); daily quests, decay, attacks on held land (punish days off); a small endless bonus per
building level (one more invisible 1%); land taken back.

## 4 · The proposal, after a critic took it apart

A fifth agent attacked the first version. It was right that harder enemies first would put the first
stronghold out of reach, and that some steps went against decisions already made (section 6). The order now:

1. **Losing stops paying, and a standing order** (small). A lost place pays a fifth and nothing to the
   Smithy. You tell the guild *safe, even or risky*; after a loss it steps back to a safe place, and it
   never starts a stronghold without your word. The map shows how a place looks for this guild.
2. **One stronghold with rules** (medium): the Shut Gate, below. The proof of the whole direction.
3. **Held land helps** (small to medium). Places joined to the one being fought send help of their
   house's kind, three at most, so the house on a place's card finally means something; a shrine
   sends the help you choose. *You decide:* which neighbour first.
4. **More strongholds** (large), about eight rules, a relic each.
5. **Mastery** (small). Every fifth building level past 15 deepens one big node you choose, without end.
6. **Customs** (medium). What makes two guilds differ because their Claudes do. First look at a week of
   real order to see whether Claudes differ at all.

## 5 · The Shut Gate, and its paper test

> *A shell closes over the gate before every push. Weak spots lie open, wounds bleed beneath it, and one
> great blow will crack it. What mends you mends the gate, twice over.*

Ten pushes, both sides with twice the health. Three ways in: weak spots, wounds, or one great blow. Its
relic, **the Red Hinge**: the last blow leaves wounds, as strikes do. No node does that, and it opens
the Weapon hall's wounds to a Claude that mostly talks.

**The question:** does it make you build a different guild? Played with the finished trees
(`proto/battle/gatecheck.mjs`, with and without the rules), six kinds of Claude at 10 and 25 points, with a shell of 16, cracked by 30, and
six times the mending:

- **At 10 points it is the rules that decide.** The same gate without its rules is beaten by every usual
  guild (89–100%). With them, four of the six win 0–10%. But a guild built for it wins only 13–37% for five
  of the six: so few points are not enough to answer it.
- **At 25 points there is an answer.** Built for the gate, five of six win 56–79%, the one that fails often 27%, mostly
  with half or fewer of the usual nodes. The rules take the reader's usual guild from 69% to 40% and the talker's from 80% to 19%. The
  three guilds that had put everything into the Smithy win under 20% even without the rules: they are too weak there.
- **A Claude that edits walks through** at 25 points with its usual guild (85%), as rows of strikes come with wounds.
  The gate needs something against long rows, or it is no question for that Claude.
- So the first stronghold should stand where a guild has about 20 to 25 points, not 10.
- The first run, with earlier numbers in the trees, showed no difference at all. The answer depends on the
  trees being balanced, so rerun it after every change to them.

- **`gatecheck.mjs` fails on the Claude that mostly talks since places grow the building in their picture (2026-12-23):** one of its
  usual guilds wins 41% (limit 25%), and the search finds only a 20% guild built for the gate. The first is not new: the old rule had a usual
  guild winning 52% there too, one the check doesn't try. The second is the search: with other settings it finds 60–78%.
  A Claude that talks can walk through at 25 points. Not fixed; it belongs to the talk about more gates.

### The rules as built (S3, 2026-12-23)

> *A shell closes over the gate before every push. Weak spots lie open, wounds bleed beneath it, and one great blow will
> crack it. The gate remembers nothing: no row, no rising strength, no study counts here. What mends you mends the gate.*

**The fix for the Claude that edits was one rule for everybody: nothing that builds up counts.** Rows of strikes, and
everything that grows from push to push, count as zero (the plan had "at most four pushes" and no limit on rows). A row could
add up to ten times a strike's strength, so the editor broke the shell by growing, not by wounds. Numbers: ten pushes,
twice the health, strength ×1.45, shell 20 (a blow on a weak spot gets 80% through), cracked by a blow of 20 (both × strength^1.4), mending ×6, wounds and barriers gone
after five pushes. They are in `guildfight.js` RULESETS; `gatecheck.mjs` fails if one of these stops being true at 25 points:

| | |
|---|---|
| no usual guild wins over 25% (four for each kind of Claude) | at most 16%, most of them 0% |
| every kind of Claude has a guild that wins 45% | 52–71% |
| failing never pays there, against any trait | holds |

- **All three ways in are real, for different Claudes.** (Measured with the first numbers.) With wounds and weak spots ruled out, one great blow wins 71% for the
  Claude that mostly talks. With only wounds ruled out, weak spots win 83% for the reader. The other four need wounds, and all
  of their best guilds start from the same handful of nodes (*Where it hurts*, *Jagged edges*, *Keen edges*).
- **A beaten gate falls** (2026-12-23, after the user's first tries). It used to stand until the tenth push: a guild beat it
  down early, could not finish it, and its own healing gave the gate its health back. Replayed with the user's guild, that was
  more than half of all losses for a Claude that does a bit of everything. Now it falls at the end of the push that beats it, nothing mends
  it once it is beaten, and ten pushes is only the limit.
- **A shell takes a fifth of a blow on a weak spot.** When places began to end early, one usual guild of the talker won 35%, all of
  it through weak spots, which the shell never touched, so no other number helped.
- **It is a gate for about 25 points.** With 20 a guild built for it wins 1–33%. With 30 it wins 81–95%, and the talker's
  usual guild walks through (59–77%).
- **The Red Hinge** as built also leaves wounds of its own (10% of a blow). It adds 8 to 23 wins in 100 to a guild built
  for the gate and 5 to 18 to a usual one; with a weaker wound it was only an average node.

## 6 · Questions for the user

**2026-12-23, the user: "I guess you answered the question".** Taken as a yes to the suggestions in 1 to 4. For
5 the user wants to think of purposes for the ten buildings now: section 7.

1. **What does a lost place pay?** You decided half. *Suggested: a fifth, and nothing to the Smithy.*
2. **What does the guild do while you're away?** Keep trying, or follow a standing order (safe, even, risky)
   and never start a stronghold alone? *Suggested: the standing order.*
3. **May a stronghold beat an unprepared guild nearly always?** *Suggested: yes. Otherwise it asks nothing.*
4. **What is a relic?** One of three guild-wide places, or a node of its own that costs a point? *Suggested: a
   node, because you wanted scarce points to be the trade.*
5. **Do strongholds give the ten buildings without a purpose,** each with its story? *Suggested: leave them
   free to place for now, and decide after the first stronghold.*

## 7 · The map leads, the town supports (2026-12-23)

The user asked whether the setup revolves too much around the town. It did. Agreed ("i guess"): the map is the
main screen, and **a building unlocks something that is used where it matters,** mostly on the map.

| Building | What it unlocks | Used |
|---|---|---|
| Stables | the standing order: safe, even or risky ground while you're away | map |
| Observatory | reading the rules and the relic of one far stronghold you pick | map |
| Alchemist | a bottle, bought with gold, for one marked place: an answer to its trait or rule | map |
| Carpenter | a camp on held land: its help reaches two steps further | map |
| Library | the book of foes: all five of a kind and its gatekeeper beaten, and its trait counts a third less | map, battle |
| Tavern | hearing what your adventurers did, and asking one to stay | hall |
| Chapel | giving someone who stayed a building to look after; those they replace are remembered | hall |
| Windmill | a quarter of all growth goes to one building you choose; the total stays the same | town |
| Treasury | a look at your relics | town |
| Trading post | later or never: two relics you don't use for one you pick | town |

None gives more XP, gold or growth. The user expects to change some of these later. The first version of the standing
order comes without the Stables, so the first stronghold doesn't wait for a building. **Next:** `docs/plans/stronghold-1.md`.
