import { expect, test, type Page, type Route } from '@playwright/test';

const API = '**/api/v1/calculate';

const expression = (page: Page) => page.getByRole('textbox', { name: 'Expression' });
const result = (page: Page) => page.getByLabel('Result', { exact: true });
const key = (page: Page, name: string) => page.getByRole('button', { name, exact: true });

async function calculate(page: Page, input: string) {
  await page.keyboard.press('Escape');
  await page.keyboard.type(input);
  await page.keyboard.press('Enter');
}

async function releaseFocus(page: Page) {
  await page.getByRole('heading', { name: 'Calculator' }).click();
}

function gate() {
  let open = () => {};
  const opened = new Promise<void>((resolve) => {
    open = resolve;
  });
  return { open, opened };
}

test.beforeEach(async ({ page }) => {
  await page.goto('/');
  await expect(page.getByRole('group', { name: 'Keypad' })).toBeVisible();
});

test('calculates with the keypad', async ({ page }) => {
  for (const name of ['2', 'Plus', '3', 'Multiply', '4']) {
    await key(page, name).click();
  }
  await expect(expression(page)).toHaveText('2+3×4');
  await key(page, 'Equals').click();
  await expect(result(page)).toHaveText('= 14');
});

test('follows precedence and exact arithmetic from the keyboard', async ({ page }) => {
  const cases: [string, string][] = [
    ['0.1+0.2', '= 0.3'],
    ['1/3*3', '= 1'],
    ['2^3^2', '= 512'],
    ['-2^2', '= −4'],
    ['50%200', '= 100'],
    ['r2)', '= 1.414213562373095048801688724209698'],
    ['2^0.5', '= 1.4142135623731'],
    ['2^200', '= 1.606938044258990275541962092341163 × 10^60'],
  ];
  for (const [input, expected] of cases) {
    await calculate(page, input);
    await expect(result(page)).toHaveText(expected);
  }
});

test('continues from a result with an operator', async ({ page }) => {
  await calculate(page, '6*7');
  await expect(result(page)).toHaveText('= 42');
  await page.keyboard.type('-2');
  await expect(expression(page)).toHaveText('42−2');
  await page.keyboard.press('Enter');
  await expect(result(page)).toHaveText('= 40');
});

test('keeps the expression after an error and highlights the position', async ({ page }) => {
  await calculate(page, '1/0');
  await expect(page.getByRole('alert')).toHaveText('Division by zero');
  await expect(expression(page)).toHaveText('1÷0');
  await expect(expression(page).locator('mark')).toHaveText('÷');

  await page.keyboard.press('Backspace');
  await page.keyboard.type('4');
  await page.keyboard.press('Enter');
  await expect(result(page)).toHaveText('= 0.25');
  await expect(page.getByRole('alert')).toHaveCount(0);
});

test('reports syntax errors with their position', async ({ page }) => {
  await calculate(page, '2+3)*4');
  await expect(page.getByRole('alert')).toHaveText("Unexpected ')'");
  await expect(expression(page).locator('mark')).toHaveText(')');
  await expect(expression(page)).toHaveText('2+3)×4');
});

test('rounds with the selected mode and decimal places, and remembers them', async ({ page }) => {
  await calculate(page, '5/2');
  await expect(result(page)).toHaveText('= 2.5');

  await page.getByRole('button', { name: 'Settings' }).click();
  await page.getByLabel('Decimal places').selectOption('0');
  await expect(result(page)).toHaveText('= 2');

  await page.getByRole('radio', { name: /Half-up/ }).check();
  await expect(result(page)).toHaveText('= 3');

  await page.reload();
  await page.getByRole('button', { name: 'Settings' }).click();
  await expect(page.getByRole('radio', { name: /Half-up/ })).toBeChecked();
  await expect(page.getByLabel('Decimal places')).toHaveValue('0');
  await releaseFocus(page);
  await calculate(page, '-2.5');
  await expect(result(page)).toHaveText('= −3');
});

test('applies keys typed during a request afterwards, in order', async ({ page }) => {
  const first = gate();
  let calls = 0;
  await page.route(API, async (route: Route) => {
    calls += 1;
    if (calls === 1) {
      await first.opened;
    }
    await route.continue();
  });

  await calculate(page, '2+2');
  await expect(result(page)).toHaveText('Calculating…');
  await page.keyboard.type('*3');
  await expect(expression(page)).toHaveText('2+2');

  first.open();
  await expect(expression(page)).toHaveText('4×3');
  await page.keyboard.press('Enter');
  await expect(result(page)).toHaveText('= 12');
});

