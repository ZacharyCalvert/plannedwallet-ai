import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import {
  computeAssetYAxisScale,
  convertRunwayToAssetUnits,
  convertTrendToAssetUnits,
  formatAssetUnitAmount,
  formatAssetYAxisTick,
  lookupAssetPriceOnDate,
} from './perspectiveAssets.ts';
import type { AssetValue, PerspectiveTrendPoint } from './types.ts';

function makeVal(date: string, value: number): AssetValue {
  return {
    id: `v-${date}`,
    asset_id: 'asset-1',
    value,
    value_date: date,
    created_at: `${date}T12:00:00Z`,
    updated_at: `${date}T12:00:00Z`,
  };
}

describe('perspectiveAssets helpers', () => {
  it('carries forward latest positive valuation on or before each trend date', () => {
    const vals = [makeVal('2026-11-15', 200), makeVal('2026-11-10', 100)];
    assert.equal(lookupAssetPriceOnDate(vals, '2026-11-09'), null);

    const trend: PerspectiveTrendPoint[] = [
      { date: '2026-11-09', total_value: 10000 }, // before first valuation -> omitted
      { date: '2026-11-10', total_value: 10000 }, // 10000 / 100 = 100
      { date: '2026-11-12', total_value: 12000 }, // carry-forward 100 -> 120
      { date: '2026-11-15', total_value: 12000 }, // new price 200 -> 60
    ];

    const converted = convertTrendToAssetUnits(trend, vals);
    assert.deepEqual(converted, [
      { date: '2026-11-10', total_value: 100 },
      { date: '2026-11-12', total_value: 120 },
      { date: '2026-11-15', total_value: 60 },
    ]);
  });

  it('converts runway projection points using latest asset valuation', () => {
    const vals = [makeVal('2026-11-20', 50000)];
    const proj = convertRunwayToAssetUnits(
      [
        { date: '2026-11-21', totalValue: 25000 },
        { date: '2026-11-22', totalValue: 50000 },
      ],
      vals
    );
    assert.deepEqual(proj, [
      { date: '2026-11-21', totalValue: 0.5 },
      { date: '2026-11-22', totalValue: 1 },
    ]);
  });

  it('computes fractional Y-axis scales and formats asset unit labels cleanly', () => {
    const scale = computeAssetYAxisScale(0.45, 0.62);
    assert.ok(scale.yMin <= 0.45);
    assert.ok(scale.yMax >= 0.62);
    assert.ok(scale.ticks.length >= 3);

    assert.equal(formatAssetUnitAmount(0.5421, 'BTC'), '0.5421 BTC');
    assert.equal(formatAssetUnitAmount(125.5, 'DJIA'), '125.50 DJIA');
    assert.equal(formatAssetYAxisTick(0.5), '0.5');
    assert.equal(formatAssetYAxisTick(1250), '1,250');
  });
});
