#!/usr/bin/env bash
# tokenworks hook for Claude Code (Linux/macOS). Needs bash, jq and curl.
#
# Reads the hook's JSON from stdin and POSTs only metadata to tokenworks: hook name,
# tool name, success, session id, tool_use_id, the working folder's name and the time.
# Never prompts, paths, commands, file contents or tool output.
#
# Config: ~/.config/tokenworks/hook.env (or $TW_CONFIG), lines of KEY=VALUE:
#   TW_URL=http://192.168.0.20:8088
#   TW_TOKEN=tw_...
#   TW_MACHINE=laptop
#   TW_SEND_PROJECT=1     # 0 = don't send the folder name
#
# Fire and forget: the request runs in the background with a 1 s timeout, and the
# script always exits 0 at once, so it never slows Claude down or blocks it.

conf="${TW_CONFIG:-$HOME/.config/tokenworks/hook.env}"
[ -r "$conf" ] || exit 0
command -v jq >/dev/null && command -v curl >/dev/null || exit 0

# Parse the config without executing it.
TW_URL= TW_TOKEN= TW_MACHINE= TW_SEND_PROJECT=1
while IFS='=' read -r key value; do
	value="${value%$'\r'}"
	case "$key" in
	TW_URL) TW_URL="$value" ;;
	TW_TOKEN) TW_TOKEN="$value" ;;
	TW_MACHINE) TW_MACHINE="$value" ;;
	TW_SEND_PROJECT) TW_SEND_PROJECT="$value" ;;
	esac
done <"$conf"
[ -n "$TW_URL" ] && [ -n "$TW_TOKEN" ] && [ -n "$TW_MACHINE" ] || exit 0

# Build a fresh object from an allow-list; nothing from the input passes through unchecked.
payload=$(jq -c --arg machine "$TW_MACHINE" --arg sendProject "$TW_SEND_PROJECT" '
	def ok($re): select(type == "string" and test($re));
	def iso_ms: (. * 1000 | floor) as $ms
		| (($ms / 1000 | floor) | todate | rtrimstr("Z")) + "."
		+ (($ms % 1000) | tostring | ("00" + .)[-3:]) + "Z";
	. as $in
	| ({
		"UserPromptSubmit": {hook: "UserPromptSubmit"},
		"PostToolUse": {hook: "PostToolUse", ok: true},
		"PostToolUseFailure": {hook: "PostToolUse", ok: false},
		"Stop": {hook: "Stop"},
		"SessionEnd": {hook: "SessionEnd"}
	}[$in.hook_event_name // ""] // empty)
	| .machine = $machine
	| .at = (now | iso_ms)
	| .session = ($in.session_id | ok("^[A-Za-z0-9-]{1,64}$"))
	| if .hook == "PostToolUse" then
		.tool = ($in.tool_name | ok("^[A-Za-z0-9_:.-]{1,64}$"))
		| .id = ([$in.tool_use_id | ok("^[A-Za-z0-9_-]{1,64}$")] | first)
		| if .id == null then del(.id) end
	  else . end
	| if $sendProject != "0" then
		.project = ([$in.cwd | ok(".") | sub("[/\\\\]+$"; "") | split("/") | last | split("\\") | last
			| ok("^[^/\\\\\u0000-\u001f\u007f]{1,64}$")] | first)
		| if .project == null then del(.project) end
	  else . end
' 2>/dev/null) || exit 0
[ -n "$payload" ] || exit 0

# Token goes in a header read from a file descriptor, so it never shows in `ps`.
(
	curl -s -o /dev/null --max-time 1 -X POST \
		-H @<(printf 'Authorization: Bearer %s\n' "$TW_TOKEN") \
		-H 'Content-Type: application/json' \
		--data-binary "$payload" \
		"${TW_URL%/}/api/events"
) </dev/null >/dev/null 2>&1 &
disown 2>/dev/null
exit 0
