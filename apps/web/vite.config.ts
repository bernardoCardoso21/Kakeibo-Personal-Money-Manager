import tailwindcss from '@tailwindcss/vite';
import { tanstackRouter } from '@tanstack/router-plugin/vite';
import react from '@vitejs/plugin-react';
import path from 'node:path';
import { defineConfig } from 'vitest/config';

const apiPaths = [
  '/auth',
  '/config',
  '/me',
  '/sources',
  '/categories',
  '/transactions',
  '/transfers',
  '/budgets',
  '/summary',
  '/dashboard',
  '/recurring',
  '/goals',
];

const target = process.env.VITE_API_PROXY ?? 'http://localhost:8080';

const proxy = Object.fromEntries(
  apiPaths.map((p) => [
    p,
    {
      target,
      changeOrigin: false,
      bypass: (req: { headers: Record<string, string | string[] | undefined> }) =>
        String(req.headers.accept ?? '').includes('text/html') ? '/index.html' : undefined,
    },
  ]),
);

export default defineConfig({
  plugins: [tanstackRouter({ target: 'react', autoCodeSplitting: true }), react(), tailwindcss()],
  resolve: { alias: { '@': path.resolve(import.meta.dirname, 'src') } },
  server: { port: 5173, proxy },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
    include: ['src/**/*.test.{ts,tsx}'],
    css: false,
    testTimeout: 20_000,
  },
});
