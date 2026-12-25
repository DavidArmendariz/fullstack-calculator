import { afterEach, describe, expect, it, vi } from 'vitest';
import { DEFAULT_SETTINGS, SETTINGS_STORAGE_KEY, browserStorage, loadSettings, parseSettings, saveSettings } from './settings';

describe('parseSettings', () => {
  it.each([
    ['missing', null, DEFAULT_SETTINGS],
    ['not JSON', '{oops', DEFAULT_SETTINGS],
    ['not an object', '"half-up"', DEFAULT_SETTINGS],
    ['null', 'null', DEFAULT_SETTINGS],
    ['valid', '{"rounding":"half-up","decimalPlaces":4}', { rounding: 'half-up', decimalPlaces: 4 }],
    ['auto places', '{"rounding":"half-up","decimalPlaces":null}', { rounding: 'half-up', decimalPlaces: null }],
    ['zero places', '{"rounding":"half-even","decimalPlaces":0}', { rounding: 'half-even', decimalPlaces: 0 }],
    ['unknown rounding', '{"rounding":"up","decimalPlaces":2}', { rounding: 'half-even', decimalPlaces: 2 }],
    ['places too large', '{"rounding":"half-up","decimalPlaces":11}', { rounding: 'half-up', decimalPlaces: null }],
    ['negative places', '{"decimalPlaces":-1}', DEFAULT_SETTINGS],
    ['fractional places', '{"decimalPlaces":1.5}', DEFAULT_SETTINGS],
    ['places as string', '{"decimalPlaces":"2"}', DEFAULT_SETTINGS],
  ])('handles %s', (_, raw, expected) => {
    expect(parseSettings(raw)).toEqual(expected);
  });
});

describe('storage', () => {
  it('round-trips settings', () => {
    saveSettings(localStorage, { rounding: 'half-up', decimalPlaces: 3 });
    expect(localStorage.getItem(SETTINGS_STORAGE_KEY)).toBe('{"rounding":"half-up","decimalPlaces":3}');
    expect(loadSettings(localStorage)).toEqual({ rounding: 'half-up', decimalPlaces: 3 });
  });

  it('falls back to defaults when storage cannot be read', () => {
    const storage = { getItem: vi.fn(() => { throw new Error('denied'); }) };
    expect(loadSettings(storage)).toEqual(DEFAULT_SETTINGS);
  });

  it('reports when storage cannot be written', () => {
    const storage = { setItem: vi.fn(() => { throw new Error('quota'); }) };
    expect(saveSettings(storage, DEFAULT_SETTINGS)).toBe(false);
    expect(saveSettings(localStorage, DEFAULT_SETTINGS)).toBe(true);
  });
});

describe('browserStorage', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('returns localStorage when it is available', () => {
    expect(browserStorage()).toBe(window.localStorage);
  });

  it('returns null when reading localStorage throws', () => {
    vi.spyOn(window, 'localStorage', 'get').mockImplementation(() => {
      throw new DOMException('denied', 'SecurityError');
    });
    expect(browserStorage()).toBeNull();
  });
});
