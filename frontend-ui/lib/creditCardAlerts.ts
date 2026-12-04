import type { Account } from './types.ts';
import { getLocalTodayIso } from './bills.ts';

export interface CreditCardAlertReminder {
  account: Account;
  alertOn: string;
  alertDay: number;
  daysOverdue: number;
}

function parseIsoUtcMs(isoDate: string): number {
  const [y, m, d] = isoDate.split('-').map(Number);
  return Date.UTC(y, m - 1, d);
}

export function getCreditCardAlertDaysOverdue(alertOn: string, todayIso?: string): number {
  const todayMs = parseIsoUtcMs(todayIso || getLocalTodayIso());
  const alertMs = parseIsoUtcMs(alertOn);
  return Math.floor((todayMs - alertMs) / 86_400_000);
}

export function isPaymentAlertAccountType(type: string | undefined): boolean {
  return type === 'credit card' || type === 'loan';
}

export function getDueCreditCardAlerts(
  accounts: Account[],
  hiddenAccountIds: Set<string>,
  todayIso?: string
): CreditCardAlertReminder[] {
  const today = todayIso || getLocalTodayIso();
  const due: CreditCardAlertReminder[] = [];
  for (const account of accounts) {
    if (
      !isPaymentAlertAccountType(account.type) ||
      !account.alert_on ||
      hiddenAccountIds.has(account.id)
    ) {
      continue;
    }
    if (today < account.alert_on) {
      continue;
    }
    const dayFromDate = Number(account.alert_on.split('-')[2]) || 1;
    due.push({
      account,
      alertOn: account.alert_on,
      alertDay: account.alert_day ?? dayFromDate,
      daysOverdue: getCreditCardAlertDaysOverdue(account.alert_on, today),
    });
  }
  return due.sort((a, b) => a.alertOn.localeCompare(b.alertOn) || a.account.name.localeCompare(b.account.name));
}

export function formatOrdinalDay(day: number): string {
  const mod100 = day % 100;
  if (mod100 >= 11 && mod100 <= 13) {
    return `${day}th`;
  }
  switch (day % 10) {
    case 1:
      return `${day}st`;
    case 2:
      return `${day}nd`;
    case 3:
      return `${day}rd`;
    default:
      return `${day}th`;
  }
}

export function parseValidAlertDay(raw: string): number | null {
  const trimmed = raw.trim();
  if (!/^\d+$/.test(trimmed)) {
    return null;
  }
  const num = Number(trimmed);
  if (!Number.isInteger(num) || num < 1 || num > 31) {
    return null;
  }
  return num;
}
