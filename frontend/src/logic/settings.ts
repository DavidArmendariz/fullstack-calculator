export type Rounding = 'half-even' | 'half-up';

export interface Settings {
  rounding: Rounding;
  decimalPlaces: number | null;
}

export const DEFAULT_SETTINGS: Settings = { rounding: 'half-even', decimalPlaces: null };
export const MAX_DECIMAL_PLACES = 10;
export const SETTINGS_STORAGE_KEY = 'calculator.settings.v1';

export const ROUNDING_OPTIONS: readonly { value: Rounding; label: string; example: string }[] = [
  { value: 'half-even', label: 'Half-even', example: 'Ties go to the even digit: 2.5 → 2, 3.5 → 4' },
  { value: 'half-up', label: 'Half-up', example: 'Ties go away from zero: 2.5 → 3, −2.5 → −3' },
];

export function isRounding(value: unknown): value is Rounding {
  return value === 'half-even' || value === 'half-up';
}

export function isDecimalPlaces(value: unknown): value is number | null {
  return value === null || (Number.isInteger(value) && (value as number) >= 0 && (value as number) <= MAX_DECIMAL_PLACES);
}

export function parseSettings(raw: string | null): Settings {
  if (raw === null) {
    return DEFAULT_SETTINGS;
  }
  let data: unknown;
  try {
    data = JSON.parse(raw);
  } catch {
    return DEFAULT_SETTINGS;
  }
  if (typeof data !== 'object' || data === null) {
    return DEFAULT_SETTINGS;
  }
  const { rounding, decimalPlaces } = data as Record<string, unknown>;
  return {
    rounding: isRounding(rounding) ? rounding : DEFAULT_SETTINGS.rounding,
    decimalPlaces: isDecimalPlaces(decimalPlaces) ? decimalPlaces : DEFAULT_SETTINGS.decimalPlaces,
  };
}

type ReadableStorage = Pick<Storage, 'getItem'>;
type WritableStorage = Pick<Storage, 'setItem'>;

export function loadSettings(storage: ReadableStorage): Settings {
  try {
    return parseSettings(storage.getItem(SETTINGS_STORAGE_KEY));
  } catch {
    return DEFAULT_SETTINGS;
  }
}

export function saveSettings(storage: WritableStorage, settings: Settings): boolean {
  try {
    storage.setItem(SETTINGS_STORAGE_KEY, JSON.stringify(settings));
    return true;
  } catch {
    return false;
  }
}

export function browserStorage(): Storage | null {
  try {
    return typeof window === 'undefined' ? null : window.localStorage;
  } catch {
    return null;
  }
}
