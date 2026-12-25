import { useCallback, useState } from 'react';
import { DEFAULT_SETTINGS, browserStorage, loadSettings, saveSettings, type Settings } from '../logic/settings';

export function useSettings(storageOverride?: Storage | null) {
  const [storage] = useState(() => (storageOverride === undefined ? browserStorage() : storageOverride));
  const [settings, setSettings] = useState<Settings>(() => (storage ? loadSettings(storage) : DEFAULT_SETTINGS));

  const update = useCallback(
    (next: Settings) => {
      setSettings(next);
      if (storage) {
        saveSettings(storage, next);
      }
    },
    [storage],
  );

  return [settings, update] as const;
}
