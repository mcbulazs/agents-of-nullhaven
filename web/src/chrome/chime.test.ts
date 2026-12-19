import { describe, expect, it } from "vitest";
import { createMute, type KV } from "./chime";

const mem = (init: Record<string, string> = {}): KV & { data: Record<string, string> } => {
  const data = { ...init };
  return { data, getItem: (k) => data[k] ?? null, setItem: (k, v) => void (data[k] = v) };
};

describe("mute", () => {
  it("is off by default and remembered", () => {
    const kv = mem();
    const m = createMute(kv);
    expect(m.get()).toBe(false);
    let calls = 0;
    m.subscribe(() => calls++);
    m.set(true);
    expect(kv.data["tokenworks.mute"]).toBe("1");
    expect(createMute(kv).get()).toBe(true);
    m.set(true);
    expect(calls).toBe(1);
  });
  it("survives storage that throws", () => {
    const bad: KV = { getItem: () => { throw new Error("blocked"); }, setItem: () => { throw new Error("blocked"); } };
    const m = createMute(bad);
    expect(m.get()).toBe(false);
    m.set(true);
    expect(m.get()).toBe(true);
    expect(createMute(null).get()).toBe(false);
  });
});
