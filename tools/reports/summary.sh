#!/usr/bin/env bash
# Summarises work-report dumps (tw-hook.sh --dump / tw-hook.ps1 -Dump): one block per file.
# Checks the fields phase A needs (failures, subagents, tokens) and flags odd values.
#   tools/reports/summary.sh ~/claude-sync/aon/dump-*.jsonl
for f in "$@"; do
	echo "== $f"
	jq -s -r '
	def pct(n): if length == 0 then "-" else ((n * 1000 / length | round) / 10 | tostring) + "%" end;
	def median: sort | if length == 0 then 0 else .[length / 2 | floor] end;
	def total: .calls | add;
	. as $all
	| (map(.calls.read + .calls.search + .calls.web + .calls.shell_look) | add) as $look
	| (map(.calls.edit + .calls.shell_do) | add) as $do
	| [
		"turns            \(length) in \(map(.session) | unique | length) sessions, \(map(.start[0:10]) | unique | join(" "))",
		"with tokens      \(pct(map(select(.tokens)) | length))",
		"with failures    \(pct(map(select(.failed > 0)) | length))   (failed calls: \(map(.failed) | add) of \(map(total) | add))",
		"with subagents   \(pct(map(select(.subagents > 0)) | length))   (runs: \(map(.subagents) | add))",
		"interrupted      \(pct(map(select(.interrupted)) | length))",
		"no tool calls    \(pct(map(select(total == 0)) | length))",
		"calls per turn   median \(map(total) | median), max \(map(total) | max)",
		"minutes per turn median \(map(((.end | sub("\\.\\d+Z$"; "Z") | fromdate) - (.start | sub("\\.\\d+Z$"; "Z") | fromdate)) / 60 | floor) | median)",
		"look vs do calls \($look) vs \($do) (shell: \(map(.calls.shell_look) | add) look, \(map(.calls.shell_do) | add) do)",
		"by group         \(map(.calls) | reduce .[] as $c ({}; reduce ($c | keys[]) as $k (.; .[$k] += $c[$k])) | to_entries | map("\(.key) \(.value)") | join(", "))",
		"out tokens/call  median \(map(select(.tokens and total > 0) | (.tokens.out / total | floor)) | median)",
		"thinking/out     median \(map(select(.tokens and .tokens.out > 0) | (.tokens.thinking * 100 / .tokens.out | floor)) | median)%",
		"overlapping      \(group_by(.session) | map(sort_by(.start) | [range(1; length) as $i | select(.[$i].start < .[$i-1].end)] | length) | add) turns start before the previous one in their session ended",
		"odd values       \(map(select(.end < .start or (.tokens and (.tokens.thinking > .tokens.out)) or total > 500)) | length)"
	] | .[]' "$f"
done
