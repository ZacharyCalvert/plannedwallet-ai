import type {
  AccountRecord,
  Category,
  PerspectiveTrendPoint,
  RecurringTransaction,
} from './types.ts';
import type { BalanceRange } from './accountTrend.ts';
import { computeCategoryPieData, type CategoryPieSummary } from './accountCategories.ts';
import { computeBillEarmarkOnDate, roundEarmarkCents } from './earmarks.ts';

export interface RunwayTrajectoryPoint {
  date: string;
  totalValue: number;
}

export interface RunwayProjectionResult {
  dailyIncome: number;
  dailyBills: number;
  dailyCustomSpend: number;
  netDailyChange: number;
  daysUntilZero: number | null;
  projectedZeroDate: string | null;
  isSustainable: boolean;
  points: RunwayTrajectoryPoint[];
}

export function getRecurringDailyMultiplier(frequency: string): number {
  switch (frequency) {
    case 'weekly':
      return 1 / 7;
    case 'biweekly':
      return 1 / 14;
    case 'bi-monthly':
      return 24 / 365.25;
    case 'monthly':
      return 12 / 365.25;
    case 'yearly':
      return 1 / 365.25;
    default:
      return 0;
  }
}

export function addDaysIso(isoDate: string, days: number): string {
  const [y, m, d] = isoDate.split('-').map((n) => parseInt(n, 10));
  const dt = new Date(Date.UTC(y, m - 1, d));
  dt.setUTCDate(dt.getUTCDate() + days);
  return dt.toISOString().slice(0, 10);
}

export function getTodayIsoDate(): string {
  const d = new Date();
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  return `${y}-${m}-${day}`;
}

export function computeRecurringDailyBreakdown(
  recurringTxs: RecurringTransaction[],
  disabledIds: ReadonlySet<string> = new Set()
): { dailyIncome: number; dailyBills: number; netDailyRecurring: number } {
  let dailyIncome = 0;
  let dailyBills = 0;

  for (const tx of recurringTxs) {
    if (disabledIds.has(tx.id)) continue;
    const rate = Math.abs(tx.amount) * getRecurringDailyMultiplier(tx.frequency);
    if (tx.amount > 0) {
      dailyIncome += rate;
    } else if (tx.amount < 0) {
      dailyBills += rate;
    }
  }

  return {
    dailyIncome,
    dailyBills,
    netDailyRecurring: dailyIncome - dailyBills,
  };
}

function stepForwardBiMonthlyIso(isoDate: string, scheduleType?: string): string {
  const [y, m, d] = isoDate.split('-').map((n) => parseInt(n, 10));
  if (scheduleType === 'fifteenth_last') {
    if (d < 15) {
      return new Date(Date.UTC(y, m - 1, 15)).toISOString().slice(0, 10);
    }
    const lastDay = new Date(Date.UTC(y, m, 0)).getUTCDate();
    if (d < lastDay) {
      return new Date(Date.UTC(y, m - 1, lastDay)).toISOString().slice(0, 10);
    }
    return new Date(Date.UTC(y, m, 15)).toISOString().slice(0, 10);
  }
  if (d < 15) {
    return new Date(Date.UTC(y, m - 1, 15)).toISOString().slice(0, 10);
  }
  return new Date(Date.UTC(y, m, 1)).toISOString().slice(0, 10);
}

function advanceNextDueDateIso(
  isoDate: string,
  frequency: string,
  interval: number,
  scheduleType?: string
): string {
  const step = Math.max(1, interval || 1);
  const [y, m, d] = isoDate.split('-').map((n) => parseInt(n, 10));
  const dt = new Date(Date.UTC(y, m - 1, d));
  switch (frequency) {
    case 'weekly':
      dt.setUTCDate(dt.getUTCDate() + 7 * step);
      return dt.toISOString().slice(0, 10);
    case 'bi-monthly': {
      let cur = isoDate;
      for (let i = 0; i < step; i++) {
        cur = stepForwardBiMonthlyIso(cur, scheduleType);
      }
      return cur;
    }
    case 'yearly': {
      const targetYear = dt.getUTCFullYear() + step;
      const maxDay = new Date(Date.UTC(targetYear, m, 0)).getUTCDate();
      return new Date(Date.UTC(targetYear, m - 1, Math.min(d, maxDay))).toISOString().slice(0, 10);
    }
    case 'monthly':
    default: {
      const targetMonth = dt.getUTCMonth() + step;
      const targetYear = dt.getUTCFullYear() + Math.floor(targetMonth / 12);
      const normMonth = ((targetMonth % 12) + 12) % 12;
      const maxDay = new Date(Date.UTC(targetYear, normMonth + 1, 0)).getUTCDate();
      return new Date(Date.UTC(targetYear, normMonth, Math.min(d, maxDay))).toISOString().slice(0, 10);
    }
  }
}

