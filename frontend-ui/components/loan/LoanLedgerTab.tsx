'use client';

import { useMemo, useState, type FormEvent } from 'react';
import { createLoanRecord, deleteLoanRecord, updateLoanRecord } from '../../lib/api';
import { getLocalTodayIso } from '../../lib/bills';
import { formatCurrency } from '../../lib/formatters';
import {
  buildLoanLedgerRows,
  parseNonNegativeCurrency,
  resolveLoanCurrentPrincipal,
} from '../../lib/loans';
import type { Account, LoanRecord } from '../../lib/types';
import { DateInput } from '../DateInput';

interface LoanLedgerTabProps {
  token: string;
  account: Account;
  records: LoanRecord[];
  loading: boolean;
  onRecordsChanged: (nextRecords: LoanRecord[], updatedAccount?: Account) => void;
}

export function LoanLedgerTab({
  token,
  account,
  records,
  loading,
  onRecordsChanged,
}: LoanLedgerTabProps) {
  const details = account.loan_details;
  const currentPrincipal = useMemo(
    () => resolveLoanCurrentPrincipal(details, records),
    [details, records]
  );
  const rows = useMemo(
    () => (details ? buildLoanLedgerRows(details, records) : []),
    [details, records]
  );

  const todayIso = getLocalTodayIso();
  const hasActiveAlert = Boolean(account.alert_on);
  const isAlertDue = Boolean(account.alert_on && todayIso >= account.alert_on);

  const [editingId, setEditingId] = useState<string | null>(null);
  const [paymentDate, setPaymentDate] = useState(todayIso);
  const [paymentAmount, setPaymentAmount] = useState('');
  const [principalRemaining, setPrincipalRemaining] = useState('');
  const [description, setDescription] = useState('');
  const [advanceAlert, setAdvanceAlert] = useState(isAlertDue);
  const [submitting, setSubmitting] = useState(false);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const [confirmDeleteId, setConfirmDeleteId] = useState<string | null>(null);
  const [error, setError] = useState('');

  const resetForm = (nextAlertOn?: string | null) => {
    const nextToday = getLocalTodayIso();
    setEditingId(null);
    setPaymentDate(nextToday);
    setPaymentAmount('');
    setPrincipalRemaining('');
    setDescription('');
    setAdvanceAlert(Boolean(nextAlertOn && nextToday >= nextAlertOn));
    setError('');
  };

  const startEdit = (rec: LoanRecord) => {
    setEditingId(rec.id);
    setPaymentDate(rec.payment_date);
    setPaymentAmount(String(rec.payment_amount));
    setPrincipalRemaining(String(rec.principal_remaining));
    setDescription(rec.description || '');
    setAdvanceAlert(false);
    setError('');
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError('');

    if (!paymentDate.trim()) {
      setError('Payment date is required.');
      return;
    }
    const parsedPayment = parseNonNegativeCurrency(paymentAmount || '0');
    if (parsedPayment === null) {
      setError('Payment amount must be a valid non-negative dollar amount.');
      return;
    }
    const parsedPrincipal = parseNonNegativeCurrency(principalRemaining);
    if (parsedPrincipal === null) {
      setError('Principal remaining must be a valid non-negative dollar amount.');
      return;
    }

    setSubmitting(true);
    try {
      if (editingId) {
        const updated = await updateLoanRecord(token, account.id, editingId, {
          payment_date: paymentDate.trim(),
          payment_amount: parsedPayment,
          principal_remaining: parsedPrincipal,
          description: description.trim(),
        });
        const nextRecords = records.map((r) => (r.id === updated.id ? updated : r));
        onRecordsChanged(nextRecords);
        resetForm(account.alert_on);
      } else {
        const res = await createLoanRecord(token, account.id, {
          payment_date: paymentDate.trim(),
          payment_amount: parsedPayment,
          principal_remaining: parsedPrincipal,
          description: description.trim(),
          advance_alert: hasActiveAlert && advanceAlert,
        });
        onRecordsChanged([...records, res.record], res.account);
        resetForm(res.account?.alert_on ?? account.alert_on);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save loan record.');
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (recordId: string) => {
    setError('');
    setDeletingId(recordId);
    try {
      await deleteLoanRecord(token, account.id, recordId);
      onRecordsChanged(records.filter((r) => r.id !== recordId));
      if (editingId === recordId) {
        resetForm(account.alert_on);
      }
      setConfirmDeleteId(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete loan record.');
    } finally {
      setDeletingId(null);
    }
  };

  return (
    <div className="loan-ledger-tab">
      <section className="new-record-section">
        <div className="loan-form-header">
          <h3>{editingId ? 'Edit Loan Payment Record' : 'Log Loan Payment / Principal Update'}</h3>
          <span className="loan-current-hint">
            Current principal: <strong>{formatCurrency(currentPrincipal)}</strong>
          </span>
        </div>

        {error && <div className="alert-error mb-3">{error}</div>}

        <form onSubmit={handleSubmit}>
          <div className="loan-entry-grid">
            <div className="form-group">
              <label htmlFor="loan-rec-date">Payment Date</label>
              <DateInput
                id="loan-rec-date"
                value={paymentDate}
                onChange={setPaymentDate}
                required
                disabled={submitting}
              />
            </div>
            <div className="form-group">
              <label htmlFor="loan-rec-payment">Payment Amount ($)</label>
              <input
                id="loan-rec-payment"
                type="text"
                inputMode="decimal"
                placeholder="0.00"
                disabled={submitting}
                value={paymentAmount}
                onChange={(e) => setPaymentAmount(e.target.value)}
              />
            </div>
            <div className="form-group">
              <label htmlFor="loan-rec-principal">Principal Remaining ($)</label>
              <input
                id="loan-rec-principal"
                type="text"
                inputMode="decimal"
                required
                placeholder={currentPrincipal.toFixed(2)}
                disabled={submitting}
                value={principalRemaining}
                onChange={(e) => setPrincipalRemaining(e.target.value)}
              />
            </div>
            <div className="form-group loan-entry-desc">
              <label htmlFor="loan-rec-desc">Description (Optional)</label>
              <input
                id="loan-rec-desc"
                type="text"
                maxLength={255}
                placeholder="e.g. Monthly payment or extra principal payment"
                disabled={submitting}
                value={description}
                onChange={(e) => setDescription(e.target.value)}
              />
            </div>
          </div>

          {!editingId && hasActiveAlert && (
            <div className="form-group loan-advance-alert-row">
              <label style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', cursor: 'pointer' }}>
                <input
                  id="loan-advance-alert"
                  type="checkbox"
                  checked={advanceAlert}
                  disabled={submitting}
                  onChange={(e) => setAdvanceAlert(e.target.checked)}
                />
                <span>
                  Advance monthly payment reminder by 1 month (current alert: {account.alert_on})
                </span>
              </label>
            </div>
          )}

          <div className="form-actions">
            {editingId && (
              <button
                type="button"
                className="btn-secondary"
                onClick={() => resetForm(account.alert_on)}
                disabled={submitting}
              >
                Cancel Edit
              </button>
            )}
            <button type="submit" className="btn-primary" disabled={submitting}>
              {submitting
                ? 'Saving...'
                : editingId
                ? 'Update Record'
                : 'Log Payment Record'}
            </button>
          </div>
        </form>
      </section>

      <section className="records-section mt-4">
        <div className="records-header">
          <h3>Payment &amp; Principal Ledger</h3>
          <span className="record-count">
            {records.length} {records.length === 1 ? 'record' : 'records'}
          </span>
        </div>

        {loading ? (
          <div className="records-loading">Loading loan records...</div>
        ) : (
          <div className="table-responsive">
            <table className="records-table">
              <thead>
                <tr>
                  <th>Date</th>
                  <th className="text-right">Payment</th>
                  <th className="text-right">Principal Remaining</th>
                  <th className="text-right">Principal Change</th>
                  <th className="text-right">Observed Interest</th>
                  <th>Description</th>
                  <th className="text-right">Actions</th>
                </tr>
              </thead>
              <tbody>
                {rows.length === 0 ? (
                  <tr>
                    <td colSpan={7} className="empty-table-cell">
                      No payment records logged yet. Use the form above to log your first payment
                      or principal update.
                    </td>
                  </tr>
                ) : (
                  rows.map((row) => {
                    const rec = row.record;
                    const isDeleting = deletingId === rec.id;
                    const isConfirming = confirmDeleteId === rec.id;
                    const deltaClass =
                      row.principalDelta < 0
                        ? 'text-success'
                        : row.principalDelta > 0
                        ? 'text-danger'
                        : 'text-muted';
                    return (
                      <tr key={rec.id} className={editingId === rec.id ? 'loan-row-editing' : ''}>
                        <td>
                          <span className="snapshot-date-badge">{rec.payment_date}</span>
                          {!row.inTrackingScope && (
                            <span
                              className="loan-prebaseline-badge"
                              title="Predates mid-term tracking baseline"
                            >
                              Pre-baseline
                            </span>
                          )}
                        </td>
                        <td className="text-right font-mono">
                          {rec.payment_amount > 0 ? formatCurrency(rec.payment_amount) : '—'}
                        </td>
                        <td className="text-right font-mono font-semibold">
                          {formatCurrency(rec.principal_remaining)}
                        </td>
                        <td className={`text-right font-mono ${deltaClass}`}>
                          {row.principalDelta > 0 ? '+' : ''}
                          {formatCurrency(row.principalDelta)}
                        </td>
                        <td className="text-right font-mono">
                          {row.impliedInterest !== null
                            ? formatCurrency(row.impliedInterest)
                            : '—'}
                        </td>
                        <td>{rec.description || <span className="text-muted">—</span>}</td>
                        <td className="text-right">
                          {isConfirming ? (
                            <div className="snapshot-action-buttons">
                              <button
                                type="button"
                                className="btn-danger btn-sm"
                                disabled={isDeleting}
                                onClick={() => void handleDelete(rec.id)}
                              >
                                {isDeleting ? 'Deleting...' : 'Confirm'}
                              </button>
                              <button
                                type="button"
                                className="btn-secondary btn-sm"
                                disabled={isDeleting}
                                onClick={() => setConfirmDeleteId(null)}
                              >
                                Cancel
                              </button>
                            </div>
                          ) : (
                            <div className="snapshot-action-buttons">
                              <button
                                type="button"
                                className="btn-edit-snapshot"
                                onClick={() => startEdit(rec)}
                                disabled={submitting || isDeleting}
                              >
                                Edit
                              </button>
                              <button
                                type="button"
                                className="btn-delete-snapshot"
                                onClick={() => setConfirmDeleteId(rec.id)}
                                disabled={submitting || isDeleting}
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
        )}
      </section>
    </div>
  );
}
