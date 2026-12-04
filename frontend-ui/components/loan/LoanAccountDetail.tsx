'use client';

import { useCallback, useEffect, useMemo, useState } from 'react';
import { fetchLoanRecords } from '../../lib/api';
import {
  invalidateAccountData,
  invalidateAllPerspectives,
  loanRecordsKey,
  peekLoanRecords,
  sessionDataCache,
} from '../../lib/dataCache';
import { computeLoanSummary } from '../../lib/loans';
import type { Account, LoanRecord } from '../../lib/types';
import { AccountHeaderInfo } from '../AccountHeaderInfo';
import { DeleteAccountModal } from '../DeleteAccountModal';
import { LoanDetailsTab } from './LoanDetailsTab';
import { LoanLedgerTab } from './LoanLedgerTab';
import { LoanSummaryCards } from './LoanSummaryCards';
import { LoanTrendTab } from './LoanTrendTab';

type LoanTab = 'ledger' | 'trend' | 'details';

function normalizeLoanTab(tab?: string): LoanTab {
  if (tab === 'trend' || tab === 'details') return tab;
  return 'ledger';
}

interface LoanAccountDetailProps {
  account: Account;
  token: string;
  urlTab?: string;
  onTabChange?: (nextTab: string) => void;
  onAccountUpdated?: (updated: Account) => void;
  onAccountDeleted?: (deletedId: string) => void;
  showPinToggle?: boolean;
  isPinned?: boolean;
  onTogglePin?: () => void;
}

export function LoanAccountDetail({
  account,
  token,
  urlTab,
  onTabChange,
  onAccountUpdated,
  onAccountDeleted,
  showPinToggle = false,
  isPinned = false,
  onTogglePin,
}: LoanAccountDetailProps) {
  const [activeTab, setActiveTab] = useState<LoanTab>(() => normalizeLoanTab(urlTab));
  const [records, setRecords] = useState<LoanRecord[]>(() => peekLoanRecords(account.id) ?? []);
  const [loading, setLoading] = useState(() => !peekLoanRecords(account.id));
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState('');
  const [showDeleteModal, setShowDeleteModal] = useState(false);

  useEffect(() => {
    setActiveTab(normalizeLoanTab(urlTab));
  }, [urlTab]);

  const loadRecords = useCallback(
    async (force = false) => {
      const cacheKey = loanRecordsKey(account.id);
      if (force) {
        setRefreshing(true);
      } else if (!peekLoanRecords(account.id)) {
        setLoading(true);
      }
      setError('');
      try {
        const fetched = await sessionDataCache.fetchSWR(
          cacheKey,
          () => fetchLoanRecords(token, account.id),
          {
            force,
            onUpdate: (fresh) => setRecords(fresh),
          }
        );
        setRecords(fetched);
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Failed to load loan records.');
      } finally {
        setLoading(false);
        setRefreshing(false);
      }
    },
    [account.id, token]
  );

  useEffect(() => {
    void loadRecords(false);
  }, [loadRecords]);

  const handleTabSelect = (nextTab: LoanTab) => {
    setActiveTab(nextTab);
    onTabChange?.(nextTab);
  };

  const handleRecordsChanged = (nextRecords: LoanRecord[], updatedAccount?: Account) => {
    setRecords(nextRecords);
    sessionDataCache.set(loanRecordsKey(account.id), nextRecords);
    invalidateAllPerspectives();
    if (updatedAccount) {
      onAccountUpdated?.(updatedAccount);
    }
  };

  const handleAccountDeleted = (deletedId: string) => {
    invalidateAccountData(deletedId);
    setShowDeleteModal(false);
    onAccountDeleted?.(deletedId);
  };

  const details = account.loan_details;
  const summary = useMemo(
    () => (details ? computeLoanSummary(details, records) : null),
    [details, records]
  );

  return (
    <div className="account-detail card">
      <div className="account-detail-header">
        <AccountHeaderInfo
          account={account}
          token={token}
          badgeClassName="badge-loan"
          onAccountUpdated={onAccountUpdated}
          onDeleteClick={() => setShowDeleteModal(true)}
          onRefreshClick={() => void loadRecords(true)}
          refreshing={refreshing}
          showPinToggle={showPinToggle}
          isPinned={isPinned}
          onTogglePin={onTogglePin}
        />
      </div>

      {error && <div className="alert-error mb-3">{error}</div>}

      {summary && <LoanSummaryCards summary={summary} />}

      <div className="snapshot-tabs-bar" role="tablist" aria-label="Loan account views">
        <button
          type="button"
          role="tab"
          aria-selected={activeTab === 'ledger'}
          className={`snapshot-tab-button ${activeTab === 'ledger' ? 'active' : ''}`}
          onClick={() => handleTabSelect('ledger')}
        >
          <svg
            width="15"
            height="15"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <line x1="8" y1="6" x2="21" y2="6" />
            <line x1="8" y1="12" x2="21" y2="12" />
            <line x1="8" y1="18" x2="21" y2="18" />
            <line x1="3" y1="6" x2="3.01" y2="6" />
            <line x1="3" y1="12" x2="3.01" y2="12" />
            <line x1="3" y1="18" x2="3.01" y2="18" />
          </svg>
          Payment Ledger
          <span className="snapshot-tab-count">{records.length}</span>
        </button>

        <button
          type="button"
          role="tab"
          aria-selected={activeTab === 'trend'}
          className={`snapshot-tab-button ${activeTab === 'trend' ? 'active' : ''}`}
          onClick={() => handleTabSelect('trend')}
        >
          <svg
            width="15"
            height="15"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <polyline points="22 12 18 12 15 21 9 3 6 12 2 12" />
          </svg>
          Principal Trend
        </button>

        <button
          type="button"
          role="tab"
          aria-selected={activeTab === 'details'}
          className={`snapshot-tab-button ${activeTab === 'details' ? 'active' : ''}`}
          onClick={() => handleTabSelect('details')}
        >
          <svg
            width="15"
            height="15"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <circle cx="12" cy="12" r="3" />
            <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09a1.65 1.65 0 0 0-1-1.51 1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09a1.65 1.65 0 0 0 1.51-1 1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33h.09a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82v.09a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z" />
          </svg>
          Loan Details
        </button>
      </div>

      {activeTab === 'ledger' && (
        <LoanLedgerTab
          token={token}
          account={account}
          records={records}
          loading={loading}
          onRecordsChanged={handleRecordsChanged}
        />
      )}

      {activeTab === 'trend' && details && (
        <LoanTrendTab details={details} records={records} />
      )}

      {activeTab === 'details' && (
        <LoanDetailsTab
          token={token}
          account={account}
          onAccountUpdated={(updated) => {
            invalidateAllPerspectives();
            onAccountUpdated?.(updated);
          }}
        />
      )}

      <DeleteAccountModal
        isOpen={showDeleteModal}
        onClose={() => setShowDeleteModal(false)}
        token={token}
        account={account}
        onSuccess={handleAccountDeleted}
      />
    </div>
  );
}
