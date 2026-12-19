import { useFactory } from "../store";
import { statusText, throughputText } from "./model";

export function StatusBar() {
  const connected = useFactory((s) => s.connected);
  const running = useFactory((s) => s.running);
  const sessions = useFactory((s) => s.sessions);
  const power = useFactory((s) => s.power);
  const throughput = useFactory((s) => s.throughput);
  const st = statusText({ connected, running, sessions, power });
  return (
    <footer className="statusbar">
      <span className={st.kind}>{st.text}</span>
      <span className="throughput">{throughputText(throughput)}</span>
    </footer>
  );
}
