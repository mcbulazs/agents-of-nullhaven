#!/usr/bin/env bash
# Agents of Nullhaven installer for Claude Code (Linux/macOS). Needs bash, jq and curl.
#
#   curl -fsSL __TW_URL__/install.sh | bash -s -- YOUR-INSTALL-CODE
#
# Get the command from your account page: sign in with GitHub, then "Add a computer".
#
# What it does, and nothing else:
#   1. trades the one-time install code for this computer's token (the game server makes it)
#   2. puts the hook in ~/.claude/hooks/tw-hook.sh and its settings in
#      ~/.config/agents-of-nullhaven/hook.env (readable by you only), with a random key that hashes your
#      session ids on this computer (it never leaves it)
#   3. adds the hook to ~/.claude/settings.json for four events (UserPromptSubmit, PostToolUse,
#      PostToolUseFailure, Stop), async, so Claude Code never waits for it; a backup of the old
#      file is kept, and an old hook entry for SessionEnd is taken out
#   4. takes out the settings an older install left in ~/.config/tokenworks (its key is kept)
#
# The hook sends each action's kind, whether it worked and the hashed session
# (docs/design/work-report.md): never prompts, answers, paths, commands, tool names or output.
# See what it would send: echo '<hook JSON>' | ~/.claude/hooks/tw-hook.sh --dry-run
# To remove it: delete the tw-hook.sh entries from ~/.claude/settings.json.
# (--guild, from older instructions, is accepted and changes nothing.)
#
# TW_URL overrides the server.
set -euo pipefail

url="${TW_URL:-__TW_URL__}"
url="${url%/}"
code=
for a in "$@"; do
	case "$a" in
	--guild) ;;
	*) code="$a" ;;
	esac
done

die() {
	printf 'install: %s\n' "$*" >&2
	exit 1
}

[ -n "$code" ] || die "usage: curl -fsSL $url/install.sh | bash -s -- YOUR-INSTALL-CODE (get it from your account page: Add a computer)"
case "$code" in
aon_*) die "That's an invite code: open your invite link in a browser, sign in with GitHub, then use Add a computer on your account page." ;;
esac
[[ "$code" =~ ^aoc_[a-z0-9]{1,100}$ ]] || die "that doesn't look like an install code (get one from your account page: Add a computer)"
for c in jq curl; do
	command -v "$c" >/dev/null || die "needs $c: install it, then run this again"
done

claude="$HOME/.claude"
hook="$claude/hooks/tw-hook.sh"
confdir="$HOME/.config/agents-of-nullhaven"
conf="$confdir/hook.env"
olddir="$HOME/.config/tokenworks" # where the settings were before the game had its name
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
# The key the session is hashed with stays the same across installs (the same sessions keep
# their adventurers); a new one is made the first time.
salt=
for f in "$conf" "$olddir/hook.env"; do
	[ -n "$salt" ] || [ ! -r "$f" ] || salt=$(sed -n 's/^TW_SALT=\([0-9a-f]\{32,64\}\)$/\1/p' "$f" | head -n 1)
done
[ -n "$salt" ] || salt=$(od -An -tx1 -N16 /dev/urandom | tr -d ' \n')
[[ "$salt" =~ ^[0-9a-f]{32,64}$ ]] || die "can't make a random key"
(
	umask 077
	printf 'TW_URL=%s\nTW_TOKEN=%s\nTW_MACHINE=%s\n' "$url" "$token" "$machine" >"$tmp/hook.env"
	printf 'TW_GUILD=1\nTW_SALT=%s\n' "$salt" >>"$tmp/hook.env"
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
events='["Stop", "UserPromptSubmit", "PostToolUse", "PostToolUseFailure"]'
# SessionEnd was the old work reports' event: a hook left there goes.
jq --arg cmd "~/.claude/hooks/tw-hook.sh" --argjson events "$events" '
	.hooks = (.hooks // {})
	| reduce (["SessionEnd"] - $events)[] as $e (.;
		if .hooks[$e] == null then . else
		.hooks[$e] |= (map(.hooks = ((.hooks // []) | map(select(((.command | type) == "string" and (.command | test("tw-hook\\.(sh|ps1)"))) | not))))
			| map(select((.hooks | length) > 0)))
		| if .hooks[$e] == [] then del(.hooks[$e]) else . end end)
	| reduce $events[] as $e (.;
		if [.hooks[$e][]?.hooks[]?.command | strings | select(test("tw-hook\\.(sh|ps1)"))] | length > 0 then .
		else .hooks[$e] = (.hooks[$e] // []) + [{hooks: [{type: "command", command: $cmd, async: true, timeout: 5}]}] end)
' "$tmp/settings.json" >"$tmp/settings.new"
# Write through the file (not mv): a settings.json that is a link into dotfiles stays a link.
cat "$tmp/settings.new" >"$settings"
# The old settings are carried over: they go (the folder too, if nothing else is in it).
rm -f "$olddir/hook.env"
rmdir "$olddir" 2>/dev/null || true
echo "Hook installed: $hook (machine $machine)"
echo "Your guild: $url (sign in with GitHub)"

echo
echo "Send Claude Code a prompt: your guild's adventurers set out, live on your guild page."
