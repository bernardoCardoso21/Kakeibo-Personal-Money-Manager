import type { Schemas } from '@kakeibo/api-client';
import { eur } from '@/test/utils';

export const japan: Schemas['Goal'] = {
  id: 'dddddddd-dddd-4ddd-8ddd-dddddddddddd',
  name: 'Japan move',
  target: eur(500000),
  saved: eur(125000),
  remaining: eur(375000),
  percent: 25,
  deadline: '2027-06-30',
  requiredPerMonth: eur(53572),
  color: '#0ea5e9',
  icon: 'plane',
  createdAt: '2026-12-01T00:00:00Z',
  updatedAt: '2026-12-01T00:00:00Z',
};
