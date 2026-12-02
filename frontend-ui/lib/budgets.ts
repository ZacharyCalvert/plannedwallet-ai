import type { Account, RecurringTransaction, RecurringTransactionRequest } from './types';
import type { Budget, BudgetDailyPoint } from './budgetTypes';

export type BudgetWindowKey = '30d' | '60d' | '90d' | '1y' | 'all';
export type BudgetDayMode = 'daily' | 'cumulative';

export interface BudgetWindowSummary {
  points: BudgetDailyPoint[];
  totalDays: number;
  daysUnderDaily: number;
  daysFailedDaily: number;
  daysUnderCumulative: number;
  daysFailedCumulative: number;
  totalVariance: number;
  totalNetSavings: number;
}

export interface BudgetRecurringImpact {
  budget: Budget;
  oldDailyLimit: number;
  newDailyIncome: number;
  newDailyBills: number;
  newAutoLimit: number | null;
  requiresCustomLimit: boolean;
  billsExceedIncome: boolean;
}

const BUDGET_ELIGIBLE_TYPES = new Set(['checking', 'savings', 'credit card', 'credit_card']);

export function isBudgetEligibleAccount(account: Pick<Account, 'type'>): boolean {
  return BUDGET_ELIGIBLE_TYPES.has((account.type || '').toLowerCase());
}

export function roundCents(val: number): number {
  return Math.round(val * 100) / 100;
}

export function computeRecurringDailyAmount(
  rt: Pick<RecurringTransaction, 'amount' | 'frequency' | 'interval'>
): number {
  const interval = Math.max(1, rt.interval || 1);
  const absAmt = Math.abs(rt.amount);
  switch (rt.frequency) {
    case 'weekly':
      return absAmt / (7 * interval);
    case 'bi-monthly':
      return (absAmt * 24) / 365;
    case 'monthly':
      return (absAmt * 12) / (365 * interval);
    case 'yearly':
      return absAmt / (365 * interval);
    default:
      return 0;
  }
}

export function computeBudgetDailyRates(
  txs: ReadonlyArray<Pick<RecurringTransaction, 'amount' | 'frequency' | 'interval'>>
): { dailyIncome: number; dailyBills: number } {
  let dailyIncome = 0;
  let dailyBills = 0;
  for (const rt of txs) {
    if (rt.amount > 0) {
      dailyIncome += computeRecurringDailyAmount(rt);
    } else if (rt.amount < 0) {
      dailyBills += computeRecurringDailyAmount(rt);
    }
  }
  return {
    dailyIncome: roundCents(dailyIncome),
    dailyBills: roundCents(dailyBills),
  };
}

/**
 * Default window is 30d; progressively unlocks 60d, 90d, 1y, and All as budget age exceeds prior thresholds.
 */
export function getAvailableBudgetWindows(totalDays: number): BudgetWindowKey[] {
  const windows: BudgetWindowKey[] = ['30d'];
  if (totalDays > 30) windows.push('60d');
  if (totalDays > 60) windows.push('90d');
  if (totalDays > 90) windows.push('1y');
  if (totalDays > 30) windows.push('all');
  return windows;
}

function windowDayCount(windowKey: BudgetWindowKey): number | null {
  switch (windowKey) {
    case '30d':
      return 30;
    case '60d':
      return 60;
    case '90d':
      return 90;
    case '1y':
      return 365;
    case 'all':
      return null;
  }
}

/**
 * Slices daily points to the selected window and resets cumulative variance/savings to $0 at day 1 of the window.
 */
export function computeBudgetWindowSlice(
  dailyPoints: readonly BudgetDailyPoint[],
  windowKey: BudgetWindowKey
): BudgetWindowSummary {
  const limit = windowDayCount(windowKey);
  const sliced =
    limit !== null && dailyPoints.length > limit
      ? dailyPoints.slice(dailyPoints.length - limit)
      : dailyPoints;

  let cumVar = 0;
  let cumSav = 0;
  let daysUnderDaily = 0;
  let daysFailedDaily = 0;
  let daysUnderCumulative = 0;
  let daysFailedCumulative = 0;

  const points: BudgetDailyPoint[] = sliced.map((pt) => {
    const dayVar = roundCents(pt.daily_limit - pt.spend);
    cumVar = roundCents(cumVar + dayVar);
    cumSav = roundCents(cumSav + (pt.daily_income - pt.daily_bills - pt.spend));
    const underDaily = pt.spend <= pt.daily_limit + 0.0001;
    const underCumulative = cumVar >= -0.0001;

    if (underDaily) daysUnderDaily += 1;
    else daysFailedDaily += 1;

    if (underCumulative) daysUnderCumulative += 1;
    else daysFailedCumulative += 1;

    return {
      ...pt,
      day_variance: dayVar,
      cumulative_variance: cumVar,
      cumulative_net_savings: cumSav,
      under_budget_daily: underDaily,
      under_budget_cumulative: underCumulative,
    };
  });

  return {
    points,
    totalDays: points.length,
    daysUnderDaily,
    daysFailedDaily,
    daysUnderCumulative,
    daysFailedCumulative,
    totalVariance: cumVar,
    totalNetSavings: cumSav,
  };
}

/**
 * Evaluates how updating or deleting a recurring transaction affects all linked budgets.
 */
export function computeRecurringChangeBudgetImpacts(
  budgets: readonly Budget[],
  allRecurring: readonly RecurringTransaction[],
  targetId: string,
  replacement: Pick<RecurringTransactionRequest, 'amount' | 'frequency' | 'interval'> | null
): BudgetRecurringImpact[] {
  const byId = new Map(allRecurring.map((r) => [r.id, r]));
  const impacts: BudgetRecurringImpact[] = [];

  for (const budget of budgets) {
    if (!budget.recurring_transaction_ids.includes(targetId)) {
      continue;
    }
    const nextTxs: Array<Pick<RecurringTransaction, 'amount' | 'frequency' | 'interval'>> = [];
    for (const id of budget.recurring_transaction_ids) {
      if (id === targetId) {
        if (replacement) {
          nextTxs.push({
            amount: replacement.amount,
            frequency: replacement.frequency,
            interval: replacement.interval ?? 1,
          });
        }
        continue;
      }
      const existing = byId.get(id);
      if (existing) nextTxs.push(existing);
    }

    const { dailyIncome, dailyBills } = computeBudgetDailyRates(nextTxs);
    const billsExceedIncome = dailyBills >= dailyIncome;
    const isAuto = budget.custom_daily_spend === null || budget.custom_daily_spend === undefined;
    const newAutoLimit = !billsExceedIncome ? roundCents(dailyIncome - dailyBills) : null;
    const requiresCustomLimit = isAuto && billsExceedIncome;

    impacts.push({
      budget,
      oldDailyLimit: budget.daily_spend_limit,
      newDailyIncome: dailyIncome,
      newDailyBills: dailyBills,
      newAutoLimit,
      requiresCustomLimit,
      billsExceedIncome,
    });
  }

  return impacts;
}
