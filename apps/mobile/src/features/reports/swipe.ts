const THRESHOLD = 60;

export function swipeStep(dx: number): -1 | 0 | 1 {
  if (dx >= THRESHOLD) return -1;
  if (dx <= -THRESHOLD) return 1;
  return 0;
}
