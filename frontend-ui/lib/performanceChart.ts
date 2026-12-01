import type { SnapshotPerformancePoint } from './snapshotFlows.ts';

export type PerformanceChartMode = 'worth_vs_invested' | 'gain_loss';
export type PerformanceRangeFilter = 'all' | '30d' | '60d' | '90d' | '1y';

export interface DatedWorthPoint {
  date: string;
  value: number;
}

export interface PerformanceMetrics {
  first: SnapshotPerformancePoint;
  latest: SnapshotPerformancePoint;
  change: number;
  pctChange: number;
  minVal: number;
  maxVal: number;
}

export interface PerformancePlotPoint {
  x: number;
  y: number;
  investedY: number;
  primaryVal: number;
  point: SnapshotPerformancePoint;
  index: number;
}

export interface PerformanceChartGeometry {
  points: PerformancePlotPoint[];
  linePath: string;
  investedPath: string;
  areaPath: string;
  gridLines: { y: number; val: number }[];
  zeroY: number | null;
  strokeColor: string;
}

export const PERF_SVG_WIDTH = 840;
export const PERF_SVG_HEIGHT = 340;
export const PERF_PAD_LEFT = 85;
export const PERF_PAD_RIGHT = 45;
export const PERF_PAD_TOP = 30;
export const PERF_PAD_BOTTOM = 45;
export const PERF_PLOT_WIDTH = PERF_SVG_WIDTH - PERF_PAD_LEFT - PERF_PAD_RIGHT;
export const PERF_PLOT_HEIGHT = PERF_SVG_HEIGHT - PERF_PAD_TOP - PERF_PAD_BOTTOM;

const RANGE_DAYS: Record<Exclude<PerformanceRangeFilter, 'all'>, number> = {
  '30d': 30,
  '60d': 60,
  '90d': 90,
  '1y': 365,
};

export function filterWorthPointsByRange(
  sorted: DatedWorthPoint[],
  rangeFilter: PerformanceRangeFilter
): DatedWorthPoint[] {
  if (rangeFilter === 'all' || sorted.length === 0) return sorted;
  const latestDate = new Date(sorted[sorted.length - 1].date);
  const cutoff = new Date(latestDate);
  cutoff.setDate(cutoff.getDate() - RANGE_DAYS[rangeFilter]);
  const cutoffStr = cutoff.toISOString().split('T')[0];
  const result = sorted.filter((s) => s.date >= cutoffStr);
  return result.length > 0 ? result : sorted;
}

export function computePerformanceMetrics(
  series: SnapshotPerformancePoint[],
  mode: PerformanceChartMode
): PerformanceMetrics | null {
  if (series.length === 0) return null;
  const first = series[0];
  const latest = series[series.length - 1];
  const change = latest.worth - first.worth;
  const pctChange = first.worth !== 0 ? (change / Math.abs(first.worth)) * 100 : 0;

  let minVal = mode === 'gain_loss' ? series[0].gainLoss : series[0].worth;
  let maxVal = minVal;
  for (const s of series) {
    const v = mode === 'gain_loss' ? s.gainLoss : s.worth;
    if (v < minVal) minVal = v;
    if (v > maxVal) maxVal = v;
  }
  return { first, latest, change, pctChange, minVal, maxVal };
}

