import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import {
  applyEarmarksToAccountSeries,
  computeAccountEarmarkSummary,
  computeBillEarmarkOnDate,
} from './earmarks.ts';
import {
  computeEffectiveRunwayStartBalance,
  computeRunwayProjection,
} from './perspectives.ts';
import type { RecurringTransaction } from './types.ts';

function makeBill(overrides: Partial<RecurringTransaction> = {}): RecurringTransaction {
  return {
    id: 'b-1',
    user_id: 'u-1',
    account_id: 'a-1',
    category_id: null,
    amount: -3650,
    last_date_applied: '2026-01-01',
    frequency: 'yearly',
    interval: 1,
    schedule: { type: 'month_day', scope: 'year', month: 1, day: 1 },
    name: 'Property Tax',
    entity: 'County Tax Collector',
    description: 'Annual property tax',
    reminder: true,
    notify_days: 30,
    earmark: true,
    cycle_start_date: '2026-01-01',
    earmarked_amount: 3330,
    next_due_date: '2027-01-01',
    due_status: 'scheduled',
    days_until_due: 32,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    ...overrides,
  };
}

describe('Bill Earmarking Helpers', () => {
  it('computes (365 - 32) / 365 * bill for annual Jan 1 property tax and clamps 0%..100%', () => {
    const bill = makeBill();
    assert.strictEqual(computeBillEarmarkOnDate(bill, '2026-11-30'), 3330);
    assert.strictEqual(computeBillEarmarkOnDate(bill, '2026-01-01'), 0);
    assert.strictEqual(computeBillEarmarkOnDate(bill, '2025-12-15'), 0);
    assert.strictEqual(computeBillEarmarkOnDate(bill, '2027-01-01'), 3650);
    assert.strictEqual(computeBillEarmarkOnDate(bill, '2027-02-01'), 3650); // clamped at 100%

    // Positive income never earmarked even if flag forced
    assert.strictEqual(
      computeBillEarmarkOnDate(makeBill({ amount: 1500, earmark: true }), '2026-11-30'),
      0
    );
    // Unscheduled (no cycle bounds) => $0.00
    assert.strictEqual(
      computeBillEarmarkOnDate(
        makeBill({ cycle_start_date: null, next_due_date: null }),
        '2026-11-30'
      ),
      0
    );
  });

  it('summarizes itemized account earmarks and reduces only the active cycle in account trend', () => {
    const bills = [
      makeBill({ id: 'b-1', name: 'Property Tax', amount: -3650 }),
      makeBill({ id: 'b-2', earmark: false, amount: -500 }),
    ];
    const summary = computeAccountEarmarkSummary(bills, '2026-11-30');
    assert.strictEqual(summary.totalEarmarked, 3330);
    assert.strictEqual(summary.items.length, 1);
    assert.strictEqual(summary.items[0].amount, 3330);

    const series = [
      { date: '2025-12-01', balance: 5000, delta: 5000, transactionCount: 1 },
      { date: '2026-01-01', balance: 5000, delta: 0, transactionCount: 0 },
      { date: '2026-11-30', balance: 5000, delta: 0, transactionCount: 0 },
    ];
    const adj = applyEarmarksToAccountSeries(series, bills, '2026-11-30');
    assert.strictEqual(adj[0].balance, 5000); // pre-cycle untouched
    assert.strictEqual(adj[1].balance, 5000); // 0% on cycle start
    assert.strictEqual(adj[adj.length - 1].date, '2026-11-30');
    assert.strictEqual(adj[adj.length - 1].balance, 1670); // 5000 - 3330
  });

  it('projects discrete remainder on next due date and full bill on future cycles when showEarmarks=true', () => {
    // Today = 2026-11-30, currentTotal already earmarked = 5000 - 3330 = 1670
    // Due 2027-01-01 (32 days later): remainder = 3650 - 3330 = 320
    // Custom daily spend = 50/day => hits 0 before 32 days (day 34 without bill, wait: 32*50=1600 -> 70 left on day 32 minus 320 remainder => 0 on day 32!)
    const tax = makeBill();
    const res = computeRunwayProjection(1670, 50, [tax], new Set(), '2026-11-30', true);
    assert.strictEqual(res.isSustainable, false);
    assert.strictEqual(res.daysUntilZero, 32);
    assert.strictEqual(res.projectedZeroDate, '2027-01-01');
  });

  it('handles leap-year 366-day cycle math and future-dated pre-entered account records', () => {
    const leapTax = makeBill({
      amount: -3660,
      last_date_applied: '2028-01-01',
      cycle_start_date: '2028-01-01',
      next_due_date: '2029-01-01',
    });
    // 2028-07-01 is 182 days into a 366-day leap year => 182/366 * 3660 = 1820
    assert.strictEqual(computeBillEarmarkOnDate(leapTax, '2028-07-01'), 1820);

    // Multiple earmarked bills + pre-entered future record (clamped at todayEarmark, no future accrual)
    const monthlyBill = makeBill({
      id: 'b-2',
      name: 'Trash Service',
      amount: -300,
      frequency: 'monthly',
      cycle_start_date: '2028-06-01',
      next_due_date: '2028-07-01',
    });
    const series = [
      { date: '2027-12-15', balance: 6000, delta: 6000, transactionCount: 1 },
      { date: '2028-01-01', balance: 6000, delta: 0, transactionCount: 0 },
      { date: '2028-07-01', balance: 6000, delta: 0, transactionCount: 0 },
      { date: '2028-07-10', balance: 5900, delta: -100, transactionCount: 1 },
    ];
    const adj = applyEarmarksToAccountSeries(series, [leapTax, monthlyBill], '2028-07-01');
    const byDate = new Map(adj.map((p) => [p.date, p.balance]));
    assert.strictEqual(byDate.get('2027-12-15'), 6000);
    assert.strictEqual(byDate.get('2028-01-01'), 6000);
    // On 2028-07-01: leapTax=1820 + monthlyBill=300 (due today => 100%) = 2120
    assert.strictEqual(byDate.get('2028-07-01'), 3880);
    // Future pre-entered point keeps todayEarmark=2120 without accruing future earmarks
    assert.strictEqual(byDate.get('2028-07-10'), 3780);
  });

  it('advances multi-cycle overdue bills cleanly in discrete runway and extrapolates >3yr burns', () => {
    // Monthly bill 2 cycles overdue (next_due_date 2026-09-15, today 2026-11-30)
    // Next future cycle after 2026-11-30 must be 2026-12-15 (day 15), dropping full $1000!
    const overdueMonthly = makeBill({
      id: 'b-over',
      amount: -1000,
      frequency: 'monthly',
      interval: 1,
      cycle_start_date: '2026-08-15',
      next_due_date: '2026-09-15',
    });
    const resOverdue = computeRunwayProjection(800, 0, [overdueMonthly], new Set(), '2026-11-30', true);
    assert.strictEqual(resOverdue.isSustainable, false);
    assert.strictEqual(resOverdue.daysUntilZero, 15);
    assert.strictEqual(resOverdue.projectedZeroDate, '2026-12-15');

    // Slow burn exceeding 3-year discrete simulation horizon must NOT falsely report isSustainable=true
    const yearlyTax = makeBill({ amount: -3650 });
    const resLong = computeRunwayProjection(500000, 100, [yearlyTax], new Set(), '2026-11-30', true);
    assert.strictEqual(resLong.isSustainable, false);
    assert.ok(resLong.daysUntilZero !== null && resLong.daysUntilZero > 1095);
    assert.ok(resLong.projectedZeroDate !== null);

    // Positive net daily cashflow remains sustainable
    const salary = makeBill({
      id: 'inc-1',
      amount: 10000,
      frequency: 'monthly',
      earmark: false,
      cycle_start_date: null,
      next_due_date: null,
    });
    const resSust = computeRunwayProjection(50000, 10, [yearlyTax, salary], new Set(), '2026-11-30', true);
    assert.strictEqual(resSust.isSustainable, true);
    assert.strictEqual(resSust.daysUntilZero, null);
  });

  it('steps bi-monthly discrete runway accurately and restores What-If disabled earmarks', () => {
    const biBill = makeBill({
      id: 'b-bi',
      amount: -500,
      frequency: 'bi-monthly',
      interval: 1,
      schedule: { type: 'fifteenth_last', scope: 'bi-monthly' },
      cycle_start_date: '2026-02-15',
      next_due_date: '2026-02-28',
    });
    // Start on 2026-02-28 (overdue/due today => 100% already deducted). Next due is 2026-03-15 (day 15), then 2026-03-31 (day 31).
    const resBi = computeRunwayProjection(750, 0, [biBill], new Set(), '2026-02-28', true);
    assert.strictEqual(resBi.isSustainable, false);
    assert.strictEqual(resBi.daysUntilZero, 31);
    assert.strictEqual(resBi.projectedZeroDate, '2026-03-31');

    // What-If: server current_total_value = 5000 - 3330 = 1670 with show_earmarks=true.
    // Disabling the earmarked bill must restore 3330 back to 5000!
    const tax = makeBill();
    const restored = computeEffectiveRunwayStartBalance(
      1670,
      [tax],
      new Set([tax.id]),
      true,
      '2026-11-30'
    );
    assert.strictEqual(restored, 5000);
    // When showEarmarks=false, no restoration happens
    assert.strictEqual(
      computeEffectiveRunwayStartBalance(5000, [tax], new Set([tax.id]), false, '2026-11-30'),
      5000
    );
  });
});
