'use client';

import { useState } from 'react';
import { deleteBudget } from '../../lib/api';
import type { Budget } from '../../lib/types';

interface DeleteBudgetModalProps {
  isOpen: boolean;
  onClose: () => void;
  token: string;
  budget: Budget;
  onSuccess: (deletedId: string) => void;
}

export function DeleteBudgetModal({
  isOpen,
  onClose,
  token,
  budget,
  onSuccess,
}: DeleteBudgetModalProps) {
  const [deleting, setDeleting] = useState(false);
  const [error, setError] = useState('');

  if (!isOpen) return null;

  const handleDelete = async () => {
    setDeleting(true);
    setError('');
    try {
      await deleteBudget(token, budget.id);
      onSuccess(budget.id);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to delete budget');
      setDeleting(false);
    }
  };

  return (
    <div
      className="modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="delete-budget-modal-title"
    >
      <div className="modal-content modal-danger">
        <div className="modal-header">
          <h3 id="delete-budget-modal-title">Delete Budget</h3>
          <button
            type="button"
            className="btn-close"
            onClick={onClose}
            disabled={deleting}
            aria-label="Close"
          >
            &times;
          </button>
        </div>

        <div className="modal-body">
          <div className="warning-banner">
            <span className="warning-icon" aria-hidden="true">⚠️</span>
            <div>
              <strong>Warning: This action is permanent and cannot be undone!</strong>
            </div>
          </div>

          <p className="mt-3">
            Are you sure you want to delete <strong>{budget.name}</strong>?
          </p>

          <p className="text-muted font-sm mt-2">
            {budget.budget_type === 'ledger'
              ? 'Deleting this budget will permanently remove its configuration and all ledger entries. Linked account transactions will not be affected.'
              : 'Deleting this budget will remove its configuration. Linked account transactions will not be affected.'}
          </p>

          {error && <p className="text-danger font-sm mt-3">{error}</p>}
        </div>

        <div className="modal-actions mt-4">
          <button type="button" className="btn-secondary" onClick={onClose} disabled={deleting}>
            Cancel
          </button>
          <button type="button" className="btn-danger" onClick={handleDelete} disabled={deleting}>
            {deleting ? 'Deleting...' : 'Yes, Delete Budget'}
          </button>
        </div>
      </div>
    </div>
  );
}
