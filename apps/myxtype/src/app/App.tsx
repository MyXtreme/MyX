import { MyxShell } from "@myx/shell";
import { RunHistory } from "../features/history/RunHistory";
import { TypingSettings } from "../features/settings/TypingSettings";
import TypingScreen from "./TypingScreen";

function App() {
  return (
    <MyxShell
      appName="type"
      settings={<TypingSettings />}
      account={<RunHistory />}
    >
      <TypingScreen />
    </MyxShell>
  );
}

export default App;
