'use client';

import { useState, useEffect, type FormEvent } from 'react';
import { patchAccount } from '../../lib/api';
import { getLocalTodayIso } from '../../lib/bills';
import { parseNonNegativeCurrency, parsePositiveCurrency } from '../../lib/loans';
import type { Account, LoanDetailsPatchRequest } from '../../lib/types';
import { DateInput } from '../DateInput';

interface LoanDetailsTabProps {
  token: string;
  account: Account;
  onAccountUpdated: (updated: Account) => void;
}

export function LoanDetailsTab({ token, account, onAccountUpdated }: LoanDetailsTabProps) {
  const details = account.loan_details;
  const [startDate, setStartDate] = useState(details?.start_date ?? getLocalTodayIso());
  const [originalPrincipal, setOriginalPrincipal] = useState(
    details ? String(details.original_principal) : ''
  );
  const [useBaseline, setUseBaseline] = useState(
    Boolean(details?.tracking_start_date && details?.tracking_start_principal !== null)
  );
  const [trackingStartDate, setTrackingStartDate] = useState(
    details?.tracking_start_date ?? getLocalTodayIso()
  );
  const [trackingStartPrincipal, setTrackingStartPrincipal] = useState(
    details?.tracking_start_principal !== null && details?.tracking_start_principal !== undefined
      ? String(details.tracking_start_principal)
      : ''
  );
  const [lastPaidDate, setLastPaidDate] = useState(details?.last_paid_date ?? '');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const [successMsg, setSuccessMsg] = useState('');

  useEffect(() => {
    const next = account.loan_details;
    if (!next) return;
    setStartDate(next.start_date);
    setOriginalPrincipal(String(next.original_principal));
    const hasBase = Boolean(
      next.tracking_start_date &&
        next.tracking_start_principal !== null &&
        next.tracking_start_principal !== undefined
    );
    setUseBaseline(hasBase);
    setTrackingStartDate(next.tracking_start_date ?? getLocalTodayIso());
    setTrackingStartPrincipal(
      next.tracking_start_principal !== null && next.tracking_start_principal !== undefined
        ? String(next.tracking_start_principal)
        : ''
    );
    setLastPaidDate(next.last_paid_date ?? '');
  }, [account.loan_details]);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError('');
    setSuccessMsg('');

    const parsedOrig = parsePositiveCurrency(originalPrincipal);
    if (parsedOrig === null) {
      setError('Original principal must be greater than $0.00.');
      return;
    }
    if (!startDate.trim()) {
      setError('Loan start date is required.');
      return;
    }

    const patch: LoanDetailsPatchRequest = {
      start_date: startDate.trim(),
      original_principal: parsedOrig,
      last_paid_date: lastPaidDate.trim() ? lastPaidDate.trim() : null,
    };

    if (useBaseline) {
      const parsedTrack = parseNonNegativeCurrency(trackingStartPrincipal);
      if (!trackingStartDate.trim() || parsedTrack === null) {
        setError('Both baseline date and non-negative baseline principal are required.');
        return;
      }
      if (trackingStartDate.trim() < startDate.trim()) {
        setError('Baseline date cannot be earlier than the loan start date.');
        return;
      }
      patch.tracking_start_date = trackingStartDate.trim();
      patch.tracking_start_principal = parsedTrack;
    } else {
      patch.tracking_start_date = null;
      patch.tracking_start_principal = null;
    }

    setSaving(true);
    try {
      const updated = await patchAccount(token, account.id, { loan_details: patch });
      onAccountUpdated(updated);
      setSuccessMsg('Loan details saved.');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to update loan details.');
    } finally {
      setSaving(false);
    }
  };

  return (
    <section className="new-record-section loan-details-tab">
      <h3>Loan Origination &amp; Tracking Baseline</h3>
      <p className="text-muted mb-3">
        Update your original loan terms or configure a mid-term principal baseline to scope
        observed interest calculations.
      </p>
      {error && <div className="alert-error mb-3">{error}</div>}
      {successMsg && <div className="alert-success mb-3">{successMsg}</div>}

      <form onSubmit={handleSubmit}>
        <div className="loan-form-grid">
          <div className="form-group">
            <label htmlFor="edit-loan-start-date">Loan Start Date</label>
            <DateInput
              id="edit-loan-start-date"
              value={startDate}
              onChange={setStartDate}
              required
              disabled={saving}
            />
          </div>
          <div className="form-group">
            <label htmlFor="edit-loan-orig-principal">Original Principal ($)</label>
            <input
              id="edit-loan-orig-principal"
              type="text"
              inputMode="decimal"
              required
              disabled={saving}
              value={originalPrincipal}
              onChange={(e) => setOriginalPrincipal(e.target.value)}
            />
          </div>
        </div>

        <div className="form-group">
          <label htmlFor="edit-loan-last-paid">Last Paid Date (Optional)</label>
          <div style={{ display: 'flex', gap: '0.5rem', alignItems: 'center' }}>
            <DateInput
              id="edit-loan-last-paid"
              value={lastPaidDate}
              onChange={setLastPaidDate}
              disabled={saving}
            />
            {lastPaidDate && (
              <button
                type="button"
                className="btn-secondary btn-sm"
                onClick={() => setLastPaidDate('')}
                disabled={saving}
              >
                Clear
              </button>
            )}
          </div>
          <p className="loan-field-hint">
            Automatically updates when you log a payment record or mark a payment reminder as paid.
          </p>
        </div>

        <div className="form-group mt-3">
          <label style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', cursor: 'pointer' }}>
            <input
              id="edit-loan-baseline-toggle"
              type="checkbox"
              checked={useBaseline}
              disabled={saving}
              onChange={(e) => setUseBaseline(e.target.checked)}
            />
            <span>Use mid-term tracking baseline for observed interest</span>
          </label>
          <p className="loan-field-hint">
            When enabled, observed interest paid only compares logged payments and principal changes
            on or after the baseline date.
          </p>
        </div>

        {useBaseline && (
          <div className="loan-form-grid loan-baseline-box">
            <div className="form-group">
              <label htmlFor="edit-loan-baseline-date">Baseline Date</label>
              <DateInput
                id="edit-loan-baseline-date"
                value={trackingStartDate}
                onChange={setTrackingStartDate}
                required
                disabled={saving}
              />
            </div>
            <div className="form-group">
              <label htmlFor="edit-loan-baseline-principal">Principal on Baseline Date ($)</label>
              <input
                id="edit-loan-baseline-principal"
                type="text"
                inputMode="decimal"
                required
                disabled={saving}
                value={trackingStartPrincipal}
                onChange={(e) => setTrackingStartPrincipal(e.target.value)}
              />
            </div>
          </div>
        )}

        <div className="form-actions mt-3">
          <button type="submit" className="btn-primary" disabled={saving}>
            {saving ? 'Saving...' : 'Save Loan Details'}
          </button>
        </div>
      </form>
    </section>
  );
}
