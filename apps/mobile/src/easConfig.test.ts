import easJson from '../eas.json';

describe('eas.json', () => {
  it('has a development client profile for internal distribution', () => {
    expect(easJson.build.development).toMatchObject({
      developmentClient: true,
      distribution: 'internal',
    });
  });

  it('builds an installable APK for the preview profile', () => {
    expect(easJson.build.preview).toMatchObject({
      distribution: 'internal',
      android: { buildType: 'apk' },
    });
    expect(easJson.build.preview).not.toHaveProperty('developmentClient', true);
  });

  it('has a LAN test profile that opts in to cleartext traffic', () => {
    expect(easJson.build['preview-lan']).toMatchObject({
      extends: 'preview',
      env: {
        ALLOW_CLEARTEXT: '1',
        EXPO_PUBLIC_API_URL: expect.stringMatching(/^http:\/\//),
      },
    });
    expect(easJson.build.preview).not.toHaveProperty('env.ALLOW_CLEARTEXT');
  });
});
