import { describe, it } from 'node:test';
import assert from 'node:assert';
import type { Account, AccountRecord, Budget, BudgetLedgerEntry, Category } from './types.ts';
import { computeCategoryPieData } from './accountCategories.ts';
import {
  budgetSummaryToPieRecords,
  computeBudgetLedgerSummary,
  computeBudgetSpendSummary,
  computeLedgerExclusionImpact,
  computeRecommendedDailySpend,
  findMatchingLedgerBudgets,
} from './budgets.ts';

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

  it('computes Budget by Ledger summary clamped to start_date with standalone +$40 savings credit', () => {
    const accounts: Account[] = [
      { id: 'acc-1', admin_id: 'u-1', name: 'Main Checking', type: 'checking', description: '', created_at: '', updated_at: '' },
    ];
    const budget: Budget = {
      id: 'b-led',
      user_id: 'u-1',
      name: 'Ledger Budget',
      description: '',
      budget_type: 'ledger',
      daily_spend_limit: 50,
      start_date: '2026-04-14',
      account_ids: ['acc-1'],
      excluded_category_ids: ['cat-rent'],
      created_at: '',
      updated_at: '',
    };
    const entries: BudgetLedgerEntry[] = [
      { id: 'e-1', budget_id: 'b-led', source_account_id: 'acc-1', amount: -30, entry_date: '2026-04-14', entity: 'Grocery', description: '', created_at: '2026-04-14T10:00:00Z', updated_at: '' },
      { id: 'e-2', budget_id: 'b-led', source_account_id: null, amount: 40, entry_date: '2026-04-15', entity: 'Electric Savings', description: 'Under bill', created_at: '2026-04-15T12:00:00Z', updated_at: '' },
    ];
    const summary = computeBudgetLedgerSummary(budget, '7d', entries, accounts, [], '2026-04-15');
    assert.strictEqual(summary.daysTracked, 2);
    assert.strictEqual(summary.totalAllowance, 100);
    assert.strictEqual(summary.totalSpend, -10);
    assert.strictEqual(summary.netSavings, 110);
    assert.strictEqual(summary.daysOnBudget, 2);
    assert.strictEqual(summary.ledgerEntries[0].accountName, 'Standalone');

    const matches = findMatchingLedgerBudgets([budget], 'acc-1', -25, '2026-04-15', null);
    assert.strictEqual(matches.length, 1);
    assert.strictEqual(findMatchingLedgerBudgets([budget], 'acc-1', -25, '2026-04-15', 'cat-rent').length, 0);
    assert.strictEqual(findMatchingLedgerBudgets([budget], 'acc-1', 100, '2026-04-15', null).length, 0);
  });

  it('computes ledger exclusion removal count and adjusted spend accurately', () => {
    const entries: BudgetLedgerEntry[] = [
      { id: 'e-1', budget_id: 'b-led', source_account_id: 'acc-1', category_id: 'cat-food', amount: -50, entry_date: '2026-04-14', entity: 'Grocery', description: '', created_at: '', updated_at: '' },
      { id: 'e-2', budget_id: 'b-led', source_account_id: 'acc-1', category_id: 'cat-debt', amount: -40, entry_date: '2026-04-14', entity: 'Loan Payment', description: '', created_at: '', updated_at: '' },
      { id: 'e-3', budget_id: 'b-led', source_account_id: 'acc-1', category_id: 'cat-debt', amount: -30, entry_date: '2026-04-15', entity: 'Card Fee', description: '', created_at: '', updated_at: '' },
      { id: 'e-4', budget_id: 'b-led', source_account_id: null, category_id: null, amount: 10, entry_date: '2026-04-15', entity: 'Utility Credit', description: '', created_at: '', updated_at: '' },
    ];

    const impact = computeLedgerExclusionImpact(entries, ['cat-debt']);
    assert.strictEqual(impact.removedCount, 2);
    assert.strictEqual(impact.removedSpend, 70);
    assert.strictEqual(impact.previousTotalSpend, 110);
    assert.strictEqual(impact.adjustedTotalSpend, 40);
    assert.deepStrictEqual(impact.affectedCategoryIds, ['cat-debt']);
    assert.deepStrictEqual(impact.remainingEntries.map((e) => e.id), ['e-1', 'e-4']);

    const noImpact = computeLedgerExclusionImpact(entries, ['cat-unused']);
    assert.strictEqual(noImpact.removedCount, 0);
    assert.strictEqual(noImpact.adjustedTotalSpend, 110);
  });

  it('computes Budget by Ledger Since Start (all) window spanning start_date through asOfDate', () => {
    const budget: Budget = {
      id: 'b-led-all',
      user_id: 'u-1',
      name: 'Ledger Spend',
      description: '',
      budget_type: 'ledger',
      daily_spend_limit: 80,
      start_date: '2026-11-01',
      account_ids: ['acc-1'],
      excluded_category_ids: [],
      created_at: '',
      updated_at: '',
    };
    const entries: BudgetLedgerEntry[] = [
      { id: 'e-1', budget_id: 'b-led-all', source_account_id: 'acc-1', amount: -83, entry_date: '2026-11-26', entity: 'Pharmacy', description: '', created_at: '2026-11-26T10:00:00Z', updated_at: '' },
      { id: 'e-2', budget_id: 'b-led-all', source_account_id: null, amount: -40, entry_date: '2026-12-03', entity: 'Utility', description: '', created_at: '2026-12-03T10:00:00Z', updated_at: '' },
    ];

    const allSummary = computeBudgetLedgerSummary(budget, 'all', entries, [], [], '2026-12-03');
    assert.strictEqual(allSummary.startDate, '2026-11-01');
    assert.strictEqual(allSummary.endDate, '2026-12-03');
    assert.strictEqual(allSummary.daysTracked, 33);
    assert.strictEqual(allSummary.ledgerEntries.length, 2);
    assert.strictEqual(allSummary.totalSpend, 123);

    const sevenDaySummary = computeBudgetLedgerSummary(budget, '7d', entries, [], [], '2026-12-03');
    assert.strictEqual(sevenDaySummary.startDate, '2026-11-27');
    assert.strictEqual(sevenDaySummary.ledgerEntries.length, 1);
    assert.strictEqual(sevenDaySummary.totalSpend, 40);
  });

  it('scopes exclusion impact spend math to active date range while still removing all matching entries', () => {
    const entries: BudgetLedgerEntry[] = [
      { id: 'e-pre', budget_id: 'b-1', source_account_id: 'acc-1', category_id: 'cat-debt', amount: -100, entry_date: '2026-10-15', entity: 'Old Debt', description: '', created_at: '', updated_at: '' },
      { id: 'e-in-debt', budget_id: 'b-1', source_account_id: 'acc-1', category_id: 'cat-debt', amount: -40, entry_date: '2026-11-10', entity: 'Current Debt', description: '', created_at: '', updated_at: '' },
      { id: 'e-in-food', budget_id: 'b-1', source_account_id: 'acc-1', category_id: 'cat-food', amount: -25, entry_date: '2026-11-12', entity: 'Grocery', description: '', created_at: '', updated_at: '' },
      { id: 'e-future', budget_id: 'b-1', source_account_id: null, category_id: 'cat-food', amount: -50, entry_date: '2026-12-20', entity: 'Scheduled', description: '', created_at: '', updated_at: '' },
    ];

    const impact = computeLedgerExclusionImpact(entries, ['cat-debt'], {
      startDate: '2026-11-01',
      endDate: '2026-12-03',
    });
    assert.strictEqual(impact.removedCount, 2);
    assert.strictEqual(impact.previousTotalSpend, 65);
    assert.strictEqual(impact.removedSpend, 40);
    assert.strictEqual(impact.adjustedTotalSpend, 25);
    assert.deepStrictEqual(impact.remainingEntries.map((e) => e.id), ['e-in-food', 'e-future']);
  });

  it('converts both Spend and Ledger budget summaries into Expense Pie records matching the active window', () => {
    const accounts: Account[] = [
      { id: 'acc-1', admin_id: 'u-1', name: 'Main Checking', type: 'checking', description: '', created_at: '', updated_at: '' },
    ];
    const categories: Category[] = [
      { id: 'cat-food', user_id: null, name: 'Groceries', is_default: true, created_at: '', updated_at: '' },
      { id: 'cat-health', user_id: null, name: 'Healthcare', is_default: true, created_at: '', updated_at: '' },
      { id: 'cat-debt', user_id: null, name: 'Debt', is_default: true, created_at: '', updated_at: '' },
    ];

    // Spend budget (excludes Debt, 7d window)
    const spendBudget: Budget = {
      id: 'b-spend',
      user_id: 'u-1',
      name: 'Spend Budget',
      description: '',
      budget_type: 'spend',
      daily_spend_limit: 50,
      account_ids: ['acc-1'],
      excluded_category_ids: ['cat-debt'],
      created_at: '',
      updated_at: '',
    };
    const recordsByAcc: Record<string, AccountRecord[]> = {
      'acc-1': [
        { id: 'r1', account_id: 'acc-1', category_id: 'cat-food', value: -60, date_sent: '2026-12-01', date_cleared: null, entity: 'Market', description: '', created_at: '', updated_at: '' },
        { id: 'r2', account_id: 'acc-1', category_id: 'cat-debt', value: -200, date_sent: '2026-12-01', date_cleared: null, entity: 'Loan', description: '', created_at: '', updated_at: '' },
        { id: 'r3', account_id: 'acc-1', category_id: 'cat-health', value: -40, date_sent: '2026-11-20', date_cleared: null, entity: 'Clinic', description: '', created_at: '', updated_at: '' },
      ],
    };
    const spend7d = computeBudgetSpendSummary(spendBudget, '7d', recordsByAcc, accounts, categories, '2026-12-03');
    const spendPie = computeCategoryPieData(budgetSummaryToPieRecords(spend7d), categories, 'all', true);
    assert.strictEqual(spendPie.totalExpenses, 60);
    assert.strictEqual(spendPie.slices.length, 1);
    assert.strictEqual(spendPie.slices[0].categoryName, 'Groceries');

    // Ledger budget (ignores positive standalone savings credit, respects Since Start vs 7d window)
    const ledgerBudget: Budget = {
      id: 'b-led',
      user_id: 'u-1',
      name: 'Ledger Budget',
      description: '',
      budget_type: 'ledger',
      daily_spend_limit: 80,
      start_date: '2026-11-01',
      account_ids: ['acc-1'],
      excluded_category_ids: [],
      created_at: '',
      updated_at: '',
    };
    const ledgerEntries: BudgetLedgerEntry[] = [
      { id: 'e1', budget_id: 'b-led', source_account_id: 'acc-1', category_id: 'cat-health', amount: -80, entry_date: '2026-11-26', entity: 'Pharmacy', description: '', created_at: '', updated_at: '' },
      { id: 'e2', budget_id: 'b-led', source_account_id: null, category_id: 'cat-food', amount: -20, entry_date: '2026-12-03', entity: 'Bakery', description: '', created_at: '', updated_at: '' },
      { id: 'e3', budget_id: 'b-led', source_account_id: null, category_id: 'cat-food', amount: 40, entry_date: '2026-12-03', entity: 'Savings Credit', description: '', created_at: '', updated_at: '' },
    ];
    const ledgerAll = computeBudgetLedgerSummary(ledgerBudget, 'all', ledgerEntries, accounts, categories, '2026-12-03');
    const ledgerAllPie = computeCategoryPieData(budgetSummaryToPieRecords(ledgerAll), categories, 'all', true);
    assert.strictEqual(ledgerAllPie.totalExpenses, 100);
    assert.strictEqual(ledgerAllPie.slices.length, 2);
    assert.strictEqual(ledgerAllPie.slices[0].categoryName, 'Healthcare');
    assert.strictEqual(ledgerAllPie.slices[0].amount, 80);
    assert.strictEqual(ledgerAllPie.slices[1].categoryName, 'Groceries');
    assert.strictEqual(ledgerAllPie.slices[1].amount, 20);

    const ledger7d = computeBudgetLedgerSummary(ledgerBudget, '7d', ledgerEntries, accounts, categories, '2026-12-03');
    const ledger7dPie = computeCategoryPieData(budgetSummaryToPieRecords(ledger7d), categories, 'all', true);
    assert.strictEqual(ledger7dPie.totalExpenses, 20);
    assert.strictEqual(ledger7dPie.slices.length, 1);
    assert.strictEqual(ledger7dPie.slices[0].categoryName, 'Groceries');
  });
});
