'use client';

import { useState } from 'react';
import { downgradeSessionToBasic } from '../lib/api';

interface DowngradeSessionModalProps {
  token: string;
  username: string;
  onClose: () => void;
  onDowngraded: (nextToken: string) => void;
}

export function DowngradeSessionModal({
  token,
  username,
  onClose,
  onDowngraded,
}: DowngradeSessionModalProps) {
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState('');

  const handleConfirm = async () => {
    setSubmitting(true);
    setError('');
    try {
      const nextToken = await downgradeSessionToBasic(username, token);
      onDowngraded(nextToken);
    } catch (err: unknown) {
      setError(
        err instanceof Error ? err.message : 'Failed to downgrade session to Basic mode.'
      );
      setSubmitting(false);
    }
  };

  return (
    <div
      className="modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="downgrade-session-modal-title"
    >
      <div className="modal-content">
        <div className="modal-header">
          <h3 id="downgrade-session-modal-title">Hide Premium Features</h3>
          <button
            type="button"
            className="btn-close"
            onClick={onClose}
            disabled={submitting}
            aria-label="Close"
          >
            ×
          </button>
        </div>

        <div className="modal-body">
          <div className="warning-banner">
            <span className="warning-icon" aria-hidden="true">⚠️</span>
            <div>
              <strong>This downgrades your current session to Basic mode.</strong>
            </div>
          </div>

          <p className="mt-3">
            Premium features will be hidden and premium features will be
            blocked for the remainder of this session.
          </p>

          <p className="text-muted font-sm mt-2">
            You must sign out and sign back in to reclaim premium features.
          </p>

          {error && <p className="text-danger font-sm mt-3">{error}</p>}
        </div>

        <div className="modal-actions mt-4">
          <button
            type="button"
            className="btn-secondary"
            onClick={onClose}
            disabled={submitting}
          >
            Cancel
          </button>
          <button
            type="button"
            className="btn-primary"
            onClick={() => void handleConfirm()}
            disabled={submitting}
          >
            {submitting ? 'Downgrading...' : 'Hide Premium Features'}
          </button>
        </div>
      </div>
    </div>
  );
}
