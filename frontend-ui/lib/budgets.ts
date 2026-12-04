import type { Account, AccountRecord, Budget, BudgetLedgerEntry, Category, RecurringTransaction } from './types.ts';
import { getLocalTodayIso } from './bills.ts';
import { getRecurringDailyMultiplier } from './perspectives.ts';

export type BudgetWindow = 'all' | '7d' | '30d' | '90d' | '1y';

export const BUDGET_WINDOWS: ReadonlyArray<{ value: BudgetWindow; label: string; days: number }> = [
  { value: '7d', label: '7d', days: 7 },
  { value: '30d', label: '30d', days: 30 },
  { value: '90d', label: '90d', days: 90 },
  { value: '1y', label: '1year', days: 365 },
];

export const BUDGET_LEDGER_WINDOWS: ReadonlyArray<{ value: BudgetWindow; label: string; days: number }> = [
  { value: 'all', label: 'Since Start', days: 0 },
  ...BUDGET_WINDOWS,
];

export interface BudgetDailyPoint {
  date: string;
  spend: number;
  dailyLimit: number;
  dailyDelta: number;
  cumulativeSaved: number;
  onBudget: boolean;
}

export interface BudgetLedgerRow {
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
  ledgerEntries: BudgetLedgerRow[];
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
  const ledgerEntries: BudgetLedgerRow[] = [];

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

function diffDaysInclusive(startIso: string, endIso: string): number {
  const [sy, sm, sd] = startIso.split('-').map(Number);
  const [ey, em, ed] = endIso.split('-').map(Number);
  const startMs = Date.UTC(sy, sm - 1, sd);
  const endMs = Date.UTC(ey, em - 1, ed);
  return Math.floor((endMs - startMs) / 86_400_000) + 1;
}

export function findMatchingLedgerBudgets(
  budgets: Budget[],
  accountId: string,
  recordValue: number,
  dateSent: string,
  categoryId?: string | null
): Budget[] {
  if (recordValue >= 0) return [];
  return budgets.filter((b) => {
    if (b.budget_type !== 'ledger') return false;
    if (!b.account_ids.includes(accountId)) return false;
    if (b.start_date && dateSent < b.start_date) return false;
    if (categoryId && b.excluded_category_ids.includes(categoryId)) return false;
    return true;
  });
}

export function computeBudgetLedgerSummary(
  budget: Budget,
  window: BudgetWindow,
  entries: BudgetLedgerEntry[],
  accounts: Account[],
  categories: Category[],
  asOfDate?: string
): BudgetSpendSummary {
  const endDate = asOfDate || getLocalTodayIso();
  let effectiveStart: string;
  if (window === 'all') {
    if (budget.start_date) {
      effectiveStart = budget.start_date;
    } else if (entries.length > 0) {
      effectiveStart = entries.reduce(
        (min, e) => (e.entry_date < min ? e.entry_date : min),
        entries[0].entry_date
      );
    } else {
      effectiveStart = endDate;
    }
  } else {
    const windowDays = getBudgetWindowDays(window);
    const windowStart = addDaysIso(endDate, -(windowDays - 1));
    effectiveStart =
      budget.start_date && budget.start_date > windowStart ? budget.start_date : windowStart;
  }

  const daysTracked = effectiveStart <= endDate ? diffDaysInclusive(effectiveStart, endDate) : 0;
  const accountNameById = new Map(accounts.map((a) => [a.id, a.name]));
  const categoryNameById = new Map(categories.map((c) => [c.id, c.name]));

  const netByDay = new Map<string, number>();
  const ledgerEntries: BudgetLedgerRow[] = [];

  for (const e of entries) {
    if (e.entry_date < effectiveStart || e.entry_date > endDate) {
      continue;
    }
    netByDay.set(e.entry_date, (netByDay.get(e.entry_date) ?? 0) + e.amount);
    ledgerEntries.push({
      id: e.id,
      accountId: e.source_account_id ?? '',
      accountName: e.source_account_id ? (accountNameById.get(e.source_account_id) ?? 'Deleted Account') : 'Standalone',
      dateSent: e.entry_date,
      entity: e.entity,
      description: e.description,
      categoryId: e.category_id ?? null,
      categoryName: e.category_id ? (categoryNameById.get(e.category_id) ?? 'Uncategorized') : 'Uncategorized',
      amountSpent: roundCents(-e.amount),
      createdAt: e.created_at,
    });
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
    const date = addDaysIso(effectiveStart, i);
    const netAmount = netByDay.get(date) ?? 0;
    const spend = roundCents(-netAmount);
    const dailyDelta = roundCents(budget.daily_spend_limit - spend);
    cumulativeSaved = roundCents(cumulativeSaved + dailyDelta);
    const onBudget = dailyDelta >= 0;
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
    startDate: effectiveStart,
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

export interface LedgerExclusionImpact {
  entriesToRemove: BudgetLedgerEntry[];
  remainingEntries: BudgetLedgerEntry[];
  removedCount: number;
  removedSpend: number;
  previousTotalSpend: number;
  adjustedTotalSpend: number;
  affectedCategoryIds: string[];
}

export interface LedgerDateRange {
  startDate?: string | null;
  endDate?: string | null;
}

export function computeLedgerExclusionImpact(
  entries: BudgetLedgerEntry[],
  excludedCategoryIds: string[],
  activeRange?: LedgerDateRange
): LedgerExclusionImpact {
  const excludedSet = new Set(excludedCategoryIds);
  const entriesToRemove: BudgetLedgerEntry[] = [];
  const remainingEntries: BudgetLedgerEntry[] = [];
  const affectedCategorySet = new Set<string>();
  let previousTotalSpend = 0;
  let removedSpend = 0;

  const isInActiveRange = (entryDate: string): boolean => {
    if (activeRange?.startDate && entryDate < activeRange.startDate) return false;
    if (activeRange?.endDate && entryDate > activeRange.endDate) return false;
    return true;
  };

  for (const entry of entries) {
    const entrySpend = roundCents(-entry.amount);
    const counted = isInActiveRange(entry.entry_date);
    if (counted) {
      previousTotalSpend += entrySpend;
    }
    if (entry.category_id && excludedSet.has(entry.category_id)) {
      entriesToRemove.push(entry);
      if (counted) {
        removedSpend += entrySpend;
      }
      affectedCategorySet.add(entry.category_id);
    } else {
      remainingEntries.push(entry);
    }
  }

  const roundedPrev = roundCents(previousTotalSpend);
  const roundedRemoved = roundCents(removedSpend);
  return {
    entriesToRemove,
    remainingEntries,
    removedCount: entriesToRemove.length,
    removedSpend: roundedRemoved,
    previousTotalSpend: roundedPrev,
    adjustedTotalSpend: roundCents(roundedPrev - roundedRemoved),
    affectedCategoryIds: Array.from(affectedCategorySet),
  };
}

export function budgetSummaryToPieRecords(summary: BudgetSpendSummary): AccountRecord[] {
  return summary.ledgerEntries.map((row) => ({
    id: row.id,
    account_id: row.accountId,
    category_id: row.categoryId,
    value: roundCents(-row.amountSpent),
    date_sent: row.dateSent,
    date_cleared: null,
    entity: row.entity,
    description: row.description,
    created_at: row.createdAt,
    updated_at: row.createdAt,
  }));
}
