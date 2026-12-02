'use client';

import type { AccountRecord } from '../../lib/types';
import { formatCurrency } from '../../lib/formatters';
import { isoToDisplayDate } from '../DateInput';

interface DeleteRecordModalProps {
  record: AccountRecord;
  deleting: boolean;
  error: string;
  onClose: () => void;
  onConfirm: () => void;
}

export function DeleteRecordModal({
  record,
  deleting,
  error,
  onClose,
  onConfirm,
}: DeleteRecordModalProps) {
  return (
    <div
      className="modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="delete-transaction-modal-title"
    >
      <div className="modal-content modal-danger">
        <div className="modal-header">
          <h3 id="delete-transaction-modal-title">Remove Transaction</h3>
          <button
            type="button"
            className="btn-close"
            onClick={onClose}
            disabled={deleting}
            aria-label="Close"
          >
            ×
          </button>
        </div>

        <div className="modal-body">
          <div className="warning-banner">
            <span className="warning-icon" aria-hidden="true">⚠️</span>
            <div>
              <strong>Warning: This action cannot be undone!</strong>
            </div>
          </div>

          <p className="mt-3">
            Are you sure you want to permanently remove the transaction for{' '}
            <strong>{record.entity}</strong> ({formatCurrency(record.value)}) sent on{' '}
            <strong>{isoToDisplayDate(record.date_sent)}</strong>?
          </p>

          <p className="text-muted font-sm mt-2">
            Removing this record will recalculate your account balance immediately.
          </p>

          {error && <p className="text-danger font-sm mt-3">{error}</p>}
        </div>

        <div className="modal-actions mt-4">
          <button
            type="button"
            className="btn-secondary"
            onClick={onClose}
            disabled={deleting}
          >
            Cancel
          </button>
          <button
            type="button"
            className="btn-danger"
            onClick={onConfirm}
            disabled={deleting}
          >
            {deleting ? 'Removing...' : 'Yes, Remove Transaction'}
          </button>
        </div>
      </div>
    </div>
  );
}

