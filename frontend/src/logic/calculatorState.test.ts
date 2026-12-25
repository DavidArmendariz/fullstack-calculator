import { describe, expect, it } from 'vitest';
import { calculatorReducer, initialState, RESULT_TOO_LONG, type CalculatorAction, type CalculatorState } from './calculatorState';
import { MAX_EXPRESSION_LENGTH, type Key } from './expression';
import type { CalculationFailure } from './types';

function press(state: CalculatorState, ...keys: Key[]): CalculatorState {
  return keys.reduce((current, key) => calculatorReducer(current, { type: 'key', key }), state);
}

function type(text: string, state: CalculatorState = initialState): CalculatorState {
  return press(state, ...(text.split('') as Key[]));
}

function succeed(state: CalculatorState, result: string): CalculatorState {
  if (!state.request) {
    throw new Error('no pending request');
  }
  return calculatorReducer(state, { type: 'succeeded', requestId: state.request.id, result });
}

function fail(state: CalculatorState, failure: CalculationFailure): CalculatorState {
  if (!state.request) {
    throw new Error('no pending request');
  }
  return calculatorReducer(state, { type: 'failed', requestId: state.request.id, failure });
}

const divisionByZero: CalculationFailure = {
  kind: 'calculation',
  code: 'DIVISION_BY_ZERO',
  message: 'Division by zero',
  position: 1,
};

describe('editing', () => {
  it('builds the expression from keys', () => {
    const state = press(initialState, '2', '+', '3', '*', 'sqrt', '4', ')');
    expect(state.expression).toBe('2+3*sqrt(4)');
    expect(state.status).toBe('editing');
  });

  it('deletes the last token with backspace', () => {
    const state = press(initialState, '2', '*', 'sqrt', 'backspace');
    expect(state.expression).toBe('2*');
  });

  it('clears everything', () => {
    const state = press(initialState, '1', '2', 'clear');
    expect(state).toEqual({ ...initialState, nextRequestId: state.nextRequestId });
  });

  it('ignores evaluate on an empty or blank expression', () => {
    expect(press(initialState, 'evaluate')).toBe(initialState);
  });
});

describe('evaluating', () => {
  it('starts a request for the expression', () => {
    const state = press(type('2+3*4'), 'evaluate');
    expect(state.status).toBe('pending');
    expect(state.request).toEqual({ id: 1, expression: '2+3*4' });
    expect(state.nextRequestId).toBe(2);
  });

  it('shows the result and keeps the expression', () => {
    const state = succeed(press(type('2+3*4'), 'evaluate'), '14');
    expect(state).toMatchObject({ status: 'result', expression: '2+3*4', result: '14', request: null });
  });

  it('keeps the expression after an error so it can be corrected', () => {
    let state = fail(press(type('1/0'), 'evaluate'), divisionByZero);
    expect(state).toMatchObject({ status: 'error', expression: '1/0', failure: divisionByZero });

    state = press(state, 'backspace', '2');
    expect(state).toMatchObject({ status: 'editing', expression: '1/2', failure: null });
  });

  it('clears the error when typing after it', () => {
    const state = press(fail(press(type('2+'), 'evaluate'), { kind: 'network', message: 'offline' }), '3');
    expect(state).toMatchObject({ status: 'editing', expression: '2+3', failure: null });
  });

  it('retries the same expression after an error', () => {
    const failed = fail(press(type('2+2'), 'evaluate'), { kind: 'network', message: 'offline' });
    const retried = press(failed, 'evaluate');
    expect(retried.request).toEqual({ id: 2, expression: '2+2' });
  });

  it('ignores responses for requests that are no longer current', () => {
    const pending = press(type('1+1'), 'evaluate');
    const stale: CalculatorAction = { type: 'succeeded', requestId: 99, result: '5' };
    expect(calculatorReducer(pending, stale)).toBe(pending);
    expect(calculatorReducer(initialState, stale)).toBe(initialState);
    expect(calculatorReducer(pending, { type: 'failed', requestId: 99, failure: divisionByZero })).toBe(pending);
  });

  it('ignores evaluate when the result is already shown', () => {
    const result = succeed(press(type('2+2'), 'evaluate'), '4');
    expect(press(result, 'evaluate')).toBe(result);
  });
});

describe('continuing after a result', () => {
  const result = (value: string) => succeed(press(type('9-1'), 'evaluate'), value);

  it.each<[string, Key, string]>([
    ['8', '+', '8+'],
    ['8', '%', '8%'],
    ['-4', '^', '(-4)^'],
    ['1.5E+40', '*', '(1.5*10^40)*'],
  ])('continues from %j with operator %j', (value, key, expected) => {
    expect(press(result(value), key).expression).toBe(expected);
  });

  it.each<[Key, string]>([
    ['7', '7'],
    ['.', '.'],
    ['(', '('],
    ['sqrt', 'sqrt('],
  ])('starts a new expression with %j', (key, expected) => {
    const state = press(result('8'), key);
    expect(state).toMatchObject({ status: 'editing', expression: expected, result: null });
  });

  it('goes back to editing the expression with backspace', () => {
    expect(press(result('8'), 'backspace')).toMatchObject({ status: 'editing', expression: '9-', result: null });
  });
});

