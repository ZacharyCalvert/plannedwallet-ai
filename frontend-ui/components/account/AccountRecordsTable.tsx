'use client';

import { memo, useEffect, useMemo, useRef, useState } from 'react';
import type { AccountRecord } from '../../lib/types';
import { formatCurrency } from '../../lib/formatters';

const INITIAL_VISIBLE_ROWS = 100;
const VISIBLE_ROWS_INCREMENT = 150;

interface AccountRecordsTableProps {
  records: AccountRecord[];
  categoryNameById: Map<string, string>;
  selectedRecordId: string | null;
  loading: boolean;
  isCreditCard: boolean;
  hasLinkedBudget?: boolean;
  onSelectRecord: (rec: AccountRecord) => void;
  onMarkCleared: (recordId: string) => void;
  onOpenCsvModal: () => void;
}

function isRecordCleared(r: AccountRecord): boolean {
  return Boolean(r.date_cleared && r.date_cleared.trim() !== '');
}

function compareDesc(a: string, b: string): number {
  return a === b ? 0 : b > a ? 1 : -1;
}

function compareAsc(a: string, b: string): number {
  return a === b ? 0 : a < b ? -1 : 1;
}

function compareRecordsForDisplay(a: AccountRecord, b: AccountRecord): number {
  const aCleared = isRecordCleared(a);
  const bCleared = isRecordCleared(b);

  // 1. Not cleared -> top priority, Cleared -> second priority
  if (!aCleared && bCleared) return -1;
  if (aCleared && !bCleared) return 1;

  // 2. Both are Not Cleared:
  // Sort by date sent with most recent records at the top (descending).
  // For records with the same sent date, sort by largest number at the top.
  if (!aCleared && !bCleared) {
    if (a.date_sent !== b.date_sent) return compareDesc(a.date_sent, b.date_sent);
    if (a.value !== b.value) return b.value - a.value;
    const aCreated = a.created_at || '';
    const bCreated = b.created_at || '';
    if (aCreated !== bCreated) return compareDesc(aCreated, bCreated);
    return compareAsc(a.id, b.id);
  }

  // 3. Both are Cleared:
  // Sort by date cleared with latest clear date at the top.
  // For records with the same clear date, sort by the largest number being at the top.
  const aDateCleared = a.date_cleared?.trim() || '';
  const bDateCleared = b.date_cleared?.trim() || '';
  if (aDateCleared !== bDateCleared) return compareDesc(aDateCleared, bDateCleared);
  if (a.value !== b.value) return b.value - a.value;
  const aCreated = a.created_at || '';
  const bCreated = b.created_at || '';
  if (aCreated !== bCreated) return compareDesc(aCreated, bCreated);
  return compareAsc(a.id, b.id);
}

