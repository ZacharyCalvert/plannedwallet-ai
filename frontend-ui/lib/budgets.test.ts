import { describe, it } from 'node:test';
import assert from 'node:assert';
import type { Account, AccountRecord, Budget, Category, RecurringTransaction } from './types.ts';
import { computeBudgetSpendSummary, computeRecommendedDailySpend } from './budgets.ts';

describe('budgets helpers', () => {
  it('computes 7d spend saved from $0, days on budget, total savings, and excludes income + excluded categories', () => {
    const accounts: Account[] = [
      { id: 'acc-1', admin_id: 'u-1', name: 'Main Checking', type: 'checking', description: '', created_at: '', updated_at: '' },
      { id: 'acc-2', admin_id: 'u-1', name: 'Rewards Card', type: 'credit card', description: '', created_at: '', updated_at: '' },
    ];
    const categories: Category[] = [
      { id: 'cat-rent', user_id: null, name: 'Housing', is_default: true, created_at: '', updated_at: '' },
      { id: 'cat-food', user_id: null, name: 'Groceries', is_default: true, created_at: '', updated_at: '' },
    ];
    const budget: Budget = {
      id: 'b-1',
      user_id: 'u-1',
      name: 'Daily Discretionary',
      description: '',
      budget_type: 'spend',
      daily_spend_limit: 50,
      account_ids: ['acc-1', 'acc-2'],
      excluded_category_ids: ['cat-rent'],
      created_at: '',
      updated_at: '',
    };
    const recordsByAccountId: Record<string, AccountRecord[]> = {
      'acc-1': [
        { id: 'r-inc', account_id: 'acc-1', value: 1000, date_sent: '2026-04-14', date_cleared: null, entity: 'Employer', description: 'Payroll', created_at: '2026-04-14T10:00:00Z', updated_at: '' },
        { id: 'r-rent', account_id: 'acc-1', value: -500, date_sent: '2026-04-14', date_cleared: null, entity: 'Landlord', description: 'Rent', category_id: 'cat-rent', created_at: '2026-04-14T11:00:00Z', updated_at: '' },
        { id: 'r-old', account_id: 'acc-1', value: -99, date_sent: '2026-04-01', date_cleared: null, entity: 'Old Store', description: 'Too old', created_at: '2026-04-01T10:00:00Z', updated_at: '' },
      ],
      'acc-2': [
        { id: 'r-food', account_id: 'acc-2', value: -30, date_sent: '2026-04-14', date_cleared: null, entity: 'Corner Grocery', description: 'Produce', category_id: 'cat-food', created_at: '2026-04-14T12:00:00Z', updated_at: '' },
        { id: 'r-dine', account_id: 'acc-2', value: -80, date_sent: '2026-04-15', date_cleared: null, entity: 'Bistro', description: 'Dinner', created_at: '2026-04-15T19:00:00Z', updated_at: '' },
      ],
    };

    const summary = computeBudgetSpendSummary(budget, '7d', recordsByAccountId, accounts, categories, '2026-04-15');
    assert.strictEqual(summary.daysTracked, 7);
    assert.strictEqual(summary.startDate, '2026-04-09');
    assert.strictEqual(summary.endDate, '2026-04-15');
    assert.strictEqual(summary.totalSpend, 110);
    assert.strictEqual(summary.totalAllowance, 350);
    assert.strictEqual(summary.netSavings, 240);
    assert.strictEqual(summary.daysOnBudget, 6);
    assert.strictEqual(summary.daysOffBudget, 1);
    assert.strictEqual(summary.dailyPoints[summary.dailyPoints.length - 1].cumulativeSaved, 240);
    assert.strictEqual(summary.ledgerEntries.length, 2);
    // Most recent first
    assert.strictEqual(summary.ledgerEntries[0].id, 'r-dine');
    assert.strictEqual(summary.ledgerEntries[1].id, 'r-food');
  });

  it('computes recommended daily spend from recurring income minus bills', () => {
    const txs = [
      { amount: 700, frequency: 'weekly' as const, interval: 1 },
      { amount: -350, frequency: 'weekly' as const, interval: 1 },
    ];
    const rec = computeRecommendedDailySpend(txs);
    assert.strictEqual(rec.dailyIncome, 100);
    assert.strictEqual(rec.dailyBills, 50);
    assert.strictEqual(rec.recommendedLimit, 50);
  });
});