test('cancels pending work on clear', async ({ page }) => {
  const first = gate();
  let calls = 0;
  await page.route(API, async (route: Route) => {
    calls += 1;
    if (calls === 1) {
      await first.opened;
      await route.abort().catch(() => {});
      return;
    }
    await route.continue();
  });

  await calculate(page, '9*9');
  await expect(result(page)).toHaveText('Calculating…');
  await page.keyboard.type('+1');
  await key(page, 'Clear').click();
  await expect(expression(page)).toHaveText('0');
  await expect(result(page)).toBeEmpty();

  await page.keyboard.type('5+5');
  await page.keyboard.press('Enter');
  await expect(result(page)).toHaveText('= 10');
  first.open();
  await expect(result(page)).toHaveText('= 10');
  await expect(page.getByRole('alert')).toHaveCount(0);
});

test('explains network failures and keeps the expression', async ({ page }) => {
  await page.route(API, (route) => route.abort('internetdisconnected'));
  await calculate(page, '7*6');
  await expect(page.getByRole('alert')).toHaveText("Couldn't reach the server. Check your connection and try again.");
  await expect(expression(page)).toHaveText('7×6');

  await page.unroute(API);
  await page.keyboard.press('Enter');
  await expect(result(page)).toHaveText('= 42');
});

test('explains server failures', async ({ page }) => {
  await page.route(API, (route) => route.fulfill({ status: 502, body: '<html>Bad gateway</html>' }));
  await calculate(page, '1+1');
  await expect(page.getByRole('alert')).toHaveText('The server had a problem (HTTP 502). Please try again.');
});

test('fits the viewport without horizontal scrolling', async ({ page }) => {
  await page.getByRole('button', { name: 'Settings' }).click();
  await releaseFocus(page);
  await calculate(page, '2^10000');
  await expect(result(page)).toContainText('× 10^3010');

  const layout = await page.evaluate(() => {
    const width = document.documentElement.clientWidth;
    const keys = [...document.querySelectorAll('.key')].map((k) => k.getBoundingClientRect());
    return {
      overflow: document.documentElement.scrollWidth - width,
      keysInside: keys.every((r) => r.left >= 0 && r.right <= width),
      smallestKeyHeight: Math.min(...keys.map((r) => r.height)),
      smallestKeyWidth: Math.min(...keys.map((r) => r.width)),
    };
  });
  expect(layout.overflow).toBe(0);
  expect(layout.keysInside).toBe(true);
  expect(layout.smallestKeyHeight).toBeGreaterThanOrEqual(44);
  expect(layout.smallestKeyWidth).toBeGreaterThanOrEqual(44);
});

test('shows a visible focus indicator for keyboard users', async ({ page }) => {
  await page.keyboard.press('Tab');
  const focused = page.locator(':focus');
  await expect(focused).toHaveAccessibleName('Settings');
  const outline = await focused.evaluate((el) => {
    const style = getComputedStyle(el);
    return { style: style.outlineStyle, width: parseFloat(style.outlineWidth) };
  });
  expect(outline.style).toBe('solid');
  expect(outline.width).toBeGreaterThanOrEqual(2);
});

test('follows the system color scheme', async ({ page }, testInfo) => {
  const background = await page.evaluate(() => getComputedStyle(document.documentElement).backgroundColor);
  const dark = testInfo.project.use.colorScheme === 'dark';
  expect(background).toBe(dark ? 'rgb(16, 18, 22)' : 'rgb(243, 244, 247)');
});

test('captures screenshots', async ({ page }, testInfo) => {
  const directory = process.env.SCREENSHOT_DIR;
  const path = (name: string) => (directory ? `${directory}/${testInfo.project.name}-${name}.png` : testInfo.outputPath(`${name}.png`));

  await calculate(page, '(1+2)*r16)/3');
  await expect(result(page)).toHaveText('= 4');
  await page.getByRole('button', { name: 'Settings' }).click();
  await page.getByLabel('Decimal places').selectOption('2');
  await expect(result(page)).toHaveText('= 4.00');
  await releaseFocus(page);
  await page.screenshot({ path: path('result-with-settings') });

  await page.getByRole('button', { name: 'Settings' }).click();
  await releaseFocus(page);
  await calculate(page, '2^0.5+1/0');
  await expect(page.getByRole('alert')).toBeVisible();
  await page.keyboard.press('Tab');
  await page.keyboard.press('Tab');
  await page.screenshot({ path: path('error-and-focus') });
});
