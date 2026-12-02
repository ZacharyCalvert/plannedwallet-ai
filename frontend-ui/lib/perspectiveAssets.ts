import type { AssetValue, PerspectiveTrendPoint } from './types.ts';
import type { RunwayTrajectoryPoint } from './perspectives.ts';

export interface AssetYAxisScale {
  yMin: number;
  yMax: number;
  ticks: number[];
}

/**
 * Sorts asset valuation datapoints chronologically by value_date (then created_at).
 */
export function sortAssetValuesChronological(values: AssetValue[]): AssetValue[] {
  return [...values].sort((a, b) => {
    const da = a.value_date.slice(0, 10);
    const db = b.value_date.slice(0, 10);
    if (da !== db) return da.localeCompare(db);
    return a.created_at.localeCompare(b.created_at);
  });
}

/**
 * Resolves the latest positive asset unit price on or before `isoDate` using carry-forward.
 * Returns null if no positive valuation exists on or before `isoDate`.
 */
export function lookupAssetPriceOnDate(
  sortedValues: AssetValue[],
  isoDate: string
): number | null {
  const target = isoDate.slice(0, 10);
  let latest: number | null = null;
  for (const v of sortedValues) {
    const vd = v.value_date.slice(0, 10);
    if (vd > target) break;
    if (v.value > 0) {
      latest = v.value;
    }
  }
  return latest;
}

/**
 * Converts USD perspective trend points into units of the given asset using carry-forward
 * valuations on or before each date. Points prior to the asset's first positive valuation are omitted.
 */
export function convertTrendToAssetUnits(
  trend: PerspectiveTrendPoint[],
  assetValues: AssetValue[]
): PerspectiveTrendPoint[] {
  if (trend.length === 0 || assetValues.length === 0) return [];
  const sorted = sortAssetValuesChronological(assetValues);
  const out: PerspectiveTrendPoint[] = [];
  for (const pt of trend) {
    const price = lookupAssetPriceOnDate(sorted, pt.date);
    if (price === null || price <= 0) continue;
    out.push({
      date: pt.date,
      total_value: pt.total_value / price,
    });
  }
  return out;
}

/**
 * Converts projected USD runway points into units of the selected asset using the latest
 * known positive asset valuation carried forward.
 */
export function convertRunwayToAssetUnits(
  points: RunwayTrajectoryPoint[],
  assetValues: AssetValue[]
): RunwayTrajectoryPoint[] {
  if (points.length === 0 || assetValues.length === 0) return [];
  const sorted = sortAssetValuesChronological(assetValues);
  const out: RunwayTrajectoryPoint[] = [];
  for (const pt of points) {
    const price = lookupAssetPriceOnDate(sorted, pt.date);
    if (price === null || price <= 0) continue;
    out.push({
      date: pt.date,
      totalValue: pt.totalValue / price,
    });
  }
  return out;
}

/**
 * Computes nice fractional or integer Y-axis ticks suitable for asset unit counts (e.g., 0.25 BTC or 150 shares).
 */
export function computeAssetYAxisScale(minVal: number, maxVal: number): AssetYAxisScale {
  if (!Number.isFinite(minVal) || !Number.isFinite(maxVal)) {
    return { yMin: 0, yMax: 1, ticks: [0, 0.25, 0.5, 0.75, 1] };
  }
  let lo = minVal;
  let hi = maxVal;
  if (lo === hi) {
    const pad = Math.abs(lo) > 0 ? Math.abs(lo) * 0.1 : 1;
    lo -= pad;
    hi += pad;
  } else {
    const pad = (hi - lo) * 0.08;
    lo -= pad;
    hi += pad;
  }
  if (minVal >= 0 && lo < 0) lo = 0;
  if (maxVal <= 0 && hi > 0) hi = 0;

  const span = hi - lo || 1;
  const rawStep = span / 4;
  const mag = Math.pow(10, Math.floor(Math.log10(rawStep)));
  const norm = rawStep / mag;
  const niceNorm = norm <= 1 ? 1 : norm <= 2 ? 2 : norm <= 5 ? 5 : 10;
  const step = niceNorm * mag;

  const yMin = Math.floor(lo / step) * step;
  const yMax = Math.ceil(hi / step) * step;
  const ticks: number[] = [];
  const count = Math.max(1, Math.round((yMax - yMin) / step));
  for (let i = 0; i <= count; i++) {
    ticks.push(Number((yMin + i * step).toPrecision(10)));
  }
  return { yMin, yMax: ticks[ticks.length - 1], ticks };
}

/**
 * Formats an asset-denominated value with adaptive decimal precision (e.g. "0.5421 BTC" or "125.40 DJIA").
 */
export function formatAssetUnitAmount(val: number, assetLabel: string): string {
  const clean = Object.is(val, -0) ? 0 : val;
  const abs = Math.abs(clean);
  const maxDecimals = abs > 0 && abs < 10 ? 4 : 2;
  const minDecimals = abs > 0 && abs < 10 ? 2 : 2;
  const formatted = clean.toLocaleString('en-US', {
    minimumFractionDigits: minDecimals,
    maximumFractionDigits: maxDecimals,
  });
  return `${formatted} ${assetLabel}`;
}

/**
 * Formats a compact Y-axis tick label for asset-denominated charts.
 */
export function formatAssetYAxisTick(val: number): string {
  const clean = Object.is(val, -0) ? 0 : val;
  const abs = Math.abs(clean);
  if (abs === 0) return '0';
  const maxDecimals = abs < 10 ? 4 : abs < 100 ? 2 : 0;
  return clean.toLocaleString('en-US', {
    minimumFractionDigits: 0,
    maximumFractionDigits: maxDecimals,
  });
}
