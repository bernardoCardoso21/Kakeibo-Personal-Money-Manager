import { createFileRoute, redirect, useRouter } from '@tanstack/react-router';
import { useEffect } from 'react';
import { useAuth } from '@/features/auth/AuthProvider';
import { LoginForm } from '@/features/auth/LoginForm';

function safeRedirect(value: unknown): string {
  return typeof value === 'string' &&
    value.startsWith('/') &&
    !value.startsWith('//')
    ? value
    : '/';
}

export const Route = createFileRoute('/login')({
  validateSearch: (search: Record<string, unknown>) => ({
    redirect: safeRedirect(search.redirect),
  }),
  beforeLoad: ({ context, search }) => {
    if (context.auth.status === 'authenticated')
      throw redirect({ href: search.redirect });
  },
  component: LoginPage,
});

function LoginPage() {
  const auth = useAuth();
  const router = useRouter();
  const { redirect: target } = Route.useSearch();

  useEffect(() => {
    if (auth.status === 'authenticated') router.history.push(target);
  }, [auth.status, router, target]);

  return (
    <main className="grid min-h-dvh place-items-center px-4">
      <div className="w-full max-w-sm rounded-xl border bg-card p-6 shadow-xs">
        <h1 className="mb-1 text-2xl font-semibold">Kakeibo</h1>
        <p className="mb-6 text-sm text-muted-foreground">
          Sign in to your money manager.
        </p>
        <LoginForm
          onSubmit={(values) => auth.login(values.email, values.password)}
        />
      </div>
    </main>
  );
}
