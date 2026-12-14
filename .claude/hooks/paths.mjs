import path from 'node:path';
import { fileURLToPath } from 'node:url';

export const root = fileURLToPath(new URL('../../', import.meta.url));

// Windows paths are case-insensitive, so compare lowercased there.
export function repoRelative(file) {
  let rel = path.relative(root, path.resolve(file)).replaceAll(path.sep, '/');
  if (process.platform === 'win32') rel = rel.toLowerCase();
  return rel;
}
