#!/usr/bin/env bash
# Agents of Nullhaven installer for Claude Code (Linux/macOS). Needs bash, jq and curl.
#
#   curl -fsSL __TW_URL__/install.sh | bash -s -- YOUR-INSTALL-CODE [--guild]
#
# Get the command from your hero page: sign in with GitHub, then "Add a computer".
#
# What it does, and nothing else:
#   1. trades the one-time install code for this computer's token (the game server makes it)
#   2. puts the hook in ~/.claude/hooks/tw-hook.sh and its settings in
#      ~/.config/tokenworks/hook.env (readable by you only)
#   3. adds the hook to ~/.claude/settings.json for three events (Stop, UserPromptSubmit,
#      SessionEnd), async, so Claude Code never waits for it; a backup of the old file is kept
#   with --guild (guild players): also sends each action as it happens (its kind, whether it
#      worked, the session hashed with a random key kept in hook.env), so the hook is added for
#      PostToolUse and PostToolUseFailure too (docs/design/work-report.md, "Guild mode")
#   4. asks whether to send your last few turns, so your hero starts with places already scouted (default: no)
#
# The hook sends counts only (docs/design/work-report.md): never prompts, answers, paths,
# commands, tool names or output. See what it would send: ~/.claude/hooks/tw-hook.sh --report FILE
# To remove it: delete the tw-hook.sh entries from ~/.claude/settings.json.
#
# TW_URL overrides the server; TW_HISTORY=yes|no answers the history question.
set -euo pipefail

url="${TW_URL:-__TW_URL__}"
url="${url%/}"
code= guild=
for a in "$@"; do
	case "$a" in
	--guild) guild=1 ;;
	*) code="$a" ;;
	esac
done

die() {
	printf 'install: %s\n' "$*" >&2
	exit 1
}

[ -n "$code" ] || die "usage: curl -fsSL $url/install.sh | bash -s -- YOUR-INSTALL-CODE (get it from your hero page: Add a computer)"
case "$code" in
aon_*) die "That's an invite code: open your invite link in a browser, sign in with GitHub, then use Add a computer on your hero page." ;;
esac
[[ "$code" =~ ^aoc_[a-z0-9]{1,100}$ ]] || die "that doesn't look like an install code (get one from your hero page: Add a computer)"
for c in jq curl; do
	command -v "$c" >/dev/null || die "needs $c: install it, then run this again"
done

claude="$HOME/.claude"
hook="$claude/hooks/tw-hook.sh"
confdir="$HOME/.config/tokenworks"
conf="$confdir/hook.env"
settings="$claude/settings.json"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# Check settings.json before anything is used up: a file we can't read stays untouched.
if [ -e "$settings" ] && ! jq -e 'type == "object"' "$settings" >/dev/null 2>&1; then
	die "$settings is not a JSON object; fix it (or move it away) and run this again"
fi

# 1. The install code for a token.
echo "Joining $url ..."
status=$(curl -sS --max-time 20 -o "$tmp/join" -w '%{http_code}' -H 'Content-Type: application/json' \
	--data-binary "$(jq -nc --arg c "$code" '{code: $c}')" "$url/api/join") || die "can't reach $url"
if [ "$status" != 200 ]; then
	die "the server said: $(jq -r '.error // empty' "$tmp/join" 2>/dev/null || true) (HTTP $status)"
fi
machine=$(jq -r '.machine | strings | select(test("^[a-z0-9][a-z0-9-]{0,31}$"))' "$tmp/join")
token=$(jq -r '.token | strings | select(test("^tw_[a-z0-9]{1,125}$"))' "$tmp/join")
[ -n "$machine" ] && [ -n "$token" ] || die "the server's answer made no sense"

# 2. The hook and its config.
mkdir -p "$claude/hooks" "$confdir"
curl -fsS --max-time 20 -o "$tmp/tw-hook.sh" "$url/hook/tw-hook.sh" || die "can't download the hook"
head -n 1 "$tmp/tw-hook.sh" | grep -q '^#!/usr/bin/env bash' || die "the hook download looks wrong"
install -m 755 "$tmp/tw-hook.sh" "$hook"
# Guild mode: the key the session is hashed with stays the same across installs (the same
# sessions keep their adventurers); a new one is made the first time.
salt=
if [ -n "$guild" ]; then
	[ -r "$conf" ] && salt=$(sed -n 's/^TW_SALT=\([0-9a-f]\{32,64\}\)$/\1/p' "$conf" | head -n 1)
	[ -n "$salt" ] || salt=$(od -An -tx1 -N16 /dev/urandom | tr -d ' \n')
	[[ "$salt" =~ ^[0-9a-f]{32,64}$ ]] || die "can't make a random key"
