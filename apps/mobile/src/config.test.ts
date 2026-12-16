import { resolveApiBaseUrl } from './config';

describe('resolveApiBaseUrl', () => {
  it('uses EXPO_PUBLIC_API_URL without a trailing slash', () => {
    expect(resolveApiBaseUrl('http://192.168.1.20:8080/', 'android')).toBe(
      'http://192.168.1.20:8080',
    );
  });

  it('falls back to the host machine as seen from the Android emulator', () => {
    expect(resolveApiBaseUrl(undefined, 'android')).toBe(
      'http://10.0.2.2:8080',
    );
  });

  it('falls back to localhost on other platforms', () => {
    expect(resolveApiBaseUrl('', 'ios')).toBe('http://localhost:8080');
  });
});
