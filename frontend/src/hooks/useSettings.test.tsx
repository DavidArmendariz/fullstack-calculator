import { act, render, renderHook, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { CalculateFn } from '../api/client';
import { App } from '../components/App';
import { DEFAULT_SETTINGS, SETTINGS_STORAGE_KEY, type Settings } from '../logic/settings';
import { useSettings } from './useSettings';

const HALF_UP: Settings = { rounding: 'half-up', decimalPlaces: 2 };

function blockLocalStorage() {
  vi.spyOn(window, 'localStorage', 'get').mockImplementation(() => {
    throw new DOMException('denied', 'SecurityError');
  });
}

afterEach(() => {
  vi.restoreAllMocks();
});

describe('useSettings', () => {
  it('keeps settings in memory without storage', () => {
    const { result } = renderHook(() => useSettings(null));
    expect(result.current[0]).toEqual(DEFAULT_SETTINGS);
    act(() => result.current[1](HALF_UP));
    expect(result.current[0]).toEqual(HALF_UP);
  });

  it('works when localStorage is blocked', () => {
    blockLocalStorage();
    const { result } = renderHook(() => useSettings());
    expect(result.current[0]).toEqual(DEFAULT_SETTINGS);
    act(() => result.current[1](HALF_UP));
    expect(result.current[0]).toEqual(HALF_UP);
  });

  it('loads and persists settings in localStorage', () => {
    localStorage.setItem(SETTINGS_STORAGE_KEY, JSON.stringify({ rounding: 'half-up', decimalPlaces: 4 }));
    const { result } = renderHook(() => useSettings());
    expect(result.current[0]).toEqual({ rounding: 'half-up', decimalPlaces: 4 });
    act(() => result.current[1](HALF_UP));
    expect(JSON.parse(localStorage.getItem(SETTINGS_STORAGE_KEY) ?? 'null')).toEqual(HALF_UP);
  });
});

describe('App without localStorage', () => {
  it('renders and lets settings change', async () => {
    blockLocalStorage();
    const calculateFn = vi.fn<CalculateFn>(async () => ({ ok: true, result: '2' }));
    const user = userEvent.setup();
    render(<App calculateFn={calculateFn} />);
    expect(screen.getByRole('group', { name: 'Keypad' })).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Settings' }));
    await user.click(screen.getByRole('radio', { name: /Half-up/ }));
    await user.selectOptions(screen.getByLabelText('Decimal places'), '2');
    expect(screen.getByRole('radio', { name: /Half-up/ })).toBeChecked();
    expect(screen.getByLabelText('Decimal places')).toHaveValue('2');
  });
});
