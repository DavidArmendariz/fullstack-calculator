import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Settings } from '../logic/settings';
import { CALCULATE_URL, MESSAGES, calculate, isAbortError } from './client';

const settings: Settings = { rounding: 'half-even', decimalPlaces: null };

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
}

function fetchReturning(response: Response) {
  return vi.fn<typeof fetch>().mockResolvedValue(response);
}

function hangingFetch() {
  return vi.fn<typeof fetch>(
    (_input, init) =>
      new Promise<Response>((_resolve, reject) => {
        init?.signal?.addEventListener('abort', () => reject(new DOMException('aborted', 'AbortError')));
      }),
  );
}

afterEach(() => {
  vi.useRealTimers();
});

describe('calculate', () => {
  it('posts the expression and settings as JSON', async () => {
    const fetchFn = fetchReturning(jsonResponse(200, { result: '14.00' }));
    const outcome = await calculate('2+3*4', { rounding: 'half-up', decimalPlaces: 2 }, { fetchFn });

    expect(outcome).toEqual({ ok: true, result: '14.00' });
    expect(fetchFn).toHaveBeenCalledOnce();
    const [url, init] = fetchFn.mock.calls[0]!;
    expect(url).toBe(CALCULATE_URL);
    expect(init?.method).toBe('POST');
    expect(init?.headers).toMatchObject({ 'Content-Type': 'application/json' });
    expect(JSON.parse(init?.body as string)).toEqual({ expression: '2+3*4', rounding: 'half-up', decimalPlaces: 2 });
  });

  it('omits decimalPlaces when it is Auto', async () => {
    const fetchFn = fetchReturning(jsonResponse(200, { result: '0.3333' }));
    await calculate('1/3', settings, { fetchFn });
    expect(JSON.parse(fetchFn.mock.calls[0]![1]?.body as string)).toEqual({ expression: '1/3', rounding: 'half-even' });
  });

  it('uses the global fetch by default', async () => {
    const fetchFn = fetchReturning(jsonResponse(200, { result: '2' }));
    vi.stubGlobal('fetch', fetchFn);
    await expect(calculate('1+1', settings)).resolves.toEqual({ ok: true, result: '2' });
    expect(fetchFn).toHaveBeenCalledOnce();
  });

  it.each([
    [400, { error: { code: 'SYNTAX_ERROR', message: "unexpected '*'", position: 2 } }, { code: 'SYNTAX_ERROR', message: "Unexpected '*'", position: 2 }],
    [422, { error: { code: 'DIVISION_BY_ZERO', message: 'division by zero', position: 1 } }, { code: 'DIVISION_BY_ZERO', message: 'Division by zero', position: 1 }],
    [400, { error: { code: 'LIMIT_EXCEEDED', message: 'expression has 1001 characters' } }, { code: 'LIMIT_EXCEEDED', message: 'Expression has 1001 characters' }],
    [422, { error: { code: 'UNDEFINED', message: '0^0 is undefined', position: -1 } }, { code: 'UNDEFINED', message: '0^0 is undefined' }],
  ])('returns API errors with status %i as calculation failures', async (status, body, expected) => {
    const outcome = await calculate('x', settings, { fetchFn: fetchReturning(jsonResponse(status, body)) });
    expect(outcome).toEqual({ ok: false, failure: { kind: 'calculation', ...expected } });
  });

  it.each([
    ['a 500 with an error body', jsonResponse(500, { error: { code: 'INTERNAL_ERROR', message: 'internal server error' } }), 500],
    ['a 502 with an HTML body', new Response('<html>Bad gateway</html>', { status: 502 }), 502],
    ['a 200 without a result', jsonResponse(200, { value: 1 }), 200],
    ['a 200 with a non-string result', jsonResponse(200, { result: 14 }), 200],
    ['a 400 without an error body', jsonResponse(400, { message: 'nope' }), 400],
    ['a 404 with a malformed error', jsonResponse(404, { error: { code: 404 } }), 404],
  ])('reports %s as a server failure', async (_, response, status) => {
    const outcome = await calculate('1', settings, { fetchFn: fetchReturning(response) });
    expect(outcome).toEqual({ ok: false, failure: { kind: 'server', message: MESSAGES.server(status) } });
  });

  it('reports network errors clearly', async () => {
    const fetchFn = vi.fn<typeof fetch>().mockRejectedValue(new TypeError('Failed to fetch'));
    const outcome = await calculate('1', settings, { fetchFn });
    expect(outcome).toEqual({ ok: false, failure: { kind: 'network', message: MESSAGES.network } });
  });

  it('times out slow requests', async () => {
    vi.useFakeTimers();
    const fetchFn = hangingFetch();
    const pending = calculate('1', settings, { fetchFn, timeoutMs: 5000 });
    await vi.advanceTimersByTimeAsync(5000);
    await expect(pending).resolves.toEqual({ ok: false, failure: { kind: 'timeout', message: MESSAGES.timeout } });
    expect(fetchFn.mock.calls[0]![1]?.signal?.aborted).toBe(true);
  });

  it('times out while reading a slow body', async () => {
    vi.useFakeTimers();
    let abortBody: (() => void) | undefined;
    const response = {
      status: 200,
      json: () =>
        new Promise((_resolve, reject) => {
          abortBody = () => reject(new DOMException('aborted', 'AbortError'));
        }),
    } as unknown as Response;
    const fetchFn = vi.fn<typeof fetch>((_input, init) => {
      init?.signal?.addEventListener('abort', () => abortBody?.());
      return Promise.resolve(response);
    });
    const pending = calculate('1', settings, { fetchFn, timeoutMs: 100 });
    await vi.advanceTimersByTimeAsync(100);
    await expect(pending).resolves.toEqual({ ok: false, failure: { kind: 'timeout', message: MESSAGES.timeout } });
  });

  it('rejects with an AbortError when the caller cancels', async () => {
    const controller = new AbortController();
    const fetchFn = hangingFetch();
    const pending = calculate('1', settings, { fetchFn, signal: controller.signal });
    controller.abort();
    const error = await pending.catch((e: unknown) => e);
    expect(isAbortError(error)).toBe(true);
    expect(fetchFn.mock.calls[0]![1]?.signal?.aborted).toBe(true);
  });

  it('rejects immediately when the signal is already aborted', async () => {
    const controller = new AbortController();
    controller.abort();
    const fetchFn = fetchReturning(jsonResponse(200, { result: '1' }));
    const error = await calculate('1', settings, { fetchFn, signal: controller.signal }).catch((e: unknown) => e);
    expect(isAbortError(error)).toBe(true);
    expect(fetchFn).not.toHaveBeenCalled();
  });

  it('rejects when the caller cancels while the body is read', async () => {
    const controller = new AbortController();
    const response = {
      status: 200,
      json: () => {
        controller.abort();
        return Promise.resolve({ result: '1' });
      },
    } as unknown as Response;
    const error = await calculate('1', settings, { fetchFn: fetchReturning(response), signal: controller.signal }).catch((e: unknown) => e);
    expect(isAbortError(error)).toBe(true);
  });

  it('identifies abort errors', () => {
    expect(isAbortError(new DOMException('x', 'AbortError'))).toBe(true);
    expect(isAbortError(new DOMException('x', 'NetworkError'))).toBe(false);
    expect(isAbortError(new Error('AbortError'))).toBe(false);
  });
});
