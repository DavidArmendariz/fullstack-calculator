import { useCallback, useState } from 'react';
import { loadSettings, saveSettings, type Settings } from '../logic/settings';

export function useSettings(storage: Storage = window.localStorage) {
  const [settings, setSettings] = useState<Settings>(() => loadSettings(storage));

  const update = useCallback(
    (next: Settings) => {
      setSettings(next);
      saveSettings(storage, next);
    },
    [storage],
  );

  return [settings, update] as const;
}
