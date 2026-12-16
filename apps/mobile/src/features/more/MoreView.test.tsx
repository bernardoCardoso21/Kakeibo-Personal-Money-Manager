import { fireEvent, render, screen } from '@testing-library/react-native';
import { MoreView } from './MoreView';

describe('MoreView', () => {
  it('shows the account and API URL and logs out', async () => {
    const onLogout = jest.fn();
    await render(
      <MoreView
        email="owner@kakeibo.app"
        apiUrl="http://10.0.2.2:8080"
        onLogout={onLogout}
        onOpen={jest.fn()}
      />,
    );
    expect(screen.getByText('owner@kakeibo.app')).toBeOnTheScreen();
    expect(screen.getByText('http://10.0.2.2:8080')).toBeOnTheScreen();
    await fireEvent.press(screen.getByRole('button', { name: 'Log out' }));
    expect(onLogout).toHaveBeenCalledTimes(1);
  });

  it.each([
    ['Sources', '/sources'],
    ['Budget', '/budget'],
    ['Recurring', '/recurring'],
    ['Goals', '/goals'],
    ['Categories', '/categories'],
  ])('opens %s', async (label, path) => {
    const onOpen = jest.fn();
    await render(
      <MoreView
        email="a@b.c"
        apiUrl="http://x"
        onLogout={jest.fn()}
        onOpen={onOpen}
      />,
    );
    await fireEvent.press(screen.getByRole('button', { name: label }));
    expect(onOpen).toHaveBeenCalledWith(path);
  });
});
