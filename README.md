# tokenworks

A factory game you play while Claude Code works. Claude Code hooks send event metadata (tool
name, success, session id; never prompts, paths or file contents) to a Go server, which turns
them into factory resources. The factory only runs while Claude is working.

Status: P3 (factory UI) done. See `docs/spec.md` and `docs/plans/`.

## Layout

- `internal/sim`: the factory itself. Pure and deterministic (no clock, no I/O): grid,
  belts, splitter, merger, smelter, assembler, dock, intake ports, events → resources.
  All tunable numbers are in `internal/sim/tuning.go`.
- `internal/factory`: the runner. Feeds new events from the log to the world, ticks
  10/s while an intake is open, saves a snapshot (table `factory`) on pause, every 30 s
  and on shutdown.
- `web/`: the React UI (Vite + TypeScript + Vitest). Built into `internal/web/dist/app`
  (git-ignored), which `internal/web` embeds and the server serves at `/`; without a build
  it serves a placeholder page.
- `internal/store`, `internal/server`, `internal/intake`, `internal/auth`: ingest (P1).
- `testdata/scenarios`: recorded event streams; `testdata/layouts/starter.json`: the
  factory the scenario tests run.

## Dev

Everything runs in Docker.

```sh
cp .env.example .env               # then set TOKEN_PEPPER (openssl rand -hex 32)
docker compose up -d --build app   # server on :8088 (debug page: /debug)
docker compose run --rm test       # go test ./...
```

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
