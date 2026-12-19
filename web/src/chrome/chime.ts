// The done chime: two short notes made with Web Audio (no audio file), and its mute switch.

export interface KV {
  getItem(k: string): string | null;
  setItem(k: string, v: string): void;
}

const KEY = "tokenworks.mute";

/** Mute switch kept in storage; on (sound plays) by default. */
export function createMute(store: KV | null) {
  let muted = false;
  try {
    muted = store?.getItem(KEY) === "1";
  } catch {
    // storage may be blocked; stay unmuted
  }
  const subs = new Set<() => void>();
  return {
    get: () => muted,
    set(v: boolean) {
      if (v === muted) return;
      muted = v;
      try {
        store?.setItem(KEY, v ? "1" : "0");
      } catch {
        // keep it for this page only
      }
      for (const fn of subs) fn();
    },
    subscribe(fn: () => void) {
      subs.add(fn);
      return () => subs.delete(fn);
    },
  };
}

export const mute = createMute(typeof localStorage === "undefined" ? null : localStorage);

let ctx: AudioContext | null = null;

/** Browsers play sound only after a user gesture: the first click or key makes (or resumes) the context. */
export function unlockAudio(): () => void {
  const go = () => {
    try {
      ctx ??= new AudioContext();
      if (ctx.state === "suspended") void ctx.resume();
    } catch {
      // no Web Audio: the chime stays silent
    }
  };
  window.addEventListener("pointerdown", go, { capture: true });
  window.addEventListener("keydown", go, { capture: true });
  return () => {
    window.removeEventListener("pointerdown", go, { capture: true });
    window.removeEventListener("keydown", go, { capture: true });
  };
}

/** Two rising notes (E5, A5), soft sine with a quick fade. */
export function chime() {
  if (mute.get() || !ctx || ctx.state !== "running") return;
  const t0 = ctx.currentTime;
  for (const [i, f] of [659.25, 880].entries()) {
    const osc = ctx.createOscillator();
    const gain = ctx.createGain();
    osc.type = "sine";
    osc.frequency.value = f;
    const t = t0 + i * 0.16;
    gain.gain.setValueAtTime(0, t);
    gain.gain.linearRampToValueAtTime(0.18, t + 0.015);
    gain.gain.exponentialRampToValueAtTime(0.001, t + 0.45);
    osc.connect(gain).connect(ctx.destination);
    osc.start(t);
    osc.stop(t + 0.5);
  }
}
