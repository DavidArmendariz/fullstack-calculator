import { defineConfig } from '@playwright/test';

const externalServer = process.env.E2E_BASE_URL;
const baseURL = externalServer ?? 'http://localhost:8080';

const desktop = { viewport: { width: 1280, height: 860 } };
const mobile360 = { viewport: { width: 360, height: 780 }, isMobile: true, hasTouch: true, deviceScaleFactor: 2 };

export default defineConfig({
  testDir: './e2e',
  fullyParallel: true,
  forbidOnly: Boolean(process.env.CI),
  retries: process.env.CI ? 1 : 0,
  reporter: [[process.env.CI ? 'github' : 'list'], ['html', { open: 'never' }]],
  use: {
    baseURL,
    channel: 'chrome',
    trace: 'retain-on-failure',
  },
  projects: [
    { name: 'desktop-light', use: { ...desktop, colorScheme: 'light' } },
    { name: 'desktop-dark', use: { ...desktop, colorScheme: 'dark' } },
    { name: 'mobile-360-light', use: { ...mobile360, colorScheme: 'light' } },
    { name: 'mobile-360-dark', use: { ...mobile360, colorScheme: 'dark' } },
  ],
  ...(externalServer
    ? {}
    : {
        webServer: {
          command: 'just serve',
          cwd: '..',
          url: `${baseURL}/healthz`,
          reuseExistingServer: true,
          timeout: 120_000,
        },
      }),
});
