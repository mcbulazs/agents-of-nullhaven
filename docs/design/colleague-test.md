> **2026-12-22:** the hero game this test was about is gone (`docs/plans/hero-removal.md`); the
> colleague left the test. The Deploy section below still holds; the rest is history.

# Colleague test (phase A, step 4)

The last part of phase A (`docs/plans/phase-a.md`, game-loop.md 10): 3 to 5 colleagues install
the hook, see their hero and its map, and get the battle prototype for two weeks. It
answers the stop rule's two questions: **do the reasons feel true** ("that was about my
turn"), and **does anyone come back on day 5 and day 10 without being asked**.

What they get: a GitHub sign-in, a hero page with their hero's personality, "My computers" (add
one with a one-time install code, remove one), "My data" and delete buttons, a public or private
checkbox for the hero, and (since step 10) a **map**: every turn their agent finishes scouts one
place out of the fog, with a one-line reason for what stands there; they point the hero where to
go next, pick a class and fight the places next to their land for XP, levels and loot. Three
regions behind gatekeepers (the third is endless), a passive to pick at levels 5 and 10, and four
kinds of fight (Boss, Swarm, Explore, Waves). No guild yet: this is a test of the core idea, not the game.

## Before telling colleagues (the operator)

1. The server is deployed (see Deploy below) and `https://aon.bulazs.com` shows the front page.
2. Create the GitHub OAuth app once: github.com, Settings, Developer settings, OAuth Apps, New.
   Name "Agents of Nullhaven", homepage `https://aon.bulazs.com`, callback
   `https://aon.bulazs.com/auth/github/callback`, device flow off. Generate a client secret.
   Put the client id and secret in the server's `.env` (see Deploy), then
   `docker compose up -d` in `/srv/stacks/web/aon` (a `docker restart` or Watchtower keeps the
   container's old environment: only compose reads `.env` again).
3. Sign-up is open (user, 2026-12-21: sign-in replaces invites): anyone who signs in with
   GitHub gets a hero named after their GitHub login (lowercase; `-2` if taken). Just send
   colleagues the address.
4. Be player one: a hero made before sign-in existed (`bulazs`) is kept for your GitHub
   account with `docker exec aon /tokenworks bind bulazs <your-github-login>`; your first
   sign-in then gets it, with its computers. (Already bound through the old invite link? Then
   `bind` says so and there's nothing to do.)

### Upgrading the live server (accounts, A5)

The live server runs the previous version (migration 5). Do these in order:

1. Create the GitHub OAuth app (step 2 above).
2. Add `GITHUB_CLIENT_ID` and `GITHUB_CLIENT_SECRET` to `/srv/stacks/web/aon/.env`
   (`sudo vim`).
3. Once the new image is built, in `/srv/stacks/web/aon`: `docker compose pull && docker
   compose up -d`. Don't wait for Watchtower here: it recreates the container with its old
   environment, without the GitHub keys. `docker logs aon 2>&1 | grep sign-in` must say
   `signin=github`. Migration 006 runs at start; it keeps players, machines, reports and
   pending invites, and empties the page links.
4. `docker exec aon /tokenworks bind bulazs <your-github-login>`, then sign in at the home page:
   your existing hero (and its computers) becomes your GitHub account's.
5. Existing machines keep working: their tokens are unchanged. The old `TW_PAGE` line in their
   `hook.env` is ignored. The old page links (`/p/...`) are gone (404): sign in instead.

If Watchtower pulls the new image before step 3, the server runs with sign-in off: the home
page loads, hooks keep sending reports, `/login` says sign-in isn't set up, and the old page
links are already gone. Step 3 fixes it.

## The message to colleagues (copy and send)

> Hi! I'm testing a small game I'm building, **Agents of Nullhaven**: every turn your coding
> agent (Claude Code) finishes scouts a new place on your hero's map, and you decide where to go
> and what to fight. It's a two-week test with a few colleagues, and I'd love
> your honest reaction.
>
> **What it sends:** after each turn, one small report of counts (how many reads, edits, shell
> commands, failures, subagents, tokens). Never your prompts, answers, file names, paths,
> commands or output. Field by field:
> https://github.com/mcbulazs/agents-of-nullhaven/blob/main/docs/design/work-report.md.
> Reports are deleted after 30 days, your page lists every one and has a delete button, and
> nobody else (me included) gets any page about how much or when you work. Your hero is
> private unless you tick the public box on your hero page.
>
> **Join** (about two minutes): open https://aon.bulazs.com and sign in with GitHub; that
> makes your hero.
>
> Then press **Add a computer** on your hero page and paste the command it shows into a terminal
> on the computer you code on (Linux, macOS or Windows PowerShell). It asks once whether to send
> your last 3 turns so your hero starts with places already scouted, default no.
>
> I keep your GitHub id and user name, nothing else from GitHub. Look at your hero whenever you
> like: click a place on the map to fight there or to send your hero that way.
> Beat a region's gatekeeper to open the next one. I'll ask you three quick
> questions in a few days. Removing it: the "Leave" button on your hero page deletes everything,
> then delete the three `tw-hook` lines from Claude Code's `settings.json`.

## What the installer does

`hooks/install.sh` and `hooks/install.ps1`, served by the game server with its address filled
in. Both are short; a colleague's security team can read them before running.

1. Checks Claude Code's `settings.json` is valid JSON (else stops before using the code).
2. Trades the install code (`aoc_...`, from "Add a computer" on the hero page, one use) at
   `POST /api/join` for a machine token (`<name>-1`, `-2`, ...). The server keeps only its hash.
   An old invite code (`aon_...`) is refused with a pointer to the hero page.
3. Puts the hook in `~/.claude/hooks/` and its config (URL, token, machine) in
   `~/.config/tokenworks/hook.env` (`%APPDATA%\tokenworks\hook.env`; mode 600 on Linux/macOS).
4. Adds the hook to `settings.json` for Stop, UserPromptSubmit and SessionEnd, async, once
   (a rerun doesn't double it), after a backup `settings.json.bak-aon-<time>`.
5. Asks the history question (`[y/N]`). On yes: the newest three of this computer's own
   transcripts, the hook's `--report` on each, the last three turns overall, printed and
   then sent. Turns older than 30 days are refused by the server.

Windows note: hooks run as `powershell.exe -NoProfile -NonInteractive -ExecutionPolicy Bypass
-File "C:/Users/<you>/.claude/hooks/tw-hook.ps1"`. The installer is tested with PowerShell 7
on Linux, not yet on a real Windows PC: the operator tries it on the PC first. Known limit: on
a work PC where Group Policy sets the execution policy, or PowerShell runs in Constrained
Language Mode, `-ExecutionPolicy Bypass` doesn't help: the install fails, or the hook
quietly sends nothing (it never slows Claude Code). Such a colleague can use WSL or Git Bash
with the Linux command.

## Deploy (A4.3)

One container: the game server, with the battle prototype at `/proto/`. Image
`ghcr.io/mcbulazs/agents-of-nullhaven:latest`, built by GitHub Actions on every push to main.
Stack at `/srv/stacks/web/aon` (on the SSD; the nightly copy backs up `data/`). Web UI only,
so no published ports; no Cloudflare Access (colleagues and their hooks must reach it
without a Cloudflare login: GitHub sign-in and machine tokens are the access control). `DEV` is never
set there: it would open `/debug`, which lists every machine's turns.

`compose.yaml`:

```yaml
services:
  aon:
    image: ghcr.io/mcbulazs/agents-of-nullhaven:latest
    container_name: aon
    restart: unless-stopped
    read_only: true
    tmpfs:
      - /tmp
    security_opt:
      - no-new-privileges:true
    env_file:
      - .env
    networks:
      - traefik
    volumes:
      - ./data:/data
    labels:
      - "traefik.enable=true"
      - "traefik.docker.network=traefik"
      - "traefik.http.routers.aon.rule=Host(`aon.bulazs.com`)"
      - "traefik.http.routers.aon.entrypoints=websecure"
      - "traefik.http.services.aon.loadbalancer.server.port=8080"
      - "com.centurylinklabs.watchtower.enable=true"
      - "dashboard.name=Agents of Nullhaven"

networks:
  traefik:
    external: true
```

`.env`:

```
TOKEN_PEPPER=<openssl rand -hex 32>
PUBLIC_URL=https://aon.bulazs.com
OPERATOR=<your name>
GITHUB_CLIENT_ID=<from the GitHub OAuth app>
GITHUB_CLIENT_SECRET=<from the GitHub OAuth app>
```

Keys: `TOKEN_PEPPER`, `PUBLIC_URL`, `OPERATOR`, `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET`. Set
`PUBLIC_URL`: the sign-in callback address follows it (without it the server warns and uses
the request's host).

The image runs as distroless `nonroot` (uid 65532), so `data/` belongs to that user
(`sudo install -d -o 65532 -g 65532 /srv/stacks/web/aon/data` before the first start).
Watchtower pulls `:latest`, so every push to main reaches the colleagues within a day: keep
main working during the test. Admin
commands run in the container: `docker exec aon /tokenworks players` (name, GitHub login,
guild on or off, the date the player was made, number of computers; never counts or times)
and `... guild <player> on|off` (puts a player in the guild test or takes them out).
`token list` leaves out the last-seen time unless `DEV=1` (never set there).

The homelab dashboard picks it up by itself: the `web` group from the folder, the link and
the uptime check from the Traefik Host rule, the name from `dashboard.name`, and the image
build from GitHub Actions. No Umami script: the pages stay free of analytics.

## What the server keeps

Per player: the name, the **GitHub numeric id and user name** (nothing else from GitHub: no
email, no repos; the OAuth token is used once at sign-in and dropped), whether the hero is
public, the computers' token hashes, the work reports (counts only, 30 days), and the hero's
game side: class, XP, items, regions opened, passives, and the map: places found and taken, where the hero is sent, and the
finds in waiting, with turns as hashes and no times. Deleting your reports keeps the map and drops
the finds in waiting. Logins are a
cookie, 30 days, sliding. "Leave and delete everything" deletes all of it, the GitHub id and
user name included.

## Public heroes

A player can tick "public" on their hero page (default private). Then `/h/<name>` and the home
page show the **hero only**: name, personality dot, corner and tendencies. Never the map, counts,
dates, computers or the GitHub login. A private hero and a name nobody has look the same. The
public dot is built from the turns before this week's Monday 00:00 UTC only, so it moves at most
once a week: built from every turn it would move with each one, and anyone reloading the page
would see when its owner works. A new player's public hero shows "Still forming" until the
Monday after their first turn.

Known limit: reports are deleted after 30 days and the personality is computed from the reports
that are left, ending at the latest one (so an idle hero doesn't drift). So anyone watching a
public hero can tell its owner has been away for more than about two weeks: the dot shifts as old
reports expire, and after 30 days it shows "Still forming".

## Admin commands

`tokenworks serve`, `bind <player> <github-login>`, `players`. (`invite` and `link` are gone:
sign-up is open and there are no page links. A lost login is just signing in with GitHub
again.)

## Day 5 and day 10

Ask each colleague, one-to-one, the same three questions (and nothing about how much they
used their agent):

1. "Did you open your hero's page since we last talked, without me reminding you? About how
   many days?"
2. "Pick two or three of the places your agent found lately. Does the reason fit the turn you remember?
   ('that was about my turn', 'kind of', 'no')"
3. "Anything you wanted to do on the page that you couldn't?" (and, if they played it: did a
   Boss feel different from a Swarm?)

How returns are measured: **by asking**, not by logging. The server records no page visits,
and the operator doesn't read access logs for it: a visit log per colleague would be exactly
the tracking rule 7 forbids, even for a test.

## Passing the stop rule

- **Reasons feel true:** at least half the colleagues say most reasons they checked fit their
  turn ("that was about my turn"); nobody says they feel random.
- **They return:** at least one colleague (better: two of five) opened their page on their
  own between signing up and day 5, and again between day 5 and day 10.

If either fails: change the core (what a turn becomes, how it's shown) or stop. Results, with
the answers in short and no names, go to game-loop.md 12.