fi
(
	umask 077
	printf 'TW_URL=%s\nTW_TOKEN=%s\nTW_MACHINE=%s\n' "$url" "$token" "$machine" >"$tmp/hook.env"
	[ -z "$guild" ] || printf 'TW_GUILD=1\nTW_SALT=%s\n' "$salt" >>"$tmp/hook.env"
)
mv "$tmp/hook.env" "$conf"
chmod 600 "$conf"

# 3. Claude Code's settings: add the hook once per event, keep everything else.
if [ -e "$settings" ]; then
	cp -p "$settings" "$settings.bak-aon-$(date +%Y%m%d-%H%M%S)"
	cp "$settings" "$tmp/settings.json"
else
	echo '{}' >"$tmp/settings.json"
fi
events='["Stop", "UserPromptSubmit", "SessionEnd"]'
[ -z "$guild" ] || events='["Stop", "UserPromptSubmit", "SessionEnd", "PostToolUse", "PostToolUseFailure"]'
# Without --guild the tool events aren't needed: a hook left there from a guild install goes.
jq --arg cmd "~/.claude/hooks/tw-hook.sh" --argjson events "$events" '
	.hooks = (.hooks // {})
	| reduce (["PostToolUse", "PostToolUseFailure"] - $events)[] as $e (.;
		if .hooks[$e] == null then . else
		.hooks[$e] |= (map(.hooks |= map(select(((.command | type) == "string" and (.command | test("tw-hook\\.(sh|ps1)"))) | not)))
			| map(select((.hooks | length) > 0)))
		| if .hooks[$e] == [] then del(.hooks[$e]) else . end end)
	| reduce $events[] as $e (.;
		if [.hooks[$e][]?.hooks[]?.command | strings | select(test("tw-hook\\.(sh|ps1)"))] | length > 0 then .
		else .hooks[$e] = (.hooks[$e] // []) + [{hooks: [{type: "command", command: $cmd, async: true, timeout: 5}]}] end)
' "$tmp/settings.json" >"$tmp/settings.new"
# Write through the file (not mv): a settings.json that is a link into dotfiles stays a link.
cat "$tmp/settings.new" >"$settings"
echo "Hook installed: $hook (machine $machine)"
[ -z "$guild" ] || echo "Guild mode on: each action's kind goes out as it happens (see docs/design/work-report.md)"
echo "Your hero: $url (sign in with GitHub)"

# 4. The history question. Only this computer's own sessions are read (a project folder
# named after a local path, "-home-..." or "-Users-..."); the newest three transcripts give
# the last three turns.
answer="${TW_HISTORY:-}"
if [ -z "$answer" ]; then
	if { exec 3</dev/tty; } 2>/dev/null; then
		printf '\nSend your last few turns so your hero starts with places already scouted? Counts only, as the hook sends them. [y/N] ' >/dev/tty
		read -r -t 120 answer <&3 || answer=
		exec 3<&-
	else
		answer=no
	fi
fi
case "$answer" in
[yY] | [yY][eE][sS])
	: >"$tmp/history"
	# shellcheck disable=SC2012 # names come from Claude Code: ids, no newlines
	# (ls stops early once head has three: never fatal here.)
	{ ls -t "$claude"/projects/-*/*.jsonl 2>/dev/null || true; } | head -n 3 | while IFS= read -r f; do
		bash "$hook" --report "$f" 3 >>"$tmp/history" || true
	done || true
	jq -cs 'sort_by(.end) | .[-3:][]' "$tmp/history" >"$tmp/last3" 2>/dev/null || : >"$tmp/last3"
	if [ -s "$tmp/last3" ]; then
		echo "Sending these $(wc -l <"$tmp/last3" | tr -d ' ') reports:"
		sent=0
		while IFS= read -r report; do
			echo "  $report"
			st=$(curl -sS --max-time 20 -o /dev/null -w '%{http_code}' -X POST \
				-H @<(printf 'Authorization: Bearer %s\n' "$token") -H 'Content-Type: application/json' \
				--data-binary "$report" "$url/api/reports") || st=000
			[ "$st" != 200 ] || sent=$((sent + 1))
		done <"$tmp/last3"
		echo "Sent $sent (turns older than 30 days are refused, and that's fine)."
	else
		echo "No past turns found on this computer: your hero starts at the first place on the map."
	fi
	;;
*) echo "No history sent: your hero scouts its first place when your agent finishes a turn." ;;
esac

echo
echo "Send Claude Code a prompt: when it finishes, your hero scouts a new place on the map."
