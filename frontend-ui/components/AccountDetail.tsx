'use client';

import { useState, useEffect, useMemo, useRef, useCallback, type Dispatch, type SetStateAction } from 'react';
import { Account, AccountRecord, Category, RecurringTransaction } from '../lib/types';
import { computeAccountEarmarkSummary } from '../lib/earmarks';
import {
  accountRecordsKey,
  invalidateAllBudgets,
  invalidateAllPerspectives,
  peekAccountRecords,
  sessionDataCache,
} from '../lib/dataCache';
import CsvUploadModal from './CsvUploadModal';
import { DeleteAccountModal } from './DeleteAccountModal';
import { AccountHeaderInfo } from './AccountHeaderInfo';
import { AccountBalanceTrendGraph } from './AccountBalanceTrendGraph';
import { AccountCategoryPieChart } from './AccountCategoryPieChart';
import { AccountCategoriesTab } from './AccountCategoriesTab';
import { AccountReconcileTab } from './AccountReconcileTab';
import { RecordSearchModal } from './RecordSearchModal';
import { AccountRecordForm } from './account/AccountRecordForm';
import { AccountRecordsTable } from './account/AccountRecordsTable';
import { isSearchHotkeyEvent } from '../lib/recordSearch';
import { formatCurrency, getTodayDateString } from '../lib/formatters';
import {
  fetchAccountRecords,
  patchAccountRecord,
  fetchCategories,
} from '../lib/api';

interface AccountDetailProps {
  account: Account;
  token: string;
  categories?: Category[];
  earmarkedBills?: RecurringTransaction[];
  recurringTransactions?: RecurringTransaction[];
  hasLinkedBudget?: boolean;
  onCategoriesChange?: Dispatch<SetStateAction<Category[]>>;
  urlTab?: string;
  onTabChange?: (tab: string, replace?: boolean) => void;
  onAccountUpdated?: (updated: Account) => void;
  onAccountDeleted?: (deletedId: string) => void;
  refreshVersion?: number;
  showPinToggle?: boolean;
  isPinned?: boolean;
  onTogglePin?: () => void;
}

type AccountTab = 'records' | 'trend' | 'expenses' | 'categories' | 'reconcile';

function resolveAccountTab(tab?: string): AccountTab {
  if (tab === 'trend' || tab === 'expenses' || tab === 'categories' || tab === 'reconcile') return tab;
  return 'records';
}

