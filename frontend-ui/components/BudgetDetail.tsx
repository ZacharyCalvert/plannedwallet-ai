'use client';

import { useEffect, useMemo, useRef, useState } from 'react';
import type { Account, Budget, BudgetView, RecurringTransaction } from '../lib/types';
import {
  deleteBudget,
  fetchBudgetView,
  linkBudgetAccount,
  linkBudgetRecurringTransaction,
  unlinkBudgetAccount,
  unlinkBudgetRecurringTransaction,
  updateBudget,
} from '../lib/api';
import {
  BudgetDayMode,
  BudgetWindowKey,
  computeBudgetWindowSlice,
  getAvailableBudgetWindows,
} from '../lib/budgets';
import { budgetViewKey, peekBudgetView, sessionDataCache } from '../lib/dataCache';
import { formatCurrency, formatDateDisplay } from '../lib/formatters';
import { BudgetTrendChart } from './budget/BudgetTrendChart';
import { BudgetSettingsPanel } from './budget/BudgetSettingsPanel';

interface BudgetDetailProps {
  budgetId: string;
  token: string;
  allAccounts: Account[];
  allRecurringTransactions: RecurringTransaction[];
  onBudgetUpdated: (updated: Budget) => void;
  onBudgetDeleted: (deletedId: string) => void;
  showPinToggle?: boolean;
  isPinned?: boolean;
  onTogglePin?: () => void;
}

type BudgetTab = 'trend' | 'history' | 'settings';

const WINDOW_LABELS: Record<BudgetWindowKey, string> = {
  '30d': '30d',
  '60d': '60d',
  '90d': '90d',
  '1y': '1y',
  all: 'All',
};

