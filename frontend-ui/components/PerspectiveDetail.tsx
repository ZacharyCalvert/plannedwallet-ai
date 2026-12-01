'use client';

import { useEffect, useMemo, useRef, useState } from 'react';
import {
  Account,
  AccountRecord,
  Category,
  Perspective,
  PerspectiveView,
  RecurringTransaction,
} from '../lib/types';
import {
  deletePerspective,
  fetchAccountRecords,
  fetchPerspectiveView,
  linkPerspectiveAccount,
  linkPerspectiveRecurringTransaction,
  unlinkPerspectiveAccount,
  unlinkPerspectiveRecurringTransaction,
  updatePerspective,
  updatePerspectiveSettings,
} from '../lib/api';
import { formatCurrency } from '../lib/formatters';
import { buildPerspectiveCategoryRecords } from '../lib/perspectives';
import { computeAccountEarmarkSummary } from '../lib/earmarks';
import { AccountCategoryPieChart } from './AccountCategoryPieChart';
import { PerspectiveTrendChart } from './perspective/PerspectiveTrendChart';
import { PerspectiveSettingsPanel } from './perspective/PerspectiveSettingsPanel';

interface PerspectiveDetailProps {
  perspectiveId: string;
  token: string;
  allAccounts: Account[];
  allRecurringTransactions: RecurringTransaction[];
  categories: Category[];
  onPerspectiveUpdated: (updated: Perspective) => void;
  onPerspectiveDeleted: (deletedId: string) => void;
  showPinToggle?: boolean;
  isPinned?: boolean;
  onTogglePin?: () => void;
}

type PerspectiveTab = 'trend' | 'categories' | 'settings';

