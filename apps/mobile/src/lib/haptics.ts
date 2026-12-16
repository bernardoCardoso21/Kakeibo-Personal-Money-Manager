import * as Haptics from 'expo-haptics';

export function savedHaptic(): void {
  try {
    void Haptics.notificationAsync(Haptics.NotificationFeedbackType.Success);
  } catch {
    // Devices without a haptic engine have nothing to report.
  }
}
