# Prompts

## 1

```text
Build a full-stack calculator: a React + TypeScript frontend that consumes a Go REST API. All parsing and arithmetic happen in the backend. Prioritize correctness, clarity and maintainability over extra features. Do not write documentation comments in the code.

Operations
- Addition, subtraction, multiplication, division, exponentiation, square root, percentage ("a percent of b") and parentheses.
- Respect precedence: 2+3*4 = 14. From highest to lowest: parentheses and sqrt(), ^, unary minus, * / %, + -.
- ^ is right-associative: 2^3^2 = 512, and -2^2 = -4.
- 0^0 is undefined.

API
- One endpoint: POST /api/v1/calculate, plus GET /healthz.
- Request: {"expression":"2+3*4","rounding":"half-even","decimalPlaces":2}. rounding is half-even (default) or half-up. decimalPlaces is optional, 0 to 20; without it, return up to 34 significant digits.
- Response: {"result":"14.00"}. Results are strings, to avoid precision loss in JavaScript.
- Errors: {"error":{"code":"DIVISION_BY_ZERO","message":"..."}}. Use 400 for malformed requests or expressions, and 422 for valid expressions with no result (division by zero, undefined, out of range). Unknown fields are rejected.

Backend (Go 1.24+, standard library only)
- Separate packages: calculator (parser, arithmetic, rounding, no HTTP) and httpapi.
- Write a small recursive-descent parser that builds a tree. Report syntax errors with their position, and before any math error.
- Use exact rational arithmetic with math/big: 0.1+0.2 = 0.3 and 1/3*3 = 1. Round once, at the end.
- Use float64 only for fractional exponents, and show 15 significant digits for those results.
- Limit body size, expression length, nesting, number length, exponent size and the size of intermediate fractions, so no request is expensive.
- Add server timeouts, graceful shutdown and structured request logs. Serve the built frontend from STATIC_DIR when it is set.

Frontend (React + TypeScript, Vite)
- Show the expression while it is typed. Support keypad and keyboard, screens down to 360 px, light and dark mode, accessible labels and visible focus.
- Settings panel: rounding mode (half-even or half-up, each with an example) and decimal places (Auto, 0 to 10). Save the settings in the browser and recalculate the current result when they change.
- Keep expression editing and state changes in pure functions, separate from the components.
- Keep the expression after an error so it can be corrected. Handle network failures with clear messages.
- Keys typed while a request is in flight must be applied afterwards, in order. Clear must cancel pending work.

Testing
- Table-driven Go tests with edge cases and error paths, including rounding ties in both modes and expressions designed to be slow.
- Vitest and Testing Library tests for the pure logic, the API client and the main user flows.
- Coverage reports for both layers.

Deliverables
- README with setup, how to run both apps, API examples, coverage, design decisions and assumptions.
- A multi-stage Dockerfile that serves the frontend and the API from one container, and a Makefile with install, backend, frontend, test, coverage and docker targets.
- A GitHub Actions workflow that runs both test suites, builds the Docker image, starts it and checks /healthz.
- PROMPTS.md with every prompt I give you, verbatim and in order.

Process
1. Show me the project structure and any open trade-offs, and wait for my approval.
2. Implement the backend with its tests, then the frontend with its tests.
3. Run all tests, run `make docker`, and check the app in a browser at desktop and 360 px widths.
4. Commit, and ask me before you create or push to a public GitHub repository.
```

## 2

```text
Approved, install Go with brew and start the backend
```

## 3

```text
Use the latest version from go, this avoids security issues.
```

## 4

```text
Continue with the frontend: implement it with its tests as agreed in the plan, then run the frontend tests with coverage and show me the results.
```

## 5

```text
Continue with step 3, using just instead of Make: first add a justfile with install, backend, frontend, test, coverage and docker recipes, the multi-stage Dockerfile, the GitHub Actions workflow and the README as described in the deliverables. Then run all tests, run `just docker`, start the container, and check the app in the browser at desktop and 360 px widths, in light and dark mode. Show me the results and screenshots.
```

## 6

```text
Use playwright to do e2e testing.
```

## 7

```text
After you finish, run /code-review in the project, find the issues, triage them and if they are real bugs, tell me about them and fix them in subagents.
```

## 8

```text
After you finish fixing the code review issues, record a video showing the calculator working in multiple scenarios and open the video after you finish recording it.
```

## 9

```text
In another subagent, search for security vulnerabilities in the code, triage them and fix them
```

## 10

```text
Commit the video
```

## 11

```text
Add the video link to the README
```

## 12

```text
Create the public repo, push main
```

## 13

```text
Pin the actions and images, add dependabot
```

## 14

```text
Merge the node 26 Dependabot PR
```

## 15

```text
Switch CI and README to Node 26
```

## 16

```text
Add voice to the video, use pocket-tts for this
```
