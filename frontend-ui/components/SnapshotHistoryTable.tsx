'use client';

import type React from 'react';
import { AccountSnapshot } from '../lib/types';
import { formatCurrency } from '../lib/formatters';

interface SnapshotHistoryTableProps {
  snapshots: AccountSnapshot[];
  displaySnapshots: AccountSnapshot[];
  diffMap: Map<string, number | null>;
  selectedSnapshotId: string | null;
  loading: boolean;
  onSelectForEdit: (snap: AccountSnapshot) => void;
  onDelete: (e: React.MouseEvent, snapshotId: string) => void;
}

export function SnapshotHistoryTable({
  snapshots,
  displaySnapshots,
  diffMap,
  selectedSnapshotId,
  loading,
  onSelectForEdit,
  onDelete,
}: SnapshotHistoryTableProps) {
  return (
    <section className="existing-records-section">
      <div className="section-title-row">
        <h3>Snapshot History</h3>
        <span className="records-count-badge">
          {snapshots.length} snapshot{snapshots.length === 1 ? '' : 's'}
        </span>
      </div>

      {loading ? (
        <div className="records-loading">Loading snapshots...</div>
      ) : (
        <div className="records-table-container">
          <table className="records-table">
            <thead>
              <tr>
                <th className="th-sent">Date</th>
                <th className="th-amount">Valuation</th>
                <th className="th-balance">Change from Prior</th>
                <th className="th-description">Recorded At</th>
                <th className="th-action">Actions</th>
              </tr>
            </thead>
            <tbody>
              {displaySnapshots.length === 0 ? (
                <tr>
                  <td colSpan={5} className="records-empty">
                    No snapshots recorded yet. Use the form above to record your first valuation.
                  </td>
                </tr>
              ) : (
                displaySnapshots.map((snap) => {
                  const isSelected = selectedSnapshotId === snap.id;
                  const diff = diffMap.get(snap.id);
                  const isPositiveDiff = diff !== null && diff !== undefined && diff > 0;
                  const isNegativeDiff = diff !== null && diff !== undefined && diff < 0;

                  return (
                    <tr
                      key={snap.id}
                      className={`record-row ${isSelected ? 'record-row-selected' : ''}`}
                      onClick={() => onSelectForEdit(snap)}
                    >
                      <td className="td-sent">
                        <span className="snapshot-date-badge">{snap.snapshot_date}</span>
                      </td>
                      <td className="td-amount">
                        <span
                          className={`amount-badge ${
                            snap.value >= 0 ? 'amount-positive' : 'amount-negative'
                          }`}
                        >
                          {formatCurrency(snap.value)}
                        </span>
                      </td>
                      <td className="td-balance">
                        {diff === null || diff === undefined ? (
                          <span className="balance-zero">— (First entry)</span>
                        ) : (
                          <span
                            className={`balance-cell ${
                              isPositiveDiff
                                ? 'balance-positive'
                                : isNegativeDiff
                                ? 'balance-negative'
                                : 'balance-zero'
                            }`}
                          >
                            {isPositiveDiff ? '+' : ''}
                            {formatCurrency(diff)}
                          </span>
                        )}
                      </td>
                      <td className="td-description">
                        <span className="snapshot-timestamp">
                          {new Date(snap.created_at).toLocaleString('en-US', {
                            month: 'short',
                            day: 'numeric',
                            year: 'numeric',
                            hour: '2-digit',
                            minute: '2-digit',
                          })}
                        </span>
                      </td>
                      <td className="td-action">
                        <div className="snapshot-action-buttons">
                          <button
                            type="button"
                            className="btn-edit-snapshot"
                            onClick={(e) => {
                              e.stopPropagation();
                              onSelectForEdit(snap);
                            }}
                            title="Edit valuation"
                          >
                            Edit
                          </button>
                          <button
                            type="button"
                            className="btn-delete-snapshot"
                            onClick={(e) => onDelete(e, snap.id)}
                            title="Delete snapshot"
                          >
                            Delete
                          </button>
                        </div>
                      </td>
                    </tr>
                  );
                })
              )}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
