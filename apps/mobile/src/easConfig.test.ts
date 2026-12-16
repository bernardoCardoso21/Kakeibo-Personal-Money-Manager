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
});
