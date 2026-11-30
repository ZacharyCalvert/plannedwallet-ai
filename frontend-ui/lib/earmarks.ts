import type { BalanceTrendPoint } from './accountTrend.ts';
import type { RecurringTransaction } from './types.ts';

export interface EarmarkItemBreakdown {
  id: string;
  label: string;
  amount: number;
  billAmount: number;
  nextDueDate: string | null;
}

export interface AccountEarmarkSummary {
  totalEarmarked: number;
  items: EarmarkItemBreakdown[];
}

export function roundEarmarkCents(value: number): number {
  if (!Number.isFinite(value)) return 0;
  const rounded = Math.round(value * 100) / 100;
  return Object.is(rounded, -0) ? 0 : rounded;
}

function parseIsoUtcMs(iso: string): number | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec((iso || '').trim());
  if (!m) return null;
  return Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3]));
}

export function getTodayIsoLocal(ref: Date = new Date()): string {
  const y = ref.getFullYear();
  const m = String(ref.getMonth() + 1).padStart(2, '0');
  const d = String(ref.getDate()).padStart(2, '0');
  return `${y}-${m}-${d}`;
}

function addDaysIso(isoDate: string, days: number): string {
  const ms = parseIsoUtcMs(isoDate);
  if (ms === null) return isoDate;
  const dt = new Date(ms);
  dt.setUTCDate(dt.getUTCDate() + days);
  return dt.toISOString().slice(0, 10);
}

/**
 * Computes the positive earmarked amount accrued for a bill on targetIso within its active cycle.
 * Clamped to [0%, 100%], returning 0 if not earmarked, positive (income), or unscheduled.
 */
export function computeBillEarmarkOnDate(
  bill: Pick<
    RecurringTransaction,
    'earmark' | 'amount' | 'cycle_start_date' | 'next_due_date'
  >,
  targetIso: string
): number {
  if (!bill.earmark || bill.amount >= 0 || !bill.cycle_start_date || !bill.next_due_date) {
    return 0;
  }
  const targetMs = parseIsoUtcMs(targetIso);
  const startMs = parseIsoUtcMs(bill.cycle_start_date);
  const dueMs = parseIsoUtcMs(bill.next_due_date);
  if (targetMs === null || startMs === null || dueMs === null) {
    return 0;
  }

  const fullAmount = Math.abs(bill.amount);
  if (targetMs >= dueMs) {
    return roundEarmarkCents(fullAmount);
  }
  if (targetMs <= startMs) {
    return 0;
  }
  const totalDays = (dueMs - startMs) / 86400000;
  if (totalDays <= 0) {
    return roundEarmarkCents(fullAmount);
  }
  const elapsedDays = (targetMs - startMs) / 86400000;
  const ratio = Math.min(1, Math.max(0, elapsedDays / totalDays));
  return roundEarmarkCents(ratio * fullAmount);
}

export function computeAccountEarmarkSummary(
  bills: RecurringTransaction[],
  todayIso: string = getTodayIsoLocal()
): AccountEarmarkSummary {
  const items: EarmarkItemBreakdown[] = [];
  let total = 0;

  for (const bill of bills) {
    if (!bill.earmark || bill.amount >= 0) continue;
    const earmarked = computeBillEarmarkOnDate(bill, todayIso);
    total += earmarked;
    items.push({
      id: bill.id,
      label: (bill.name || '').trim() || bill.entity,
      amount: earmarked,
      billAmount: Math.abs(bill.amount),
      nextDueDate: bill.next_due_date,
    });
  }

  return {
    totalEarmarked: roundEarmarkCents(total),
    items,
  };
}

/**
 * Applies current-cycle earmark deductions across [max(seriesStart, earliestCycleStart), todayIso]
 * for checking/savings/credit card account balance trend lines.
 */
export function applyEarmarksToAccountSeries(
  baseSeries: BalanceTrendPoint[],
  bills: RecurringTransaction[],
  todayIso: string = getTodayIsoLocal()
): BalanceTrendPoint[] {
  if (baseSeries.length === 0) return baseSeries;

  const activeBills = bills.filter(
    (b) => b.earmark && b.amount < 0 && Boolean(b.cycle_start_date) && Boolean(b.next_due_date)
  );
  if (activeBills.length === 0) return baseSeries;

  let earliestCycleStart = activeBills[0].cycle_start_date!;
  for (const b of activeBills) {
    if (b.cycle_start_date! < earliestCycleStart) {
      earliestCycleStart = b.cycle_start_date!;
    }
  }

  const byDate = new Map<string, BalanceTrendPoint>();
  for (const pt of baseSeries) {
    byDate.set(pt.date, pt);
  }

  const dateSet = new Set<string>(baseSeries.map((p) => p.date));
  const mergeStart = baseSeries[0].date > earliestCycleStart ? baseSeries[0].date : earliestCycleStart;
  if (mergeStart <= todayIso) {
    let cur = mergeStart;
    while (cur <= todayIso) {
      dateSet.add(cur);
      cur = addDaysIso(cur, 1);
    }
  }

  const sortedDates = Array.from(dateSet).sort();
  let todayEarmark = 0;
  for (const b of activeBills) {
    todayEarmark += computeBillEarmarkOnDate(b, todayIso);
  }
  todayEarmark = roundEarmarkCents(todayEarmark);

  const result: BalanceTrendPoint[] = [];
  let carryBalance = 0;

  for (const d of sortedDates) {
    const orig = byDate.get(d);
    if (orig) {
      carryBalance = orig.balance;
    }
    let adjusted = carryBalance;
    if (d > todayIso) {
      adjusted = roundEarmarkCents(carryBalance - todayEarmark);
    } else if (d >= earliestCycleStart) {
      let earmarkedOnDate = 0;
      for (const b of activeBills) {
        earmarkedOnDate += computeBillEarmarkOnDate(b, d);
      }
      adjusted = roundEarmarkCents(carryBalance - roundEarmarkCents(earmarkedOnDate));
    }
    result.push({
      date: d,
      balance: adjusted,
      delta: orig ? orig.delta : 0,
      transactionCount: orig ? orig.transactionCount : 0,
    });
  }

  return result;
}
