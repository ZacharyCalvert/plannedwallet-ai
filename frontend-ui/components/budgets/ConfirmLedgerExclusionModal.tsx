'use client';

import type { LedgerExclusionImpact } from '../../lib/budgets';
import { formatCurrency } from '../../lib/formatters';

interface ConfirmLedgerExclusionModalProps {
  isOpen: boolean;
  saving: boolean;
  impact: LedgerExclusionImpact;
  affectedCategoryNames: string[];
  onCancel: () => void;
  onConfirm: () => void;
}

export function ConfirmLedgerExclusionModal({
  isOpen,
  saving,
  impact,
  affectedCategoryNames,
  onCancel,
  onConfirm,
}: ConfirmLedgerExclusionModalProps) {
  if (!isOpen) return null;

  const recordWord = impact.removedCount === 1 ? 'record' : 'records';
  const categoryList =
    affectedCategoryNames.length > 0 ? affectedCategoryNames.join(', ') : 'the selected categories';

  return (
    <div
      className="modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="confirm-ledger-exclusion-title"
    >
      <div className="modal-content">
        <div className="modal-header">
          <h3 id="confirm-ledger-exclusion-title">Confirm Category Exclusion</h3>
          <button
            type="button"
            className="btn-close"
            onClick={onCancel}
            disabled={saving}
            aria-label="Close"
          >
            &times;
          </button>
        </div>

        <div className="modal-body">
          <div className="warning-banner">
            <span className="warning-icon" aria-hidden="true">⚠️</span>
            <div>
              <strong>
                Warning: This will permanently remove {impact.removedCount} ledger {recordWord}.
              </strong>
            </div>
          </div>

          <p className="mt-3">
            Excluding <strong>{categoryList}</strong> will remove{' '}
            <strong>
              {impact.removedCount} ledger {recordWord}
            </strong>{' '}
            from this budget&apos;s ledger.
          </p>

          <div
            className="mt-3"
            style={{
              backgroundColor: '#f8fafc',
              border: '1px solid var(--border)',
              borderRadius: '6px',
              padding: '0.75rem 0.9rem',
              fontSize: '0.9rem',
              display: 'flex',
              flexDirection: 'column',
              gap: '0.35rem',
            }}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between' }}>
              <span style={{ color: 'var(--muted)' }}>Current ledger spend:</span>
              <strong>{formatCurrency(impact.previousTotalSpend)}</strong>
            </div>
            <div style={{ display: 'flex', justifyContent: 'space-between' }}>
              <span style={{ color: 'var(--muted)' }}>Spend removed:</span>
              <strong>{formatCurrency(impact.removedSpend)}</strong>
            </div>
            <div
              style={{
                display: 'flex',
                justifyContent: 'space-between',
                borderTop: '1px solid var(--border)',
                paddingTop: '0.35rem',
                marginTop: '0.15rem',
              }}
            >
              <span>Adjusted spend after removal:</span>
              <strong>{formatCurrency(impact.adjustedTotalSpend)}</strong>
            </div>
          </div>

          <p className="font-sm mt-3" style={{ color: 'var(--muted)' }}>
            Original transactions in your linked accounts will not be affected. Do you want to continue?
          </p>
        </div>

        <div className="modal-actions mt-4">
          <button type="button" className="btn-secondary" onClick={onCancel} disabled={saving}>
            Cancel
          </button>
          <button type="button" className="btn-danger" onClick={onConfirm} disabled={saving}>
            {saving ? 'Removing...' : `Confirm & Remove ${impact.removedCount} ${recordWord}`}
          </button>
        </div>
      </div>
    </div>
  );
}
