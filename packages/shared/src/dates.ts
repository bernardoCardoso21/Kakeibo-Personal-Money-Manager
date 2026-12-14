export const APP_TIMEZONE = 'Europe/Lisbon';

const DAY_MS = 86_400_000;

function utc(date: string): Date {
  const [y = 0, m = 1, d = 1] = date.split('-').map(Number);
  return new Date(Date.UTC(y, m - 1, d));
}

function iso(d: Date): string {
  return d.toISOString().slice(0, 10);
}

export function formatLocalDate(d: Date): string {
  const y = String(d.getFullYear()).padStart(4, '0');
  const m = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  return `${y}-${m}-${day}`;
}

export function todayLocal(
  now: Date = new Date(),
  timeZone: string = APP_TIMEZONE,
): string {
  return new Intl.DateTimeFormat('en-CA', {
    timeZone,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).format(now);
}

export function monthOf(date: string): string {
  return date.slice(0, 7);
}

export function currentMonth(
  now: Date = new Date(),
  timeZone: string = APP_TIMEZONE,
): string {
  return monthOf(todayLocal(now, timeZone));
}

export function addMonths(month: string, n: number): string {
  const [y = 0, m = 1] = month.split('-').map(Number);
  const index = y * 12 + (m - 1) + n;
  const year = Math.floor(index / 12);
  return `${String(year).padStart(4, '0')}-${String((index % 12) + 1).padStart(2, '0')}`;
}

export function daysInMonth(month: string): number {
  const [y = 0, m = 1] = month.split('-').map(Number);
  return new Date(Date.UTC(y, m, 0)).getUTCDate();
}

export function addDays(date: string, n: number): string {
  return iso(new Date(utc(date).getTime() + n * DAY_MS));
}

export function isoWeekKey(date: string): string {
  const d = utc(date);
  const weekday = d.getUTCDay() || 7;
  d.setUTCDate(d.getUTCDate() + 4 - weekday);
  const year = d.getUTCFullYear();
  const week = Math.ceil(
    ((d.getTime() - Date.UTC(year, 0, 1)) / DAY_MS + 1) / 7,
  );
  return `${year}-W${String(week).padStart(2, '0')}`;
}

export function isValidLocalDate(value: string): boolean {
  return /^\d{4}-\d{2}-\d{2}$/.test(value) && iso(utc(value)) === value;
}

export function dayHeading(date: string, today: string): string {
  if (date === today) return 'Today';
  if (date === addDays(today, -1)) return 'Yesterday';
  const d = utc(date);
  const weekday = d.toLocaleDateString('en-GB', {
    weekday: 'long',
    timeZone: 'UTC',
  });
  const month = d.toLocaleDateString('en-GB', {
    month: 'long',
    timeZone: 'UTC',
  });
  const sameYear = date.slice(0, 4) === today.slice(0, 4);
  return `${weekday}, ${d.getUTCDate()} ${month}${sameYear ? '' : ` ${d.getUTCFullYear()}`}`;
}
