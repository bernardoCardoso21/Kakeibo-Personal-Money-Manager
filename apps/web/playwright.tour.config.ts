import { defineConfig, devices } from '@playwright/test';

const API_PORT = 8082;
const WEB_PORT = 5175;

// Records docs/screenshots from fake demo data in its own database (`make tour`).
export default defineConfig({
  testDir: './tour',
  outputDir: './test-results/tour',
  timeout: 120_000,
  fullyParallel: false,
  workers: 1,
  reporter: 'list',
  use: {
    ...devices['Desktop Chrome'],
    baseURL: `http://localhost:${WEB_PORT}`,
    timezoneId: 'Europe/Lisbon',
    viewport: { width: 1280, height: 800 },
  },
  webServer: [
    {
      command: 'node e2e/start-api.mjs',
      url: `http://localhost:${API_PORT}/healthz`,
      timeout: 180_000,
      reuseExistingServer: false,
      env: {
        KAKEIBO_DB: 'kakeibo_tour',
        DEMO_MODE: 'true',
        PORT: String(API_PORT),
        JWT_SECRET: 'tour-only-jwt-secret-0123456789abcdef',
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
        VITE_CACHE_DIR: 'node_modules/.vite-tour',
      },
    },
  ],
});
