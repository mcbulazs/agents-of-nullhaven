import type { Ack, ClientMsg, Command, ServerMsg } from "./proto";

export interface WSLike {
  onopen: ((ev: unknown) => void) | null;
  onmessage: ((ev: { data: unknown }) => void) | null;
  onclose: ((ev: unknown) => void) | null;
  onerror: ((ev: unknown) => void) | null;
  send(data: string): void;
  close(): void;
}

export interface SocketOptions {
  url: string;
  onMessage(msg: ServerMsg): void;
  onConnection(connected: boolean): void;
  WebSocket?: new (url: string) => WSLike;
  ackTimeoutMs?: number;
  minBackoffMs?: number;
  maxBackoffMs?: number;
}

export function defaultUrl(loc: { protocol: string; host: string } = location): string {
  return `${loc.protocol === "https:" ? "wss" : "ws"}://${loc.host}/ws`;
}

interface Pending {
  resolve(a: Ack): void;
  timer: ReturnType<typeof setTimeout>;
}

export class FactorySocket {
  private ws: WSLike | null = null;
  private pending = new Map<number, Pending>();
  private nextReq = 1;
  private backoff: number;
  private retry: ReturnType<typeof setTimeout> | null = null;
  private stopped = true;
  private readonly o: Required<Omit<SocketOptions, "WebSocket">> & { WS: new (url: string) => WSLike };

  constructor(opts: SocketOptions) {
    const min = opts.minBackoffMs ?? 500;
    this.o = {
      ackTimeoutMs: 5000,
      minBackoffMs: min,
      maxBackoffMs: 10_000,
      ...opts,
      WS: opts.WebSocket ?? (WebSocket as unknown as new (url: string) => WSLike),
    };
    this.backoff = min;
  }

  start(): void {
    if (!this.stopped) return;
    this.stopped = false;
    this.backoff = this.o.minBackoffMs;
    this.connect();
  }

  stop(): void {
    this.stopped = true;
    if (this.retry) clearTimeout(this.retry);
    this.retry = null;
    const ws = this.ws;
    this.ws = null;
    ws?.close();
    this.failAll("disconnected");
    this.o.onConnection(false);
  }

  /** Resolves with the matching ack; ok:false (never rejects) on disconnect, timeout or send failure. */
  send(cmd: Command): Promise<Ack> {
    const ws = this.ws;
    if (!ws) return Promise.resolve(fail(0, "not connected"));
    const req = this.nextReq++;
    return new Promise<Ack>((resolve) => {
      const timer = setTimeout(() => {
        this.pending.delete(req);
        resolve(fail(req, "no answer from the factory"));
      }, this.o.ackTimeoutMs);
      this.pending.set(req, { resolve, timer });
      const msg: ClientMsg = { ...cmd, req };
      try {
        ws.send(JSON.stringify(msg));
      } catch {
        this.settle(req, fail(req, "send failed"));
      }
    });
  }

  get pendingCount(): number {
    return this.pending.size;
  }

  private connect(): void {
    const ws = new this.o.WS(this.o.url);
    this.ws = ws;
    ws.onmessage = (ev) => {
      if (this.ws !== ws || typeof ev.data !== "string") return;
      let msg: ServerMsg;
      try {
        msg = JSON.parse(ev.data) as ServerMsg;
        if (msg === null || typeof msg !== "object") return;
      } catch {
        return;
      }
      if (msg.type === "ack") {
        if (typeof msg.req === "number") this.settle(msg.req, msg);
        return;
      }
      if (msg.type === "hello") this.backoff = this.o.minBackoffMs;
      this.o.onMessage(msg);
    };
    ws.onclose = () => {
      if (this.ws !== ws) return;
      this.ws = null;
      this.failAll("disconnected");
      this.o.onConnection(false);
      if (this.stopped) return;
      this.retry = setTimeout(() => {
        this.retry = null;
        if (!this.stopped) this.connect();
      }, this.backoff);
      this.backoff = Math.min(this.backoff * 2, this.o.maxBackoffMs);
    };
    ws.onerror = () => {}; // a close follows
  }

  private settle(req: number, ack: Ack): void {
    const p = this.pending.get(req);
    if (!p) return;
    clearTimeout(p.timer);
    this.pending.delete(req);
    p.resolve(ack);
  }

  private failAll(error: string): void {
    for (const req of [...this.pending.keys()]) this.settle(req, fail(req, error));
  }
}

function fail(req: number, error: string): Ack {
  return { type: "ack", req, ok: false, error };
}
