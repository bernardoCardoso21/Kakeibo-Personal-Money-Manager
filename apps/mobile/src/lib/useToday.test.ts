import { act, renderHook } from '@testing-library/react-native';
import { AppState, type AppStateStatus } from 'react-native';
import { useToday } from './useToday';

describe('useToday', () => {
  it('moves to the new Lisbon date when the app comes back to the foreground', async () => {
    let listener: ((state: AppStateStatus) => void) | undefined;
    jest.spyOn(AppState, 'addEventListener').mockImplementation((_type, fn) => {
      listener = fn as (state: AppStateStatus) => void;
      return { remove: jest.fn() } as unknown as ReturnType<
        typeof AppState.addEventListener
      >;
    });
    let now = new Date('2026-12-16T23:30:00Z');
    const { result } = await renderHook(() => useToday(() => now));
    expect(result.current).toBe('2026-12-16');
    now = new Date('2026-12-17T08:00:00Z');
    await act(() => listener?.('active'));
    expect(result.current).toBe('2026-12-17');
  });
});
