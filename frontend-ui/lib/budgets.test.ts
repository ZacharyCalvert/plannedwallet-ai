import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import {
  computeBudgetDailyRates,
  computeBudgetWindowSlice,
  computeRecurringChangeBudgetImpacts,
  getAvailableBudgetWindows,
  isBudgetEligibleAccount,
} from './budgets.ts';
import type { Budget, BudgetDailyPoint } from './budgetTypes.ts';
import type { RecurringTransaction } from './types.ts';

function makePoint(date: string, dailyLimit: number, spend: number, inc = 100, bills = 50): BudgetDailyPoint {
  return {
    date,
    daily_limit: dailyLimit,
    daily_income: inc,
    daily_bills: bills,
    spend,
    day_variance: dailyLimit - spend,
    cumulative_variance: 0,
    cumulative_net_savings: 0,
    under_budget_daily: spend <= dailyLimit,
    under_budget_cumulative: true,
  };
}

describe('Budgets Helpers', () => {
  it('filters eligible transactional accounts only', () => {
    assert.equal(isBudgetEligibleAccount({ type: 'checking' }), true);
    assert.equal(isBudgetEligibleAccount({ type: 'savings' }), true);
    assert.equal(isBudgetEligibleAccount({ type: 'credit card' }), true);
    assert.equal(isBudgetEligibleAccount({ type: 'snapshot' }), false);
    assert.equal(isBudgetEligibleAccount({ type: 'asset' }), false);
  });

  it('progressively reveals 60d, 90d, 1y, and all windows as budget ages', () => {
    assert.deepEqual(getAvailableBudgetWindows(15), ['30d']);
    assert.deepEqual(getAvailableBudgetWindows(30), ['30d']);
    assert.deepEqual(getAvailableBudgetWindows(45), ['30d', '60d', 'all']);
    assert.deepEqual(getAvailableBudgetWindows(75), ['30d', '60d', '90d', 'all']);
    assert.deepEqual(getAvailableBudgetWindows(120), ['30d', '60d', '90d', '1y', 'all']);
  });

  it('starts window calculations fresh at $0 on day 1 of selected window and supports both daily & cumulative modes', () => {
    const pts: BudgetDailyPoint[] = [];
    // Days 1..10: huge overspend (-$500 total before the 30-day window)
    for (let i = 1; i <= 10; i++) {
      pts.push(makePoint(`2026-01-${String(i).padStart(2, '0')}`, 50, 100));
    }
    // Days 11..40 (30 days): day 11 saves $50 (spend 0), day 12 spends $80 (fails daily, stays cumulative >= 0!)
    pts.push(makePoint('2026-01-11', 50, 0));
    pts.push(makePoint('2026-01-12', 50, 80));
    for (let i = 13; i <= 40; i++) {
      const day = i <= 31 ? `2026-01-${String(i).padStart(2, '0')}` : `2026-02-${String(i - 31).padStart(2, '0')}`;
      pts.push(makePoint(day, 50, 40)); // +$10/day
    }

    const slice30 = computeBudgetWindowSlice(pts, '30d');
    assert.equal(slice30.totalDays, 30);
    // Day 11 (+50), Day 12 (-30 -> cum +20), Days 13..40 (28 * +10 = +280) => total +300 (old -$500 excluded!)
    assert.equal(slice30.totalVariance, 300);
    assert.equal(slice30.daysUnderDaily, 29);
    assert.equal(slice30.daysFailedDaily, 1);
    assert.equal(slice30.daysUnderCumulative, 30);
    assert.equal(slice30.daysFailedCumulative, 0);
    assert.equal(slice30.points[0].cumulative_variance, 50);
  });

  it('computes recurring daily rates and flags budgets needing explicit custom limit when bills exceed income', () => {
    const rates = computeBudgetDailyRates([
      { amount: 3650, frequency: 'yearly', interval: 1 },
      { amount: -70, frequency: 'weekly', interval: 1 },
    ]);
    assert.equal(rates.dailyIncome, 10);
    assert.equal(rates.dailyBills, 10);

    const budget: Budget = {
      id: 'b-1',
      user_id: 'u-1',
      name: 'Household',
      description: '',
      start_date: '2026-01-01',
      custom_daily_spend: null,
      daily_income: 100,
      daily_bills: 40,
      daily_spend_limit: 60,
      account_ids: ['a-1'],
      recurring_transaction_ids: ['inc-1', 'bill-1'],
      created_at: '',
      updated_at: '',
    };
    const txs: RecurringTransaction[] = [
      {
        id: 'inc-1', user_id: 'u-1', account_id: null, category_id: null,
        amount: 36500, last_date_applied: null, frequency: 'yearly', interval: 1, schedule: null,
        name: 'Pay', entity: 'Employer', description: '', reminder: false, notify_days: null,
        earmark: false, cycle_start_date: null, earmarked_amount: 0,
        next_due_date: null, days_until_due: null, due_status: 'scheduled',
        created_at: '', updated_at: '',
      },
      {
        id: 'bill-1', user_id: 'u-1', account_id: null, category_id: null,
        amount: -14600, last_date_applied: null, frequency: 'yearly', interval: 1, schedule: null,
        name: 'Rent', entity: 'Landlord', description: '', reminder: false, notify_days: null,
        earmark: false, cycle_start_date: null, earmarked_amount: 0,
        next_due_date: null, days_until_due: null, due_status: 'scheduled',
        created_at: '', updated_at: '',
      },
    ];

    // Raising Rent from $14,600/yr ($40/day) to $40,150/yr ($110/day) exceeds $100/day income
    const impacts = computeRecurringChangeBudgetImpacts(budgetsFrom(budget), txs, 'bill-1', {
      amount: -40150,
      frequency: 'yearly',
      interval: 1,
    });
    assert.equal(impacts.length, 1);
    assert.equal(impacts[0].billsExceedIncome, true);
    assert.equal(impacts[0].requiresCustomLimit, true);
    assert.equal(impacts[0].newAutoLimit, null);

    // Deleting income also flags requiresCustomLimit
    const delImpacts = computeRecurringChangeBudgetImpacts(budgetsFrom(budget), txs, 'inc-1', null);
    assert.equal(delImpacts[0].requiresCustomLimit, true);
  });
});

function budgetsFrom(b: Budget): Budget[] {
  return [b];
}
