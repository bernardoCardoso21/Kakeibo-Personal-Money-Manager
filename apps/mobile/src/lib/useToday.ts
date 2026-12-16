import { todayLocal } from '@kakeibo/shared';
import { useEffect, useState } from 'react';
import { AppState } from 'react-native';

const systemNow = () => new Date();

export function useToday(now: () => Date = systemNow): string {
  const [today, setToday] = useState(() => todayLocal(now()));
  useEffect(() => {
    const sub = AppState.addEventListener('change', (state) => {
      if (state === 'active') setToday(todayLocal(now()));
    });
    return () => sub.remove();
  }, [now]);
  return today;
}
