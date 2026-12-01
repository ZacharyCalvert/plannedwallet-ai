'use client';

import type { Account, RecurringTransaction } from '../../lib/types';
import { formatCurrency } from '../../lib/formatters';
import {
  formatBillScheduleLabel,
  getBillDisplayName,
  getEffectiveNotifyDays,
} from '../../lib/bills';
import { isoToDisplayDate } from '../DateInput';
import {
  capitalize,
  isCashFlowAccount,
  type PaneCopyConfig,
} from './recurringCopy';

interface RecurringScheduleTableProps {
  copy: PaneCopyConfig;
  sortedItems: RecurringTransaction[];
  totalCount: number;
  editingId: string | null;
  applyingId: string | null;
  confirmDeleteId: string | null;
  deletingId: string | null;
  allowTransfers: boolean;
  accountById: Map<string, Account>;
  accountNameById: Map<string, string>;
  categoryNameById: Map<string, string>;
  onApply: (item: RecurringTransaction) => void;
  onStartEdit: (item: RecurringTransaction) => void;
  onRequestDelete: (id: string) => void;
  onCancelDelete: () => void;
  onConfirmDelete: (id: string) => void;
}

export function RecurringScheduleTable({
  copy,
  sortedItems,
  totalCount,
  editingId,
  applyingId,
  confirmDeleteId,
  deletingId,
  allowTransfers,
  accountById,
  accountNameById,
  categoryNameById,
  onApply,
  onStartEdit,
  onRequestDelete,
  onCancelDelete,
  onConfirmDelete,
}: RecurringScheduleTableProps) {
  return (
    <section className="records-table-section">
      <div className="section-title-row">
        <h3>
          {copy.tableHeading} <span className="records-count-badge">{totalCount}</span>
        </h3>
      </div>
      <div className="records-table-container">
        <table className="records-table">
          <thead>
            <tr>
              <th>{copy.firstColumnHeader}</th>
              <th style={{ textAlign: 'right' }}>Amount</th>
              <th>Schedule</th>
              <th>Next Due</th>
              <th>{copy.lastDateLabel}</th>
              <th>Account / Category</th>
              <th>Reminder</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            {sortedItems.length === 0 ? (
              <tr>
                <td colSpan={8} className="records-empty">
                  {copy.emptyTableText}
                </td>
              </tr>
            ) : (
              sortedItems.map((item) => {
                const isApplying = applyingId === item.id;
                const isConfirming = confirmDeleteId === item.id;
                const isDeleting = deletingId === item.id;
                const accName = item.account_id ? accountNameById.get(item.account_id) : null;
                const transferAcc = item.transfer_account_id
                  ? accountById.get(item.transfer_account_id) || null
                  : null;
                const catName = item.category_id ? categoryNameById.get(item.category_id) : null;
                return (
                  <tr key={item.id} className={editingId === item.id ? 'record-row-selected' : ''}>
                    <td>
                      <div className="font-semibold">{getBillDisplayName(item)}</div>
                      {item.name && item.name.trim() !== '' && (
                        <div className="text-sm">{item.entity}</div>
                      )}
                      {item.description && (
                        <div className="text-muted text-sm">{item.description}</div>
                      )}
                    </td>
                    <td
                      className={
                        item.amount < 0 ? 'amount-negative td-amount' : 'amount-positive td-amount'
                      }
                      style={{ textAlign: 'right' }}
                    >
                      {formatCurrency(item.amount)}
                    </td>
                    <td>{formatBillScheduleLabel(item)}</td>
                    <td>
                      <div className="bill-due-cell">
                        <span>
                          {item.next_due_date ? isoToDisplayDate(item.next_due_date) : '—'}
                        </span>
                        <span className={`badge-bill-status badge-due-${item.due_status}`}>
                          {capitalize(item.due_status)}
                        </span>
                      </div>
                    </td>
                    <td>
                      {item.last_date_applied ? (
                        isoToDisplayDate(item.last_date_applied)
                      ) : (
                        <span className="text-muted">Never</span>
                      )}
                    </td>
                    <td>
                      {accName ? (
                        <div>
                          <div>{accName}</div>
                          {allowTransfers && transferAcc && (
                            <div
                              className="text-sm font-medium"
                              style={{ color: 'var(--primary)' }}
                            >
                              → {transferAcc.name}
                              {isCashFlowAccount(transferAcc) ? ' (Money In)' : ''}
                            </div>
                          )}
                          <div className="text-muted text-sm">{catName || 'Uncategorized'}</div>
                        </div>
                      ) : (
                        <span className="text-muted">Unlinked</span>
                      )}
                    </td>
                    <td>
                      {item.reminder ? `On (${getEffectiveNotifyDays(item)}d)` : 'Off'}
                      {item.earmark && <div className="text-xs text-muted">Earmarked</div>}
                    </td>
                    <td>
                      {isConfirming ? (
                        <div className="delete-confirm-actions">
                          <button
                            type="button"
                            className="btn-secondary btn-sm"
                            onClick={onCancelDelete}
                            disabled={isDeleting}
                          >
                            Cancel
                          </button>
                          <button
                            type="button"
                            className="btn-danger-outline btn-sm"
                            onClick={() => onConfirmDelete(item.id)}
                            disabled={isDeleting}
                          >
                            {isDeleting ? 'Deleting...' : 'Confirm'}
                          </button>
                        </div>
                      ) : (
                        <div className="bill-row-actions">
                          {item.account_id && (
                            <button
                              type="button"
                              className="btn-primary btn-sm"
                              disabled={isApplying}
                              onClick={() => onApply(item)}
                            >
                              {isApplying ? 'Applying...' : 'Apply'}
                            </button>
                          )}
                          <button
                            type="button"
                            className="btn-secondary btn-sm"
                            onClick={() => onStartEdit(item)}
                          >
                            Edit
                          </button>
                          <button
                            type="button"
                            className="btn-danger-outline btn-sm"
                            onClick={() => onRequestDelete(item.id)}
                          >
                            Delete
                          </button>
                        </div>
                      )}
                    </td>
                  </tr>
                );
              })
            )}
          </tbody>
        </table>
      </div>
    </section>
  );
}
