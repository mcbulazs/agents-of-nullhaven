# Colleague test (phase A, step 4)

The last part of phase A (`docs/plans/phase-a.md`, game-loop.md 10): 3 to 5 colleagues install
the hook, see their hero and first cards, and get the battle prototype for two weeks. It
answers the stop rule's two questions: **do the card reasons feel true** ("that was about my
turn"), and **does anyone come back on day 5 and day 10 without being asked**.

What they get: the hook (one command), a private page with their hero's personality, a card
for every finished agent turn with its one-line reason, "My data" and delete buttons, and a
link to the throwaway battle prototype (a Boss or a Swarm fight). No accounts, no guild, no
progress kept between fights yet: this is a test of the core idea, not the game.

## Before the invites (the operator)

1. The server is deployed (see Deploy below) and `https://aon.bulazs.com` shows the front page.
2. For each colleague: `tokenworks invite <name>` (send the code one-to-one) on the server prints a one-time code (one
   computer, 7 days) and the two install commands. A second computer needs a second invite.
3. Be player one: `invite` yourself and run the installer on the laptop (and the Windows one on
   the PC). It rewrites `hook.env`, so your own reports move from the dev server (:8088) to
   the game server; your hook entries stay as they are (they already exist and point at
   `~/.claude/hooks/tw-hook.*`, which the installer replaces with the served copy). Check
   your page.

## The invite (copy, fill in, send one-to-one)

> Hi! I'm testing a small game I'm building, **Agents of Nullhaven**: every turn your coding
> agent (Claude Code) finishes becomes an encounter card for your hero, and how your agent
> works shapes how your hero fights. It's a two-week test with a few colleagues, and I'd love
> your honest reaction.
>
> **What it sends:** after each turn, one small report of counts (how many reads, edits, shell
> commands, failures, subagents, tokens). Never your prompts, answers, file names, paths,
> commands or output. Field by field:
> https://github.com/mcbulazs/agents-of-nullhaven/blob/main/docs/design/work-report.md.
> Reports are deleted after 30 days, your page lists every one and has a delete button, and
> nobody else (me included) gets any page about how much or when you work.
>
> **Install** (one command, about a minute; it asks once whether to send your last 3 turns so
> your hero starts with cards, default no):
>
> Linux / macOS (needs `jq` and `curl`):
> `curl -fsSL https://aon.bulazs.com/install.sh | bash -s -- <CODE>`
>
> Windows (PowerShell):
> `& ([scriptblock]::Create((irm https://aon.bulazs.com/install.ps1))) <CODE>`
>
> It prints your hero's page link: that link is your login, keep it to yourself (don't paste
> it into a chat that previews links: the preview bot would open your page).
> Look at it whenever you like; there's also a little fight prototype linked from it. I'll
> ask you three quick questions in a few days. Removing it: the "Leave" button on your page,
> then delete the three `tw-hook` lines from Claude Code's `settings.json`.

## What the installer does

`hooks/install.sh` and `hooks/install.ps1`, served by the game server with its address filled
in. Both are short; a colleague's security team can read them before running.

1. Checks Claude Code's `settings.json` is valid JSON (else stops before using the code).
2. Trades the invite code at `POST /api/join` for a machine token (`<name>-1`, `-2`, ...) and,
   on the first computer, the page link. The server keeps only hashes of both.
3. Puts the hook in `~/.claude/hooks/` and its config (URL, token, machine, page link) in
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
without a login: the page links and machine tokens are the access control). `DEV` is never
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
```

The image runs as distroless `nonroot` (uid 65532), so `data/` belongs to that user
(`sudo install -d -o 65532 -g 65532 /srv/stacks/web/aon/data` before the first start).
Watchtower pulls `:latest`, so every push to main reaches the colleagues within a day: keep
main working during the test. Admin
commands run in the container: `docker exec aon /tokenworks invite anna`, `... players`,
`... link anna` (a new page link for a lost one).

The homelab dashboard picks it up by itself: the `web` group from the folder, the link and
the uptime check from the Traefik Host rule, the name from `dashboard.name`, and the image
build from GitHub Actions. No Umami script: the pages stay free of analytics.

## Day 5 and day 10

Ask each colleague, one-to-one, the same three questions (and nothing about how much they
used their agent):

1. "Did you open your hero's page since we last talked, without me reminding you? About how
   many days?"
2. "Pick two or three of your recent cards. Does the reason fit the turn you remember?
   ('that was about my turn', 'kind of', 'no')"
3. "Anything you wanted to do on the page that you couldn't?" (and, if they played it: did a
   Boss feel different from a Swarm?)

How returns are measured: **by asking**, not by logging. The server records no page visits,
and the operator doesn't read access logs for it: a visit log per colleague would be exactly
the tracking rule 7 forbids, even for a test.

## Passing the stop rule

- **Reasons feel true:** at least half the colleagues say most cards they checked fit their
  turn ("that was about my turn"); nobody says they feel random.
- **They return:** at least one colleague (better: two of five) opened their page on their
  own between the invite and day 5, and again between day 5 and day 10.

If either fails: change the core (what a card is, how it's shown) or stop. Results, with
the answers in short and no names, go to game-loop.md 12.
