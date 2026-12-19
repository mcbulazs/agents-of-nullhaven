"""Writes the golden-test transcript: one Claude Code session shaped like a real one
(records as Claude Code writes them, 2026-12), with SECRET-7f3a planted in every field
that must never be sent. Run it again only to change the fixture; then update the goldens:
docker compose run --rm test go test ./hooks/ -update
"""
import json, os

SECRET = "SECRET-7f3a"
SID = "a50df38e-1111-2222-3333-444455556666"
here = os.path.dirname(os.path.abspath(__file__))
base = os.path.join(here, "transcripts")
sub = os.path.join(base, SID, "subagents")
os.makedirs(sub, exist_ok=True)

def ts(m, s, ms=0): return f"2026-12-18T10:{m:02d}:{s:02d}.{ms:03d}Z"
n = 0
def uid():
    global n; n += 1; return f"00000000-0000-4000-8000-{n:012d}"
common = {"cwd": f"/home/u/{SECRET}/proj", "sessionId": SID, "gitBranch": SECRET, "version": "2.9.0", "userType": "external"}

def prompt(pid, t, text, origin="human", meta=False):
    r = {**common, "type": "user", "uuid": uid(), "timestamp": t, "promptId": pid, "isSidechain": False,
         "origin": {"kind": origin}, "message": {"role": "user", "content": text}}
    if meta: r["isMeta"] = True
    return r
def usage(i, cc, cr, o, th=None):
    u = {"input_tokens": i, "cache_creation_input_tokens": cc, "cache_read_input_tokens": cr, "output_tokens": o,
         "service_tier": "standard"}
    if th is not None: u["output_tokens_details"] = {"thinking_tokens": th}
    return u
def asst(mid, t, content, u=None, side=False):
    msg = {"id": mid, "role": "assistant", "model": "claude-opus-5-5", "content": content}
    if u is not None: msg["usage"] = u
    return {**common, "type": "assistant", "uuid": uid(), "timestamp": t, "isSidechain": side,
            "requestId": "req_" + SECRET, "message": msg}
def use(tid, name, inp): return {"type": "tool_use", "id": tid, "name": name, "input": inp}
def results(pid, t, *res, side=False):
    content = [{"type": "tool_result", "tool_use_id": tid, "content": f"output {SECRET}", **({"is_error": err} if err else {})}
               for tid, err in res]
    r = {**common, "type": "user", "uuid": uid(), "timestamp": t, "isSidechain": side,
         "message": {"role": "user", "content": content}, "toolUseResult": {"stdout": SECRET}}
    if pid: r["promptId"] = pid
    return r

