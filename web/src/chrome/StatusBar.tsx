import { useFactory } from "../store";
import { fmtNum, statusText } from "./model";

export function StatusBar() {
  const connected = useFactory((s) => s.connected);
  const running = useFactory((s) => s.running);
  const sessions = useFactory((s) => s.sessions);
  const tick = useFactory((s) => s.tick);
  const st = statusText({ connected, running, sessions });
  return (
    <footer className="statusbar">
      <span className={st.kind}>{st.text}</span>
      <span className="tick">tick {fmtNum(tick)}</span>
    </footer>
  );
}
