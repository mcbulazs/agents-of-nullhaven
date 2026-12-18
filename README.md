# tokenworks

A factory game you play while Claude Code works. Claude Code hooks send event metadata (tool
name, success, session id; never prompts, paths or file contents) to a Go server, which turns
them into factory resources. The factory only runs while Claude is working.

Status: P2 (simulation core) done. See `docs/spec.md` and `docs/plans/`.

## Layout

- `internal/sim`: the factory itself. Pure and deterministic (no clock, no I/O): grid,
  belts, splitter, merger, smelter, assembler, dock, intake ports, events → resources.
  All tunable numbers are in `internal/sim/tuning.go`.
- `internal/factory`: the runner. Feeds new events from the log to the world, ticks
  10/s while an intake is open, saves a snapshot (table `factory`) on pause, every 30 s
  and on shutdown.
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