/**
 * Restores today's earmarked reserve into the runway starting balance for any earmarked bills
 * disabled in What-If mode when server-side currentTotalValue already has show_earmarks applied.
 */
/**
 * Resolves the starting ISO date for the runway projection so it never begins
 * earlier than the latest known balance point on the trend chart (or today).
 */
export function resolveRunwayStartDate(
  knownDates: ReadonlyArray<string>,
  todayIso: string = getTodayIsoDate()
): string {
  let latest = todayIso;
  for (const raw of knownDates) {
    const iso = raw.slice(0, 10);
    if (iso > latest) latest = iso;
  }
  return latest;
}

export function computeEffectiveRunwayStartBalance(
  currentTotalValue: number,
  recurringTxs: RecurringTransaction[],
  disabledRecurringIds: ReadonlySet<string>,
  showEarmarks: boolean,
  startDateIso: string = getTodayIsoDate()
): number {
  if (!showEarmarks || disabledRecurringIds.size === 0) {
    return currentTotalValue;
  }
  let restored = 0;
  for (const tx of recurringTxs) {
    if (!disabledRecurringIds.has(tx.id)) continue;
    if (tx.earmark && tx.amount < 0) {
      restored += computeBillEarmarkOnDate(tx, startDateIso);
    }
  }
  return roundEarmarkCents(currentTotalValue + restored);
}

function computeRunwayWithDiscreteEarmarks(
  currentTotalValue: number,
  dailyCustomSpend: number,
  recurringTxs: RecurringTransaction[],
  disabledRecurringIds: ReadonlySet<string>,
  startDateIso: string
): RunwayProjectionResult {
  const enabledNonEarmarked = recurringTxs.filter(
    (tx) => !disabledRecurringIds.has(tx.id) && !(tx.earmark && tx.amount < 0)
  );
  const enabledEarmarkedBills = recurringTxs.filter(
    (tx) => !disabledRecurringIds.has(tx.id) && tx.earmark && tx.amount < 0 && Boolean(tx.next_due_date)
  );
  const { dailyIncome, dailyBills: nonEarDailyBills, netDailyRecurring } =
    computeRecurringDailyBreakdown(enabledNonEarmarked);
  const totalBillsAvg = computeRecurringDailyBreakdown(recurringTxs, disabledRecurringIds).dailyBills;
  const smoothDailyDelta = netDailyRecurring - dailyCustomSpend;
  const netDailyChange = smoothDailyDelta - (totalBillsAvg - nonEarDailyBills);

  if (currentTotalValue <= 0) {
    return {
      dailyIncome,
      dailyBills: totalBillsAvg,
      dailyCustomSpend,
      netDailyChange,
      daysUntilZero: 0,
      projectedZeroDate: startDateIso,
      isSustainable: false,
      points: [{ date: startDateIso, totalValue: currentTotalValue }],
    };
  }

  interface ScheduledDue {
    dueIso: string;
    remainder: number;
    fullAmount: number;
    frequency: string;
    interval: number;
    scheduleType?: string;
    isFirstCycle: boolean;
  }

  const queues: ScheduledDue[] = enabledEarmarkedBills.map((b) => {
    const fullAmt = Math.abs(b.amount);
    const earmarkedToday = computeBillEarmarkOnDate(b, startDateIso);
    const scheduleType = b.schedule?.type;
    let dueIso = b.next_due_date!;
    let isFirstCycle = true;
    // If overdue/due today, 100% was already deducted from start balance; advance to the next future cycle.
    let guard = 0;
    while (dueIso <= startDateIso && guard < 500) {
      const nextIso = advanceNextDueDateIso(dueIso, b.frequency, b.interval, scheduleType);
      if (nextIso <= dueIso) break;
      dueIso = nextIso;
      isFirstCycle = false;
      guard++;
    }
    return {
      dueIso,
      remainder: roundEarmarkCents(Math.max(0, fullAmt - earmarkedToday)),
      fullAmount: fullAmt,
      frequency: b.frequency,
      interval: b.interval,
      scheduleType,
      isFirstCycle,
    };
  });

  const maxHorizonDays = 1095; // 3 years discrete simulation
  const dailySnapshots: { date: string; value: number }[] = [
    { date: startDateIso, value: currentTotalValue },
  ];
  let balance = currentTotalValue;
  let zeroDayOffset: number | null = null;

  for (let day = 1; day <= maxHorizonDays; day++) {
    const curDate = addDaysIso(startDateIso, day);
    balance += smoothDailyDelta;
    for (const q of queues) {
      if (q.dueIso === curDate) {
        const drop = q.isFirstCycle ? q.remainder : q.fullAmount;
        balance = roundEarmarkCents(balance - drop);
        q.isFirstCycle = false;
        q.dueIso = advanceNextDueDateIso(q.dueIso, q.frequency, q.interval, q.scheduleType);
      }
    }
    dailySnapshots.push({ date: curDate, value: Math.max(0, balance) });
    if (balance <= 0) {
      zeroDayOffset = day;
      break;
    }
  }

  if (zeroDayOffset === null) {
    const sampleSpan = Math.min(365, dailySnapshots.length - 1);
    const points: RunwayTrajectoryPoint[] = [];
    for (let i = 0; i <= 6; i++) {
      const idx = Math.round((sampleSpan * i) / 6);
      points.push({ date: dailySnapshots[idx].date, totalValue: dailySnapshots[idx].value });
    }
    if (netDailyChange >= -1e-9) {
      return {
        dailyIncome,
        dailyBills: totalBillsAvg,
        dailyCustomSpend,
        netDailyChange,
        daysUntilZero: null,
        projectedZeroDate: null,
        isSustainable: true,
        points,
      };
    }
    const extraDays = Math.max(1, Math.ceil(balance / Math.abs(netDailyChange)));
    const totalDays = maxHorizonDays + extraDays;
    return {
      dailyIncome,
      dailyBills: totalBillsAvg,
      dailyCustomSpend,
      netDailyChange,
      daysUntilZero: totalDays,
      projectedZeroDate: addDaysIso(startDateIso, totalDays),
      isSustainable: false,
      points,
    };
  }

  const steps = Math.min(12, Math.max(2, zeroDayOffset));
  const points: RunwayTrajectoryPoint[] = [];
  for (let i = 0; i <= steps; i++) {
    const idx = Math.round((zeroDayOffset * i) / steps);
    points.push({
      date: dailySnapshots[idx].date,
      totalValue: i === steps ? 0 : dailySnapshots[idx].value,
    });
  }
  return {
    dailyIncome,
    dailyBills: totalBillsAvg,
    dailyCustomSpend,
    netDailyChange,
    daysUntilZero: zeroDayOffset,
    projectedZeroDate: addDaysIso(startDateIso, zeroDayOffset),
    isSustainable: false,
    points,
  };
}