export function PerspectiveDetail({
  perspectiveId,
  token,
  allAccounts,
  allRecurringTransactions,
  categories,
  onPerspectiveUpdated,
  onPerspectiveDeleted,
  showPinToggle = false,
  isPinned = false,
  onTogglePin,
}: PerspectiveDetailProps) {
  const [view, setView] = useState<PerspectiveView | null>(null);
  const [accountRecords, setAccountRecords] = useState<AccountRecord[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [actionError, setActionError] = useState('');
  const [activeTab, setActiveTab] = useState<PerspectiveTab>('trend');
  const [disabledRecurringIds, setDisabledRecurringIds] = useState<Set<string>>(() => new Set());
  const [deleting, setDeleting] = useState(false);
  const [confirmDeleteOpen, setConfirmDeleteOpen] = useState(false);

  const [editName, setEditName] = useState('');
  const [editDesc, setEditDesc] = useState('');
  const [showCategories, setShowCategories] = useState(false);
  const [showEarmarks, setShowEarmarks] = useState(false);
  const [togglingEarmarks, setTogglingEarmarks] = useState(false);
  const [trackRuinedDate, setTrackRuinedDate] = useState(false);
  const [dailySpendStr, setDailySpendStr] = useState('');
  const [savingSettings, setSavingSettings] = useState(false);
  const [settingsMsg, setSettingsMsg] = useState('');
  const tokenRef = useRef(token);
  tokenRef.current = token;

  const loadView = async (silent = false) => {
    if (!silent) {
      setLoading(true);
      setError('');
    }
    const activeToken = tokenRef.current;
    try {
      const data = await fetchPerspectiveView(activeToken, perspectiveId);
      setView(data);
      setEditName(data.perspective.name);
      setEditDesc(data.perspective.description);
      setShowCategories(data.settings.show_categories);
      setShowEarmarks(Boolean(data.settings.show_earmarks));
      setTrackRuinedDate(data.settings.track_ruined_date);
      setDailySpendStr(
        data.settings.custom_daily_spend !== undefined && data.settings.custom_daily_spend !== null
          ? String(data.settings.custom_daily_spend)
          : ''
      );

      if (data.settings.show_categories) {
        const recordTypes = new Set(['checking', 'savings', 'credit card', 'credit_card']);
        const recordAccounts = (data.accounts || []).filter((a) =>
          recordTypes.has((a.type || '').toLowerCase())
        );
        const recLists = await Promise.all(
          recordAccounts.map((a) => fetchAccountRecords(activeToken, a.id).catch(() => []))
        );
        setAccountRecords(recLists.flat());
      } else {
        setAccountRecords([]);
      }
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to load perspective');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    setDisabledRecurringIds(new Set());
    loadView();
  }, [perspectiveId]);

  const linkedAccountIds = useMemo(
    () => new Set((view?.accounts || []).map((a) => a.id)),
    [view]
  );
  const linkedRecurring = useMemo(() => view?.recurring_transactions || [], [view]);
  const linkedRecurringIds = useMemo(
    () => new Set(linkedRecurring.map((r) => r.id)),
    [linkedRecurring]
  );
  const hasEarmarkedBills = useMemo(
    () => linkedRecurring.some((r) => r.earmark && r.amount < 0),
    [linkedRecurring]
  );
  const earmarkSummary = useMemo(
    () => computeAccountEarmarkSummary(linkedRecurring),
    [linkedRecurring]
  );
  const combinedCategoryRecords = useMemo(
    () => buildPerspectiveCategoryRecords(accountRecords, linkedRecurring, disabledRecurringIds),
    [accountRecords, linkedRecurring, disabledRecurringIds]
  );

  if (loading) {
    return (
      <div className="card empty-prompt">
        <p>Loading perspective...</p>
      </div>
    );
  }

  if (error || !view) {
    return (
      <div className="card empty-prompt">
        <p className="text-danger">{error || 'Perspective not found.'}</p>
      </div>
    );
  }

  const toggleWhatIfRecurring = (id: string) => {
    setDisabledRecurringIds((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  const handleToggleAccountLink = async (accId: string) => {
    setActionError('');
    try {
      if (linkedAccountIds.has(accId)) {
        await unlinkPerspectiveAccount(token, perspectiveId, accId);
      } else {
        await linkPerspectiveAccount(token, perspectiveId, accId);
      }
      await loadView(true);
    } catch (err: unknown) {
      setActionError(err instanceof Error ? err.message : 'Failed to update account link');
    }
  };

  const handleToggleRecurringLink = async (recId: string) => {
    setActionError('');
    try {
      if (linkedRecurringIds.has(recId)) {
        await unlinkPerspectiveRecurringTransaction(token, perspectiveId, recId);
      } else {
        await linkPerspectiveRecurringTransaction(token, perspectiveId, recId);
      }
      await loadView(true);
    } catch (err: unknown) {
      setActionError(err instanceof Error ? err.message : 'Failed to update recurring link');
    }
  };

  const handleSaveSettings = async (e: React.FormEvent) => {
    e.preventDefault();
    setSettingsMsg('');
    const trimmedName = editName.trim();
    if (!trimmedName) {
      setSettingsMsg('Perspective name is required.');
      return;
    }
    let parsedSpend: number | null = null;
    if (dailySpendStr.trim()) {
      const n = parseFloat(dailySpendStr.replace(/[$,\s]/g, ''));
      if (!Number.isFinite(n) || n < 0) {
        setSettingsMsg('Custom daily spend must be a valid non-negative number.');
        return;
      }
      parsedSpend = n;
    }

    setSavingSettings(true);
    try {
      const updated = await updatePerspective(token, perspectiveId, {
        name: trimmedName,
        description: editDesc.trim(),
      });
      await updatePerspectiveSettings(token, perspectiveId, {
        show_financial_trend: true,
        show_categories: showCategories,
        show_earmarks: showEarmarks,
        track_ruined_date: trackRuinedDate,
        custom_daily_spend: parsedSpend,
      });
      onPerspectiveUpdated(updated);
      setSettingsMsg('Perspective settings saved.');
      await loadView(true);
    } catch (err: unknown) {
      setSettingsMsg(err instanceof Error ? err.message : 'Failed to save settings.');
    } finally {
      setSavingSettings(false);
    }
  };

  const handleConfirmDelete = async () => {
    setDeleting(true);
    try {
      await deletePerspective(token, perspectiveId);
      onPerspectiveDeleted(perspectiveId);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to delete perspective');
      setDeleting(false);
    }
  };

  const handleQuickToggleEarmarks = async (nextVal: boolean) => {
    setActionError('');
    setShowEarmarks(nextVal);
    setTogglingEarmarks(true);
    try {
      await updatePerspectiveSettings(token, perspectiveId, {
        show_financial_trend: view.settings.show_financial_trend,
        show_categories: view.settings.show_categories,
        show_earmarks: nextVal,
        calculate_average_daily_spend: view.settings.calculate_average_daily_spend,
        track_ruined_date: view.settings.track_ruined_date,
        custom_daily_spend: view.settings.custom_daily_spend ?? null,
      });
      await loadView(true);
    } catch (err: unknown) {
      setShowEarmarks(!nextVal);
      setActionError(err instanceof Error ? err.message : 'Failed to toggle earmarks');
    } finally {
      setTogglingEarmarks(false);
    }
  };

  return (
    <div className="account-detail-container">
      <div className="account-header-card">
        <div className="account-header-top">
          <div>
            <div className="account-title-row">
              <h2>{view.perspective.name}</h2>
              <span className="badge-account-type badge-perspective">Perspective</span>
            </div>
            {view.perspective.description && (
              <p className="account-desc">{view.perspective.description}</p>
            )}
          </div>
          <div className="perspective-header-metrics">
            <div
              className="perspective-metric-box"
              title={
                view.settings.show_earmarks && hasEarmarkedBills
                  ? earmarkSummary.items
                      .map(
                        (it) =>
                          `${it.label}: -${formatCurrency(it.amount)} of ${formatCurrency(it.billAmount)}`
                      )
                      .join('\n')
                  : undefined
              }
            >
              <span className="text-muted text-sm">
                {view.settings.show_earmarks && hasEarmarkedBills
                  ? 'Aggregate Value (After Earmarks)'
                  : 'Aggregate Value'}
              </span>
              <strong className={view.current_total_value < 0 ? 'text-danger' : 'text-success'}>
                {formatCurrency(view.current_total_value)}
              </strong>
              {view.settings.show_earmarks && hasEarmarkedBills && (
                <span className="text-xs text-muted">
                  -{formatCurrency(earmarkSummary.totalEarmarked)} earmarked ({earmarkSummary.items.length} bill
                  {earmarkSummary.items.length === 1 ? '' : 's'})
                </span>
              )}
            </div>
            <button
              type="button"
              className="btn-danger-outline btn-sm"
              onClick={() => setConfirmDeleteOpen(true)}
            >
              Delete
            </button>
            {showPinToggle && onTogglePin && (
              <label className="pin-balance-toggle" title="Pin expected balance to top bar">
                <input type="checkbox" checked={isPinned} onChange={onTogglePin} />
                <span>Pin to top</span>
              </label>
            )}
          </div>
        </div>
      </div>

      {actionError && (
        <div className="alert-error mb-3" role="alert">
          {actionError}
        </div>
      )}

      <div className="snapshot-tabs-bar">
        <button
          type="button"
          className={`snapshot-tab-button ${activeTab === 'trend' ? 'active' : ''}`}
          onClick={() => setActiveTab('trend')}
        >
          Trend &amp; Runway
        </button>
        {view.settings.show_categories && (
          <button
            type="button"
            className={`snapshot-tab-button ${activeTab === 'categories' ? 'active' : ''}`}
            onClick={() => setActiveTab('categories')}
          >
            Categories
          </button>
        )}
        <button
          type="button"
          className={`snapshot-tab-button ${activeTab === 'settings' ? 'active' : ''}`}
          onClick={() => setActiveTab('settings')}
        >
          Settings
        </button>
      </div>

      {activeTab === 'trend' && (
        <PerspectiveTrendChart
          perspectiveId={perspectiveId}
          view={view}
          linkedRecurring={linkedRecurring}
          disabledRecurringIds={disabledRecurringIds}
          hasEarmarkedBills={hasEarmarkedBills}
          showEarmarks={showEarmarks}
          togglingEarmarks={togglingEarmarks}
          onQuickToggleEarmarks={handleQuickToggleEarmarks}
          onToggleWhatIfRecurring={toggleWhatIfRecurring}
        />
      )}

      {activeTab === 'categories' && view.settings.show_categories && (
        <AccountCategoryPieChart records={combinedCategoryRecords} categories={categories} />
      )}

      {activeTab === 'settings' && (
        <PerspectiveSettingsPanel
          editName={editName}
          editDesc={editDesc}
          showCategories={showCategories}
          trackRuinedDate={trackRuinedDate}
          showEarmarks={showEarmarks}
          hasEarmarkedBills={hasEarmarkedBills}
          dailySpendStr={dailySpendStr}
          savingSettings={savingSettings}
          settingsMsg={settingsMsg}
          allAccounts={allAccounts}
          linkedAccountIds={linkedAccountIds}
          linkedAccountCount={view.accounts.length}
          allRecurringTransactions={allRecurringTransactions}
          linkedRecurringIds={linkedRecurringIds}
          linkedRecurringCount={linkedRecurring.length}
          onEditNameChange={setEditName}
          onEditDescChange={setEditDesc}
          onShowCategoriesChange={setShowCategories}
          onTrackRuinedDateChange={setTrackRuinedDate}
          onShowEarmarksChange={setShowEarmarks}
          onDailySpendChange={setDailySpendStr}
          onSaveSettings={handleSaveSettings}
          onToggleAccountLink={handleToggleAccountLink}
          onToggleRecurringLink={handleToggleRecurringLink}
        />
      )}

      {confirmDeleteOpen && (
        <div className="modal-backdrop" onClick={() => !deleting && setConfirmDeleteOpen(false)}>
          <div className="modal-content" onClick={(e) => e.stopPropagation()}>
            <div className="modal-header">
              <h2 className="modal-title">Delete Perspective</h2>
            </div>
            <div className="modal-body">
              <p>
                Delete perspective <strong>{view.perspective.name}</strong>? Linked accounts, bills, and income will not be deleted.
              </p>
            </div>
            <div className="modal-actions mt-4">
              <button
                type="button"
                className="btn-secondary"
                onClick={() => setConfirmDeleteOpen(false)}
                disabled={deleting}
              >
                Cancel
              </button>
              <button
                type="button"
                className="btn-danger"
                onClick={handleConfirmDelete}
                disabled={deleting}
              >
                {deleting ? 'Deleting...' : 'Delete Perspective'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
