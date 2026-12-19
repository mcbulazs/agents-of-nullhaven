import { useEffect } from "react";
import { BuildView } from "./build/BuildView";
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
      <BuildView />
    </div>
  );
}