export function AccountDetail({
  account,
  token,
  categories: propCategories,
  earmarkedBills = [],
  recurringTransactions = [],
  hasLinkedBudget = false,
  onCategoriesChange,
  urlTab,
  onTabChange,
  onAccountUpdated,
  onAccountDeleted,
  refreshVersion = 0,
  showPinToggle = false,
  isPinned = false,
  onTogglePin,
}: AccountDetailProps) {
  const initialCached = peekAccountRecords(account.id);
  const [records, setRecords] = useState<AccountRecord[]>(() => initialCached ?? []);
  const [localCategories, setLocalCategories] = useState<Category[]>([]);
  const categories = propCategories ?? localCategories;
  const updateCategories: Dispatch<SetStateAction<Category[]>> = (updater) => {
    if (onCategoriesChange) {
      onCategoriesChange(updater);
    } else {
      setLocalCategories(updater);
    }
  };
  const [loading, setLoading] = useState(() => initialCached === undefined);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState('');
  const mountedRef = useRef(true);
  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
    };
  }, []);

  const updateRecords = (updater: (prev: AccountRecord[]) => AccountRecord[]) => {
    setRecords((prev) => {
      const next = updater(prev);
      sessionDataCache.set(accountRecordsKey(account.id), next);
      invalidateAllPerspectives();
      invalidateAllBudgets();
      return next;
    });
  };
  const [activeTab, setActiveTab] = useState<AccountTab>(() => resolveAccountTab(urlTab));
  const [selectedRecordId, setSelectedRecordId] = useState<string | null>(null);
  const [focusCounter, setFocusCounter] = useState(0);
  const [deleteModalOpen, setDeleteModalOpen] = useState(false);
  const [csvModalOpen, setCsvModalOpen] = useState(false);
  const [searchModalOpen, setSearchModalOpen] = useState(false);

  const normalizedType = (account.type || '').toLowerCase();
  const isCreditCard = normalizedType === 'credit card' || normalizedType === 'credit_card';

  useEffect(() => {
    if (urlTab) {
      setActiveTab(resolveAccountTab(urlTab));
    }
  }, [urlTab]);

  const selectTab = (nextTab: AccountTab) => {
    setActiveTab(nextTab);
    onTabChange?.(nextTab);
    if (nextTab === 'records') {
      setFocusCounter((c) => c + 1);
    }
  };

  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement | null;
      if (isSearchHotkeyEvent(e, target?.tagName, target?.isContentEditable)) {
        e.preventDefault();
        setSearchModalOpen(true);
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, []);

  const loadCategories = async () => {
    try {
      const list = await fetchCategories(token);
      updateCategories(list);
    } catch {
      // Categories failure handled gracefully
    }
  };

  const loadRecords = async (force = false) => {
    const key = accountRecordsKey(account.id);
    const hasCached = peekAccountRecords(account.id) !== undefined;
    try {
      if (force) {
        setRefreshing(true);
      } else if (!hasCached) {
        setLoading(true);
      }
      setError('');
      const data = await sessionDataCache.fetchSWR(
        key,
        () => fetchAccountRecords(token, account.id),
        {
          force,
          onUpdate: (fresh) => {
            if (mountedRef.current) {
              setRecords(fresh);
            }
          },
        }
      );
      if (mountedRef.current) {
        setRecords(data);
      }
      if (force) {
        invalidateAllPerspectives();
      }
    } catch (err: unknown) {
      if (mountedRef.current) {
        setError(err instanceof Error ? err.message : 'Failed to load records');
      }
    } finally {
      if (mountedRef.current) {
        setLoading(false);
        setRefreshing(false);
      }
    }
  };

  useEffect(() => {
    const key = accountRecordsKey(account.id);
    if (!sessionDataCache.isFresh(key)) {
      void loadRecords(false);
    }
    if (propCategories === undefined) {
      void loadCategories();
    }
    setSelectedRecordId(null);
  }, [account.id]);

  useEffect(() => {
    if (refreshVersion > 0) {
      void loadRecords(true);
      if (propCategories === undefined) {
        void loadCategories();
      }
    }
  }, [refreshVersion]);

  const categoryNameById = useMemo(() => {
    const map = new Map<string, string>();
    for (const c of categories) {
      map.set(c.id, c.name);
    }
    return map;
  }, [categories]);

  const { expectedBalance, currentBalance } = useMemo(() => {
    // Expected balance assumes all records apply to the total value of the account
    let expected = 0;
    // Cleared balance includes only what has been given a cleared date
    let cleared = 0;
    for (const r of records) {
      expected += r.value;
      if (r.date_cleared !== null && r.date_cleared !== undefined && r.date_cleared.trim() !== '') {
        cleared += r.value;
      }
    }
    return { expectedBalance: expected, currentBalance: cleared };
  }, [records]);

  const hasEarmarkedBills = earmarkedBills.length > 0;
  const earmarkSummary = useMemo(
    () => computeAccountEarmarkSummary(earmarkedBills),
    [earmarkedBills]
  );
  const balanceAfterEarmarks = expectedBalance - earmarkSummary.totalEarmarked;
  const earmarkTooltip = earmarkSummary.items
    .map((it) => `${it.label}: -${formatCurrency(it.amount)} of ${formatCurrency(it.billAmount)}`)
    .join('\n');

  const selectedRecord = useMemo(
    () => (selectedRecordId ? records.find((r) => r.id === selectedRecordId) ?? null : null),
    [records, selectedRecordId]
  );

  const handleSelectRecord = useCallback((rec: AccountRecord) => {
    setSelectedRecordId(rec.id);
  }, []);

  const handleOpenCsvModal = useCallback(() => {
    setCsvModalOpen(true);
  }, []);

  const handleMarkCleared = useCallback(async (recordId: string) => {
    try {
      const today = getTodayDateString();
      const updated = await patchAccountRecord(token, account.id, recordId, {
        date_cleared: today,
      });
      setRecords((prev) => {
        const next = prev.map((r) => (r.id === recordId ? updated : r));
        sessionDataCache.set(accountRecordsKey(account.id), next);
        invalidateAllPerspectives();
        return next;
      });
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to mark record as cleared');
    }
  }, [token, account.id]);

  return (
    <div className="card account-detail-card">
      <div className="account-detail-header">
        <AccountHeaderInfo
          account={account}
          token={token}
          onAccountUpdated={onAccountUpdated}
          onDeleteClick={() => setDeleteModalOpen(true)}
          onRefreshClick={() => void loadRecords(true)}
          refreshing={refreshing}
          showPinToggle={showPinToggle}
          isPinned={isPinned}
          onTogglePin={onTogglePin}
        />

        <div className="account-balances">
          <div className="balance-box current-balance-box">
            <span className="balance-label">
              {hasEarmarkedBills ? 'Amount cleared' : 'Cleared balance'}
            </span>
            <span
              className={`balance-value ${
                currentBalance >= 0 ? 'balance-positive' : 'balance-negative'
              }`}
            >
              {formatCurrency(currentBalance)}
            </span>
            <span className="balance-subtext">Cleared records only</span>
          </div>
          <div className="balance-box expected-balance-box">
            <span className="balance-label">
              {hasEarmarkedBills ? 'Amount sent' : 'Expected balance'}
            </span>
            <span
              className={`balance-value ${
                expectedBalance >= 0 ? 'balance-positive' : 'balance-negative'
              }`}
            >
              {formatCurrency(expectedBalance)}
            </span>
            <span className="balance-subtext">All records included</span>
          </div>
          {hasEarmarkedBills && (
            <div className="balance-box expected-balance-box" title={earmarkTooltip}>
              <span className="balance-label">Sent + Earmarks</span>
              <span
                className={`balance-value ${
                  balanceAfterEarmarks >= 0 ? 'balance-positive' : 'balance-negative'
                }`}
              >
                {formatCurrency(balanceAfterEarmarks)}
              </span>
              <span className="balance-subtext">
                -{formatCurrency(earmarkSummary.totalEarmarked)} across {earmarkSummary.items.length} bill
                {earmarkSummary.items.length === 1 ? '' : 's'}
              </span>
            </div>
          )}
        </div>
      </div>

      {error && <div className="alert-error mb-4">{error}</div>}

      <div className="snapshot-tabs-bar">
        <button
          type="button"
          className={`snapshot-tab-button ${activeTab === 'records' ? 'active' : ''}`}
          onClick={() => selectTab('records')}
        >
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <line x1="8" y1="6" x2="21" y2="6" />
            <line x1="8" y1="12" x2="21" y2="12" />
            <line x1="8" y1="18" x2="21" y2="18" />
            <line x1="3" y1="6" x2="3.01" y2="6" />
            <line x1="3" y1="12" x2="3.01" y2="12" />
            <line x1="3" y1="18" x2="3.01" y2="18" />
          </svg>
          Records
          <span className="tab-count-pill">{records.length}</span>
        </button>

        <button
          type="button"
          className={`snapshot-tab-button ${activeTab === 'trend' ? 'active' : ''}`}
          onClick={() => selectTab('trend')}
        >
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <polyline points="22 12 18 12 15 21 9 3 6 12 2 12" />
          </svg>
          Trend
        </button>

        <button
          type="button"
          className={`snapshot-tab-button ${activeTab === 'expenses' ? 'active' : ''}`}
          onClick={() => selectTab('expenses')}
        >
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <path d="M21.21 15.89A10 10 0 1 1 8 2.83" />
            <path d="M22 12A10 10 0 0 0 12 2v10z" />
          </svg>
          Expense Pie
        </button>

        <button
          type="button"
          className={`snapshot-tab-button ${activeTab === 'categories' ? 'active' : ''}`}
          onClick={() => selectTab('categories')}
        >
          Categories
          <span className="tab-count-pill">{categories.length}</span>
        </button>

        <button
          type="button"
          className={`snapshot-tab-button ${activeTab === 'reconcile' ? 'active' : ''}`}
          onClick={() => selectTab('reconcile')}
        >
          Reconcile
        </button>

        <button
          type="button"
          className="snapshot-tab-button record-search-tab-btn"
          onClick={() => setSearchModalOpen(true)}
          title="Search and edit records (/, Cmd/Ctrl+F, or Cmd/Ctrl+K)"
        >
          Search (/)
        </button>
      </div>

      {activeTab === 'trend' ? (
        <AccountBalanceTrendGraph
          records={records}
          accountType={account.type}
          earmarkedBills={earmarkedBills}
        />
      ) : activeTab === 'expenses' ? (
        <AccountCategoryPieChart records={records} categories={categories} />
      ) : activeTab === 'categories' ? (
        <AccountCategoriesTab
          token={token}
          accountId={account.id}
          records={records}
          categories={categories}
          onCategoryCreated={(cat) => updateCategories((prev) => [...prev, cat])}
          onCategoryDeleted={(deletedId, transitionId) => {
            updateCategories((prev) => prev.filter((c) => c.id !== deletedId));
            updateRecords((prev) =>
              prev.map((r) => (r.category_id === deletedId ? { ...r, category_id: transitionId } : r))
            );
          }}
          onRecordsUpdated={(updatedList) => {
            const byId = new Map(updatedList.map((r) => [r.id, r]));
            updateRecords((prev) => prev.map((r) => byId.get(r.id) ?? r));
          }}
        />
      ) : activeTab === 'reconcile' ? (
        <AccountReconcileTab
          accountId={account.id}
          token={token}
          records={records}
          categories={categories}
          onRecordUpdated={(updated) =>
            updateRecords((prev) => prev.map((r) => (r.id === updated.id ? updated : r)))
          }
          onReportCreated={(report) => {
            const byId = new Map(report.records.map((r) => [r.id, r]));
            updateRecords((prev) => prev.map((r) => byId.get(r.id) ?? r));
          }}
          onReportDeleted={(reportId) => {
            updateRecords((prev) =>
              prev.map((r) =>
                r.reconcile_report_id === reportId ? { ...r, reconcile_report_id: null } : r
              )
            );
          }}
        />
      ) : (
        <>
          <AccountRecordForm
            token={token}
            accountId={account.id}
            isCreditCard={isCreditCard}
            records={records}
            categories={categories}
            recurringTransactions={recurringTransactions}
            hasLinkedBudget={hasLinkedBudget}
            selectedRecord={selectedRecord}
            focusTrigger={focusCounter}
            onRecordCreated={(newRecord) => updateRecords((prev) => [newRecord, ...prev])}
            onRecordUpdated={(updated) =>
              updateRecords((prev) => prev.map((r) => (r.id === updated.id ? updated : r)))
            }
            onRecordDeleted={(deletedId) =>
              updateRecords((prev) => prev.filter((r) => r.id !== deletedId))
            }
            onPartialSplitCreated={(created) => updateRecords((prev) => [...created, ...prev])}
            onSplitSaved={({ created, updatedOriginal }) =>
              updateRecords((prev) => [
                ...created,
                ...prev.map((r) => (r.id === updatedOriginal.id ? updatedOriginal : r)),
              ])
            }
            onClearSelection={() => setSelectedRecordId(null)}
          />

          <AccountRecordsTable
            records={records}
            categoryNameById={categoryNameById}
            selectedRecordId={selectedRecordId}
            loading={loading}
            isCreditCard={isCreditCard}
            hasLinkedBudget={hasLinkedBudget}
            onSelectRecord={handleSelectRecord}
            onMarkCleared={handleMarkCleared}
            onOpenCsvModal={handleOpenCsvModal}
          />
        </>
      )}

      {csvModalOpen && (
        <CsvUploadModal
          isOpen={csvModalOpen}
          onClose={() => setCsvModalOpen(false)}
          token={token}
          accountId={account.id}
          accountName={account.name}
          accountType={account.type}
          existingRecords={records}
          existingCategories={categories}
          onSuccess={() => {
            void loadRecords(true);
            void loadCategories();
          }}
        />
      )}

      {deleteModalOpen && (
        <DeleteAccountModal
          isOpen={deleteModalOpen}
          onClose={() => setDeleteModalOpen(false)}
          token={token}
          account={account}
          onSuccess={(deletedId) => {
            setDeleteModalOpen(false);
            onAccountDeleted?.(deletedId);
          }}
        />
      )}

      {searchModalOpen && (
        <RecordSearchModal
          isOpen={searchModalOpen}
          onClose={() => setSearchModalOpen(false)}
          token={token}
          accountId={account.id}
          accountType={account.type}
          records={records}
          categories={categories}
          onRecordUpdated={(updated) =>
            updateRecords((prev) => prev.map((r) => (r.id === updated.id ? updated : r)))
          }
        />
      )}
    </div>
  );
}
