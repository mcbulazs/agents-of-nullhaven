# tokenworks

A factory game you play while Claude Code works. Claude Code hooks send event metadata (tool
name, success, session id; never prompts, paths or file contents) to a Go server, which turns
them into factory resources. The factory only runs while Claude is working.

Status: P1 (ingest & hooks). See `docs/spec.md` and `docs/plans/`.

## Dev

Everything runs in Docker.

```sh
cp .env.example .env               # then set TOKEN_PEPPER (openssl rand -hex 32)
docker compose up -d --build app   # server on :8088 (debug page: /debug)
docker compose run --rm test       # go test ./...
```
