'use client';

import { useState, type FormEvent } from 'react';
import { markAccountAlertPaid, patchAccount } from '../../lib/api/accounts';
import { getLocalTodayIso } from '../../lib/bills';
import {
  formatOrdinalDay,
  isPaymentAlertAccountType,
  parseValidAlertDay,
} from '../../lib/creditCardAlerts';
import type { Account } from '../../lib/types';
import { DateInput } from '../DateInput';

interface CreditCardAlertControlProps {
  token: string;
  account: Account;
  onAccountUpdated?: (updated: Account) => void;
}

export function CreditCardAlertControl({
  token,
  account,
  onAccountUpdated,
}: CreditCardAlertControlProps) {
  const [editing, setEditing] = useState(false);
  const [enabled, setEnabled] = useState(Boolean(account.alert_on));
  const [dayInput, setDayInput] = useState(String(account.alert_day ?? 15));
  const [alertOnInput, setAlertOnInput] = useState(account.alert_on ?? '');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  if (!isPaymentAlertAccountType(account.type)) {
    return null;
  }

  const openEditor = () => {
    setEnabled(Boolean(account.alert_on));
    setDayInput(String(account.alert_day ?? 15));
    setAlertOnInput(account.alert_on ?? '');
    setError('');
    setEditing(true);
  };

  const handleSave = async (e: FormEvent) => {
    e.preventDefault();
    setError('');
    if (!enabled) {
      setSaving(true);
      try {
        const updated = await patchAccount(token, account.id, { alert_on: null, alert_day: null });
        onAccountUpdated?.(updated);
        setEditing(false);
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Failed to disable payment alert');
      } finally {
        setSaving(false);
      }
      return;
    }

    const parsedDay = parseValidAlertDay(dayInput);
    if (parsedDay === null) {
      setError('Payment alert day must be a whole number from 1 to 31.');
      return;
    }

    setSaving(true);
    try {
      const updated = await patchAccount(token, account.id, {
        alert_day: parsedDay,
        ...(alertOnInput.trim() ? { alert_on: alertOnInput.trim() } : { as_of_date: getLocalTodayIso() }),
      });
      onAccountUpdated?.(updated);
      setEditing(false);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save payment alert');
    } finally {
      setSaving(false);
    }
  };

  const handleMarkPaid = async () => {
    setError('');
    setSaving(true);
    try {
      const updated = await markAccountAlertPaid(token, account.id, getLocalTodayIso());
      onAccountUpdated?.(updated);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to mark payment alert as paid');
    } finally {
      setSaving(false);
    }
  };

  const isDueOrOverdue = Boolean(account.alert_on && getLocalTodayIso() >= account.alert_on);

  return (
    <div className="cc-alert-control" style={{ marginTop: '0.5rem' }}>
      {error && <div className="alert-error">{error}</div>}
      {!editing ? (
        <div
          style={{
            display: 'flex',
            flexWrap: 'wrap',
            alignItems: 'center',
            gap: '0.625rem',
            marginTop: '0.35rem',
          }}
        >
          <span
            style={{
              fontSize: '0.9rem',
              color: 'var(--muted)',
              lineHeight: 1.4,
            }}
          >
            {account.alert_on
              ? `Payment alert: Next reminder ${account.alert_on} (monthly on the ${formatOrdinalDay(account.alert_day ?? 1)})`
              : 'Payment alert: Off'}
          </span>
          {isDueOrOverdue && (
            <button
              type="button"
              className="btn-paid btn-sm"
              onClick={handleMarkPaid}
              disabled={saving}
            >
              {saving ? 'Saving…' : 'Paid'}
            </button>
          )}
          <button
            type="button"
            className="btn-secondary btn-sm"
            onClick={openEditor}
            disabled={saving}
          >
            {account.alert_on ? 'Edit Alert' : 'Set Alert'}
          </button>
        </div>
      ) : (
        <form onSubmit={handleSave} className="inline-edit-form" style={{ marginTop: '0.25rem' }}>
          <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: '0.75rem' }}>
            <label style={{ display: 'flex', alignItems: 'center', gap: '0.35rem' }}>
              <input
                type="checkbox"
                checked={enabled}
                onChange={(e) => setEnabled(e.target.checked)}
              />
              Enable monthly payment reminder
            </label>
            {enabled && (
              <>
                <label style={{ display: 'flex', alignItems: 'center', gap: '0.35rem' }}>
                  Day of month (1–31):
                  <input
                    type="number"
                    min={1}
                    max={31}
                    value={dayInput}
                    onChange={(e) => setDayInput(e.target.value)}
                    style={{ width: '4.5rem' }}
                    required
                  />
                </label>
                <label
                  htmlFor={`cc-alert-on-${account.id}`}
                  style={{ display: 'flex', alignItems: 'center', gap: '0.35rem' }}
                >
                  Next alert date (optional):
                  <DateInput
                    id={`cc-alert-on-${account.id}`}
                    value={alertOnInput}
                    onChange={setAlertOnInput}
                    disabled={saving}
                  />
                </label>
              </>
            )}
            <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
              <button type="submit" className="btn-primary btn-sm" disabled={saving}>
                {saving ? 'Saving…' : 'Save Alert'}
              </button>
              <button
                type="button"
                className="btn-secondary btn-sm"
                onClick={() => setEditing(false)}
                disabled={saving}
              >
                Cancel
              </button>
            </div>
          </div>
        </form>
      )}
    </div>
  );
}
