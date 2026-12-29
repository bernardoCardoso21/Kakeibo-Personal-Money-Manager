import type { Schemas } from '@kakeibo/api-client';
import { eur, food } from '@/test/utils';

export const trips: Schemas['Category'] = {
  ...food,
  id: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa2',
  name: 'Trips',
  isSystem: false,
  sortOrder: 2,
};

export const oldHobby: Schemas['Category'] = {
  ...trips,
  id: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa3',
  name: 'Old hobby',
  sortOrder: 3,
  archivedAt: '2026-12-10T00:00:00Z',
};

export const oldGym: Schemas['Category'] = {
  ...oldHobby,
  id: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa4',
  name: 'Old gym',
  sortOrder: 4,
};

export const groceries: Schemas['NamedBudget'] = {
  id: 'ffffffff-ffff-4fff-8fff-fffffffffff1',
  name: 'Groceries',
  amount: eur(15000),
  categoryIds: [food.id],
  period: 'weeks',
  intervalWeeks: 2,
  startWeek: '2026-12-21',
  from: '2026-12-21',
  to: '2027-01-03',
  spent: eur(11250),
  remaining: eur(3750),
  percent: 75,
  status: 'ok',
  createdAt: '2026-12-01T00:00:00Z',
  updatedAt: '2026-12-01T00:00:00Z',
};

export const hobbies: Schemas['NamedBudget'] = {
  ...groceries,
  id: 'ffffffff-ffff-4fff-8fff-fffffffffff2',
  name: 'Hobbies',
  amount: eur(60000),
  categoryIds: [trips.id, oldHobby.id],
  period: 'year',
  intervalWeeks: undefined,
  startWeek: undefined,
  from: '2026-01-01',
  to: '2026-12-31',
  spent: eur(64000),
  remaining: eur(-4000),
  percent: 106.7,
  status: 'over',
};

export const oldCar: Schemas['NamedBudget'] = {
  ...hobbies,
  id: 'ffffffff-ffff-4fff-8fff-fffffffffff3',
  name: 'Old car',
  categoryIds: [trips.id],
  archivedAt: '2026-12-10T00:00:00Z',
};
