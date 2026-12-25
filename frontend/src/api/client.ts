import type { Settings } from '../logic/settings';
import type { CalculationFailure, FailureKind } from '../logic/types';

export const CALCULATE_URL = '/api/v1/calculate';
export const DEFAULT_TIMEOUT_MS = 10_000;

export type CalculateOutcome = { ok: true; result: string } | { ok: false; failure: CalculationFailure };

export interface CalculateOptions {
  signal?: AbortSignal;
  timeoutMs?: number;
  fetchFn?: typeof fetch;
}

export type CalculateFn = (expression: string, settings: Settings, options?: CalculateOptions) => Promise<CalculateOutcome>;

export const MESSAGES = {
  network: "Couldn't reach the server. Check your connection and try again.",
  timeout: 'The server took too long to respond. Please try again.',
  server: (status: number) => `The server had a problem (HTTP ${status}). Please try again.`,
} as const;

interface ApiErrorBody {
  code: string;
  message: string;
  position?: number;
}

export const calculate: CalculateFn = async (expression, settings, options = {}) => {
  const { signal, timeoutMs = DEFAULT_TIMEOUT_MS, fetchFn = fetch } = options;
  if (signal?.aborted) {
    throw abortError();
  }
  const controller = new AbortController();
  let timedOut = false;
  const timer = setTimeout(() => {
    timedOut = true;
    controller.abort();
  }, timeoutMs);
  const forwardAbort = () => controller.abort();
  signal?.addEventListener('abort', forwardAbort, { once: true });

  try {
    const response = await fetchFn(CALCULATE_URL, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify(requestBody(expression, settings)),
      signal: controller.signal,
    });
    const payload = await readJson(response);
    if (signal?.aborted) {
      throw abortError();
    }
    if (timedOut) {
      return failure('timeout', MESSAGES.timeout);
    }
    return toOutcome(response.status, payload);
  } catch {
    if (signal?.aborted) {
      throw abortError();
    }
    if (timedOut) {
      return failure('timeout', MESSAGES.timeout);
    }
    return failure('network', MESSAGES.network);
  } finally {
    clearTimeout(timer);
    signal?.removeEventListener('abort', forwardAbort);
  }
};

function requestBody(expression: string, settings: Settings): Record<string, unknown> {
  const body: Record<string, unknown> = { expression, rounding: settings.rounding };
  if (settings.decimalPlaces !== null) {
    body.decimalPlaces = settings.decimalPlaces;
  }
  return body;
}

async function readJson(response: Response): Promise<unknown> {
  try {
    return await response.json();
  } catch (error) {
    if (isAbortError(error)) {
      throw error;
    }
    return null;
  }
}

function toOutcome(status: number, payload: unknown): CalculateOutcome {
  if (status === 200 && isRecord(payload) && typeof payload.result === 'string') {
    return { ok: true, result: payload.result };
  }
  const apiError = isRecord(payload) ? parseApiError(payload.error) : null;
  if (status >= 400 && status < 500 && apiError) {
    const result: CalculationFailure = { kind: 'calculation', code: apiError.code, message: sentence(apiError.message) };
    if (apiError.position !== undefined) {
      result.position = apiError.position;
    }
    return { ok: false, failure: result };
  }
  return failure('server', MESSAGES.server(status));
}

function parseApiError(value: unknown): ApiErrorBody | null {
  if (!isRecord(value) || typeof value.code !== 'string' || typeof value.message !== 'string') {
    return null;
  }
  const error: ApiErrorBody = { code: value.code, message: value.message };
  if (Number.isInteger(value.position) && (value.position as number) >= 0) {
    error.position = value.position as number;
  }
  return error;
}

function failure(kind: FailureKind, message: string): CalculateOutcome {
  return { ok: false, failure: { kind, message } };
}

function sentence(message: string): string {
  return message.charAt(0).toUpperCase() + message.slice(1);
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null;
}

function abortError(): DOMException {
  return new DOMException('The request was cancelled.', 'AbortError');
}

export function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === 'AbortError';
}
