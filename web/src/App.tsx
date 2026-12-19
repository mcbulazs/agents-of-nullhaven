import { useEffect } from "react";
import { BuildView } from "./build/BuildView";
import { ResearchView } from "./research/ResearchView";
import { useRoute } from "./route";
import { connect, factoryStore } from "./store";
import { TopBar } from "./chrome/TopBar";
import { chime, unlockAudio } from "./chrome/chime";

export function App() {
  const route = useRoute();
  useEffect(() => connect(), []);
  useEffect(() => {
    const stop = unlockAudio();
    let last = factoryStore.getState().done?.at;
    const unsub = factoryStore.subscribe(() => {
      const at = factoryStore.getState().done?.at;
      if (at !== undefined && at !== last) chime();
      last = at;
    });
    return () => {
      stop();
      unsub();
    };
  }, []);
  return (
    <div className="app">
      <TopBar />
      {route === "research" ? <ResearchView /> : <BuildView />}
    </div>
  );
}
