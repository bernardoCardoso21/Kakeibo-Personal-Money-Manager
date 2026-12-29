import { Link, Outlet, useLocation, useNavigate } from '@tanstack/react-router';
import {
  ArrowLeftRight,
  Banknote,
  ChartColumn,
  LayoutDashboard,
  LogOut,
  Menu,
  PiggyBank,
  Repeat,
  Tags,
  TrendingUp,
  Wallet,
} from 'lucide-react';
import { useEffect, useState } from 'react';
import { useAuth } from '@kakeibo/shared';
import { Button } from './ui/button';
import {
  Dialog,
  DialogDescription,
  DialogTitle,
  SheetContent,
} from './ui/dialog';
import { DemoBanner } from '@/features/demo/DemoBanner';
import { QuickAddProvider } from '@/features/transactions/QuickAdd';
import { MAIN_ID, SkipLink } from './SkipLink';
import { ThemeToggle } from './ThemeToggle';

const NAV = [
  { to: '/', label: 'Dashboard', icon: LayoutDashboard },
  { to: '/transactions', label: 'Transactions', icon: ArrowLeftRight },
  { to: '/reports', label: 'Reports', icon: ChartColumn },
  { to: '/forecast', label: 'Forecast', icon: TrendingUp },
  { to: '/sources', label: 'Sources', icon: Wallet },
  { to: '/budgets', label: 'Budgets', icon: Banknote },
  { to: '/recurring', label: 'Recurring', icon: Repeat },
  { to: '/goals', label: 'Goals', icon: PiggyBank },
  { to: '/categories', label: 'Categories', icon: Tags },
] as const;

function NavLinks({ onNavigate }: { onNavigate?: () => void }) {
  return (
    <nav aria-label="Main" className="grid gap-1">
      {NAV.map(({ to, label, icon: Icon }) => (
        <Link
          key={to}
          to={to}
          onClick={onNavigate}
          activeOptions={{ exact: to === '/' }}
          className="flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground"
          activeProps={{
            className: 'bg-accent text-accent-foreground',
            'aria-current': 'page',
          }}
        >
          <Icon className="size-4" />
          {label}
        </Link>
      ))}
    </nav>
  );
}

function SidebarFooter() {
  const auth = useAuth();
  return (
    <div className="grid gap-2 border-t pt-4">
      <p className="truncate px-3 text-xs text-muted-foreground">
        {auth.user?.email}
      </p>
      <div className="flex items-center justify-between">
        <Button variant="ghost" size="sm" onClick={() => void auth.logout()}>
          <LogOut /> Sign out
        </Button>
        <ThemeToggle />
      </div>
    </div>
  );
}

export function AppShell() {
  const auth = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const [menuOpen, setMenuOpen] = useState(false);

  useEffect(() => {
    if (auth.status === 'unauthenticated')
      void navigate({ to: '/login', search: { redirect: location.href } });
  }, [auth.status, navigate, location.href]);

  return (
    <div className="min-h-dvh md:grid md:grid-cols-[15rem_1fr]">
      <SkipLink />
      <aside className="sticky top-0 hidden h-dvh flex-col justify-between gap-6 border-r bg-card p-4 md:flex">
        <div className="grid gap-6">
          <p className="px-3 text-lg font-semibold">Kakeibo</p>
          <NavLinks />
        </div>
        <SidebarFooter />
      </aside>
      <div className="flex min-w-0 flex-col">
        <DemoBanner />
        <header className="flex items-center justify-between border-b bg-card px-4 py-2 md:hidden">
          <p className="font-semibold">Kakeibo</p>
          <Button
            variant="ghost"
            size="icon"
            aria-label="Open menu"
            onClick={() => setMenuOpen(true)}
          >
            <Menu />
          </Button>
        </header>
        <Dialog open={menuOpen} onOpenChange={setMenuOpen}>
          <SheetContent className="right-auto left-0 max-w-64 border-r border-l-0">
            <DialogTitle>Menu</DialogTitle>
            <DialogDescription className="sr-only">
              Navigate between pages
            </DialogDescription>
            <NavLinks onNavigate={() => setMenuOpen(false)} />
            <div className="mt-auto">
              <SidebarFooter />
            </div>
          </SheetContent>
        </Dialog>
        <main
          id={MAIN_ID}
          tabIndex={-1}
          className="mx-auto w-full max-w-5xl flex-1 p-4 outline-none md:p-8"
        >
          <QuickAddProvider>
            <Outlet />
          </QuickAddProvider>
        </main>
      </div>
    </div>
  );
}
