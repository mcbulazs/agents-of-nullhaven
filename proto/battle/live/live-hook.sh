#!/usr/bin/env bash
# Live fight test (throwaway, laptop only). Claude Code's hook JSON comes in on stdin; one word
# for the action's type and whether it worked goes out, to this machine only. The tool's name,
# input, output, the prompt and the session never leave this script. Always silent, always exit 0.
#   live-hook.sh --dry-run   prints what it would send
msg=$(jq -c '
	(.tool_name // "") as $t
	| (if $t | test("^(Read|NotebookRead|Grep|Glob|LS|WebFetch|WebSearch)$") then "look"
		elif $t | test("^(Edit|Write|MultiEdit|NotebookEdit|Bash|PowerShell)$") then "strike"
		elif $t | test("^(Agent|Task)$") then "ally"
		else "other" end) as $k
	| if .hook_event_name == "UserPromptSubmit" then {k: "prompt", ok: true}
		elif .hook_event_name == "Stop" then {k: "end", ok: true}
		elif .hook_event_name == "PostToolUse" then {k: $k, ok: true}
		elif .hook_event_name == "PostToolUseFailure" and .is_interrupt != true then {k: $k, ok: false}
		else empty end' 2>/dev/null)
[ -n "$msg" ] || exit 0
if [ "$1" = "--dry-run" ]; then echo "$msg"; exit 0; fi
curl -s -m 2 -o /dev/null -H 'Content-Type: application/json' -d "$msg" http://127.0.0.1:8090/event >/dev/null 2>&1
exit 0
