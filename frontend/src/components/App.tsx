import { useId, useState } from 'react';
import { calculate, type CalculateFn } from '../api/client';
import { useCalculator } from '../hooks/useCalculator';
import { useKeyboard } from '../hooks/useKeyboard';
import { useSettings } from '../hooks/useSettings';
import { Display } from './Display';
import { Keypad } from './Keypad';
import { SettingsPanel } from './SettingsPanel';

interface AppProps {
  calculateFn?: CalculateFn;
}

export function App({ calculateFn = calculate }: AppProps) {
  const [settings, setSettings] = useSettings();
  const { state, press } = useCalculator(settings, calculateFn);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const settingsId = useId();
  useKeyboard(press);

  return (
    <main className="app">
      <div className="calculator">
        <header className="calculator__header">
          <h1 className="calculator__title">Calculator</h1>
          <button
            type="button"
            className="settings-toggle"
            aria-expanded={settingsOpen}
            aria-controls={settingsId}
            onClick={() => setSettingsOpen((open) => !open)}
          >
            Settings
          </button>
        </header>
        {settingsOpen && <SettingsPanel id={settingsId} settings={settings} onChange={setSettings} />}
        <Display state={state} />
        <Keypad onPress={press} />
      </div>
    </main>
  );
}
