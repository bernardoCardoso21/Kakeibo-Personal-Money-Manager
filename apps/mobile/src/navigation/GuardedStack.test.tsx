import { renderRouter, screen } from 'expo-router/testing-library';
import { Text } from 'react-native';
import { GuardedStack } from './GuardedStack';

const routes = (signedIn: boolean) => ({
  _layout: () => <GuardedStack signedIn={signedIn} />,
  '(tabs)/index': () => <Text>home screen</Text>,
  login: () => <Text>login screen</Text>,
  add: () => <Text>add screen</Text>,
  'transaction/[id]': () => <Text>edit screen</Text>,
  sources: () => <Text>sources screen</Text>,
  budget: () => <Text>budget screen</Text>,
  recurring: () => <Text>recurring screen</Text>,
  goals: () => <Text>goals screen</Text>,
  categories: () => <Text>categories screen</Text>,
});

describe('GuardedStack', () => {
  it.each([
    '/transaction/t1',
    '/add',
    '/sources',
    '/budget',
    '/recurring',
    '/goals',
    '/categories',
  ])('does not open %s when signed out', async (url) => {
    await renderRouter(routes(false), { initialUrl: url });
    expect(screen.queryByText('edit screen')).toBeNull();
    expect(screen.queryByText('add screen')).toBeNull();
    expect(screen.queryByText('sources screen')).toBeNull();
    expect(screen.queryByText('budget screen')).toBeNull();
    expect(screen.queryByText('recurring screen')).toBeNull();
    expect(screen.queryByText('goals screen')).toBeNull();
    expect(screen.queryByText('categories screen')).toBeNull();
  });

  it('opens the edit screen when signed in', async () => {
    await renderRouter(routes(true), { initialUrl: '/transaction/t1' });
    expect(screen.getByText('edit screen')).toBeOnTheScreen();
  });
});
