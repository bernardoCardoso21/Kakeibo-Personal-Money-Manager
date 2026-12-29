import { expect, it } from 'vitest';
import { segmentBox } from './trendSeries';

it('leaves a gap above a segment that has another on top', () => {
  expect(segmentBox(100, 50, false)).toEqual({ y: 102, height: 48 });
  expect(segmentBox(100, 50, true)).toEqual({ y: 100, height: 50 });
});

it('keeps a tiny segment visible without crossing its bottom edge', () => {
  expect(segmentBox(100, 1.5, false)).toEqual({ y: 100.5, height: 1 });
  expect(segmentBox(100, 0.2, false)).toEqual({ y: 100, height: 0.2 });
});
