import type { Account, AccountRecord, Budget, Category, RecurringTransaction } from './types.ts';
import { getLocalTodayIso } from './bills.ts';
import { getRecurringDailyMultiplier } from './perspectives.ts';

export type BudgetWindow = '7d' | '30d' | '90d' | '1y';

export const BUDGET_WINDOWS: ReadonlyArray<{ value: BudgetWindow; label: string; days: number }> = [
  { value: '7d', label: '7d', days: 7 },
  { value: '30d', label: '30d', days: 30 },
  { value: '90d', label: '90d', days: 90 },
  { value: '1y', label: '1year', days: 365 },
];

export interface BudgetDailyPoint {
  date: string;
  spend: number;
  dailyLimit: number;
  dailyDelta: number;
  cumulativeSaved: number;
  onBudget: boolean;
}

export interface BudgetLedgerEntry {
  id: string;
  accountId: string;
  accountName: string;
  dateSent: string;
  entity: string;
  description: string;
  categoryId: string | null;
  categoryName: string;
  amountSpent: number;
  createdAt: string;
}

export interface BudgetSpendSummary {
  window: BudgetWindow;
  startDate: string;
  endDate: string;
  daysTracked: number;
  daysOnBudget: number;
  daysOffBudget: number;
  totalSpend: number;
  totalAllowance: number;
  netSavings: number;
  dailyPoints: BudgetDailyPoint[];
  ledgerEntries: BudgetLedgerEntry[];
}

function roundCents(v: number): number {
  return Math.round(v * 100) / 100;
}

function addDaysIso(isoDate: string, deltaDays: number): string {
  const [y, m, d] = isoDate.split('-').map(Number);
  const dt = new Date(Date.UTC(y, m - 1, d + deltaDays));
  return dt.toISOString().slice(0, 10);
}

export interface RecommendedDailySpend {
  dailyIncome: number;
  dailyBills: number;
  recommendedLimit: number;
}

export function computeRecommendedDailySpend(
  recurringTransactions: Pick<RecurringTransaction, 'amount' | 'frequency' | 'interval'>[]
): RecommendedDailySpend {
  let dailyIncome = 0;
  let dailyBills = 0;
  for (const tx of recurringTransactions) {
    const rate = getRecurringDailyMultiplier(tx.frequency) / Math.max(1, tx.interval || 1);
    if (tx.amount > 0) {
      dailyIncome += tx.amount * rate;
    } else if (tx.amount < 0) {
      dailyBills += Math.abs(tx.amount) * rate;
    }
  }
  const roundedIncome = roundCents(dailyIncome);
  const roundedBills = roundCents(dailyBills);
  return {
    dailyIncome: roundedIncome,
    dailyBills: roundedBills,
    recommendedLimit: roundCents(roundedIncome - roundedBills),
  };
}

export function getBudgetWindowDays(window: BudgetWindow): number {
  return BUDGET_WINDOWS.find((w) => w.value === window)?.days ?? 7;
}

export function computeBudgetSpendSummary(
  budget: Budget,
  window: BudgetWindow,
  recordsByAccountId: Record<string, AccountRecord[]>,
  accounts: Account[],
  categories: Category[],
  asOfDate?: string
): BudgetSpendSummary {
  const endDate = asOfDate || getLocalTodayIso();
  const daysTracked = getBudgetWindowDays(window);
  const startDate = addDaysIso(endDate, -(daysTracked - 1));

  const accountNameById = new Map(accounts.map((a) => [a.id, a.name]));
  const categoryNameById = new Map(categories.map((c) => [c.id, c.name]));
  const excludedSet = new Set(budget.excluded_category_ids);

  const spendByDay = new Map<string, number>();
  const ledgerEntries: BudgetLedgerEntry[] = [];

  for (const accountId of budget.account_ids) {
    const records = recordsByAccountId[accountId] ?? [];
    const accountName = accountNameById.get(accountId) ?? 'Account';
    for (const rec of records) {
      if (rec.value >= 0 || rec.date_sent < startDate || rec.date_sent > endDate) {
        continue;
      }
      if (rec.category_id && excludedSet.has(rec.category_id)) {
        continue;
      }
      const spent = Math.abs(rec.value);
      spendByDay.set(rec.date_sent, (spendByDay.get(rec.date_sent) ?? 0) + spent);
      ledgerEntries.push({
        id: rec.id,
        accountId,
        accountName,
        dateSent: rec.date_sent,
        entity: rec.entity,
        description: rec.description ?? '',
        categoryId: rec.category_id ?? null,
        categoryName: rec.category_id ? (categoryNameById.get(rec.category_id) ?? 'Uncategorized') : 'Uncategorized',
        amountSpent: roundCents(spent),
        createdAt: rec.created_at,
      });
    }
  }

  ledgerEntries.sort(
    (a, b) =>
      b.dateSent.localeCompare(a.dateSent) ||
      b.createdAt.localeCompare(a.createdAt) ||
      a.id.localeCompare(b.id)
  );

  const dailyPoints: BudgetDailyPoint[] = [];
  let daysOnBudget = 0;
  let daysOffBudget = 0;
  let totalSpend = 0;
  let cumulativeSaved = 0;

  for (let i = 0; i < daysTracked; i++) {
    const date = addDaysIso(startDate, i);
    const spend = roundCents(spendByDay.get(date) ?? 0);
    const dailyDelta = roundCents(budget.daily_spend_limit - spend);
    cumulativeSaved = roundCents(cumulativeSaved + dailyDelta);
    const onBudget = spend <= budget.daily_spend_limit;
    if (onBudget) {
      daysOnBudget += 1;
    } else {
      daysOffBudget += 1;
    }
    totalSpend = roundCents(totalSpend + spend);
    dailyPoints.push({
      date,
      spend,
      dailyLimit: budget.daily_spend_limit,
      dailyDelta,
      cumulativeSaved,
      onBudget,
    });
  }

  const totalAllowance = roundCents(daysTracked * budget.daily_spend_limit);
  return {
    window,
    startDate,
    endDate,
    daysTracked,
    daysOnBudget,
    daysOffBudget,
    totalSpend,
    totalAllowance,
    netSavings: roundCents(totalAllowance - totalSpend),
    dailyPoints,
    ledgerEntries,
  };
}
