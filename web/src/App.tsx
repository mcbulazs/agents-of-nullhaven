import { useEffect } from "react";
import { connect, useFactory } from "./store";

export function App() {
  useEffect(() => connect(), []);
  const connected = useFactory((s) => s.connected);
  const pieces = useFactory((s) => s.pieces.size);
  return (
    <div className="app">
      <header className="topbar">
        <span className="wordmark">
          token<b>works</b>
        </span>
        <span>
          {connected ? "connected" : "connecting..."} · {pieces} pieces
        </span>
      </header>
      <main className="floor">floor 16 x 12</main>
    </div>
  );
}