export function computeRunwayProjection(
  currentTotalValue: number,
  customDailySpend: number,
  recurringTxs: RecurringTransaction[],
  disabledRecurringIds: ReadonlySet<string> = new Set(),
  startDateIso: string = getTodayIsoDate(),
  showEarmarks = false
): RunwayProjectionResult {
  const dailyCustomSpend = Math.max(0, Number.isFinite(customDailySpend) ? customDailySpend : 0);
  const hasEnabledEarmarks =
    showEarmarks &&
    recurringTxs.some(
      (tx) => !disabledRecurringIds.has(tx.id) && tx.earmark && tx.amount < 0 && Boolean(tx.next_due_date)
    );
  if (hasEnabledEarmarks) {
    return computeRunwayWithDiscreteEarmarks(
      currentTotalValue,
      dailyCustomSpend,
      recurringTxs,
      disabledRecurringIds,
      startDateIso
    );
  }
  const { dailyIncome, dailyBills, netDailyRecurring } = computeRecurringDailyBreakdown(
    recurringTxs,
    disabledRecurringIds
  );
  const netDailyChange = netDailyRecurring - dailyCustomSpend;

  if (currentTotalValue <= 0) {
    return {
      dailyIncome,
      dailyBills,
      dailyCustomSpend,
      netDailyChange,
      daysUntilZero: 0,
      projectedZeroDate: startDateIso,
      isSustainable: false,
      points: [{ date: startDateIso, totalValue: currentTotalValue }],
    };
  }

  if (netDailyChange >= -1e-9) {
    const horizonDays = 365;
    const points: RunwayTrajectoryPoint[] = [];
    const steps = 6;
    for (let i = 0; i <= steps; i++) {
      const dayOffset = Math.round((horizonDays * i) / steps);
      points.push({
        date: addDaysIso(startDateIso, dayOffset),
        totalValue: currentTotalValue + netDailyChange * dayOffset,
      });
    }
    return {
      dailyIncome,
      dailyBills,
      dailyCustomSpend,
      netDailyChange,
      daysUntilZero: null,
      projectedZeroDate: null,
      isSustainable: true,
      points,
    };
  }

  const dailyBurn = Math.abs(netDailyChange);
  const daysUntilZero = Math.ceil(currentTotalValue / dailyBurn);
  const projectedZeroDate = addDaysIso(startDateIso, daysUntilZero);
  const steps = Math.min(12, Math.max(2, daysUntilZero));
  const points: RunwayTrajectoryPoint[] = [];

  for (let i = 0; i <= steps; i++) {
    const dayOffset = Math.round((daysUntilZero * i) / steps);
    const projected = Math.max(0, currentTotalValue - dailyBurn * dayOffset);
    points.push({
      date: addDaysIso(startDateIso, dayOffset),
      totalValue: i === steps ? 0 : projected,
    });
  }

  return {
    dailyIncome,
    dailyBills,
    dailyCustomSpend,
    netDailyChange,
    daysUntilZero,
    projectedZeroDate,
    isSustainable: false,
    points,
  };
}

