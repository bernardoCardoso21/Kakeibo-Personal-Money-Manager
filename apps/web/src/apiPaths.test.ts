import { readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';
import { apiPaths } from '../api-paths';

const caddyfile = readFileSync(
  path.resolve(import.meta.dirname, '../../../install/Caddyfile'),
  'utf8',
);
const apiMatcher = /@api \{([\s\S]*?)\n\t\}/.exec(caddyfile)?.[1] ?? '';
const proxiedPaths = apiMatcher
  .split('\n')
  .map((line) => line.trim().split(/\s+/))
  .filter(([directive]) => directive === 'path')
  .flatMap(([, ...paths]) => paths);

describe('home install routing', () => {
  it('includes named budgets', () => {
    expect(apiPaths).toContain('/named-budgets');
  });

  it('includes imports', () => {
    expect(apiPaths).toContain('/imports');
  });

  it('includes the forecast', () => {
    expect(apiPaths).toContain('/forecast');
  });

  it('includes the tax reserve', () => {
    expect(apiPaths).toContain('/tax-reserve');
  });

  it.each(apiPaths)('Caddy proxies %s', (p) => {
    expect(proxiedPaths).toContain(p);
    expect(proxiedPaths).toContain(`${p}/*`);
  });
});
