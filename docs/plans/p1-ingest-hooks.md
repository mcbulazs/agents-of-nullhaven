# P1 · Ingest & hooks — plan

Source: Penpot `tokenworks` → 00 Plan (P1 row) and 03 Systems (A architecture, B turn lifecycle,
D event payload, E data). Penpot wins over `docs/spec.md`.

**Done when:** events from both machines (laptop + Windows PC) show on the debug page.

## Decisions (made while planning, change freely)

- **Go module** `github.com/mcbulazs/tokenworks`, one binary `tokenworks` with subcommands
  (`serve`, `token`, `replay`). SQLite via `modernc.org/sqlite` (pure Go, no cgo → tiny image).
- **The token decides the machine.** The payload's `machine` field must match the token's
  machine or the request is rejected (400), so a leaked laptop token can't post as the PC.
- **Tokens:** `tw_` + 32 random bytes (base32). Stored as HMAC-SHA256(`TOKEN_PEPPER`, token),
  never in plain text. Created by `tokenworks token add <machine>` (prints the token once).
  P5 later adds the setup UI on top of this.
- **Schema extends Penpot E** with two columns it needs: `events.tool_use_id` (dedupe key, unique
  per session, NULL for non-tool hooks) and `events.received_at` (server time; `at` is the
  client's clock and is only trusted within ±5 min, else replaced by server time).
- **Failures:** Claude Code fires `PostToolUseFailure` for failed tool calls (checked: present in
  2.1.316). The hook scripts send it as `hook: "PostToolUse", ok: false`, so the server only
  knows Penpot's four hooks.
- **Intake rules:** `UserPromptSubmit` opens; `PostToolUse` on a closed session also opens it
  (covers resumed sessions and a missed prompt hook); `Stop` closes; `SessionEnd` closes and
  marks the session ended; a sweeper closes intakes with no event for 10 min. Duplicate
  `(session, tool_use_id)` → `200 {"duplicate": true}`, not stored.
- **Ingest guards:** body ≤ 4 KiB, unknown fields rejected, `tool` ≤ 64 chars `[A-Za-z0-9_:.-]`
  (MCP tool names have colons/underscores), per-machine rate limit 20/s burst 60 → 429.
  Events older than 90 days are pruned daily.
- **Project field:** hook scripts send the basename of the working folder only (never a path),
  and send nothing when `TW_SEND_PROJECT=0`.
- **Hook config** per machine in `~/.config/tokenworks/hook.env` (laptop) /
  `%APPDATA%\tokenworks\hook.env` (PC): `TW_URL`, `TW_TOKEN`, `TW_MACHINE`. Not synced, since
  tokens are per machine. Scripts live in the repo's `hooks/`; installed copies go to
  `~/claude-sync/hooks/` so both machines get updates.
- **Dev server** runs on the laptop in Docker, published on `192.168.0.20:8088` (dev only; 8080 is taken on the laptop;
  prod in P6 has no ports). The PC's hooks point there for the done check.
- **Debug page** `GET /debug`: server-rendered HTML, auto-refresh every 2 s. Unauthenticated in
  dev; in prod Cloudflare Access covers it like the rest of the UI.

## Tasks

Each task ends with tests passing in Docker (`docker compose run --rm test`) and a commit.

1. **Skeleton.** `git init`, `go.mod`, `cmd/tokenworks/main.go` with `serve` (`/healthz`),
   config from env (`ADDR`, `DB_PATH`, `TOKEN_PEPPER`), multi-stage `Dockerfile`,
   `compose.yaml` (services `app` and `test`, `./data` volume, `env_file: .env`),
   `.env.example`, `.gitignore`, short README.
2. **Store.** `internal/store`: open SQLite (WAL, busy timeout), embedded migrations for
   `machines`, `sessions`, `events` (Penpot E + the two extra columns, unique
   `(session_id, tool_use_id)`). Unit tests on a temp DB.
3. **Machine tokens.** `internal/auth`: generate, hash with pepper, look up by hash
   (constant-time). CLI `token add | list | revoke`. Tests.
4. **Ingest endpoint.** `POST /api/events`: bearer auth, strict JSON decode + validation,
   machine check, clock-skew rule, rate limit, dedupe, append, update `machines.last_seen`.
   `httptest` table tests for every status (200, 400, 401, 413, 429, duplicate).
5. **Intakes.** `internal/intake`: session state machine from the rules above, applied in the
   same transaction as the insert; sweeper goroutine (10 min silence) + daily 90-day prune,
   both on an injectable clock. Tests for every transition and the timeout.
6. **Debug page.** `GET /debug`: machines (last seen), open intakes (machine, project, opened,
   event count), last 200 events (time, machine, session short id, hook, tool, ok). Test that
   it renders and escapes.
7. **Fake-Claude replayer.** `tokenworks replay <file.jsonl>` with `--url --token --speed`;
   scenarios in `testdata/scenarios/`: normal turn, failures, two parallel sessions, killed
   session (no Stop), duplicate ids. An end-to-end test runs the server + replayer in compose
   and checks the DB.
8. **Bash hook.** `hooks/tw-hook.sh`: read hook JSON from stdin with `jq`, build the payload
   from an allow-list of fields only, `curl --max-time 1` in the background, always exit 0,
   silent when config is missing. Test feeds real-shaped hook inputs (with prompts, file
   contents and commands in them) and asserts the sent body holds only the allowed keys.
9. **PowerShell hook.** `hooks/tw-hook.ps1`: same behaviour, works on Windows PowerShell 5.1
   and pwsh 7 (`HttpClient` with 1 s timeout). Same leak test, run in a `pwsh` container.
10. **Laptop install.** Create the laptop token, write `hook.env`, copy the script to
    `~/claude-sync/hooks/`, add the five hooks (`UserPromptSubmit`, `PostToolUse`,
    `PostToolUseFailure`, `Stop`, `SessionEnd`) to `~/.claude/settings.json` (asks first: it's
    your global config). Check a real turn shows on `/debug`.
11. **PC install + done check.** Make sure the laptop accepts `:8088` from the LAN, create the
    PC token, then a handoff prompt for a Windows session to write `hook.env` and the settings
    hooks there. Done when PC events show on `/debug` next to laptop ones.
12. **Publish.** Create the public GitHub repo `mcbulazs/tokenworks` and push (asks first).
