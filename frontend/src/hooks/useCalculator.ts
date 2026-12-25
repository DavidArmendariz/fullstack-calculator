import { useCallback, useEffect, useReducer } from 'react';
import { calculate, MESSAGES, type CalculateFn } from '../api/client';
import { calculatorReducer, initialState } from '../logic/calculatorState';
import type { Key } from '../logic/expression';
import type { Settings } from '../logic/settings';

export function useCalculator(settings: Settings, calculateFn: CalculateFn = calculate) {
  const [state, dispatch] = useReducer(calculatorReducer, initialState);
  const { request } = state;

  useEffect(() => {
    dispatch({ type: 'settingsChanged' });
  }, [settings]);

  useEffect(() => {
    if (!request) {
      return;
    }
    const controller = new AbortController();
    calculateFn(request.expression, settings, { signal: controller.signal }).then(
      (outcome) => {
        if (controller.signal.aborted) {
          return;
        }
        dispatch(
          outcome.ok
            ? { type: 'succeeded', requestId: request.id, result: outcome.result }
            : { type: 'failed', requestId: request.id, failure: outcome.failure },
        );
      },
      () => {
        if (controller.signal.aborted) {
          return;
        }
        dispatch({ type: 'failed', requestId: request.id, failure: { kind: 'network', message: MESSAGES.network } });
      },
    );
    return () => controller.abort();
  }, [request, settings, calculateFn]);

  const press = useCallback((key: Key) => dispatch({ type: 'key', key }), []);

  return { state, press };
}
