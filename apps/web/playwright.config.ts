import { defineConfig, devices } from '@playwright/test';

const API_PORT = 8081;
const WEB_PORT = 5174;

export const E2E_EMAIL = 'owner@e2e.test';
export const E2E_PASSWORD = 'e2e-password-not-secret';

export default defineConfig({
  testDir: './e2e',
  timeout: 90_000,
  fullyParallel: false,
  workers: 1,
  forbidOnly: !!process.env.CI,
  reporter: process.env.CI ? 'github' : 'list',
  use: {
    baseURL: `http://localhost:${WEB_PORT}`,
    timezoneId: 'Europe/Lisbon',
    trace: 'retain-on-failure',
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: [
    {
      command: 'node e2e/start-api.mjs',
      url: `http://localhost:${API_PORT}/healthz`,
      timeout: 180_000,
      reuseExistingServer: false,
      env: {
        PORT: String(API_PORT),
        DATABASE_URL:
          'postgres://kakeibo:kakeibo@localhost:5432/kakeibo_e2e?sslmode=disable',
        JWT_SECRET: 'e2e-only-jwt-secret-0123456789abcdef',
        OWNER_EMAIL: E2E_EMAIL,
        OWNER_PASSWORD: E2E_PASSWORD,
        APP_TIMEZONE: 'Europe/Lisbon',
        COOKIE_SECURE: 'false',
      },
    },
    {
      command: `pnpm exec vite --port ${WEB_PORT} --strictPort --bypass-lock`,
      url: `http://localhost:${WEB_PORT}`,
      timeout: 120_000,
      reuseExistingServer: false,
      env: {
        VITE_API_PROXY: `http://localhost:${API_PORT}`,
        VITE_CACHE_DIR: 'node_modules/.vite-e2e',
      },
    },
  ],
});
