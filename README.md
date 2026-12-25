# Full-stack calculator

A calculator with a React + TypeScript frontend and a Go REST API. All parsing and arithmetic happen in the backend, with exact rational numbers; the frontend only edits the expression and shows results.

| Light, desktop | Dark, 360 px |
| --- | --- |
| ![Light mode on desktop](docs/screenshots/desktop-light-result-with-settings.png) | ![Dark mode at 360 px with an error](docs/screenshots/mobile-360-dark-error-and-focus.png) |

More in [docs/screenshots](docs/screenshots). A narrated demo video of 14 scenarios is in [docs/calculator-demo.mp4](docs/calculator-demo.mp4).

## Contents

- [Project structure](#project-structure)
- [Setup](#setup)
- [Running](#running)
- [API](#api)
- [Testing and coverage](#testing-and-coverage)
- [Design decisions](#design-decisions)
- [Assumptions and limitations](#assumptions-and-limitations)

## Project structure

```
backend/
  cmd/server/            entry point: config, timeouts, graceful shutdown, JSON logs
  internal/calculator/   lexer, recursive-descent parser, exact evaluation, rounding (no HTTP)
  internal/httpapi/      routes, strict JSON decoding, error mapping, logging, static files
frontend/
  src/logic/             pure functions: expression editing, state reducer, keyboard, settings
  src/api/               API client (timeouts, cancellation, error mapping)
  src/hooks/             React glue: requests, keyboard, persisted settings
  src/components/        App, Display, Keypad, SettingsPanel
  e2e/                   Playwright end-to-end tests
Dockerfile               node build → go build → distroless image
justfile                 install, backend, frontend, test, e2e, coverage, docker, …
.github/workflows/ci.yml unit tests, coverage, Docker image, /healthz check, e2e tests
```

## Setup

Requirements:

- Go 1.27.5 or later
- Node.js 26 and npm
- [just](https://github.com/casey/just)
- Docker, for the container
- Google Chrome, for the Playwright tests (they use the installed Chrome instead of downloading a browser)

```sh
just install
```

## Running

Run the API and the Vite dev server in two terminals:

```sh
just backend    # API on http://localhost:8080
just frontend   # app on http://localhost:5173, proxies /api and /healthz to :8080
```

Or build the frontend and serve everything from the Go binary:

```sh
just serve      # http://localhost:8080
```

Or run the production container (frontend and API in one 9 MB image):

```sh
just docker     # builds the image and runs it on http://localhost:8080
```

Environment variables for the server:

| Variable | Default | Meaning |
| --- | --- | --- |
| `PORT` | `8080` | Port to listen on |
| `STATIC_DIR` | unset | Directory with the built frontend. When set, the server serves it, with a fallback to `index.html` for client routes |

Run `just` to list every recipe.

## API

### `POST /api/v1/calculate`

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `expression` | string | yes | Up to 1000 characters |
| `rounding` | `"half-even"` or `"half-up"` | no | Default `"half-even"` |
| `decimalPlaces` | integer 0–20 | no | Without it, the result has up to 34 significant digits |

Unknown fields, including fields that differ only in case, are rejected.

```sh
curl -s localhost:8080/api/v1/calculate \
  -H 'Content-Type: application/json' \
  -d '{"expression":"2+3*4","rounding":"half-even","decimalPlaces":2}'
# {"result":"14.00"}

curl -s localhost:8080/api/v1/calculate -d '{"expression":"0.1+0.2"}'
# {"result":"0.3"}

curl -s localhost:8080/api/v1/calculate -d '{"expression":"1/3"}'
# {"result":"0.3333333333333333333333333333333333"}

curl -s localhost:8080/api/v1/calculate -d '{"expression":"2.5","rounding":"half-up","decimalPlaces":0}'
# {"result":"3"}

curl -s localhost:8080/api/v1/calculate -d '{"expression":"2^0.5"}'
# {"result":"1.4142135623731"}

curl -s localhost:8080/api/v1/calculate -d '{"expression":"2^200"}'
# {"result":"1.606938044258990275541962092341163E+60"}

curl -s localhost:8080/api/v1/calculate -d '{"expression":"1/0"}'
# 422 {"error":{"code":"DIVISION_BY_ZERO","message":"division by zero","position":1}}

curl -s localhost:8080/api/v1/calculate -d '{"expression":"2+*3"}'
# 400 {"error":{"code":"SYNTAX_ERROR","message":"unexpected '*'","position":2}}
```

Errors have the shape `{"error":{"code":"...","message":"...","position":3}}`. `position` is a 0-based character index into the expression and appears only when it is known.

| Status | Code | When |
| --- | --- | --- |
| 400 | `MALFORMED_REQUEST` | Body is not one JSON object, a field is missing, unknown or has the wrong type |
| 400 | `INVALID_ROUNDING` | `rounding` is not `half-even` or `half-up` |
| 400 | `INVALID_DECIMAL_PLACES` | `decimalPlaces` is not an integer from 0 to 20 |
| 400 | `SYNTAX_ERROR` | The expression cannot be parsed |
| 400 | `LIMIT_EXCEEDED` | Expression longer than 1000 characters, nested more than 64 levels, or a number longer than 100 digits |
| 413 | `PAYLOAD_TOO_LARGE` | Body larger than 4 KiB |
| 422 | `DIVISION_BY_ZERO` | Division by zero, including `0^-1` |
| 422 | `UNDEFINED` | `0^0`, square root of a negative number, a negative number to a fractional power, or a result too imprecise to compute (dividing by an approximate value that may be zero) |
| 422 | `OUT_OF_RANGE` | Exponent above 10000 in absolute value, an intermediate fraction above 16384 bits, or a fractional power outside the float64 range |
| 404 / 405 | `NOT_FOUND` / `METHOD_NOT_ALLOWED` | Unknown route or wrong method |

### `GET /healthz`

```sh
curl -s localhost:8080/healthz
# {"status":"ok"}
```

### Expression syntax

| Syntax | Meaning |
| --- | --- |
| `( )`, `sqrt( )` | Grouping and square root (highest precedence) |
| `a ^ b` | Power, right-associative: `2^3^2 = 512` |
| `-a` | Unary minus, below `^`: `-2^2 = -4`. Also allowed in exponents: `2^-1 = 0.5` |
| `a * b`, `a / b`, `a % b` | Multiply, divide, and "a percent of b" (`50%200 = 100`), left to right |
| `a + b`, `a - b` | Add and subtract (lowest precedence) |

Numbers are written as `12`, `1.5` or `.5`. Unary plus, implicit multiplication (`2(3)`), scientific notation and thousands separators are not accepted.

## Testing and coverage

```sh
just test        # go vet + go test -race, then tsc + Vitest
just coverage    # Go and Vitest coverage, with HTML reports
just e2e         # Playwright, starting `just serve` if nothing is listening on :8080
```

Coverage at the time of writing:

| Layer | Statements | Notes |
| --- | --- | --- |
| Backend total | 93.9% | `calculator` 94.5%, `httpapi` 98.3%, `cmd/server` 69.0% (most of the rest is `main` itself) |
| Frontend | 98.8% statements, 96.8% branches, 100% functions | 172 tests |

Reports: `backend/coverage.html` and `frontend/coverage/index.html`.

What the tests cover:

- **Backend** (table-driven): precedence and associativity, the parse tree, syntax errors with positions, syntax errors winning over math errors, exact arithmetic, rounding ties in both modes, formatting, every limit, every HTTP error path, static file serving and path traversal, logging, panic recovery, graceful shutdown, error-bound tracking, and 24 expressions designed to be slow. Each of these must finish within 500 ms; the worst takes about 60 ms.
- **Frontend unit** (Vitest + Testing Library): the pure editing functions and state reducer, the API client (errors, timeouts, cancellation), and the main user flows through the whole app.
- **End to end** (Playwright, in four projects: desktop and 360 px, each in light and dark): calculations from the keypad and the keyboard, errors, settings and their persistence, queued keys, cancelling with Clear, network and server failures, layout without horizontal scrolling, visible focus, and screenshots. `just e2e-screenshots` refreshes `docs/screenshots`.

CI runs the backend and frontend suites with coverage, builds the Docker image, starts it, checks `/healthz`, smoke-tests the API, and runs the Playwright suite against the container.

## Design decisions

- **Exact arithmetic.** Every number is a `big.Rat`, so `0.1+0.2 = 0.3` and `1/3*3 = 1`. Rounding happens once, when the result is formatted.
- **Parsing.** A recursive-descent parser builds a tree. It pulls tokens from the lexer on demand, so the earliest error in the text is the one reported. The whole tree is parsed before anything is evaluated, so syntax errors always come before math errors.
- **Square roots.** A perfect square stays exact (`sqrt(9/4) = 1.5`). Other values use an integer square root to about 50 significant digits.
- **Error bounds for approximations.** Every value carries a conservative absolute error bound: zero for exact values, the truncation error for square roots, and the rounding error for float64 powers. Each operation propagates it. When formatting, a result within its bound is shown as `0` (`sqrt(2)*sqrt(2)-2 = 0`, `2^0.5*2^0.5-2 = 0`), and digits below the bound are not shown. Dividing by a value that may be zero is reported as `UNDEFINED`.
- **float64 only for fractional powers.** `2^0.5` uses `math.Pow`. Its result, and anything computed from it, is shown with 15 significant digits. With `decimalPlaces`, such a result is rounded once to whichever is coarser: the requested places or 15 significant digits.
- **Output format.** Results are strings: plain notation, or E-notation (`1.6E+60`) when the exponent is 34 or more (15 for float results) or below −6. With `decimalPlaces` the result is always in fixed notation. Negative zero is shown as `0`.
- **Cost limits.** The body is capped at 4 KiB, the expression at 1000 characters, nesting at 64 levels, numbers at 100 digits and exponents at ±10000. Every intermediate numerator and denominator is capped at 16384 bits, and a power's size is estimated before it is computed. Together these keep the worst request at tens of milliseconds, so evaluation needs no timeout of its own.
- **Strict requests.** The body is decoded into a map first, so unknown fields are rejected even when only their case differs (the standard decoder matches field names case-insensitively). Trailing data after the object is rejected too.
- **Server.** Read, write, header and idle timeouts are set. On SIGTERM the server shuts down gracefully, and it logs one JSON line per request with ID, status, duration and error code. Expressions are never logged.
- **Frontend state.** All editing and state changes live in pure functions (`src/logic`), tested without React. The hook only turns a pending request into a `fetch` and aborts it when the request is superseded or cleared.
- **Keys during a request.** While a request is in flight, keys are queued and replayed in order when it finishes. A queued `=` starts the next request, and the keys after it stay queued. Clear cancels the request and drops the queue, and request IDs make sure a late response is ignored.
- **Settings.** Saved in `localStorage`. Changing them recalculates the current result. If a request is in flight, it is aborted and resent with the new settings.
- **Accessibility.** Every key has a label, the result is a live region, errors use `role="alert"`, every control shows a 3 px focus ring, and the colors follow `prefers-color-scheme`. Clicking a key doesn't move focus, so Enter still means `=` after using the mouse.
- **Security headers.** Every response sets a strict Content-Security-Policy (same-origin only, no framing), `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, `Cross-Origin-Opener-Policy` and `nosniff`. The static server never serves dotfiles.
- **Container.** Multi-stage build on `distroless/static`, running as a non-root user. The image is about 9 MB.
- **Pinned dependencies.** GitHub Actions are pinned to commit SHAs and Docker base images to digests, so a moved tag cannot change what CI runs or builds. Dependabot opens weekly pull requests to update the pins, npm packages and Go modules.

## Assumptions and limitations

- `%` is a binary operator meaning "a percent of b" (`a/100*b`), at the same precedence as `*` and `/`. It is not modulo, and there is no postfix `10%`.
- Half-up rounds ties away from zero: `-2.5 → -3`.
- A negative number raised to a fractional power is `UNDEFINED`, even when a real root exists (`(-8)^(1/3)`).
- Results that went through an approximation show only the digits their error bound justifies, so a cancellation like `sqrt(2)*10^20-141421356237309504880` shows 29 significant digits instead of 34.
- Typing an operator right after a result continues from the rounded value shown. Negative and E-notation results are wrapped in parentheses so the backend can parse them, e.g. `(-4)^2`. If that would exceed the 1000-character limit, the result stays on screen with a message.
- If the browser blocks `localStorage`, settings still work but are not saved.
- Keyboard: digits, `+ - * / ^ % ( ) .`, `x` for ×, `r` for √, Enter or `=` to calculate, Backspace to delete, Esc or Delete to clear.
- Dark mode follows the system setting; there is no toggle in the app.
- Error positions count Unicode code points; the UI only sends ASCII, so they match JavaScript string indices.
