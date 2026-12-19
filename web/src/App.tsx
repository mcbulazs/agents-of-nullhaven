import { useEffect } from "react";
import { BuildView } from "./build/BuildView";
import { connect } from "./store";
import { TopBar } from "./chrome/TopBar";

export function App() {
  useEffect(() => connect(), []);
  return (
    <div className="app">
      <TopBar />
      <BuildView />
    </div>
  );
}
