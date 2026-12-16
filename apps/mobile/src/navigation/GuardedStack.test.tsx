import { renderRouter, screen } from 'expo-router/testing-library';
import { Text } from 'react-native';
import { GuardedStack } from './GuardedStack';

const routes = (signedIn: boolean) => ({
  _layout: () => <GuardedStack signedIn={signedIn} />,
  '(tabs)/index': () => <Text>home screen</Text>,
  login: () => <Text>login screen</Text>,
  add: () => <Text>add screen</Text>,
  'transaction/[id]': () => <Text>edit screen</Text>,
});

describe('GuardedStack', () => {
  it.each(['/transaction/t1', '/add'])(
    'does not open %s when signed out',
    async (url) => {
      await renderRouter(routes(false), { initialUrl: url });
      expect(screen.queryByText('edit screen')).toBeNull();
      expect(screen.queryByText('add screen')).toBeNull();
    },
  );

  it('opens the edit screen when signed in', async () => {
    await renderRouter(routes(true), { initialUrl: '/transaction/t1' });
    expect(screen.getByText('edit screen')).toBeOnTheScreen();
  });
});
