import { ApiError } from '@kakeibo/shared';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { LoginForm } from './LoginForm';

async function fill(email: string, password: string) {
  await fireEvent.changeText(screen.getByLabelText('Email'), email);
  await fireEvent.changeText(screen.getByLabelText('Password'), password);
  await fireEvent.press(screen.getByRole('button', { name: 'Sign in' }));
}

describe('LoginForm', () => {
  it('submits the trimmed email and the password', async () => {
    const onSubmit = jest.fn().mockResolvedValue(undefined);
    await render(<LoginForm onSubmit={onSubmit} />);
    await fill('  owner@kakeibo.app ', 'pw');
    expect(onSubmit).toHaveBeenCalledWith({
      email: 'owner@kakeibo.app',
      password: 'pw',
    });
  });

  it('shows the server message when sign-in fails', async () => {
    const onSubmit = jest.fn().mockRejectedValue(
      new ApiError(401, {
        title: 'Unauthorized',
        detail: 'Wrong email or password',
      }),
    );
    await render(<LoginForm onSubmit={onSubmit} />);
    await fill('owner@kakeibo.app', 'bad');
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Wrong email or password',
    );
  });

  it('does not submit an invalid email', async () => {
    const onSubmit = jest.fn();
    await render(<LoginForm onSubmit={onSubmit} />);
    await fill('nope', 'pw');
    expect(onSubmit).not.toHaveBeenCalled();
    expect(screen.getByText('Enter a valid email')).toBeOnTheScreen();
  });
});
