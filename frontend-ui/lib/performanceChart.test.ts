import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import {
  computePerformanceChartGeometry,
  computePerformanceMetrics,
  filterWorthPointsByRange,
} from './performanceChart.ts';
import type { SnapshotPerformancePoint } from './snapshotFlows.ts';

function pt(date: string, worth: number, netInvested: number, gainLoss: number): SnapshotPerformancePoint {
  return {
    date,
    periodLabel: date,
    worth,
    totalIn: netInvested,
    totalOut: 0,
    totalAccountValue: worth,
    netInvested,
    gainLoss,
    returnPct: netInvested > 0 ? (gainLoss / netInvested) * 100 : null,
    sampleCount: 1,
  };
}

describe('performanceChart helpers', () => {
  it('filters dated points by lookback range relative to latest date', () => {
    const pts = [
      { date: '2025-01-01', value: 100 },
      { date: '2026-01-01', value: 200 },
      { date: '2026-01-20', value: 250 },
    ];
    const last30 = filterWorthPointsByRange(pts, '30d');
    assert.strictEqual(last30.length, 2);
    assert.strictEqual(last30[0].date, '2026-01-01');
  });

  it('computes worth and gain/loss metrics accurately', () => {
    const series = [pt('2026-01-01', 1000, 1000, 0), pt('2026-02-01', 1250, 1000, 250)];
    const worthMetrics = computePerformanceMetrics(series, 'worth_vs_invested');
    assert.ok(worthMetrics);
    assert.strictEqual(worthMetrics.change, 250);
    assert.strictEqual(worthMetrics.pctChange, 25);
    assert.strictEqual(worthMetrics.minVal, 1000);
    assert.strictEqual(worthMetrics.maxVal, 1250);
  });

  it('generates SVG paths and zero baseline in gain_loss mode', () => {
    const series = [pt('2026-01-01', 900, 1000, -100), pt('2026-02-01', 1200, 1000, 200)];
    const geom = computePerformanceChartGeometry(series, 'gain_loss', true, '#7c3aed');
    assert.ok(geom);
    assert.strictEqual(geom.strokeColor, '#10b981');
    assert.ok(geom.zeroY !== null);
    assert.strictEqual(geom.investedPath, '');
    assert.ok(geom.linePath.includes('M') && geom.linePath.includes('L'));
  });
});
