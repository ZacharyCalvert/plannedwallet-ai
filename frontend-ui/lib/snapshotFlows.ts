import type { AccountSnapshot, AccountSnapshotFlow } from './types.ts';
import type { RollupPeriod } from './accountTrend.ts';
import { rollupValuesByPeriod } from './accountTrend.ts';

export interface SnapshotFlowSummary {
  totalIn: number;
  totalOut: number;
  netInvested: number;
  latestValuation: number | null;
  latestValuationDate: string | null;
  /** Latest account worth plus cumulative cash withdrawn (total value to the user). */
  totalAccountValue: number | null;
  /** Total Account Value minus Total In (identically: Latest Valuation - Net Invested). */
  netGain: number | null;
  /** Net Gain / Total In as a percentage (null when Total In is 0 or no valuations exist). */
  returnPct: number | null;
}

export interface SnapshotPerformancePoint {
  date: string;
  worth: number;
  totalIn: number;
  totalOut: number;
  netInvested: number;
  totalAccountValue: number;
  gainLoss: number;
  returnPct: number | null;
  sampleCount: number;
  periodLabel: string;
}

export function sortSnapshotFlows(flows: AccountSnapshotFlow[]): AccountSnapshotFlow[] {
  return [...flows].sort((a, b) => {
    const cmp = a.flow_date.localeCompare(b.flow_date);
    if (cmp !== 0) return cmp;
    const createdCmp = (a.created_at || '').localeCompare(b.created_at || '');
    if (createdCmp !== 0) return createdCmp;
    return a.id.localeCompare(b.id);
  });
}

export function sortAccountSnapshots(snapshots: AccountSnapshot[]): AccountSnapshot[] {
  return [...snapshots].sort((a, b) => {
    const cmp = a.snapshot_date.localeCompare(b.snapshot_date);
    if (cmp !== 0) return cmp;
    const createdCmp = (a.created_at || '').localeCompare(b.created_at || '');
    if (createdCmp !== 0) return createdCmp;
    return a.id.localeCompare(b.id);
  });
}

export interface WorthDatePoint {
  date: string;
  value: number;
}

export function computeWorthFlowSummary(
  latestValuation: number | null,
  latestValuationDate: string | null,
  flows: AccountSnapshotFlow[]
): SnapshotFlowSummary {
  let totalIn = 0;
  let totalOut = 0;
  for (const flow of flows) {
    if (flow.amount > 0) {
      totalIn += flow.amount;
    } else if (flow.amount < 0) {
      totalOut += Math.abs(flow.amount);
    }
  }
  const netInvested = totalIn - totalOut;
  const totalAccountValue = latestValuation !== null ? latestValuation + totalOut : null;
  const netGain = totalAccountValue !== null ? totalAccountValue - totalIn : null;
  const returnPct = netGain !== null && totalIn > 0 ? (netGain / totalIn) * 100 : null;

  return {
    totalIn,
    totalOut,
    netInvested,
    latestValuation,
    latestValuationDate,
    totalAccountValue,
    netGain,
    returnPct,
  };
}

export function computeSnapshotFlowSummary(
  snapshots: AccountSnapshot[],
  flows: AccountSnapshotFlow[]
): SnapshotFlowSummary {
  const sortedSnaps = sortAccountSnapshots(snapshots);
  const latest = sortedSnaps.length > 0 ? sortedSnaps[sortedSnaps.length - 1] : null;
  return computeWorthFlowSummary(
    latest ? latest.value : null,
    latest ? latest.snapshot_date : null,
    flows
  );
}

export function computeRunningNetInvestedByFlowId(
  flows: AccountSnapshotFlow[]
): Map<string, number> {
  const sorted = sortSnapshotFlows(flows);
  const map = new Map<string, number>();
  let running = 0;
  for (const flow of sorted) {
    running += flow.amount;
    map.set(flow.id, running);
  }
  return map;
}

/**
 * Evaluates Account Worth, Cumulative Net Invested, and Net Gain/Loss at each dated worth point
 * using all cash flows with flow_date <= point.date.
 */
export function buildWorthPerformanceSeries(
  worthPoints: WorthDatePoint[],
  flows: AccountSnapshotFlow[],
  rollupPeriod: RollupPeriod = 'daily'
): SnapshotPerformancePoint[] {
  const sortedPoints = [...worthPoints].sort((a, b) => a.date.localeCompare(b.date));
  if (sortedPoints.length === 0) return [];
  const sortedFlows = sortSnapshotFlows(flows);

  let flowIdx = 0;
  let cumIn = 0;
  let cumOut = 0;

  const dailyPoints: SnapshotPerformancePoint[] = sortedPoints.map((pt) => {
    while (flowIdx < sortedFlows.length && sortedFlows[flowIdx].flow_date <= pt.date) {
      const amt = sortedFlows[flowIdx].amount;
      if (amt > 0) {
        cumIn += amt;
      } else if (amt < 0) {
        cumOut += Math.abs(amt);
      }
      flowIdx += 1;
    }
    const netInvested = cumIn - cumOut;
    const totalAccountValue = pt.value + cumOut;
    const gainLoss = totalAccountValue - cumIn;
    const returnPct = cumIn > 0 ? (gainLoss / cumIn) * 100 : null;
    return {
      date: pt.date,
      worth: pt.value,
      totalIn: cumIn,
      totalOut: cumOut,
      netInvested,
      totalAccountValue,
      gainLoss,
      returnPct,
      sampleCount: 1,
      periodLabel: pt.date,
    };
  });

  if (rollupPeriod === 'daily') {
    return dailyPoints;
  }

  const worthRolled = rollupValuesByPeriod(dailyPoints, rollupPeriod, (p) => p.date, (p) => p.worth);
  const investedRolled = rollupValuesByPeriod(dailyPoints, rollupPeriod, (p) => p.date, (p) => p.netInvested);
  const inRolled = rollupValuesByPeriod(dailyPoints, rollupPeriod, (p) => p.date, (p) => p.totalIn);
  const outRolled = rollupValuesByPeriod(dailyPoints, rollupPeriod, (p) => p.date, (p) => p.totalOut);

  return worthRolled.map((w, idx) => {
    const netInvested = investedRolled[idx]?.value ?? 0;
    const totalIn = inRolled[idx]?.value ?? 0;
    const totalOut = outRolled[idx]?.value ?? 0;
    const totalAccountValue = w.value + totalOut;
    const gainLoss = w.value - netInvested;
    const returnPct = totalIn > 0 ? (gainLoss / totalIn) * 100 : null;
    return {
      date: w.date,
      worth: w.value,
      totalIn,
      totalOut,
      netInvested,
      totalAccountValue,
      gainLoss,
      returnPct,
      sampleCount: w.sampleCount,
      periodLabel: w.periodLabel,
    };
  });
}

/**
 * Evaluates Account Worth, Cumulative Net Invested, and Net Gain/Loss at each snapshot date
 * using all cash flows with flow_date <= snapshot_date.
 */
export function buildSnapshotPerformanceSeries(
  snapshots: AccountSnapshot[],
  flows: AccountSnapshotFlow[],
  rollupPeriod: RollupPeriod = 'daily'
): SnapshotPerformancePoint[] {
  const sortedSnaps = sortAccountSnapshots(snapshots);
  return buildWorthPerformanceSeries(
    sortedSnaps.map((s) => ({ date: s.snapshot_date, value: s.value })),
    flows,
    rollupPeriod
  );
}
