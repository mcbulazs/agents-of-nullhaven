#!/usr/bin/env bash
# Agents of Nullhaven hook for Claude Code (Linux/macOS). Needs bash, jq and curl.
#
# Sends one work report per finished agent turn: counts and kinds only (schema:
# docs/design/work-report.md). Never prompts, answers, paths, commands, tool names or output.
# The report is built from the session's transcript, the file Claude Code keeps on this disk.
# Guild mode (TW_GUILD=1, set by the installer's --guild): each action's kind, whether it worked
# and the session hashed with TW_SALT also go out, as they happen (work-report.md, "Guild mode").
#
# Config: ~/.config/tokenworks/hook.env (or $TW_CONFIG), lines of KEY=VALUE:
#   TW_URL=http://192.168.0.20:8088
#   TW_TOKEN=tw_...
#   TW_MACHINE=laptop
#   TW_GUILD=1                      guild mode (only with --guild)
#   TW_SALT=<32+ hex>               the key the session is hashed with; never sent
#
# Usage:
#   tw-hook.sh                      hook mode: Claude Code's hook JSON on stdin; silent, sends
#                                   in the background and exits 0 at once
#   tw-hook.sh --dry-run            same input, prints what it would send instead
#   tw-hook.sh --report FILE [N]    prints the reports of a transcript's last N turns (1)
#   tw-hook.sh --dump [DAYS]        prints a report for every turn of the last DAYS days (7)
#                                   of every local transcript; sends nothing

command -v jq >/dev/null || exit 0

# Parse the config without executing it.
TW_URL= TW_TOKEN= TW_MACHINE= TW_GUILD= TW_SALT=
conf="${TW_CONFIG:-$HOME/.config/tokenworks/hook.env}"
if [ -r "$conf" ]; then
	while IFS='=' read -r key value; do
		value="${value%$'\r'}"
		case "$key" in
		TW_URL) TW_URL="$value" ;;
		TW_TOKEN) TW_TOKEN="$value" ;;
		TW_MACHINE) TW_MACHINE="$value" ;;
		TW_GUILD) TW_GUILD="$value" ;;
		TW_SALT) TW_SALT="$value" ;;
		esac
	done <"$conf"
fi

# DEFS: what both the report and the guild event need: a tool's group, and whether a shell
# command only looks.
DEFS='
def group:
	if . == "Read" or . == "NotebookRead" then "read"
	elif . == "Grep" or . == "Glob" or . == "LS" then "search"
	elif . == "WebFetch" or . == "WebSearch" then "web"
	elif . == "Edit" or . == "Write" or . == "MultiEdit" or . == "NotebookEdit" then "edit"
	elif . == "Bash" or . == "PowerShell" then "shell"
	elif . == "Agent" or . == "Task" then "agent"
	else "other" end;