export function BudgetDetail({
  budgetId,
  token,
  allAccounts,
  allRecurringTransactions,
  onBudgetUpdated,
  onBudgetDeleted,
  showPinToggle = false,
  isPinned = false,
  onTogglePin,
}: BudgetDetailProps) {
  const initialCached = peekBudgetView(budgetId) ?? null;
  const [view, setView] = useState<BudgetView | null>(() => initialCached);
  const [loading, setLoading] = useState(() => !initialCached);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState('');
  const [actionError, setActionError] = useState('');
  const [activeTab, setActiveTab] = useState<BudgetTab>('trend');
  const [windowKey, setWindowKey] = useState<BudgetWindowKey>('30d');
  const [dayMode, setDayMode] = useState<BudgetDayMode>('daily');
  const [confirmDeleteOpen, setConfirmDeleteOpen] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const tokenRef = useRef(token);
  tokenRef.current = token;
  const mountedRef = useRef(true);

  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
    };
  }, []);

  const loadView = async (silent = false, force = false) => {
    const hasCached = Boolean(peekBudgetView(budgetId));
    if (force && !silent) setRefreshing(true);
    else if (!silent && !hasCached) setLoading(true);
    setError('');
    try {
      const data = await sessionDataCache.fetchSWR(
        budgetViewKey(budgetId),
        () => fetchBudgetView(tokenRef.current, budgetId),
        {
          force,
          onUpdate: (fresh) => {
            if (mountedRef.current) setView(fresh);
          },
        }
      );
      if (mountedRef.current) setView(data);
    } catch (err: unknown) {
      if (mountedRef.current) {
        setError(err instanceof Error ? err.message : 'Failed to load budget');
      }
    } finally {
      if (mountedRef.current) {
        setLoading(false);
        setRefreshing(false);
      }
    }
  };

  useEffect(() => {
    const cached = peekBudgetView(budgetId);
    if (cached) {
      setView(cached);
      setLoading(false);
    }
    if (!sessionDataCache.isFresh(budgetViewKey(budgetId))) {
      void loadView(false, false);
    }
  }, [budgetId]);

  const availableWindows = useMemo(
    () => getAvailableBudgetWindows(view?.daily_points.length ?? 0),
    [view?.daily_points.length]
  );

  useEffect(() => {
    if (!availableWindows.includes(windowKey)) {
      setWindowKey('30d');
    }
  }, [availableWindows, windowKey]);

  const windowSummary = useMemo(
    () => computeBudgetWindowSlice(view?.daily_points ?? [], windowKey),
    [view?.daily_points, windowKey]
  );

  const linkedAccountIds = useMemo(
    () => new Set(view?.budget.account_ids ?? []),
    [view?.budget.account_ids]
  );
  const linkedRecurringIds = useMemo(
    () => new Set(view?.budget.recurring_transaction_ids ?? []),
    [view?.budget.recurring_transaction_ids]
  );

  if (loading) {
    return <div className="card empty-prompt"><p>Loading budget...</p></div>;
  }
  if (error || !view) {
    return <div className="card empty-prompt"><p className="text-danger">{error || 'Budget not found.'}</p></div>;
  }

  const daysUnder = dayMode === 'daily' ? windowSummary.daysUnderDaily : windowSummary.daysUnderCumulative;
  const daysFailed = dayMode === 'daily' ? windowSummary.daysFailedDaily : windowSummary.daysFailedCumulative;

  const handleSaveMetadata = async (name: string, description: string, customDailySpend: number | null) => {
    const updated = await updateBudget(token, budgetId, {
      name,
      description,
      custom_daily_spend: customDailySpend,
    });
    onBudgetUpdated(updated);
    await loadView(true, true);
  };

  const handleToggleAccount = async (accountId: string) => {
    setActionError('');
    try {
      if (linkedAccountIds.has(accountId)) {
        await unlinkBudgetAccount(token, budgetId, accountId);
      } else {
        await linkBudgetAccount(token, budgetId, accountId);
      }
      await loadView(true, true);
      const latest = peekBudgetView(budgetId);
      if (latest) onBudgetUpdated(latest.budget);
    } catch (err: unknown) {
      setActionError(err instanceof Error ? err.message : 'Failed to update linked accounts');
    }
  };

  const handleToggleRecurring = async (recurringId: string, customDailyOverride?: number | null) => {
    setActionError('');
    try {
      if (linkedRecurringIds.has(recurringId)) {
        await unlinkBudgetRecurringTransaction(token, budgetId, recurringId, customDailyOverride);
      } else {
        await linkBudgetRecurringTransaction(token, budgetId, recurringId, customDailyOverride);
      }
      await loadView(true, true);
      const latest = peekBudgetView(budgetId);
      if (latest) onBudgetUpdated(latest.budget);
    } catch (err: unknown) {
      setActionError(err instanceof Error ? err.message : 'Failed to update linked bills/income');
    }
  };

  const handleConfirmDelete = async () => {
    setDeleting(true);
    try {
      await deleteBudget(token, budgetId);
      sessionDataCache.invalidate(budgetViewKey(budgetId));
      onBudgetDeleted(budgetId);
    } catch (err: unknown) {
      setActionError(err instanceof Error ? err.message : 'Failed to delete budget');
      setDeleting(false);
    }
  };

  return (
    <div className="account-detail-container">
      <div className="account-header-card">
        <div className="account-header-top">
          <div>
            <div className="account-title-row">
              <h2>{view.budget.name}</h2>
              <span className="badge-account-type badge-budget">Budget</span>
            </div>
            <p className="account-desc">
              {view.budget.description || `Tracking since ${formatDateDisplay(view.budget.start_date)}`}
            </p>
          </div>
          <div className="perspective-header-metrics">
            <button
              type="button"
              className="btn-secondary btn-sm"
              onClick={() => void loadView(false, true)}
              disabled={refreshing}
              aria-label="Refresh budget data"
            >
              {refreshing ? 'Refreshing...' : 'Refresh'}
            </button>
            <button
              type="button"
              className="btn-danger-outline btn-sm"
              onClick={() => setConfirmDeleteOpen(true)}
            >
              Delete
            </button>
            {showPinToggle && onTogglePin && (
              <label className="pin-balance-toggle" title="Pin total budget savings/overspend to top bar">
                <input type="checkbox" checked={isPinned} onChange={onTogglePin} />
                <span>Pin to top</span>
              </label>
            )}
          </div>
        </div>

        <div className="asset-summary-grid mt-3">
          <div className="asset-summary-card">
            <span className="summary-label">Days Under / Failed ({dayMode === 'daily' ? 'Per-Day' : 'Cumulative'})</span>
            <span className="summary-value-medium">
              <span className="text-success">{daysUnder} under</span>
              {' / '}
              <span className={daysFailed > 0 ? 'text-danger' : 'text-muted'}>{daysFailed} failed</span>
            </span>
            <div style={{ display: 'flex', gap: '0.35rem', marginTop: '0.35rem' }}>
              <button
                type="button"
                className={dayMode === 'daily' ? 'btn-primary btn-sm' : 'btn-secondary btn-sm'}
                onClick={() => setDayMode('daily')}
              >
                Per-Day
              </button>
              <button
                type="button"
                className={dayMode === 'cumulative' ? 'btn-primary btn-sm' : 'btn-secondary btn-sm'}
                onClick={() => setDayMode('cumulative')}
              >
                Cumulative
              </button>
            </div>
          </div>

          <div className="asset-summary-card">
            <span className="summary-label">Window Savings / Overspend ({WINDOW_LABELS[windowKey]})</span>
            <span
              className={`summary-value-large ${
                windowSummary.totalVariance >= 0 ? 'text-success' : 'text-danger'
              }`}
            >
              {windowSummary.totalVariance >= 0 ? '+' : ''}
              {formatCurrency(windowSummary.totalVariance)}
            </span>
            <span className="summary-subtext">
              {windowSummary.totalVariance >= 0 ? 'Under budget' : 'Over budget'} across {windowSummary.totalDays}{' '}
              {windowSummary.totalDays === 1 ? 'day' : 'days'}
            </span>
          </div>

          <div className="asset-summary-card">
            <span className="summary-label">Daily Spend Limit</span>
            <span className="summary-value-large">{formatCurrency(view.budget.daily_spend_limit)}/day</span>
            <span className="summary-subtext">
              {view.budget.custom_daily_spend !== null ? 'Explicit target' : 'Auto (Income − Bills)'}
              {view.budget.daily_income > 0 || view.budget.daily_bills > 0
                ? ` · In ${formatCurrency(view.budget.daily_income)} / Bills ${formatCurrency(view.budget.daily_bills)}`
                : ''}
            </span>
          </div>
        </div>
      </div>

      {actionError && <div className="alert-error mb-3" role="alert">{actionError}</div>}

      <div className="snapshot-tabs-bar" style={{ justifyContent: 'space-between', flexWrap: 'wrap' }}>
        <div style={{ display: 'flex', gap: '0.5rem' }}>
          <button
            type="button"
            className={`snapshot-tab-button ${activeTab === 'trend' ? 'active' : ''}`}
            onClick={() => setActiveTab('trend')}
          >
            Trend
          </button>
          <button
            type="button"
            className={`snapshot-tab-button ${activeTab === 'history' ? 'active' : ''}`}
            onClick={() => setActiveTab('history')}
          >
            History ({view.history.length})
          </button>
          <button
            type="button"
            className={`snapshot-tab-button ${activeTab === 'settings' ? 'active' : ''}`}
            onClick={() => setActiveTab('settings')}
          >
            Settings
          </button>
        </div>

        {activeTab === 'trend' && (
          <div style={{ display: 'flex', gap: '0.35rem', alignItems: 'center' }}>
            {availableWindows.map((w) => (
              <button
                key={w}
                type="button"
                className={windowKey === w ? 'btn-primary btn-sm' : 'btn-secondary btn-sm'}
                onClick={() => setWindowKey(w)}
              >
                {WINDOW_LABELS[w]}
              </button>
            ))}
          </div>
        )}
      </div>

      {activeTab === 'trend' && (
        <BudgetTrendChart points={windowSummary.points} history={view.history} />
      )}

      {activeTab === 'history' && (
        <div className="card">
          <h3>Budget Limit History</h3>
          <div className="records-table-container mt-3">
            <table className="records-table">
              <thead>
                <tr>
                  <th>Start Date</th>
                  <th>End Date</th>
                  <th>Daily Income</th>
                  <th>Daily Bills</th>
                  <th>Daily Spend Limit</th>
                </tr>
              </thead>
              <tbody>
                {view.history.map((h) => (
                  <tr key={h.id}>
                    <td>{h.start_date}</td>
                    <td>{h.end_date ?? 'Active'}</td>
                    <td>{formatCurrency(h.daily_income)}</td>
                    <td>{formatCurrency(h.daily_bills)}</td>
                    <td><strong>{formatCurrency(h.daily_spend_limit)}/day</strong></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {activeTab === 'settings' && (
        <BudgetSettingsPanel
          budget={view.budget}
          allAccounts={allAccounts}
          allRecurringTransactions={allRecurringTransactions}
          linkedAccountIds={linkedAccountIds}
          linkedRecurringIds={linkedRecurringIds}
          onSaveMetadata={handleSaveMetadata}
          onToggleAccount={handleToggleAccount}
          onToggleRecurring={handleToggleRecurring}
        />
      )}

      {confirmDeleteOpen && (
        <div className="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="delete-budget-title">
          <div className="modal-content modal-danger">
            <div className="modal-header">
              <h3 id="delete-budget-title">Delete Budget</h3>
              <button type="button" className="btn-close" onClick={() => setConfirmDeleteOpen(false)} disabled={deleting}>
                ×
              </button>
            </div>
            <div className="modal-body">
              <p>
                Permanently delete budget <strong>{view.budget.name}</strong> and its limit history?
              </p>
            </div>
            <div className="modal-actions mt-4">
              <button type="button" className="btn-secondary" onClick={() => setConfirmDeleteOpen(false)} disabled={deleting}>
                Cancel
              </button>
              <button type="button" className="btn-danger" onClick={() => void handleConfirmDelete()} disabled={deleting}>
                {deleting ? 'Deleting...' : 'Delete Budget'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
