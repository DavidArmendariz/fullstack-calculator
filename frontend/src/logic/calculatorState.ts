import {
  appendInput,
  deleteLast,
  inputText,
  isBinaryOperator,
  isCommand,
  MAX_EXPRESSION_LENGTH,
  resultAsOperand,
  type InputKey,
  type Key,
} from './expression';
import type { CalculationFailure } from './types';

export type Status = 'editing' | 'pending' | 'result' | 'error';

export interface PendingRequest {
  id: number;
  expression: string;
}

export interface CalculatorState {
  status: Status;
  expression: string;
  result: string | null;
  failure: CalculationFailure | null;
  request: PendingRequest | null;
  queue: readonly Key[];
  nextRequestId: number;
}

export type CalculatorAction =
  | { type: 'key'; key: Key }
  | { type: 'succeeded'; requestId: number; result: string }
  | { type: 'failed'; requestId: number; failure: CalculationFailure }
  | { type: 'settingsChanged' };

export const RESULT_TOO_LONG: CalculationFailure = {
  kind: 'input',
  message: 'This result is too long to continue calculating with. Start a new expression.',
};

export const initialState: CalculatorState = {
  status: 'editing',
  expression: '',
  result: null,
  failure: null,
  request: null,
  queue: [],
  nextRequestId: 1,
};

export function calculatorReducer(state: CalculatorState, action: CalculatorAction): CalculatorState {
  switch (action.type) {
    case 'key':
      if (state.status !== 'pending') {
        return applyKey(state, action.key);
      }
      if (action.key === 'clear') {
        return cleared(state);
      }
      return { ...state, queue: [...state.queue, action.key] };
    case 'succeeded':
      if (state.request?.id !== action.requestId) {
        return state;
      }
      return drainQueue({ ...state, status: 'result', result: action.result, request: null });
    case 'failed':
      if (state.request?.id !== action.requestId) {
        return state;
      }
      return drainQueue({ ...state, status: 'error', failure: action.failure, request: null });
    case 'settingsChanged':
      return state.status === 'result' ? startRequest(state, state.expression) : state;
  }
}

function applyKey(state: CalculatorState, key: Key): CalculatorState {
  if (isCommand(key)) {
    switch (key) {
      case 'clear':
        return cleared(state);
      case 'backspace':
        return editing(state, deleteLast(state.expression));
      case 'evaluate':
        if (state.status === 'result' || state.expression.trim() === '') {
          return state;
        }
        return startRequest(state, state.expression);
    }
  }
  const expression = nextExpression(state, key);
  return expression === null ? { ...state, failure: RESULT_TOO_LONG } : editing(state, expression);
}

function nextExpression(state: CalculatorState, key: InputKey): string | null {
  if (state.status !== 'result' || state.result === null) {
    return appendInput(state.expression, key);
  }
  if (isBinaryOperator(key)) {
    const continued = resultAsOperand(state.result) + key;
    return continued.length > MAX_EXPRESSION_LENGTH ? null : continued;
  }
  return inputText(key);
}

function editing(state: CalculatorState, expression: string): CalculatorState {
  return { ...state, status: 'editing', expression, result: null, failure: null };
}

function cleared(state: CalculatorState): CalculatorState {
  return { ...initialState, nextRequestId: state.nextRequestId };
}

function startRequest(state: CalculatorState, expression: string): CalculatorState {
  return {
    ...state,
    status: 'pending',
    result: null,
    failure: null,
    request: { id: state.nextRequestId, expression },
    nextRequestId: state.nextRequestId + 1,
  };
}

function drainQueue(state: CalculatorState): CalculatorState {
  const queue = state.queue;
  let current: CalculatorState = { ...state, queue: [] };
  for (const [index, key] of queue.entries()) {
    current = applyKey(current, key);
    if (current.status === 'pending') {
      return { ...current, queue: queue.slice(index + 1) };
    }
  }
  return current;
}
