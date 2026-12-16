import appJson from '../app.json';

type Plugin = string | [string, Record<string, unknown>];
const load = (cleartext: string | undefined) => {
  const previous = process.env.ALLOW_CLEARTEXT;
  if (cleartext === undefined) delete process.env.ALLOW_CLEARTEXT;
  else process.env.ALLOW_CLEARTEXT = cleartext;
  try {
    let config: { plugins: Plugin[] } = { plugins: [] };
    jest.isolateModules(() => {
      const build = require('../app.config.js') as (ctx: {
        config: unknown;
      }) => { plugins: Plugin[] };
      config = build({ config: appJson.expo });
    });
    return config;
  } finally {
    if (previous === undefined) delete process.env.ALLOW_CLEARTEXT;
    else process.env.ALLOW_CLEARTEXT = previous;
  }
};

describe('app.config.js', () => {
  it('blocks cleartext traffic by default', () => {
    const names = load(undefined).plugins.map((p) =>
      Array.isArray(p) ? p[0] : p,
    );
    expect(names).not.toContain('expo-build-properties');
  });

  it('allows cleartext traffic only when ALLOW_CLEARTEXT=1', () => {
    expect(load('1').plugins).toContainEqual([
      'expo-build-properties',
      { android: { usesCleartextTraffic: true } },
    ]);
    expect(load('0').plugins).not.toContainEqual(
      expect.arrayContaining(['expo-build-properties']),
    );
  });

  it('keeps every plugin from app.json', () => {
    expect(load(undefined).plugins).toEqual(appJson.expo.plugins);
  });
});
