# What the hook sends

What the hook sends to the Agents of Nullhaven server: **each action of your Claude Code
sessions as it happens**, so your guild's adventurers can act it out live. Kinds only. This page
is meant for players and their security teams. The hook scripts (`hooks/tw-hook.sh`,
`hooks/tw-hook.ps1`) are short and readable; check them against this page.

(Until 2026-12-22 the hook sent one work report per finished turn, with counts of tool calls and
tokens, for the hero game. The hero game is gone and the hook sends no reports any more; the
server deleted the ones it had.)

## When it is sent

Claude Code runs the hook, silently and in the background, at four moments: `UserPromptSubmit`
(you sent a prompt), `PostToolUse` and `PostToolUseFailure` (a tool call finished, or failed),
and `Stop` (the agent finished its turn). Each sends one small message at once.

## The fields

```json
{"k": "look", "ok": true, "s": "3f9c2a81d07b44e6a5c19f0e2b7d8a64"}
```

| Field | What it is |
|---|---|
| `k` | the action's kind: `prompt` (you sent a prompt), `look` (Read, Grep, Glob, WebFetch, WebSearch, or a shell command that only reads, below), `strike` (Edit, Write, NotebookEdit, or any other shell command), `ally` (Agent), `other` (any other tool, MCP tools included), `end` (the agent finished its turn) |
| `ok` | whether the tool call worked (`false` when it returned an error; a call you interrupted sends nothing) |
| `s` | the session, hashed on your machine with a random key that never leaves it (`TW_SALT` in the hook's config, made by the installer): the server can tell your sessions apart, and can't turn the hash back into Claude Code's session id |

The machine's token goes in a header, so the server knows whose guild it is. It learns when each
action happened by when it arrives.

**Shell, look or strike:** the hook looks at the first word of each part of a shell command, on
your machine. Commands that only read (`cat`, `grep`, `ls`, `find`, `git log`, `git status`,
`sed` without `-i`, …, and none of the parts writing to a file with `>`) count as `look`;
anything else counts as `strike`. Only the kind is sent, never the command.

## Never sent

Prompts, answers, thinking text, file names, paths, folder or project names, commands, tool
input or output, error messages, tool names, git data, your user name, Claude Code's session id.
The message has no field that could carry them: the server rejects any message with an unknown
field, a kind it doesn't know, or an `s` that isn't a hash.

## Try it

`--dry-run` reads a hook input from stdin like Claude Code would and prints the action it would
send. Nothing goes out unless the config has `TW_GUILD=1` and the key (the installer writes both).

`tw-hook.sh --report <transcript>` and `tw-hook.sh --dump 7` (`-Report`, `-Dump` in
`tw-hook.ps1`) print work reports of past turns (tool calls by group, failures, tokens), built
from the transcripts on your disk: a local tool for looking at your own days. They are never sent.

## Kept

The server keeps no list of the actions: it plays each one into your guild's current fight. What
it keeps: your guild (houses, map, the open place's last few hundred beats, without times); for
each hashed session a name, a count of pushes, when it was first and last seen, and while its turn
is open how many reads, edits or runs and other actions it has had and whether one failed (the gap
before an action is played as thinking, and sessions gone a month are forgotten); how far each of your
buildings has grown, a running total of what your turns were (reading, working, without tools,
getting going again after a failure), without times; when each of
the last 20 places was decided; and daily totals (places, pushes, falls, actions) for 60 days. For each of your computers it keeps
the day it was last heard from (the day only), shown on your account page.
Nobody but you sees it: there is no page, list or command that shows anyone how much or when
you work.
