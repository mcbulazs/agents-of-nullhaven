# The work report (schema v1)

What the hook sends to the Agents of Nullhaven server: **one small report per finished agent
turn**, counts and kinds only, and, only for guild players, each action's kind (below). This page is meant for players and their security teams. The
hook scripts (`hooks/tw-hook.sh`, `hooks/tw-hook.ps1`) are short and readable; check them
against this page.

## When it is sent

Claude Code runs the hook, silently and in the background, at three moments:

- **Stop** (the agent finished a turn): the report for that turn.
- **UserPromptSubmit** and **SessionEnd**: the report for the last finished turn again, so a
  turn the user interrupted (no Stop) still counts. Claude Code writes its transcript a little
  late, so the hook waits a moment before reading it, and of several copies of a turn the
  server keeps the one with the latest end.

The hook builds the report from the session's transcript, the file Claude Code itself keeps on
your disk (`~/.claude/projects/…/<session>.jsonl`). It reads only the records of that one turn
(and of the subagents the turn started). A turn in which the agent never answered sends
nothing.

## The fields

```json
{
  "v": 1,
  "agent": "claude-code",
  "machine": "laptop",
  "session": "a50df38e-1111-2222-3333-444455556666",
  "turn": "d4404f2f-9b30-4558-b6e2-71f66655b239",
  "start": "2026-12-19T17:10:16.026Z",
  "end": "2026-12-19T17:14:10.797Z",
  "calls": {"read": 4, "search": 1, "web": 0, "edit": 2, "shell_look": 6, "shell_do": 3, "agent": 1, "other": 2},
  "failed": 1,
  "subagents": 1,
  "tokens": {"in": 210000, "out": 5200, "thinking": 900},
  "interrupted": false
}
```

| Field | What it is |
|---|---|
| `v` | schema version (1) |
| `agent` | which coding agent (`claude-code`) |
| `machine` | the name you gave this connection in the hook config |
| `session` | Claude Code's random session id |
| `turn` | Claude Code's random id for the turn (used only to ignore repeats) |
| `start`, `end` | the turn's first and last record times |
| `calls` | tool calls by group, the turn's subagents included (below) |
| `failed` | how many tool calls returned an error |
| `subagents` | how many subagents the turn started |
| `tokens` | input (cache included), output and thinking tokens, the subagents included; left out when the transcript doesn't have them. `thinking` is part of `out`. |
| `interrupted` | the user stopped the turn |

**Groups:** `read` (Read), `search` (Grep, Glob), `web` (WebFetch, WebSearch), `edit` (Edit,
Write, NotebookEdit), `shell_look` and `shell_do` (Bash, PowerShell), `agent` (Agent),
`other` (everything else, MCP tools included). The tool names themselves are not sent.

**Shell, look or do:** the hook looks at the first word of each part of a shell command, on
your machine. Commands that only read (`cat`, `grep`, `ls`, `find`, `git log`, `git status`,
`sed` without `-i`, …, and none of the parts writing to a file with `>`) count as
`shell_look`; anything else counts as `shell_do`. Only the two counts are sent, never the
command.

## Guild mode (opt-in)

Players who join the guild (the installer's `--guild` switch, `-Guild` on Windows) send one more
thing: **each action as it happens**, so the guild's adventurers can act it out live. It is off
unless you install with the switch; a hook installed without it never sends these.

```json
{"k": "look", "ok": true, "s": "3f9c2a81d07b44e6a5c19f0e2b7d8a64"}
```

| Field | What it is |
|---|---|
| `k` | the action's kind: `prompt` (you sent a prompt), `look` (Read, Grep, Glob, WebFetch, WebSearch, or a shell command that only reads, judged as above), `strike` (Edit, Write, NotebookEdit, or any other shell command), `ally` (Agent), `other` (any other tool, MCP tools included), `end` (the agent finished its turn) |
| `ok` | whether the tool call worked (`false` when it returned an error; a call you interrupted sends nothing) |
| `s` | the session, hashed on your machine with a random key that never leaves it (`TW_SALT` in the hook's config): the server can tell your sessions apart, and can't turn the hash back into a report's `session`. It could still pair them by when they arrive (at a prompt and at a turn's end both come from the same hook call, a second or two apart). |

It is sent at Claude Code's `UserPromptSubmit`, `PostToolUse`, `PostToolUseFailure` and `Stop`
events, which the installer adds to `settings.json` only with the switch. The server learns when
each action happened by when it arrives. Everything under "Never sent" holds here too: the tool's
name, input and output stay on your machine. `--dry-run` prints the action the hook would send
for a hook input.

The server keeps no list of these: it plays each one into your guild's current fight. What it
keeps: the fight (its last few hundred beats, without times); for each hashed session a name, a
count of pushes, and when it was first and last seen (the gap before an action is played as
thinking, and sessions gone a month are forgotten); when each of the last 20 places was decided;
and daily totals (places, pushes, falls, actions) for 60 days.

## Never sent

Prompts, answers, thinking text, file names, paths, folder or project names, commands, tool
input or output, error messages, tool names, git data, your user name. The report has no field
that could carry them: the server rejects any report with an unknown field or a value that
isn't a count, a time or an id. The server keeps its own copy, rebuilt from the checked
values only.

## Try it

`tw-hook.sh --report <transcript>` prints the report for a session's last turn and
`tw-hook.sh --dump 7` prints the reports of every turn of the last 7 days, without sending
anything. (`tw-hook.ps1` has the same switches: `-Report`, `-Dump`.) `--dry-run` reads the hook
input from stdin like Claude Code would and prints what it would send.

## Kept for

About 30 days (the game compares each turn with your own last ~14 days), then deleted. Cards,
heroes and the game state stay. Nobody but you ever sees your reports: not guildmates, and the
server's admin tools show no per-person work stats.
