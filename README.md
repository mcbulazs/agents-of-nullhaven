# tokenworks

> **Now: Agents of Nullhaven, the guild** (`docs/design/guild.md`, `docs/plans/guild-p1.md`).
> Your Claude Code sessions are your guild's adventurers: the hook (`hooks/`) sends each action's
> kind live (`docs/design/work-report.md`), the server plays it in Go (`internal/guild`) and
> the owner watches and steers it at `/guild` (the lane, the map) and `/guild/buildings` (the
> trees); the pages' scripts are in `internal/guildui`. The server also serves the installers
> (`/install.sh`, `/install.ps1`), GitHub sign-in, install-code joins (`/api/join`) and the
> account page (`/account`). Admin: `tokenworks players`, `tokenworks guild <player> on|off`.
> Try the guild locally: `tools/guilddemo` (made-up sessions; smoke test `tools/shot/guild.mjs`).
> The guild page has a debug panel (reset the guild, play made-up Claude turns) for the players named in
> `DEBUG_PLAYERS` (comma-separated), on their own guild; with `DEV=1` and in the demo it is always there.
> The hero game that came before is gone (`docs/plans/hero-removal.md`); `proto/` keeps the
> prototypes the guild grew from. The debug page, the old event log and the factory below run
> only with `DEV=1`. Deploy: `docs/design/colleague-test.md`. What follows is the shelved factory
> game.

A factory game you play while Claude Code works. Claude Code hooks send event metadata (tool
name, success, session id; never prompts, paths or file contents) to a Go server, which turns
them into factory resources. The factory only runs while Claude is working.

Status: P4a (game rules: credits, power, recycler, storage, research, orders, turn report)
done; P4b (their UI) next. See `docs/spec.md` and `docs/plans/`.

## Layout

- `internal/sim`: the factory itself. Pure and deterministic (no clock, no I/O): grid,
  belts, splitter (with filters), merger, smelter, assembler, recycler, boiler, storage,
  dock, intake ports, events → resources; credits, research, orders and the turn report.
  All tunable numbers are in `internal/sim/tuning.go`.
- `internal/factory`: the runner. Feeds new events from the log to the world, ticks
  10/s while an intake is open, saves a snapshot (table `factory`) on pause, every 30 s
  and on shutdown.
- `web/`: the React UI (Vite + TypeScript + Vitest). Built into `internal/web/dist/app`
  (git-ignored), which `internal/web` embeds and the server serves at `/`; without a build
  it serves a placeholder page.
- `internal/store`, `internal/server`, `internal/intake`, `internal/auth`: ingest (P1).
- `testdata/scenarios`: recorded event streams; `testdata/layouts/`: the factories the
  scenario tests run (`workday.json` with `workday.jsonl` is the P4a done check).
- `tools/day`: plays a scripted work day headless and prints ₵, RP, orders and shipments
  per turn, for balancing (`docker compose run --rm test go run ./tools/day -turns 30`).

## Dev

Everything runs in Docker.

```sh
cp .env.example .env               # then set TOKEN_PEPPER (openssl rand -hex 32)
docker compose up -d --build app   # server on :8088 (debug page: /debug)
docker compose run --rm test       # go test ./...
```

`tokenworks grant -credits 1000 -rp 20 -research sorter_filters,circuits` adds ₵ and RP to the
saved factory and unlocks research, for test servers and playtesting; stop the server first
(`docker compose stop app && docker compose run --rm app grant ... && docker compose start app`).

Web UI (no Node on the host; `node_modules` is created in `web/` by the container):

```sh
docker compose --profile web up -d web   # Vite dev server on :5173, proxies /ws /api /debug to app
docker compose run --rm webtest          # tsc --noEmit + vitest
docker compose run --rm webbuild         # build into internal/web/dist/app (a local `go build` embeds it; the image builds its own)
tools/shot/run.sh byhand                 # done check: builds the 02 factory with real keys and mouse only, checks the world, ships gears (exit 1 on failure)
tools/shot/run.sh                        # screenshots of the UI with the 02 factory built: .cache/shots/*.png
                                         # (own throwaway server `preview` + headless Chromium; the dev app is untouched)
```

The release image builds the UI in a `node` stage of the Dockerfile and embeds it in the Go
binary before `go build`.