export const AccountRecordsTable = memo(function AccountRecordsTable({
  records,
  categoryNameById,
  selectedRecordId,
  loading,
  isCreditCard,
  hasLinkedBudget = false,
  onSelectRecord,
  onMarkCleared,
  onOpenCsvModal,
}: AccountRecordsTableProps) {
  const [visibleCount, setVisibleCount] = useState(INITIAL_VISIBLE_ROWS);
  const loadMoreRef = useRef<HTMLDivElement>(null);

  // Compute display records and running balance matching the record ordering
  const { sortedRecords, recordBalances } = useMemo(() => {
    // 1. Display order:
    // Not cleared -> top priority (most recent date_sent first, largest value first on ties)
    // Cleared -> second priority (latest date_cleared first, largest value first on ties)
    const display = [...records].sort(compareRecordsForDisplay);

    // 2. Balance calculations match the ordering of the records calculated bottom-up:
    // The lowest record at the bottom reflects its own value,
    // and balances accumulate upwards so the top record reflects all values added together.
    let runningBalance = 0;
    const balances = new Map<string, number>();
    for (let i = display.length - 1; i >= 0; i--) {
      const rec = display[i];
      runningBalance += rec.value;
      balances.set(rec.id, runningBalance);
    }
    return { sortedRecords: display, recordBalances: balances };
  }, [records]);

  const hasMoreRows = visibleCount < sortedRecords.length;
  const visibleRecords = useMemo(
    () => (hasMoreRows ? sortedRecords.slice(0, visibleCount) : sortedRecords),
    [sortedRecords, visibleCount, hasMoreRows]
  );

  // Automatically reveal additional rows as the user scrolls near the bottom of the rendered window
  useEffect(() => {
    if (!hasMoreRows || loading) return;
    const sentinel = loadMoreRef.current;
    if (!sentinel || typeof IntersectionObserver === 'undefined') return;
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          setVisibleCount((prev) => Math.min(prev + VISIBLE_ROWS_INCREMENT, sortedRecords.length));
        }
      },
      { rootMargin: '400px' }
    );
    observer.observe(sentinel);
    return () => observer.disconnect();
  }, [hasMoreRows, loading, sortedRecords.length]);

  return (
    <section className="existing-records-section">
      <div className="section-title-row">
        <div style={{ display: 'flex', alignItems: 'center', gap: '0.75rem' }}>
          <h3>Account Records</h3>
          <span className="records-count-badge">
            {records.length} record{records.length === 1 ? '' : 's'}
          </span>
        </div>
        <button
          type="button"
          className="btn-secondary btn-sm btn-import-csv"
          onClick={onOpenCsvModal}
          title="Import checking records from CSV"
        >
          &#128196; Import CSV
        </button>
      </div>

      {loading ? (
        <div className="records-loading">Loading records...</div>
      ) : (
        <div className="records-table-container">
          <table className="records-table checking-records-table">
            <thead>
              <tr>
                <th className="th-balance">Balance</th>
                <th className="th-amount">Amount</th>
                <th className="th-sent">Sent</th>
                <th className="th-cleared">Cleared</th>
                <th className="th-recipient">Recipient</th>
                <th className="th-category">Category</th>
                <th className="th-description">Description</th>
                <th className="th-action">Status</th>
              </tr>
            </thead>
            <tbody>
              {sortedRecords.length === 0 ? (
                <tr>
                  <td colSpan={8} className="records-empty">
                    No records found for this account.{' '}
                    {isCreditCard
                      ? 'Use the row above to add a payment or purchase.'
                      : 'Use the row above to add income or spending.'}
                  </td>
                </tr>
              ) : (
                visibleRecords.map((rec) => {
                  const isPositive = rec.value > 0;
                  const isNegative = rec.value < 0;
                  const isSelected = selectedRecordId === rec.id;
                  const recBalance = recordBalances.get(rec.id) ?? rec.value;
                  const isBalancePositive = recBalance > 0;
                  const isBalanceNegative = recBalance < 0;
                  return (
                    <tr
                      key={rec.id}
                      className={`record-row ${isSelected ? 'record-row-selected' : ''}`}
                      onClick={() => onSelectRecord(rec)}
                    >
                      <td className="td-balance">
                        <span
                          className={`balance-cell ${
                            isBalancePositive
                              ? 'balance-positive'
                              : isBalanceNegative
                              ? 'balance-negative'
                              : 'balance-zero'
                          }`}
                        >
                          {formatCurrency(recBalance)}
                        </span>
                      </td>
                      <td className="td-amount">
                        <span
                          className={`amount-badge ${
                            isPositive
                              ? 'amount-positive'
                              : isNegative
                              ? 'amount-negative'
                              : 'amount-zero'
                          }`}
                        >
                          {isPositive ? `+${formatCurrency(rec.value)}` : formatCurrency(rec.value)}
                        </span>
                      </td>
                      <td className="td-sent">{rec.date_sent}</td>
                      <td className="td-cleared">
                        {rec.date_cleared ? (
                          <span className="cleared-date">{rec.date_cleared}</span>
                        ) : (
                          <span className="badge-pending">Pending</span>
                        )}
                      </td>
                      <td className="td-recipient">{rec.entity}</td>
                      <td className="td-category">
                        {rec.category_id && categoryNameById.has(rec.category_id) ? (
                          <span className="category-pill">
                            {categoryNameById.get(rec.category_id)}
                          </span>
                        ) : (
                          <span className="text-muted">Uncategorized</span>
                        )}
                      </td>
                      <td className="td-description">{rec.description || '—'}</td>
                      <td className="td-action">
                        {rec.reconcile_report_id ? (
                          <span className="badge-reconciled">Reconciled</span>
                        ) : !rec.date_cleared ? (
                          <button
                            type="button"
                            className="btn-clear-record"
                            onClick={(e) => {
                              e.stopPropagation();
                              onMarkCleared(rec.id);
                            }}
                            title="Mark as cleared today"
                          >
                            Mark Cleared
                          </button>
                        ) : (
                          <span className="badge-cleared-check">Cleared</span>
                        )}
                        {hasLinkedBudget && rec.exclude_from_budget && (
                          <span className="badge-pending" style={{ marginLeft: '0.35rem' }} title="Excluded from budget">
                            Excluded
                          </span>
                        )}
                        {hasLinkedBudget && !rec.exclude_from_budget && rec.recurring_transaction_id && (
                          <span className="badge-account-type badge-budget" style={{ marginLeft: '0.35rem' }} title="Linked to recurring bill/income">
                            Bill
                          </span>
                        )}
                      </td>
                    </tr>
                  );
                })
              )}
            </tbody>
          </table>
          {hasMoreRows && (
            <div
              ref={loadMoreRef}
              style={{
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                gap: '0.75rem',
                padding: '0.75rem 1rem',
                borderTop: '1px solid var(--border)',
                backgroundColor: '#f8fafc',
                flexWrap: 'wrap',
              }}
            >
              <span className="text-muted font-sm">
                Showing {visibleRecords.length} of {sortedRecords.length} records
              </span>
              <div style={{ display: 'flex', gap: '0.5rem' }}>
                <button
                  type="button"
                  className="btn-secondary btn-sm"
                  onClick={() =>
                    setVisibleCount((prev) =>
                      Math.min(prev + VISIBLE_ROWS_INCREMENT, sortedRecords.length)
                    )
                  }
                >
                  Load {Math.min(VISIBLE_ROWS_INCREMENT, sortedRecords.length - visibleRecords.length)} more
                </button>
                <button
                  type="button"
                  className="btn-secondary btn-sm"
                  onClick={() => setVisibleCount(sortedRecords.length)}
                >
                  Show all
                </button>
              </div>
            </div>
          )}
        </div>
      )}
    </section>
  );
});
