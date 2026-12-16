import { useAuth } from '@kakeibo/shared';
import { router } from 'expo-router';
import { apiBaseUrl } from '@/config';
import { MoreView } from '@/features/more/MoreView';

export default function MoreTab() {
  const { user, logout } = useAuth();
  return (
    <MoreView
      email={user?.email ?? ''}
      apiUrl={apiBaseUrl}
      onLogout={logout}
      onOpen={(path) => router.push(path)}
    />
  );
}