export function filterPerspectiveTrendByRange(
  trend: PerspectiveTrendPoint[],
  range: BalanceRange,
  referenceDateIso: string = getTodayIsoDate()
): PerspectiveTrendPoint[] {
  if (range === 'all' || trend.length === 0) return trend;
  const daysMap: Record<Exclude<BalanceRange, 'all'>, number> = {
    '30d': 30,
    '60d': 60,
    '90d': 90,
    '1y': 365,
  };
  const cutoff = addDaysIso(referenceDateIso, -daysMap[range]);
  const filtered = trend.filter((pt) => pt.date >= cutoff);
  return filtered.length > 0 ? filtered : trend.slice(-1);
}

export function buildPerspectiveCategoryRecords(
  accountRecords: AccountRecord[],
  linkedRecurring: RecurringTransaction[],
  disabledRecurringIds: ReadonlySet<string> = new Set(),
  referenceDateIso: string = getTodayIsoDate()
): AccountRecord[] {
  const syntheticRecurring: AccountRecord[] = linkedRecurring
    .filter((tx) => !disabledRecurringIds.has(tx.id))
    .map((tx) => ({
      id: `recurring-${tx.id}`,
      account_id: tx.account_id || 'perspective',
      category_id: tx.category_id ?? null,
      value: -Math.abs(tx.amount),
      date_sent: referenceDateIso,
      date_cleared: referenceDateIso,
      entity: tx.entity,
      description: tx.description || '',
      created_at: tx.created_at,
      updated_at: tx.updated_at,
    }));

  return [...accountRecords, ...syntheticRecurring];
}

export function computePerspectiveCategoryPie(
  accountRecords: AccountRecord[],
  linkedRecurring: RecurringTransaction[],
  categories: Category[],
  range: BalanceRange,
  includeUncategorized: boolean,
  disabledRecurringIds: ReadonlySet<string> = new Set(),
  referenceDateIso: string = getTodayIsoDate()
): CategoryPieSummary {
  const combined = buildPerspectiveCategoryRecords(
    accountRecords,
    linkedRecurring,
    disabledRecurringIds,
    referenceDateIso
  );
  return computeCategoryPieData(combined, categories, range, includeUncategorized, referenceDateIso);
}

export interface XAxisTickLabel {
  x: number;
  label: string;
  anchor: 'start' | 'middle' | 'end';
}

export function buildNonOverlappingXAxisLabels(
  firstTimeMs: number,
  lastTimeMs: number,
  padLeft: number,
  plotWidth: number,
  formatLabelFn: (isoDate: string) => string,
  minSpacingPx: number = 85
): XAxisTickLabel[] {
  if (!Number.isFinite(firstTimeMs) || !Number.isFinite(lastTimeMs)) {
    return [];
  }
  const firstIso = new Date(firstTimeMs).toISOString().slice(0, 10);
  const lastIso = new Date(lastTimeMs).toISOString().slice(0, 10);
  if (lastTimeMs <= firstTimeMs) {
    return [{ x: padLeft + plotWidth / 2, label: formatLabelFn(firstIso), anchor: 'middle' }];
  }

  const maxSlots = Math.max(2, Math.floor(plotWidth / minSpacingPx) + 1);
  const stepCount = Math.min(6, maxSlots - 1);
  const labels: XAxisTickLabel[] = [
    { x: padLeft, label: formatLabelFn(firstIso), anchor: 'start' },
  ];
  const endX = padLeft + plotWidth;

  for (let i = 1; i < stepCount; i++) {
    const ratio = i / stepCount;
    const x = padLeft + ratio * plotWidth;
    const prevX = labels[labels.length - 1].x;
    if (x - prevX < minSpacingPx || endX - x < minSpacingPx) {
      continue;
    }
    const tickIso = new Date(Math.round(firstTimeMs + ratio * (lastTimeMs - firstTimeMs)))
      .toISOString()
      .slice(0, 10);
    const formatted = formatLabelFn(tickIso);
    if (formatted !== labels[labels.length - 1].label && formatted !== formatLabelFn(lastIso)) {
      labels.push({ x, label: formatted, anchor: 'middle' });
    }
  }

  if (endX - labels[labels.length - 1].x >= minSpacingPx) {
    labels.push({ x: endX, label: formatLabelFn(lastIso), anchor: 'end' });
  }
  return labels;
}
