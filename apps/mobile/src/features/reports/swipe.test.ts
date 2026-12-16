import { swipeStep } from './swipe';

describe('swipeStep', () => {
  it('goes to the previous period on a right swipe', () => {
    expect(swipeStep(120)).toBe(-1);
  });
  it('goes to the next period on a left swipe', () => {
    expect(swipeStep(-120)).toBe(1);
  });
  it('ignores short drags', () => {
    expect(swipeStep(30)).toBe(0);
    expect(swipeStep(-30)).toBe(0);
  });
});