function computeYBounds(
  series: SnapshotPerformancePoint[],
  mode: PerformanceChartMode,
  hasFlows: boolean
): { yMin: number; yMax: number } {
  let minVal = mode === 'gain_loss' ? series[0].gainLoss : series[0].worth;
  let maxVal = minVal;
  for (const s of series) {
    if (mode === 'gain_loss') {
      if (s.gainLoss < minVal) minVal = s.gainLoss;
      if (s.gainLoss > maxVal) maxVal = s.gainLoss;
    } else {
      if (s.worth < minVal) minVal = s.worth;
      if (s.worth > maxVal) maxVal = s.worth;
      if (hasFlows) {
        if (s.netInvested < minVal) minVal = s.netInvested;
        if (s.netInvested > maxVal) maxVal = s.netInvested;
      }
    }
  }
  if (mode === 'gain_loss') {
    if (minVal > 0) minVal = 0;
    if (maxVal < 0) maxVal = 0;
  }
  if (minVal === maxVal) {
    return {
      yMin: minVal > 0 ? minVal * 0.9 : minVal - 100,
      yMax: maxVal > 0 ? maxVal * 1.1 : maxVal + 100,
    };
  }
  const margin = (maxVal - minVal) * 0.12;
  return { yMin: minVal - margin, yMax: maxVal + margin };
}

export function computePerformanceChartGeometry(
  series: SnapshotPerformancePoint[],
  mode: PerformanceChartMode,
  hasFlows: boolean,
  accentColor: string
): PerformanceChartGeometry | null {
  if (series.length === 0) return null;

  const { yMin, yMax } = computeYBounds(series, mode, hasFlows);
  const yRange = yMax - yMin;
  const toY = (val: number) =>
    PERF_PAD_TOP + PERF_PLOT_HEIGHT - ((val - yMin) / (yRange || 1)) * PERF_PLOT_HEIGHT;

  const firstTime = new Date(series[0].date).getTime();
  const lastTime = new Date(series[series.length - 1].date).getTime();
  const timeSpan = lastTime - firstTime;

  const points: PerformancePlotPoint[] = series.map((s, idx) => {
    let x = PERF_PAD_LEFT;
    if (series.length === 1) {
      x = PERF_PAD_LEFT + PERF_PLOT_WIDTH / 2;
    } else if (timeSpan > 0) {
      const t = new Date(s.date).getTime();
      x = PERF_PAD_LEFT + ((t - firstTime) / timeSpan) * PERF_PLOT_WIDTH;
    } else {
      x = PERF_PAD_LEFT + (idx / (series.length - 1)) * PERF_PLOT_WIDTH;
    }
    const primaryVal = mode === 'gain_loss' ? s.gainLoss : s.worth;
    return {
      x,
      y: toY(primaryVal),
      investedY: toY(s.netInvested),
      primaryVal,
      point: s,
      index: idx,
    };
  });

  const linePath = points.reduce(
    (acc, pt, i) => `${acc} ${i === 0 ? 'M' : 'L'} ${pt.x.toFixed(1)} ${pt.y.toFixed(1)}`,
    ''
  );
  const investedPath =
    hasFlows && mode === 'worth_vs_invested'
      ? points.reduce(
          (acc, pt, i) =>
            `${acc} ${i === 0 ? 'M' : 'L'} ${pt.x.toFixed(1)} ${pt.investedY.toFixed(1)}`,
          ''
        )
      : '';

  const firstPt = points[0];
  const lastPt = points[points.length - 1];
  const zeroY = yMin <= 0 && yMax >= 0 ? toY(0) : null;
  const baselineY =
    mode === 'gain_loss' && zeroY !== null ? zeroY : PERF_PAD_TOP + PERF_PLOT_HEIGHT;
  const areaPath = `${linePath} L ${lastPt.x.toFixed(1)} ${baselineY.toFixed(1)} L ${firstPt.x.toFixed(1)} ${baselineY.toFixed(1)} Z`;

  const gridLines = [0, 0.333, 0.666, 1].map((ratio) => ({
    y: PERF_PAD_TOP + PERF_PLOT_HEIGHT - ratio * PERF_PLOT_HEIGHT,
    val: yMin + ratio * yRange,
  }));

  const latestGain = series[series.length - 1].gainLoss;
  const strokeColor =
    mode === 'gain_loss' ? (latestGain >= 0 ? '#10b981' : '#ef4444') : accentColor;

  return { points, linePath, investedPath, areaPath, gridLines, zeroY, strokeColor };
}
