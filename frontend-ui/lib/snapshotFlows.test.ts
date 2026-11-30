import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import {
  buildSnapshotPerformanceSeries,
  computeRunningNetInvestedByFlowId,
  computeSnapshotFlowSummary,
} from './snapshotFlows.ts';
import type { AccountSnapshot, AccountSnapshotFlow } from './types.ts';

function snap(id: string, date: string, value: number): AccountSnapshot {
  return {
    id,
    account_id: 'acc-1',
    value,
    snapshot_date: date,
    created_at: `${date}T12:00:00Z`,
    updated_at: `${date}T12:00:00Z`,
  };
}

function flow(id: string, date: string, amount: number, description = ''): AccountSnapshotFlow {
  return {
    id,
    account_id: 'acc-1',
    amount,
    flow_date: date,
    description,
    created_at: `${date}T12:00:00Z`,
    updated_at: `${date}T12:00:00Z`,
  };
}

describe('snapshotFlows calculations', () => {
  it('incorporates money out into total value and return percent (20k in, 20k out, 5k worth => +5k / +25%)', () => {
    const snapshots = [snap('s1', '2026-06-01', 5000)];
    const flows = [
      flow('f1', '2026-01-01', 10000, 'Deposit 1'),
      flow('f2', '2026-02-01', 10000, 'Deposit 2'),
      flow('f3', '2026-05-01', -20000, 'Withdrawal'),
    ];

    const summary = computeSnapshotFlowSummary(snapshots, flows);
    assert.equal(summary.totalIn, 20000);
    assert.equal(summary.totalOut, 20000);
    assert.equal(summary.netInvested, 0);
    assert.equal(summary.totalAccountValue, 25000);
    assert.equal(summary.netGain, 5000);
    assert.equal(summary.returnPct, 25);
  });

  it('handles house-money withdrawals exceeding deposits cleanly', () => {
    const snapshots = [snap('s1', '2026-06-01', 5000)];
    const flows = [
      flow('f1', '2026-01-01', 20000),
      flow('f2', '2026-05-01', -25000),
    ];

    const summary = computeSnapshotFlowSummary(snapshots, flows);
    assert.equal(summary.netInvested, -5000);
    assert.equal(summary.totalAccountValue, 30000);
    assert.equal(summary.netGain, 10000);
    assert.equal(summary.returnPct, 50);
  });

  it('evaluates cumulative net invested and gain/loss at each snapshot date', () => {
    const snapshots = [
      snap('s1', '2026-01-15', 11000),
      snap('s2', '2026-03-15', 18000),
      snap('s3', '2026-05-15', 12000),
    ];
    const flows = [
      flow('f1', '2026-01-01', 10000),
      flow('f2', '2026-02-01', 5000),
      flow('f3', '2026-04-01', -8000),
      flow('f4', '2026-06-01', 2000), // after last snapshot, should not affect s3
    ];

    const series = buildSnapshotPerformanceSeries(snapshots, flows, 'daily');
    assert.equal(series.length, 3);

    assert.equal(series[0].netInvested, 10000);
    assert.equal(series[0].gainLoss, 1000);
    assert.equal(series[0].returnPct, 10);

    assert.equal(series[1].netInvested, 15000);
    assert.equal(series[1].gainLoss, 3000);
    assert.equal(series[1].returnPct, 20);

    assert.equal(series[2].netInvested, 7000);
    assert.equal(series[2].totalAccountValue, 20000);
    assert.equal(series[2].gainLoss, 5000);
    assert.ok(Math.abs((series[2].returnPct ?? 0) - (5000 / 15000) * 100) < 0.0001);
  });

  it('computes running net invested per flow in chronological order', () => {
    const flows = [
      flow('f2', '2026-02-01', -2000),
      flow('f1', '2026-01-01', 10000),
      flow('f3', '2026-03-01', 3500),
    ];

    const running = computeRunningNetInvestedByFlowId(flows);
    assert.equal(running.get('f1'), 10000);
    assert.equal(running.get('f2'), 8000);
    assert.equal(running.get('f3'), 11500);
  });
});
