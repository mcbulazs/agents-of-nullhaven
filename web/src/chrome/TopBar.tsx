import { useSyncExternalStore } from "react";
import { useFactory } from "../store";
import { mute } from "./chime";
import { go, useRoute } from "../route";
import { ui } from "../theme";
import { useNow } from "./clock";
import { ItemIcon } from "./ItemIcon";
import { fmtNum, pillState, TOP_ITEMS } from "./model";

function Pill() {
  const sessions = useFactory((s) => s.sessions);
  const doneAt = useFactory((s) => s.doneAt);
  const pill = pillState({ sessions, doneAt }, useNow());
  return (
    <span className={`pill ${pill.kind}`}>
      <i>●</i> {pill.text}
    </span>
  );
}

function MuteToggle() {
  const muted = useSyncExternalStore(mute.subscribe, mute.get);
  return (
    <button
      type="button"
      className="mute"
      aria-label="Chime"
      aria-pressed={!muted}
      title={muted ? "Chime off: click to turn on" : "Chime on: click to mute"}
      onClick={() => mute.set(!muted)}
    >
      {muted ? "🔕" : "🔔"}
    </button>
  );
}

function Counts() {
  const counts = useFactory((s) => s.counts);
  return (
    <>
      {TOP_ITEMS.map((k) => (
        <span key={k} className="count" style={{ color: k === "slag" ? ui.danger : ui.text }} title={k.replace("_", " ")}>
          <ItemIcon item={k} size={18} />
          {fmtNum(counts[k] ?? 0)}
        </span>
      ))}
    </>
  );
}

export function TopBar() {
  const credits = useFactory((s) => s.credits);
  const rp = useFactory((s) => s.rp);
  const route = useRoute();
  return (
    <header className="topbar">
      <span className="wordmark">Agents of Nullhaven</span>
      <Pill />
      <MuteToggle />
      <Counts />
      <span className="divider" />
      <span className="credits">₵ {fmtNum(credits)}</span>
      <button type="button" className="rp link" title="Research" onClick={() => go("research")}>
        RP {fmtNum(rp)}
      </button>
      <nav className="nav">
        <button type="button" className={route === "factory" ? "active" : ""} onClick={() => go("factory")}>
          Factory
        </button>
        <button type="button" className={route === "research" ? "active" : ""} onClick={() => go("research")}>
          Research
        </button>
        {["Stats", "Setup"].map((n) => (
          <span key={n} title="coming in P5">
            {n}
          </span>
        ))}
      </nav>
    </header>
  );
}