recs = [
    {"type": "custom-title", "customTitle": SECRET, "sessionId": SID},
    {"type": "data-flow-records", "records": [SECRET], "timestamp": ts(0, 0)},
    # T1: a busy turn. One message split over two records with the same id and usage.
    prompt("p-turn-1", ts(0, 1), f"fix the bug, password {SECRET}"),
    asst("msg_1", ts(0, 5), [{"type": "thinking", "thinking": SECRET, "signature": "x"}], usage(10, 100, 1000, 50, 20)),
    asst("msg_1", ts(0, 5, 200), [use("tu_1", "Read", {"file_path": f"/etc/{SECRET}"})], usage(10, 100, 1000, 50, 20)),
    results("p-turn-1", ts(0, 6), ("tu_1", False)),
    asst("msg_2", ts(0, 10), [use("tu_2", "Grep", {"pattern": SECRET}),
                              use("tu_3", "Bash", {"command": f"grep -n '{SECRET}|x' src/*.go | head -5"})], usage(5, 0, 2000, 30)),
    results("p-turn-1", ts(0, 12), ("tu_2", False), ("tu_3", True)),
    asst("msg_3", ts(0, 20), [use("tu_4", "Bash", {"command": f"cd /src && go test ./... > /tmp/{SECRET}.log"}),
                              use("tu_5", "Edit", {"file_path": SECRET, "old_string": SECRET, "new_string": "x"}),
                              use("tu_6", "mcp__penpot__execute_code", {"code": SECRET}),
                              use("tu_7", "WebFetch", {"url": f"https://{SECRET}.example"})], usage(7, 50, 3000, 80, 0)),
    results("p-turn-1", ts(1, 30), ("tu_4", False), ("tu_5", False), ("tu_6", False), ("tu_7", False)),
    asst("msg_4", ts(2, 0), [{"type": "text", "text": f"Done. {SECRET}"}], usage(3, 0, 4000, 40, 5)),
    {"type": "system", "subtype": "stop_hook_summary", "timestamp": ts(4, 59), "content": SECRET},
    # T2: no tools at all, all thinking.
    prompt("p-turn-2", ts(5, 0), f"why is it {SECRET}?"),
    asst("msg_5", ts(5, 40), [{"type": "thinking", "thinking": SECRET}, {"type": "text", "text": SECRET}], usage(2, 10, 5000, 900, 700)),
    # T3: starts a subagent, then the user interrupts it.
    prompt("p-turn-3", ts(10, 0), f"review {SECRET}"),
    asst("msg_6", ts(10, 5), [use("tu_8", "Agent", {"prompt": SECRET, "description": SECRET}),
                              use("tu_9", "Bash", {"command": "for f in *.go; do wc -l $f; done"})], usage(4, 0, 6000, 60, 10)),
    results("p-turn-3", ts(10, 50), ("tu_8", False), ("tu_9", False)),
    prompt("p-turn-3", ts(11, 0), "[Request interrupted by user]", origin="none"),
    # T4: started by a background task's notification; this format has no usage at all.
    prompt("p-turn-4", ts(20, 0), f"<task-notification>{SECRET}</task-notification>", origin="task-notification"),
    asst("msg_7", ts(20, 3), [use("tu_10", "Bash", {"command": f"S=/tmp/{SECRET}; timeout 5 cat $S/log"})]),
    results("p-turn-4", ts(20, 4), ("tu_10", False)),
    asst("msg_8", ts(20, 9), [{"type": "text", "text": SECRET}]),
    # T6: odd shapes. A string token count (tokens left out, the turn and later turns kept),
    # a string tool input (counts as a shell look), a lower-case tool name (other), a string
    # "true" is_error (not a failure), a record whose message is a string, a string isSidechain.
    prompt("p-turn-6", ts(22, 0), f"odd {SECRET}"),
    asst("msg_9", ts(22, 1), [use("tu_11", "Bash", "oops " + SECRET), use("tu_12", "read", {})], usage("5", 0, 0, 1)),
    {**results("p-turn-6", ts(22, 2), ("tu_11", "true"), ("tu_12", False)), "isSidechain": "true"},
    {**common, "type": "user", "uuid": uid(), "timestamp": ts(22, 3), "promptId": "p-turn-6", "message": SECRET},
    # T7: a float token count: tokens left out.
    prompt("p-turn-7", ts(24, 0), f"float {SECRET}"),
    asst("msg_10", ts(24, 1), [{"type": "text", "text": SECRET}], usage(1, 0, 0, 2.5)),
    # T8: output_tokens_details is not an object (tokens left out); a background subagent that
    # outlives the turn (end includes its records) and was split over two transcripts.
    prompt("p-turn-8", ts(26, 0), f"bg {SECRET}"),
    asst("msg_11", ts(26, 1), [use("tu_bg", "Agent", {"prompt": SECRET})], {**usage(1, 0, 0, 3), "output_tokens_details": SECRET}),
    results("p-turn-8", ts(26, 2), ("tu_bg", False)),
    asst("msg_12", ts(26, 3), [{"type": "text", "text": SECRET}], usage(1, 0, 0, 1)),
    # T5: a prompt the agent never answered: no report.
    prompt("p-turn-5", ts(30, 0), f"and {SECRET}"),
]
with open(os.path.join(base, SID + ".jsonl"), "w") as f:
    for r in recs: f.write(json.dumps(r, separators=(",", ":")) + "\n")
    f.write('{"type":"assistant","message":{"content":"half a line ' + SECRET)  # cut off mid-write

def side(agent, recs):
    return [{**r, "agentId": agent, "isSidechain": True} for r in recs]
linked = side("a111", [
    {**common, "type": "user", "uuid": uid(), "timestamp": ts(10, 6), "isSidechain": True, "message": {"role": "user", "content": SECRET}},
    asst("msg_s1", ts(10, 8), [use("tu_s1", "Read", {"file_path": SECRET}), use("tu_s2", "Bash", {"command": f"rm -rf /{SECRET}"})], usage(1, 20, 300, 25, 4), side=True),
    results(None, ts(10, 9), ("tu_s1", False), ("tu_s2", True), side=True),
    asst("msg_s2", ts(10, 40), [{"type": "text", "text": SECRET}], usage(1, 0, 400, 15), side=True),
])
other = side("a222", [asst("msg_s3", ts(40, 0), [use("tu_s3", "Edit", {})], usage(1, 1, 1, 1), side=True)])
bg1 = side("a333", [asst("msg_s4", ts(26, 5), [use("tu_s4", "Grep", {"pattern": SECRET})], usage(1, 0, 0, 1), side=True)])
bg2 = side("a444", [asst("msg_s5", ts(45, 0), [use("tu_s5", "WebSearch", {"query": SECRET})], usage(1, 0, 0, 1), side=True)])
for name, rs, tu in [("agent-a111", linked, "tu_8"), ("agent-a222", other, "tu_elsewhere"),
                     ("agent-a333", bg1, "tu_bg"), ("agent-a444", bg2, "tu_bg")]:
    with open(os.path.join(sub, name + ".jsonl"), "w") as f:
        for r in rs: f.write(json.dumps(r, separators=(",", ":")) + "\n")
    with open(os.path.join(sub, name + ".meta.json"), "w") as f:
        json.dump({"agentType": "general-purpose", "description": SECRET, "toolUseId": tu}, f)
