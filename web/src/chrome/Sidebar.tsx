import { useFactory } from "../store";
import { itemTextColor, ui } from "../theme";
import { useNow } from "./clock";
import { Orders } from "./Orders";
import { feedOpacity, feedRows, intakeCards } from "./model";

export function Sidebar() {
  const sessions = useFactory((s) => s.sessions);
  const doneAt = useFactory((s) => s.doneAt);
  const feed = useFactory((s) => s.feed);
  const now = useNow();
  const cards = intakeCards({ sessions, doneAt }, now);
  const rows = feedRows(feed);
  return (
    <aside className="sidebar">
      <div className="side-label">INTAKES</div>
      {cards.length === 0 && <div className="side-empty">no intakes yet</div>}
      {cards.map((c) => (
        <div className="intake" key={c.id}>
          <div className="intake-title">
            <i className={c.state}>●</i> {c.title}
          </div>
          <div className="intake-line">
            <span className={c.state}>{c.line}</span>
            {c.tally && <span className="tally">{c.tally}</span>}
          </div>
        </div>
      ))}
      <Orders />
      <div className="side-label feed-label">LIVE FEED</div>
      <div className="feed">
        {rows.map((r, i) => (
          <div className="feed-row" key={r.id} style={{ opacity: feedOpacity(i) }}>
            <span>{r.tool}</span>
            <span style={{ color: r.shipped ? ui.done : r.item ? itemTextColor(r.item) : ui.dim }}>{r.text}</span>
          </div>
        ))}
      </div>
    </aside>
  );
}
