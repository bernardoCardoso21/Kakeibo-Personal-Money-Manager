const SAME_ORIGIN_PATH = /^\/(?![/\\])/;

function hasForbiddenChar(value: string): boolean {
  return [...value].some((c) => c === '\\' || c.charCodeAt(0) < 0x20);
}

export function safeRedirect(value: unknown): string {
  if (typeof value !== 'string') return '/';
  if (!SAME_ORIGIN_PATH.test(value) || hasForbiddenChar(value)) return '/';
  return value;
}