describe('continuing after a result that is too long', () => {
  const result = (value: string) => succeed(press(type('9-1'), 'evaluate'), value);
  const digits = (length: number) => '1'.repeat(length);

  it.each<[string, string, boolean]>([
    ['operand and operator exactly at the limit', digits(MAX_EXPRESSION_LENGTH - 1), true],
    ['negative operand exactly at the limit', `-${digits(MAX_EXPRESSION_LENGTH - 4)}`, true],
    ['operand and operator one past the limit', digits(MAX_EXPRESSION_LENGTH), false],
    ['negative operand one past the limit', `-${digits(MAX_EXPRESSION_LENGTH - 3)}`, false],
  ])('%s', (_, value, continues) => {
    const state = press(result(value), '+');
    if (continues) {
      expect(state).toMatchObject({ status: 'editing', result: null, failure: null });
      expect(state.expression).toHaveLength(MAX_EXPRESSION_LENGTH);
    } else {
      expect(state).toMatchObject({ status: 'result', expression: '9-1', result: value, failure: RESULT_TOO_LONG });
    }
  });

  it('keeps the result on screen and explains why', () => {
    const before = result(digits(3013));
    const state = press(before, '+');
    expect(state).toEqual({ ...before, failure: RESULT_TOO_LONG });
    expect(state.failure).not.toHaveProperty('position');
    expect(state.failure?.kind).toBe('input');
  });

  it.each<[Key, string]>([
    ['7', '7'],
    ['.', '.'],
    ['(', '('],
    ['sqrt', 'sqrt('],
  ])('starts a new expression with %j and clears the message', (key, expected) => {
    const state = press(result(digits(3013)), '*', key);
    expect(state).toMatchObject({ status: 'editing', expression: expected, result: null, failure: null });
  });

  it('clears the message with clear', () => {
    const state = press(result(digits(3013)), '-', 'clear');
    expect(state).toEqual({ ...initialState, nextRequestId: state.nextRequestId });
  });

  it('goes back to editing the expression with backspace and clears the message', () => {
    const state = press(result(digits(3013)), '^', 'backspace');
    expect(state).toMatchObject({ status: 'editing', expression: '9-', result: null, failure: null });
  });
});

describe('keys typed while a request is in flight', () => {
  it('queues them instead of applying them', () => {
    const state = press(type('2+2'), 'evaluate', '*', '3');
    expect(state).toMatchObject({ status: 'pending', expression: '2+2', queue: ['*', '3'] });
  });

  it('applies them in order after the response', () => {
    const state = succeed(press(type('2+2'), 'evaluate', '*', '3', 'backspace', '5'), '4');
    expect(state).toMatchObject({ status: 'editing', expression: '4*5', queue: [] });
  });

  it('applies them after an error too', () => {
    const state = fail(press(type('1/0'), 'evaluate', 'backspace', '4'), divisionByZero);
    expect(state).toMatchObject({ status: 'editing', expression: '1/4', failure: null });
  });

  it('starts the next request at a queued evaluate and keeps the rest queued', () => {
    const first = press(type('2+2'), 'evaluate', '*', '3', 'evaluate', '+', '1');
    const second = succeed(first, '4');
    expect(second).toMatchObject({
      status: 'pending',
      expression: '4*3',
      request: { id: 2, expression: '4*3' },
      queue: ['+', '1'],
    });
    const third = succeed(second, '12');
    expect(third).toMatchObject({ status: 'editing', expression: '12+1', queue: [] });
  });

  it('lets clear cancel the request and drop the queue', () => {
    const pending = press(type('2+2'), 'evaluate', '*', '3');
    const cleared = press(pending, 'clear');
    expect(cleared).toMatchObject({ status: 'editing', expression: '', request: null, queue: [] });
    expect(calculatorReducer(cleared, { type: 'succeeded', requestId: 1, result: '4' })).toBe(cleared);
  });

  it('keeps request ids unique after clear', () => {
    const cleared = press(press(type('1'), 'evaluate'), 'clear');
    expect(press(type('2', cleared), 'evaluate').request?.id).toBe(2);
  });
});

describe('settings changes', () => {
  it('recalculates the current result', () => {
    const result = succeed(press(type('1/3'), 'evaluate'), '0.33');
    const state = calculatorReducer(result, { type: 'settingsChanged' });
    expect(state).toMatchObject({ status: 'pending', expression: '1/3', request: { id: 2, expression: '1/3' } });
  });

  it.each([
    ['editing', type('1/3')],
    ['pending', press(type('1/3'), 'evaluate')],
    ['error', fail(press(type('1/0'), 'evaluate'), divisionByZero)],
  ])('does nothing while %s', (_, state) => {
    expect(calculatorReducer(state, { type: 'settingsChanged' })).toBe(state);
  });
});
