import * as Haptics from 'expo-haptics';
import { savedHaptic } from './haptics';

jest.mock('expo-haptics', () => ({
  notificationAsync: jest.fn(),
  NotificationFeedbackType: { Success: 'success' },
}));

describe('savedHaptic', () => {
  it('plays the success pattern', () => {
    savedHaptic();
    expect(Haptics.notificationAsync).toHaveBeenCalledWith('success');
  });

  it('does not throw when the device cannot vibrate', () => {
    jest.mocked(Haptics.notificationAsync).mockImplementationOnce(() => {
      throw new Error('unavailable');
    });
    expect(() => savedHaptic()).not.toThrow();
  });
});
