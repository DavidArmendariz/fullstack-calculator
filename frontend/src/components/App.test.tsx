import { act, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { MESSAGES, type CalculateFn, type CalculateOutcome } from '../api/client';
import { SETTINGS_STORAGE_KEY, type Settings } from '../logic/settings';
import { App } from './App';

interface Call {
  expression: string;
  settings: Settings;
  signal: AbortSignal | undefined;
  resolve: (outcome: CalculateOutcome) => void;
}

function controlledCalculator() {
  const calls: Call[] = [];
  const calculateFn = vi.fn<CalculateFn>(
    (expression, settings, options) =>
      new Promise<CalculateOutcome>((resolve, reject) => {
        const signal = options?.signal;
        signal?.addEventListener('abort', () => reject(new DOMException('aborted', 'AbortError')));
        calls.push({ expression, settings, signal, resolve });
      }),
  );
  const last = () => {
    const call = calls.at(-1);
    if (!call) {
      throw new Error('no calculation was requested');
    }
    return call;
  };
  const respond = async (outcome: CalculateOutcome, call: Call = last()) => {
    await act(async () => call.resolve(outcome));
  };
  return { calculateFn, calls, last, respond };
}

function setup() {
  const calculator = controlledCalculator();
  const user = userEvent.setup();
  render(<App calculateFn={calculator.calculateFn} />);
  return { user, ...calculator };
}

const expression = () => screen.getByRole('textbox', { name: 'Expression' });
const result = () => screen.getByLabelText('Result');
const key = (name: string) => screen.getByRole('button', { name });

async function clickKeys(user: ReturnType<typeof userEvent.setup>, ...names: string[]) {
  for (const name of names) {
    await user.click(key(name));
  }
}

describe('App', () => {
  it('calculates with the keypad and shows the expression while typing', async () => {
    const { user, calls, respond } = setup();
    await clickKeys(user, '2', 'Plus', '3', 'Multiply', '4');
    expect(expression()).toHaveTextContent('2+3×4');

    await user.click(key('Equals'));
    expect(result()).toHaveTextContent('Calculating…');
    expect(calls).toHaveLength(1);
    expect(calls[0]).toMatchObject({ expression: '2+3*4', settings: { rounding: 'half-even', decimalPlaces: null } });

    await respond({ ok: true, result: '14' });
    expect(result()).toHaveTextContent('= 14');
    expect(expression()).toHaveTextContent('2+3×4');
  });

  it('supports the keyboard', async () => {
    const { user, last, respond } = setup();
    await user.keyboard('(2^3)r9)-1/4');
    expect(expression()).toHaveTextContent('(2^3)√(9)−1÷4');
    await user.keyboard('{Backspace}{Backspace}{Backspace}{Backspace}{Backspace}{Backspace}2{Enter}');
    expect(last().expression).toBe('(2^3)sqrt(2');
    await respond({ ok: true, result: '-1.5E+40' });
    expect(result()).toHaveTextContent('= −1.5 × 10^40');
  });

  it('labels every key for assistive technology', () => {
    setup();
    const keypad = screen.getByRole('group', { name: 'Keypad' });
    const names = within(keypad)
      .getAllByRole('button')
      .map((button) => button.getAttribute('aria-label'));
    expect(names).toEqual(
      expect.arrayContaining(['Clear', 'Delete last', 'Square root', 'Power', 'Percent of', 'Divide', 'Equals', 'Decimal point']),
    );
    expect(names).toHaveLength(23);
  });

  it('keeps the expression after an error and highlights its position', async () => {
    const { user, calls, respond } = setup();
    await user.keyboard('1/0{Enter}');
    await respond({ ok: false, failure: { kind: 'calculation', code: 'DIVISION_BY_ZERO', message: 'Division by zero', position: 1 } });

    expect(screen.getByRole('alert')).toHaveTextContent('Division by zero');
    expect(expression()).toHaveTextContent('1÷0');
    expect(expression().querySelector('mark')).toHaveTextContent('÷');

    await user.keyboard('{Backspace}2{Enter}');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(calls[1]?.expression).toBe('1/2');
  });

  it('marks the end of the expression for errors at the end', async () => {
    const { user, respond } = setup();
    await user.keyboard('2+{Enter}');
    await respond({ ok: false, failure: { kind: 'calculation', code: 'SYNTAX_ERROR', message: 'Unexpected end of expression', position: 2 } });
    expect(expression().querySelector('mark.display__error-mark--end')).toBeInTheDocument();
  });

  it('applies keys typed during a request afterwards, in order', async () => {
    const { user, calls, respond } = setup();
    await user.keyboard('2+2{Enter}*3');
    expect(expression()).toHaveTextContent('2+2');
    expect(result()).toHaveTextContent('Calculating…');

    await respond({ ok: true, result: '4' });
    expect(expression()).toHaveTextContent('4×3');

    await user.keyboard('{Enter}');
    expect(calls[1]?.expression).toBe('4*3');
  });

  it('runs a queued equals once the earlier request finishes', async () => {
    const { user, calls, respond } = setup();
    await user.keyboard('2+2{Enter}*3{Enter}+1');
    expect(calls).toHaveLength(1);

    await respond({ ok: true, result: '4' }, calls[0]);
    expect(calls).toHaveLength(2);
    expect(calls[1]?.expression).toBe('4*3');

    await respond({ ok: true, result: '12' }, calls[1]);
    expect(expression()).toHaveTextContent('12+1');
  });

  it('cancels pending work on clear', async () => {
    const { user, calls, respond } = setup();
    await user.keyboard('2+2{Enter}*3');
    await user.click(key('Clear'));

    expect(calls[0]?.signal?.aborted).toBe(true);
    expect(expression()).toHaveTextContent('0');
    expect(result()).toBeEmptyDOMElement();

    await respond({ ok: true, result: '4' }, calls[0]);
    expect(result()).toBeEmptyDOMElement();
    expect(expression()).toHaveTextContent('0');
  });

  it('shows network failures clearly and lets the user retry', async () => {
    const { user, calls, respond } = setup();
    await user.keyboard('7*6{Enter}');
    await respond({ ok: false, failure: { kind: 'network', message: MESSAGES.network } });
    expect(screen.getByRole('alert')).toHaveTextContent(MESSAGES.network);
    expect(expression()).toHaveTextContent('7×6');

    await user.keyboard('{Enter}');
    await respond({ ok: true, result: '42' });
    expect(calls).toHaveLength(2);
    expect(result()).toHaveTextContent('= 42');
  });

  it('explains when a result is too long to continue from and recovers on a new number', async () => {
    const { user, calls, respond } = setup();
    const longResult = '9'.repeat(3013);
    await user.keyboard('2^10000{Enter}');
    await respond({ ok: true, result: longResult });

    await user.click(key('Plus'));
    expect(screen.getByRole('alert')).toHaveTextContent('This result is too long to continue calculating with.');
    expect(expression()).toHaveTextContent('2^10000');
    expect(result()).not.toBeEmptyDOMElement();
    expect(calls).toHaveLength(1);

    await clickKeys(user, '7', 'Plus', '1');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(expression()).toHaveTextContent('7+1');
  });

  it('treats an unexpected rejection as a network failure', async () => {
    const user = userEvent.setup();
    const calculateFn = vi.fn<CalculateFn>().mockRejectedValue(new Error('boom'));
    render(<App calculateFn={calculateFn} />);
    await user.keyboard('1{Enter}');
    expect(await screen.findByRole('alert')).toHaveTextContent(MESSAGES.network);
  });

  it('recalculates the current result when settings change and saves them', async () => {
    const { user, calls, respond } = setup();
    await user.keyboard('1/3{Enter}');
    await respond({ ok: true, result: '0.3333333333333333333333333333333333' });

    const toggle = screen.getByRole('button', { name: 'Settings' });
    expect(toggle).toHaveAttribute('aria-expanded', 'false');
    await user.click(toggle);
    expect(toggle).toHaveAttribute('aria-expanded', 'true');

    await user.selectOptions(screen.getByLabelText('Decimal places'), '2');
    expect(calls).toHaveLength(2);
    expect(calls[1]).toMatchObject({ expression: '1/3', settings: { rounding: 'half-even', decimalPlaces: 2 } });
    await respond({ ok: true, result: '0.33' });
    expect(result()).toHaveTextContent('= 0.33');

    await user.click(screen.getByRole('radio', { name: /Half-up/ }));
    expect(calls[2]?.settings).toEqual({ rounding: 'half-up', decimalPlaces: 2 });
    expect(JSON.parse(localStorage.getItem(SETTINGS_STORAGE_KEY) ?? '')).toEqual({ rounding: 'half-up', decimalPlaces: 2 });

    await user.selectOptions(screen.getByLabelText('Decimal places'), 'auto');
    expect(calls.at(-1)?.settings).toEqual({ rounding: 'half-up', decimalPlaces: null });
  });

  it('resends a pending request with the new settings', async () => {
    const { user, calls } = setup();
    await user.click(screen.getByRole('button', { name: 'Settings' }));
    await user.keyboard('5/2');
    await user.click(key('Equals'));
    await user.click(screen.getByRole('radio', { name: /Half-up/ }));

    expect(calls[0]?.signal?.aborted).toBe(true);
    expect(calls[1]).toMatchObject({ expression: '5/2', settings: { rounding: 'half-up' } });
  });

  it('describes each rounding mode with an example', async () => {
    const { user } = setup();
    await user.click(screen.getByRole('button', { name: 'Settings' }));
    expect(screen.getByRole('radio', { name: /Half-even/ })).toHaveAccessibleDescription(/2\.5 → 2, 3\.5 → 4/);
    expect(screen.getByRole('radio', { name: /Half-up/ })).toHaveAccessibleDescription(/2\.5 → 3/);
    const places = within(screen.getByLabelText('Decimal places')).getAllByRole('option');
    expect(places.map((option) => option.textContent)).toEqual([
      'Auto (up to 34 significant digits)',
      ...Array.from({ length: 11 }, (_, i) => String(i)),
    ]);
  });

  it('loads saved settings', async () => {
    localStorage.setItem(SETTINGS_STORAGE_KEY, JSON.stringify({ rounding: 'half-up', decimalPlaces: 4 }));
    const { user, last } = setup();
    await user.click(screen.getByRole('button', { name: 'Settings' }));
    expect(screen.getByRole('radio', { name: /Half-up/ })).toBeChecked();
    expect(screen.getByLabelText('Decimal places')).toHaveValue('4');
    await user.keyboard('{Escape}');
    await user.click(key('1'));
    await user.click(key('Equals'));
    expect(last().settings).toEqual({ rounding: 'half-up', decimalPlaces: 4 });
  });

  it('does not treat typing in a settings control as calculator input', async () => {
    const { user } = setup();
    await user.click(screen.getByRole('button', { name: 'Settings' }));
    screen.getByLabelText('Decimal places').focus();
    await user.keyboard('5');
    expect(expression()).toHaveTextContent('0');
  });

  it('lets Enter activate a focused key instead of evaluating', async () => {
    const { user, calls } = setup();
    await user.keyboard('1');
    key('7').focus();
    await user.keyboard('{Enter}');
    expect(expression()).toHaveTextContent('17');
    expect(calls).toHaveLength(0);
  });

  it('ignores keyboard shortcuts with modifiers', async () => {
    const { user } = setup();
    await user.keyboard('{Control>}r{/Control}{Meta>}1{/Meta}');
    expect(expression()).toHaveTextContent('0');
  });
});

describe('App with the real API client', () => {
  it('sends the request to the backend and shows its result', async () => {
    const fetchFn = vi.fn<typeof fetch>().mockResolvedValue(
      new Response(JSON.stringify({ result: '14.00' }), { status: 200, headers: { 'Content-Type': 'application/json' } }),
    );
    vi.stubGlobal('fetch', fetchFn);
    const user = userEvent.setup();
    render(<App />);
    await user.keyboard('2+3*4{Enter}');
    expect(await screen.findByText('= 14.00')).toBeInTheDocument();
    expect(fetchFn).toHaveBeenCalledWith('/api/v1/calculate', expect.objectContaining({ method: 'POST' }));
  });

  it('explains when the server cannot be reached', async () => {
    vi.stubGlobal('fetch', vi.fn<typeof fetch>().mockRejectedValue(new TypeError('Failed to fetch')));
    const user = userEvent.setup();
    render(<App />);
    await user.keyboard('2+2{Enter}');
    expect(await screen.findByRole('alert')).toHaveTextContent(MESSAGES.network);
    expect(expression()).toHaveTextContent('2+2');
  });
});
