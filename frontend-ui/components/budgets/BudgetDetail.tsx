'use client';

import { useCallback, useEffect, useMemo, useState } from 'react';
import { deleteBudget, fetchAccountRecords } from '../../lib/api';
import {
  BUDGET_WINDOWS,
  computeBudgetSpendSummary,
  type BudgetWindow,
} from '../../lib/budgets';
import { accountRecordsKey, sessionDataCache } from '../../lib/dataCache';
import { formatCurrency } from '../../lib/formatters';
import type { Account, AccountRecord, Budget, Category, RecurringTransaction } from '../../lib/types';
import { BudgetForm } from './BudgetForm';
import { BudgetSavingsChart } from './BudgetSavingsChart';

interface BudgetDetailProps {
  budget: Budget;
  token: string;
  accounts: Account[];
  categories: Category[];
  recurringTransactions?: RecurringTransaction[];
  onBudgetUpdated: (updated: Budget) => void;
  onBudgetDeleted: (budgetId: string) => void;
}

export function BudgetDetail({
  budget,
  token,
  accounts,
  categories,
  recurringTransactions = [],
  onBudgetUpdated,
  onBudgetDeleted,
}: BudgetDetailProps) {
  const [windowKey, setWindowKey] = useState<BudgetWindow>('7d');
  const [activeTab, setActiveTab] = useState<'trend' | 'ledger'>('trend');
  const [editing, setEditing] = useState(false);
  const [recordsByAccount, setRecordsByAccount] = useState<Record<string, AccountRecord[]>>({});
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const loadAccountRecords = useCallback(
    async (force = false) => {
      if (budget.account_ids.length === 0) {
        setRecordsByAccount({});
        return;
      }
      setLoading(true);
      setError('');
      try {
        const entries = await Promise.all(
          budget.account_ids.map(async (accountId) => {
            const key = accountRecordsKey(accountId);
            const recs = await sessionDataCache.fetchSWR(
              key,
              () => fetchAccountRecords(token, accountId),
              {
                force,
                onUpdate: (fresh) => {
                  setRecordsByAccount((prev) => ({ ...prev, [accountId]: fresh }));
                },
              }
            );
            return [accountId, recs] as const;
          })
        );
        setRecordsByAccount(Object.fromEntries(entries));
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Failed to load linked account records');
      } finally {
        setLoading(false);
      }
    },
    [budget.account_ids, token]
  );

  useEffect(() => {
    void loadAccountRecords(false);
  }, [loadAccountRecords]);

  const summary = useMemo(
    () => computeBudgetSpendSummary(budget, windowKey, recordsByAccount, accounts, categories),
    [budget, windowKey, recordsByAccount, accounts, categories]
  );

  const handleDelete = async () => {
    if (!window.confirm(`Delete budget "${budget.name}"?`)) {
      return;
    }
    try {
      await deleteBudget(token, budget.id);
      onBudgetDeleted(budget.id);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete budget');
    }
  };

  if (editing) {
    return (
      <BudgetForm
        token={token}
        accounts={accounts}
        categories={categories}
        recurringTransactions={recurringTransactions}
        initialBudget={budget}
        onSuccess={(updated) => {
          onBudgetUpdated(updated);
          setEditing(false);
        }}
        onCancel={() => setEditing(false)}
      />
    );
  }

  return (
    <div className="account-detail">
      <div className="card account-header-card">
        <div className="account-detail-info">
          <div className="account-title-row">
            <h2>{budget.name}</h2>
            <span className="badge-account-type badge-perspective">budget by spend</span>
            <button
              type="button"
              className="btn-secondary btn-sm ml-2"
              onClick={() => void loadAccountRecords(true)}
              disabled={loading}
            >
              {loading ? 'Refreshing...' : 'Refresh'}
            </button>
            <button type="button" className="btn-secondary btn-sm ml-2" onClick={() => setEditing(true)}>
              Edit
            </button>
            <button type="button" className="btn-danger-outline btn-sm ml-2" onClick={handleDelete}>
              Delete
            </button>
          </div>
          {budget.description && <p className="account-desc-text">{budget.description}</p>}
          <p style={{ fontSize: '0.9rem', color: 'var(--text-muted)', marginTop: '0.25rem' }}>
            Daily limit: <strong>{formatCurrency(budget.daily_spend_limit)}</strong> &middot;{' '}
            {budget.account_ids.length} linked account{budget.account_ids.length === 1 ? '' : 's'} &middot;{' '}
            {budget.excluded_category_ids.length} excluded categor{budget.excluded_category_ids.length === 1 ? 'y' : 'ies'}
          </p>
        </div>
      </div>

      {error && <div className="alert-error">{error}</div>}

      <div className="card" style={{ padding: '1rem 1.25rem' }}>
        <div style={{ display: 'flex', flexWrap: 'wrap', justifyContent: 'space-between', alignItems: 'center', gap: '0.75rem', marginBottom: '1rem' }}>
          <div style={{ display: 'flex', gap: '0.4rem' }}>
            <button
              type="button"
              className={activeTab === 'trend' ? 'btn-primary btn-sm' : 'btn-secondary btn-sm'}
              onClick={() => setActiveTab('trend')}
            >
              Trend
            </button>
            <button
              type="button"
              className={activeTab === 'ledger' ? 'btn-primary btn-sm' : 'btn-secondary btn-sm'}
              onClick={() => setActiveTab('ledger')}
            >
              Spend Ledger ({summary.ledgerEntries.length})
            </button>
          </div>
          <div style={{ display: 'flex', gap: '0.4rem' }} role="group" aria-label="Budget window">
            {BUDGET_WINDOWS.map((w) => (
              <button
                key={w.value}
                type="button"
                className={windowKey === w.value ? 'btn-primary btn-sm' : 'btn-secondary btn-sm'}
                onClick={() => setWindowKey(w.value)}
              >
                {w.label}
              </button>
            ))}
          </div>
        </div>

        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(170px, 1fr))', gap: '0.75rem', marginBottom: '1rem' }}>
          <div style={{ padding: '0.75rem', borderRadius: '0.5rem', background: 'var(--bg-subtle, #f8fafc)', border: '1px solid var(--border)' }}>
            <div style={{ fontSize: '0.8rem', color: 'var(--text-muted)' }}>Days on Budget</div>
            <div style={{ fontSize: '1.25rem', fontWeight: 700 }}>
              {summary.daysOnBudget} / {summary.daysTracked}
            </div>
          </div>
          <div style={{ padding: '0.75rem', borderRadius: '0.5rem', background: 'var(--bg-subtle, #f8fafc)', border: '1px solid var(--border)' }}>
            <div style={{ fontSize: '0.8rem', color: 'var(--text-muted)' }}>
              {summary.netSavings >= 0 ? 'Total Savings' : 'Total Overspend'}
            </div>
            <div style={{ fontSize: '1.25rem', fontWeight: 700, color: summary.netSavings >= 0 ? '#15803d' : '#dc2626' }}>
              {summary.netSavings >= 0 ? '+' : ''}
              {formatCurrency(summary.netSavings)}
            </div>
          </div>
          <div style={{ padding: '0.75rem', borderRadius: '0.5rem', background: 'var(--bg-subtle, #f8fafc)', border: '1px solid var(--border)' }}>
            <div style={{ fontSize: '0.8rem', color: 'var(--text-muted)' }}>Total Spend vs Allowance</div>
            <div style={{ fontSize: '1.1rem', fontWeight: 600 }}>
              {formatCurrency(summary.totalSpend)} / {formatCurrency(summary.totalAllowance)}
            </div>
          </div>
        </div>

        {activeTab === 'trend' ? (
          <BudgetSavingsChart points={summary.dailyPoints} />
        ) : summary.ledgerEntries.length === 0 ? (
          <p className="text-muted">No included spend transactions in this {windowKey === '1y' ? '1year' : windowKey} window.</p>
        ) : (
          <div style={{ overflowX: 'auto' }}>
            <table className="records-table" style={{ width: '100%' }}>
              <thead>
                <tr>
                  <th>Date</th>
                  <th>Account</th>
                  <th>Recipient</th>
                  <th>Category</th>
                  <th>Description</th>
                  <th style={{ textAlign: 'right' }}>Spent</th>
                </tr>
              </thead>
              <tbody>
                {summary.ledgerEntries.map((entry) => (
                  <tr key={`${entry.accountId}-${entry.id}`}>
                    <td>{entry.dateSent}</td>
                    <td>{entry.accountName}</td>
                    <td>{entry.entity}</td>
                    <td>{entry.categoryName}</td>
                    <td>{entry.description}</td>
                    <td style={{ textAlign: 'right', color: '#dc2626', fontWeight: 600 }}>
                      {formatCurrency(entry.amountSpent)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  );
}