# A shell command only looks if every part of it starts with a reading command and none
# writes to a file. Runs here; the command is never sent.
def looks:
	gsub("\u0027[^\u0027]*\u0027"; "\u0027\u0027") | gsub("\"([^\"\\\\]|\\\\.)*\""; "\"\"")
	| [splits("&&|\\|\\||;|\\||\n") | gsub("^\\s+|\\s+$"; "")
		| gsub("^((do|then|else|time|sudo|nice|env|timeout\\s+\\S+|[A-Za-z_][A-Za-z0-9_]*=\\S*)\\s+)+"; "")
		| select(. != "") | select(test("^([A-Za-z_][A-Za-z0-9_]*=\\S*|(cd|for|while|if|done|fi|esac|set|export|true|[{}])(\\s.*)?)$") | not)]
	| all(.[];
		(test(">>?\\s*[^&\\s]") and (test(">>?\\s*/dev/null") | not) | not)
		and ([splits("\\s+")] | map(select(. != "")) as $w | ($w[0] // "") as $c
			| ($c | test("^(cat|head|tail|less|more|grep|egrep|rg|find|fd|ls|tree|wc|jq|yq|awk|diff|file|stat|du|df|ps|pwd|which|type|echo|printf|sort|uniq|cut|tr|column|nl|date|sleep|basename|dirname|realpath|test|md5sum|sha256sum|xxd|od|Get-Content|Get-ChildItem|Select-String|Test-Path|gc|gci|dir|type)$"))
			or ($c == "sed" and ($w | index(["-i"]) | not) and ($w | map(select(startswith("-i"))) | length == 0))
			or ($c == "git" and (($w[1] // "") | test("^(log|status|diff|show|blame|branch|remote|rev-parse|ls-files|grep)$")))));
'

# BUILD turns transcript records ($recs) into reports, one per turn (promptId), in order.
# $subs holds the records of the session's subagents, each tagged with _tu, the id of the
# Agent call that started it. Every value in a report is a count, a time or a checked id.
# A record of an unexpected shape never stops the others: each turn is built on its own, and
# odd token values leave that turn's tokens out.
BUILD="$DEFS"'
def ok($re): select(type == "string" and test($re));
def tidy: map(objects | .message |= (objects // {}));
def int: . == null or (type == "number" and . == floor and . >= 0);
def uses: [.[] | select(.type == "assistant") | .message.content | arrays | .[]
	| select(type == "object" and .type == "tool_use")];
def count_calls:
	reduce (uses[] | (.name | strings | group) as $g
		| if $g == "shell" then (if ((.input | objects | .command) // "" | if type == "string" then looks else true end)
			then "shell_look" else "shell_do" end) else $g end) as $k
	({read: 0, search: 0, web: 0, edit: 0, shell_look: 0, shell_do: 0, agent: 0, other: 0}; .[$k] += 1);
def count_failed: [.[] | select(.type == "user") | .message.content | arrays | .[]
	| select(type == "object" and .type == "tool_result" and .is_error == true)] | length;
def tokens:
	[.[] | select(.type == "assistant" and (.message.usage | type) == "object")]
	| unique_by((.message.id | strings) // (.uuid | strings) // "") | map(.message.usage)
	| if length == 0 then null
	  elif all(.[]; (.output_tokens_details == null or (.output_tokens_details | type) == "object")
		and ([.input_tokens, .cache_creation_input_tokens, .cache_read_input_tokens, .output_tokens,
			(.output_tokens_details | objects | .thinking_tokens)] | all(.[]; int)))
	  then {in: (map((.input_tokens // 0) + (.cache_creation_input_tokens // 0) + (.cache_read_input_tokens // 0)) | add),
		out: (map(.output_tokens // 0) | add),
		thinking: (map((.output_tokens_details | objects | .thinking_tokens) // 0) | add)}
	  else null end;
def text: if (.message.content | type) == "string" then .message.content
	else [.message.content | arrays | .[] | select(type == "object" and .type == "text") | .text | strings] | join("") end;

($subs | tidy | map(select(._tu | type == "string")) | group_by(._tu) | map({key: .[0]._tu, value: .}) | from_entries) as $byAgent
# Only user records carry the turn id (promptId); every record after one belongs to its turn
# until a record with another id starts the next turn.
| [foreach ($recs | tidy | .[] | select(.isSidechain != true)) as $r (null;
	if ($r.promptId | type) == "string" then $r.promptId else . end;
	if . then $r + {_p: .} else empty end)] as $all
| ($all | group_by(._p) | map({key: .[0]._p, value: .}) | from_entries) as $byTurn
| ($all | reduce .[]._p as $p ({o: [], s: {}}; if .s[$p] then . else .o += [$p] | .s[$p] = true end) | .o)[]
| . as $turn | $byTurn[$turn] as $t
| try (
select(any($t[]; .type == "assistant"))
| [$t | uses[] | select(.name == "Agent" or .name == "Task") | .id | strings | $byAgent[.] // empty] as $runs
| ($t + ($runs | add // [])) as $rs
| ($rs | tokens) as $tok
| {v: 1, agent: "claude-code", machine: $machine,
	session: ($session | ok("^[A-Za-z0-9-]{1,64}$")),
	turn: ($turn | ok("^[A-Za-z0-9-]{1,64}$")),
	start: ([$t[] | select(.type == "user" or .type == "assistant") | .timestamp | strings] | min | ok("^\\d{4}-\\d\\d-\\d\\dT\\d\\d:\\d\\d:\\d\\d(\\.\\d+)?Z$")),
	end: ([$rs[] | select(.type == "user" or .type == "assistant") | .timestamp | strings] | max | ok("^\\d{4}-\\d\\d-\\d\\dT\\d\\d:\\d\\d:\\d\\d(\\.\\d+)?Z$")),
	calls: ($rs | count_calls), failed: ($rs | count_failed), subagents: ($runs | length)}
	+ (if $tok then {tokens: $tok} else {} end)
	+ {interrupted: any($t[]; .type == "user" and (text | startswith("[Request interrupted")))}
| select($since == "" or .start >= $since)
) catch empty
'

# GUILD turns a hook input into one guild action, "KIND OK", or nothing. Only the tool's group
# and whether it failed are read (and a shell command, here, to tell a look from a strike).
GUILD="$DEFS"'
(.tool_name | if type == "string" then group else "other" end) as $g
| (if $g == "read" or $g == "search" or $g == "web" then "look"
	elif $g == "edit" then "strike"
	elif $g == "shell" then (if ((.tool_input | objects | .command) // "" | if type == "string" then looks else true end)
		then "look" else "strike" end)
	elif $g == "agent" then "ally"
	else "other" end) as $k
| if .hook_event_name == "UserPromptSubmit" then "prompt true"
	elif .hook_event_name == "Stop" then "end true"
	elif .hook_event_name == "PostToolUse" then "\($k) true"
	elif .hook_event_name == "PostToolUseFailure" and .is_interrupt != true then "\($k) false"
	else empty end
'

# action INPUT: the guild action for a hook input as JSON, or nothing (guild mode off, no key,
# or an event that isn't an action). The session id is hashed here and never sent.
action() {
	[ "$TW_GUILD" = 1 ] && [[ "$TW_SALT" =~ ^[0-9a-f]{32,64}$ ]] || return 0
	local k ok s
	read -r k ok < <(jq -r "$GUILD" <<<"$1" 2>/dev/null)
	[ -n "$k" ] || return 0
	if command -v sha256sum >/dev/null; then
		s=$(printf '%s:%s' "$TW_SALT" "$2" | sha256sum)
	else
		s=$(printf '%s:%s' "$TW_SALT" "$2" | shasum -a 256)
	fi
	s="${s:0:32}"
	[[ "$s" =~ ^[0-9a-f]{32}$ ]] || return 0
	printf '{"k":"%s","ok":%s,"s":"%s"}\n' "$k" "$ok" "$s"
}

# reports TRANSCRIPT SESSION SINCE [all]: prints reports, one JSON per line. Without "all"
# only the last two turns are read (the hook's case: the one that just ended, and the one
# before it in case it was interrupted): the file from the line where the second-last turn
# id first shows up.
reports() {
	local file="$1" session="$2" since="$3" scope="$4" tmp
	[ -r "$file" ] || return 0
	tmp=$(mktemp -d) || return 0
	if [ "$scope" = all ]; then
		jq -cR 'fromjson? | objects' -- "$file" >"$tmp/recs" 2>/dev/null
	else
		local line
		line=$(grep -n -o '"promptId": *"[A-Za-z0-9-]*"' -- "$file" |
			awk '{ n = $0; sub(/:.*/, "", n); k = $0; sub(/^[0-9]+:/, "", k) } !s[k]++ { print n }' |
			tail -n 2 | head -n 1)
		[ -n "$line" ] || { rm -rf "$tmp"; return 0; }
		tail -n +"$line" -- "$file" | jq -cR 'fromjson? | objects' >"$tmp/recs" 2>/dev/null
	fi
	: >"$tmp/subs"
	local dir="${file%.jsonl}/subagents" meta tu
	if [ -d "$dir" ]; then
		for meta in "$dir"/*.meta.json; do
			[ -r "$meta" ] || continue
			tu=$(jq -r '.toolUseId // empty | select(test("^[A-Za-z0-9_-]{1,64}$"))' "$meta" 2>/dev/null)
			[ -n "$tu" ] || continue
			[ "$scope" = all ] || grep -qF -- "\"$tu\"" "$tmp/recs" || continue
			jq -cR --arg tu "$tu" 'fromjson? | objects | . + {_tu: $tu}' -- "${meta%.meta.json}.jsonl" >>"$tmp/subs" 2>/dev/null
		done
	fi
	jq -c -n --slurpfile recs "$tmp/recs" --slurpfile subs "$tmp/subs" \
		--arg machine "${TW_MACHINE:-local}" --arg session "$session" --arg since "$since" \
		"$BUILD" 2>/dev/null
	rm -rf "$tmp"
}

session_of() { basename -- "$1" .jsonl; }

case "$1" in
--report)
	n="${3:-1}"
	case "$n" in '' | *[!0-9]*) echo "usage: tw-hook.sh --report FILE [TURNS]" >&2; exit 2 ;; esac
	reports "$2" "$(session_of "$2")" "" all | tail -n "$n"
	exit 0
	;;
--dump)
	days="${2:-7}"
	case "$days" in '' | *[!0-9]*) echo "usage: tw-hook.sh --dump [DAYS]" >&2; exit 2 ;; esac
	since=$(jq -nr --argjson d "$days" 'now - $d * 86400 | floor | todate')
	# Only this machine's own sessions: the folder of a Linux or macOS session is named after
	# its absolute path ("-home-..."). The Claude desktop app keeps copies of sessions it
	# follows on other machines, under their machine's names ("C--Users-..."): skipped.
	find "$HOME/.claude/projects" -mindepth 2 -maxdepth 2 -path "$HOME/.claude/projects/-*" -name '*.jsonl' -mtime -"$((days + 1))" 2>/dev/null |
		while IFS= read -r f; do reports "$f" "$(session_of "$f")" "$since" all; done
	exit 0
	;;
--dry-run | "") ;;
*)
	echo "usage: tw-hook.sh [--dry-run | --report FILE | --dump [DAYS]]" >&2
	exit 2
	;;
esac

# Hook mode: a report for the last turns at Stop, UserPromptSubmit and SessionEnd; in guild
# mode also the action, at UserPromptSubmit, PostToolUse, PostToolUseFailure and Stop.
input=$(cat)
read -r event session file < <(jq -r '[.hook_event_name, .session_id, .transcript_path]
	| map(strings) | select(length == 3) | @tsv' <<<"$input" 2>/dev/null)
case "$event" in Stop | UserPromptSubmit | SessionEnd | PostToolUse | PostToolUseFailure) ;; *) exit 0 ;; esac
[[ "$session" =~ ^[A-Za-z0-9-]{1,64}$ ]] && [[ "$file" == *.jsonl ]] || exit 0
act=$(action "$input" "$session")
report=yes
case "$event" in PostToolUse | PostToolUseFailure) report= ;; esac

if [ "$1" = --dry-run ]; then
	[ -z "$act" ] || printf '%s\n' "$act"
	[ -z "$report" ] || reports "$file" "$session" ""
	exit 0
fi

[ -n "$TW_URL" ] && [ -n "$TW_TOKEN" ] && [ -n "$TW_MACHINE" ] || exit 0
command -v curl >/dev/null || exit 0

# send PATH BODY: one POST; the token goes in a header read from a file descriptor, so it never
# shows in `ps`.
send() {
	curl -s -o /dev/null --max-time 2 -X POST \
		-H @<(printf 'Authorization: Bearer %s\n' "$TW_TOKEN") \
		-H 'Content-Type: application/json' \
		--data-binary "$2" \
		"${TW_URL%/}$1"
}

# Everything runs in the background so Claude Code never waits. The action goes at once (the
# guild plays it live); the report waits a moment, since Claude Code writes the transcript a
# little after the hook fires.
(
	[ -z "$act" ] || send /api/guild/event "$act"
	[ -n "$report" ] || exit 0
	sleep 2
	reports "$file" "$session" "" | while IFS= read -r r; do send /api/reports "$r"; done
) </dev/null >/dev/null 2>&1 &
disown 2>/dev/null
exit 0
