'use client';

import { useCallback, useEffect, useMemo, useState } from 'react';
import { deleteBudgetLedgerEntry, fetchAccountRecords, fetchBudgetLedgerEntries } from '../../lib/api';
import { getLocalTodayIso } from '../../lib/bills';
import {
  BUDGET_LEDGER_WINDOWS,
  BUDGET_WINDOWS,
  budgetSummaryToPieRecords,
  computeBudgetLedgerSummary,
  computeBudgetSpendSummary,
  computeLedgerExclusionImpact,
  type BudgetWindow,
} from '../../lib/budgets';
import { accountRecordsKey, sessionDataCache } from '../../lib/dataCache';
import { downloadBudgetLedgerCsv } from '../../lib/exportData';
import { formatCurrency } from '../../lib/formatters';
import type { Account, AccountRecord, Budget, BudgetLedgerEntry, Category, RecurringTransaction } from '../../lib/types';
import { AccountCategoryPieChart } from '../AccountCategoryPieChart';
import { BudgetForm } from './BudgetForm';
import { BudgetLedgerTab } from './BudgetLedgerTab';
import { BudgetSavingsChart } from './BudgetSavingsChart';
import { DeleteBudgetModal } from './DeleteBudgetModal';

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
  const [windowKey, setWindowKey] = useState<BudgetWindow>(
    budget.budget_type === 'ledger' ? 'all' : '7d'
  );
  const windowOptions = budget.budget_type === 'ledger' ? BUDGET_LEDGER_WINDOWS : BUDGET_WINDOWS;
  const activeWindowLabel = windowOptions.find((w) => w.value === windowKey)?.label ?? windowKey;
  const [activeTab, setActiveTab] = useState<'trend' | 'ledger' | 'pie'>('trend');
  const [editing, setEditing] = useState(false);
  const [deleteModalOpen, setDeleteModalOpen] = useState(false);
  const [showOutsideWindow, setShowOutsideWindow] = useState(false);
  const [recordsByAccount, setRecordsByAccount] = useState<Record<string, AccountRecord[]>>({});
  const [ledgerEntries, setLedgerEntries] = useState<BudgetLedgerEntry[]>([]);
  const [loading, setLoading] = useState(false);
  const [downloading, setDownloading] = useState(false);
  const [error, setError] = useState('');
  const [exclusionNotice, setExclusionNotice] = useState<{
    removedCount: number;
    adjustedSpend: number;
  } | null>(null);

  const loadData = useCallback(
    async (force = false) => {
      setLoading(true);
      setError('');
      try {
        if (budget.budget_type === 'ledger') {
          const entries = await fetchBudgetLedgerEntries(token, budget.id);
          setLedgerEntries(entries);
        } else if (budget.account_ids.length === 0) {
          setRecordsByAccount({});
        } else {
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
        }
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Failed to load budget data');
      } finally {
        setLoading(false);
      }
    },
    [budget.account_ids, budget.budget_type, budget.id, token]
  );

  useEffect(() => {
    void loadData(false);
  }, [loadData]);

  const summary = useMemo(
    () =>
      budget.budget_type === 'ledger'
        ? computeBudgetLedgerSummary(budget, windowKey, ledgerEntries, accounts, categories)
        : computeBudgetSpendSummary(budget, windowKey, recordsByAccount, accounts, categories),
    [budget, windowKey, ledgerEntries, recordsByAccount, accounts, categories]
  );

  const windowLedgerEntries = useMemo(
    () =>
      ledgerEntries.filter(
        (e) => e.entry_date >= summary.startDate && e.entry_date <= summary.endDate
      ),
    [ledgerEntries, summary.startDate, summary.endDate]
  );

  const displayedLedgerEntries = showOutsideWindow ? ledgerEntries : windowLedgerEntries;

  const pieRecords = useMemo(() => budgetSummaryToPieRecords(summary), [summary]);

  const handleDownloadCsv = async () => {
    if (downloading) return;
    setDownloading(true);
    setError('');
    try {
      await downloadBudgetLedgerCsv(token, budget, accounts, categories);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to export budget ledger');
    } finally {
      setDownloading(false);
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
        existingLedgerEntries={ledgerEntries}
        onSuccess={async (updated) => {
          onBudgetUpdated(updated);
          if (updated.budget_type === 'ledger' && updated.excluded_category_ids.length > 0) {
            const activeRange = {
              startDate: updated.start_date || null,
              endDate: getLocalTodayIso(),
            };
            const impact = computeLedgerExclusionImpact(
              ledgerEntries,
              updated.excluded_category_ids,
              activeRange
            );
            if (impact.removedCount > 0) {
              const results = await Promise.allSettled(
                impact.entriesToRemove.map((entry) => deleteBudgetLedgerEntry(token, updated.id, entry.id))
              );
              const deletedIds = new Set<string>();
              let failedCount = 0;
              results.forEach((res, idx) => {
                if (res.status === 'fulfilled') {
                  deletedIds.add(impact.entriesToRemove[idx].id);
                } else {
                  failedCount += 1;
                }
              });
              const nextEntries = ledgerEntries.filter((entry) => !deletedIds.has(entry.id));
              setLedgerEntries(nextEntries);
              if (deletedIds.size > 0) {
                const remainingImpact = computeLedgerExclusionImpact(nextEntries, [], activeRange);
                setExclusionNotice({
                  removedCount: deletedIds.size,
                  adjustedSpend: remainingImpact.previousTotalSpend,
                });
              }
              if (failedCount > 0) {
                setError(
                  `Budget saved, but ${failedCount} excluded ledger ${
                    failedCount === 1 ? 'record' : 'records'
                  } could not be deleted. Refresh and remove manually.`
                );
              }
            }
          }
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
            <span className="badge-account-type badge-budget">
              {budget.budget_type === 'ledger' ? 'budget by ledger' : 'budget by spend'}
            </span>
            <button
              type="button"
              className="btn-secondary btn-sm ml-2"
              onClick={() => void loadData(true)}
              disabled={loading}
            >
              {loading ? 'Refreshing...' : 'Refresh'}
            </button>
            {budget.budget_type === 'ledger' && (
              <button
                type="button"
                className="btn-secondary btn-sm ml-2"
                onClick={() => void handleDownloadCsv()}
                disabled={downloading}
                title="Download all ledger entries for this budget as CSV"
              >
                {downloading ? 'Exporting...' : 'Download Data'}
              </button>
            )}
            <button
              type="button"
              className="btn-secondary btn-sm ml-2"
              onClick={() => {
                setExclusionNotice(null);
                setEditing(true);
              }}
              disabled={budget.budget_type === 'ledger' && loading}
            >
              Edit
            </button>
            <button
              type="button"
              className="btn-danger-outline btn-sm ml-2"
              onClick={() => setDeleteModalOpen(true)}
            >
              Delete
            </button>
          </div>
          {budget.description && <p className="account-desc-text">{budget.description}</p>}
          <p style={{ fontSize: '0.9rem', color: 'var(--muted)', marginTop: '0.25rem' }}>
            Daily limit: <strong>{formatCurrency(budget.daily_spend_limit)}</strong> &middot;{' '}
            {budget.budget_type === 'ledger' && budget.start_date ? (
              <>Start: <strong>{budget.start_date}</strong> &middot; </>
            ) : null}
            {budget.account_ids.length} linked account{budget.account_ids.length === 1 ? '' : 's'} &middot;{' '}
            {budget.excluded_category_ids.length} excluded categor{budget.excluded_category_ids.length === 1 ? 'y' : 'ies'}
          </p>
        </div>
      </div>

      {error && <div className="alert-error">{error}</div>}
      {exclusionNotice && (
        <div
          className="alert-success"
          role="status"
          style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: '0.75rem' }}
        >
          <span>
            Removed {exclusionNotice.removedCount} ledger{' '}
            {exclusionNotice.removedCount === 1 ? 'record' : 'records'} resulting in an adjusted spend of{' '}
            <strong>{formatCurrency(exclusionNotice.adjustedSpend)}</strong>.
          </span>
          <button
            type="button"
            className="btn-close"
            onClick={() => setExclusionNotice(null)}
            aria-label="Dismiss notice"
            style={{ fontSize: '1.15rem', lineHeight: 1 }}
          >
            &times;
          </button>
        </div>
      )}

      <div className="snapshot-tabs-bar" style={{ justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: '0.5rem' }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: '0.25rem' }}>
          <button
            type="button"
            className={`snapshot-tab-button ${activeTab === 'trend' ? 'active' : ''}`}
            onClick={() => setActiveTab('trend')}
          >
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <polyline points="22 12 18 12 15 21 9 3 6 12 2 12" />
            </svg>
            Trend
          </button>
          <button
            type="button"
            className={`snapshot-tab-button ${activeTab === 'ledger' ? 'active' : ''}`}
            onClick={() => setActiveTab('ledger')}
          >
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <line x1="8" y1="6" x2="21" y2="6" />
              <line x1="8" y1="12" x2="21" y2="12" />
              <line x1="8" y1="18" x2="21" y2="18" />
              <line x1="3" y1="6" x2="3.01" y2="6" />
              <line x1="3" y1="12" x2="3.01" y2="12" />
              <line x1="3" y1="18" x2="3.01" y2="18" />
            </svg>
            {budget.budget_type === 'ledger' ? 'Ledger' : 'Spend Ledger'}
            <span className="tab-count-pill">
              {budget.budget_type === 'ledger'
                ? displayedLedgerEntries.length
                : summary.ledgerEntries.length}
            </span>
          </button>
          <button
            type="button"
            className={`snapshot-tab-button ${activeTab === 'pie' ? 'active' : ''}`}
            onClick={() => setActiveTab('pie')}
          >
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M21.21 15.89A10 10 0 1 1 8 2.83" />
              <path d="M22 12A10 10 0 0 0 12 2v10z" />
            </svg>
            Expense Pie
          </button>
        </div>
        <div className="graph-range-pills" role="group" aria-label="Budget window" style={{ marginBottom: '0.35rem' }}>
          {windowOptions.map((w) => (
            <button
              key={w.value}
              type="button"
              className={`pill-btn ${windowKey === w.value ? 'active' : ''}`}
              onClick={() => {
                setWindowKey(w.value);
                setShowOutsideWindow(false);
              }}
            >
              {w.label}
            </button>
          ))}
        </div>
      </div>

      <div className="card" style={{ padding: '1rem 1.25rem' }}>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(170px, 1fr))', gap: '0.75rem', marginBottom: '1rem' }}>
          <div style={{ padding: '0.75rem', borderRadius: '0.5rem', background: '#f8fafc', border: '1px solid var(--border)' }}>
            <div style={{ fontSize: '0.8rem', color: 'var(--muted)' }}>Days on Budget</div>
            <div style={{ fontSize: '1.25rem', fontWeight: 700 }}>
              {summary.daysOnBudget} / {summary.daysTracked}
            </div>
          </div>
          <div style={{ padding: '0.75rem', borderRadius: '0.5rem', background: '#f8fafc', border: '1px solid var(--border)' }}>
            <div style={{ fontSize: '0.8rem', color: 'var(--muted)' }}>
              {summary.netSavings >= 0 ? 'Total Savings' : 'Total Overspend'}
            </div>
            <div style={{ fontSize: '1.25rem', fontWeight: 700, color: summary.netSavings >= 0 ? '#15803d' : '#dc2626' }}>
              {summary.netSavings >= 0 ? '+' : ''}
              {formatCurrency(summary.netSavings)}
            </div>
          </div>
          <div style={{ padding: '0.75rem', borderRadius: '0.5rem', background: '#f8fafc', border: '1px solid var(--border)' }}>
            <div style={{ fontSize: '0.8rem', color: 'var(--muted)' }}>Total Spend vs Allowance</div>
            <div style={{ fontSize: '1.1rem', fontWeight: 600 }}>
              {formatCurrency(summary.totalSpend)} / {formatCurrency(summary.totalAllowance)}
            </div>
          </div>
        </div>

        {activeTab === 'trend' ? (
          <BudgetSavingsChart points={summary.dailyPoints} />
        ) : activeTab === 'pie' ? (
          <AccountCategoryPieChart
            records={pieRecords}
            categories={categories}
            hideRangeFilter
            subtitle={`Spending breakdown by category for ${activeWindowLabel} (${summary.startDate} to ${summary.endDate}) — click a row to hide or show it`}
          />
        ) : budget.budget_type === 'ledger' ? (
          <BudgetLedgerTab
            budgetId={budget.id}
            token={token}
            entries={displayedLedgerEntries}
            totalEntryCount={ledgerEntries.length}
            windowLabel={activeWindowLabel}
            budgetStartDate={budget.start_date}
            showOutsideWindow={showOutsideWindow}
            onShowAll={windowKey !== 'all' ? () => {
              setWindowKey('all');
              setShowOutsideWindow(false);
            } : undefined}
            onToggleShowOutsideWindow={
              ledgerEntries.length > windowLedgerEntries.length || showOutsideWindow
                ? () => setShowOutsideWindow((prev) => !prev)
                : undefined
            }
            accounts={accounts}
            categories={categories}
            excludedCategoryIds={budget.excluded_category_ids}
            onEntriesChanged={() => loadData(true)}
          />
        ) : summary.ledgerEntries.length === 0 ? (
          <p className="text-muted">No included spend transactions in this {windowKey === '1y' ? '1year' : windowKey} window.</p>
        ) : (
          <div className="records-table-container">
            <table className="records-table">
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

      <DeleteBudgetModal
        isOpen={deleteModalOpen}
        onClose={() => setDeleteModalOpen(false)}
        token={token}
        budget={budget}
        onSuccess={onBudgetDeleted}
      />
    </div>
  );
}
