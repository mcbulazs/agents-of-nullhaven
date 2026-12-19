import { useFactory } from "../store";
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
  return (
    <header className="topbar">
      <span className="wordmark">tokenworks</span>
      <Pill />
      <Counts />
      <span className="divider" />
      <span className="credits">₵ {fmtNum(credits)}</span>
      <span className="rp">RP {fmtNum(rp)}</span>
      <nav className="nav">
        <span className="active">Factory</span>
        {["Research", "Stats", "Setup"].map((n) => (
          <span key={n} title={n === "Research" ? "coming in P4" : "coming in P4/P5"}>
            {n}
          </span>
        ))}
      </nav>
    </header>
  );
}
