import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { ServerMsg } from "./proto";
import { defaultUrl, FactorySocket, type WSLike } from "./socket";

class FakeWS implements WSLike {
  static all: FakeWS[] = [];
  onopen: WSLike["onopen"] = null;
  onmessage: WSLike["onmessage"] = null;
  onclose: WSLike["onclose"] = null;
  onerror: WSLike["onerror"] = null;
  sent: { type: string; req: number }[] = [];
  closed = false;
  constructor(public url: string) {
    FakeWS.all.push(this);
  }
  send(d: string) {
    this.sent.push(JSON.parse(d));
  }
  close() {
    this.closed = true;
  }
  recv(m: unknown) {
    this.onmessage?.({ data: JSON.stringify(m) });
  }
  drop() {
    this.onclose?.({});
  }
}

const hello = { type: "hello" } as ServerMsg;

function make() {
  const msgs: ServerMsg[] = [];
  const conn: boolean[] = [];
  const sock = new FactorySocket({
    url: "ws://x/ws", WebSocket: FakeWS, onMessage: (m) => msgs.push(m), onConnection: (c) => conn.push(c),
  });
  sock.start();
  return { sock, msgs, conn, ws: () => FakeWS.all.at(-1)! };
}

beforeEach(() => {
  FakeWS.all = [];
  vi.useFakeTimers();
});
afterEach(() => vi.useRealTimers());

describe("FactorySocket", () => {
  it("builds the url from the page location", () => {
    expect(defaultUrl({ protocol: "https:", host: "a.b" })).toBe("wss://a.b/ws");
    expect(defaultUrl({ protocol: "http:", host: "localhost:5173" })).toBe("ws://localhost:5173/ws");
  });

  it("resolves acks by req, even when they arrive out of order or after a diff", async () => {
    const { sock, msgs, ws } = make();
    const a = sock.send({ type: "rotate", id: 1 });
    const b = sock.send({ type: "remove", id: 2 });
    expect(ws().sent.map((m) => m.req)).toEqual([1, 2]);
    ws().recv({ type: "diff" });
    ws().recv({ type: "ack", req: 2, ok: false, error: "nope" });
    ws().recv({ type: "ack", req: 1, ok: true, id: 5 });
    expect(await b).toMatchObject({ ok: false, error: "nope" });
    expect(await a).toMatchObject({ ok: true, id: 5 });
    expect(msgs.map((m) => m.type)).toEqual(["diff"]); // acks don't reach the store
    expect(sock.pendingCount).toBe(0);
  });

  it("ignores acks it doesn't know", () => {
    const { ws, msgs } = make();
    ws().recv({ type: "ack", req: 99, ok: true });
    ws().recv({ type: "ack", ok: false, error: "bad" });
    expect(msgs).toEqual([]);
  });

  it("times out an unanswered command", async () => {
    const { sock } = make();
    const p = sock.send({ type: "rotate", id: 1 });
    vi.advanceTimersByTime(5000);
    expect(await p).toMatchObject({ ok: false });
    expect(sock.pendingCount).toBe(0);
  });

  it("fails pending commands on disconnect and reconnects with doubling backoff", async () => {
    const { sock, conn, ws } = make();
    const p = sock.send({ type: "rotate", id: 1 });
    ws().drop();
    expect(await p).toMatchObject({ ok: false, error: "disconnected" });
    expect(conn).toEqual([false]);
    expect(await sock.send({ type: "rotate", id: 1 })).toMatchObject({ ok: false, error: "not connected" });
    expect(FakeWS.all).toHaveLength(1);
    vi.advanceTimersByTime(499);
    expect(FakeWS.all).toHaveLength(1);
    vi.advanceTimersByTime(1);
    expect(FakeWS.all).toHaveLength(2);
    ws().drop(); // no hello: backoff doubles
    vi.advanceTimersByTime(999);
    expect(FakeWS.all).toHaveLength(2);
    vi.advanceTimersByTime(1);
    expect(FakeWS.all).toHaveLength(3);
    ws().recv(hello); // hello resets it
    ws().drop();
    vi.advanceTimersByTime(500);
    expect(FakeWS.all).toHaveLength(4);
  });

  it("caps backoff at 10 s", () => {
    const { ws } = make();
    for (let i = 0; i < 8; i++) {
      ws().drop();
      vi.advanceTimersByTime(10_000);
    }
    const n = FakeWS.all.length;
    ws().drop();
    vi.advanceTimersByTime(9999);
    expect(FakeWS.all).toHaveLength(n);
    vi.advanceTimersByTime(1);
    expect(FakeWS.all).toHaveLength(n + 1);
  });

  it("survives non-object json and restarts with a fresh backoff", () => {
    const { sock, msgs, ws } = make();
    ws().onmessage?.({ data: "null" });
    ws().onmessage?.({ data: "7" });
    expect(msgs).toEqual([]);
    ws().drop();
    vi.advanceTimersByTime(500);
    ws().drop(); // backoff now 1000
    sock.stop();
    sock.start();
    ws().drop();
    vi.advanceTimersByTime(500);
    expect(FakeWS.all).toHaveLength(4);
  });

  it("stop closes, fails pending and does not reconnect", async () => {
    const { sock, ws } = make();
    const w = ws();
    const p = sock.send({ type: "rotate", id: 1 });
    sock.stop();
    expect(w.closed).toBe(true);
    expect(await p).toMatchObject({ ok: false });
    vi.advanceTimersByTime(60_000);
    expect(FakeWS.all).toHaveLength(1);
  });
});
