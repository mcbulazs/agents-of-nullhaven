# Simulated playtests

Claude subagents play the real game as different people, over days or months of made-up Claude work, and say what
they think. First run and what it found: `docs/design/playtest-2026-12-23.md`.

```bash
tools/playtest/play start nina newbie 11    # a private game server: player, how their Claude works, seed
tools/playtest/play nina turns 5            # their Claude works for five turns
tools/playtest/play nina days 3             # three days pass
tools/playtest/play nina ui <<'JS'          # their browser
await go("/guild"); await shot("battle"); await text("#recap");
JS
tools/playtest/play stop                    # removes every server and the browser
```

Styles: `mixed` (60 turns a workday), `builder` (70), `reader` (45), `newbie` (25), `talker` (15), `light` (3). Weekends have
a sixth of that. Screenshots land in `.cache/playtest/shots`. Servers listen on this machine only.

**Running one:** start a server per player, then a subagent per player with: read `BRIEF.md` first, the player's name in the
tool, the person and the span to play. Use the same people again to compare:

| Player | Person | Span | Style, seed |
|---|---|---|---|
| Nina | 27, junior frontend developer, cosy games, no patience for text, never saw a skill tree | first day, slowly, and a look the next morning; phone size once | newbie, 11 |
| Tomi | 34, backend developer, Shakes & Fidget and idle games, skips fights and story, wants something to do every visit | 5–7 days, 2–3 visits a day | mixed, 12 |
| Reka | 41, tech lead, two minutes a visit, does the obvious thing | 3–4 weeks, a visit every 1–4 days | talker, 13 (both runs so far; light is the truer two-minute player) |
| Gabor | 30, 3000 hours of Path of Exile, plans builds, hates fake choices and hidden numbers | about 6 weeks, one respec comparison, the first stronghold | builder, 14 |
| Dora | 38, Civilization, Factorio and OGame, needs a long-term goal, quits when months look alike | 120 days, with a table of level, gold, won and lost | reader, 15 |

Worth adding: someone who comes back after two weeks away.

**Reading the results:** check every claim in the code or the running game before acting on it. Simulated players are good at
finding confusion, walls, bugs and the point where nothing is left to do. Their fun scores are a rough hint, not proof that
people would stay. A full run costs about 800,000 tokens and takes over an hour; one or two players do for a small change.
