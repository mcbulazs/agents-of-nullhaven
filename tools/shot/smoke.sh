#!/usr/bin/env bash
# The map and fight smoke test on all three regions at once: a throwaway demo server per region
# (tools/fightdemo), fight.mjs against each, then screenshots of the map (map.mjs).
#   tools/shot/smoke.sh [first port]        screenshots land in .cache/shots/smoke
set -u
cd "$(dirname "$0")/../.."
port="${1:-8105}"
cookie=ls_demo_login_for_the_smoke_test
mkdir -p .cache/shots/smoke
browser() {
	docker run --rm --network host -u 1000:1000 -e HOME=/tmp -v "$PWD":/src -w /src/tools/shot \
		mcr.microsoft.com/playwright:v1.65.0-noble node "$@"
}
region() {
	local r="$1" xp="$2" fights="$3" p=$((port + $1))
	docker compose run -d --rm --name "aon-smoke-$p" -p "127.0.0.1:$p:$p" test \
		go run ./tools/fightdemo -addr ":$p" -xp "$xp" -region "$r" >/dev/null 2>&1
	for _ in $(seq 60); do
		curl -sf -o /dev/null "localhost:$p/healthz" && break
		sleep 1
	done
	browser fight.mjs "http://localhost:$p" "$cookie" /src/.cache/shots/smoke "$r" "$fights" &&
		browser map.mjs "http://localhost:$p" "$cookie" /src/.cache/shots/smoke "map$r"
	local code=$?
	docker stop -t 1 "aon-smoke-$p" >/dev/null
	return $code
}
region 0 900 12 2>&1 | sed 's/^/[0] /' &
region 1 1800 4 2>&1 | sed 's/^/[1] /' &
region 2 4100 5 2>&1 | sed 's/^/[2] /' &
wait
