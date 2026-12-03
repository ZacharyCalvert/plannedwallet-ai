'use client';

import { useState } from 'react';
import { createAccount } from '../lib/api';
import { Account } from '../lib/types';
import {
  ACCOUNT_DIGITS_WARNING_TEXT,
  hasAccountDigitsWarning,
} from '../lib/accountValidation';
import { getLocalTodayIso } from '../lib/bills';
import { parseValidAlertDay } from '../lib/creditCardAlerts';

interface NewAccountFormProps {
  token: string;
  onSuccess: (newAccount: Account) => void;
  onCancel: () => void;
}

export function NewAccountForm({ token, onSuccess, onCancel }: NewAccountFormProps) {
  const [name, setName] = useState('');
  const [accountType, setAccountType] = useState('checking');
  const [description, setDescription] = useState('');
  const [alertEnabled, setAlertEnabled] = useState(false);
  const [alertDayInput, setAlertDayInput] = useState('15');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    let options: { alert_day?: number; as_of_date?: string } | undefined;
    if (accountType === 'credit card' && alertEnabled) {
      const parsedDay = parseValidAlertDay(alertDayInput);
      if (parsedDay === null) {
        setError('Payment alert day must be a whole number from 1 to 31.');
        return;
      }
      options = { alert_day: parsedDay, as_of_date: getLocalTodayIso() };
    }
    setLoading(true);
    try {
      const created = await createAccount(token, name.trim(), accountType, description.trim(), options);
      onSuccess(created);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to create account');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="card new-account-card">
      <div className="new-account-header">
        <h3>Create New Account</h3>
      </div>
      {error && <div className="alert-error">{error}</div>}
      {(hasAccountDigitsWarning(name) || hasAccountDigitsWarning(description)) && (
        <div className="warning-banner mb-3" role="alert">
          <span className="warning-icon" aria-hidden="true">⚠️</span>
          <span>{ACCOUNT_DIGITS_WARNING_TEXT}</span>
        </div>
      )}
      <form onSubmit={handleSubmit}>
        <div className="form-group">
          <label htmlFor="account-type">Account Type</label>
          <select
            id="account-type"
            value={accountType}
            onChange={(e) => setAccountType(e.target.value)}
          >
            <option value="checking">Checking</option>
            <option value="savings">Savings</option>
            <option value="credit card">Credit Card</option>
            <option value="snapshot">Snapshot</option>
            <option value="asset">Asset</option>
          </select>
        </div>
        <div className="form-group">
          <label htmlFor="account-name">Account Name</label>
          <input
            id="account-name"
            type="text"
            required
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder={
              accountType === 'savings'
                ? 'e.g. Emergency Savings'
                : accountType === 'credit card'
                ? 'e.g. Preferred Rewards Card'
                : accountType === 'snapshot'
                ? 'e.g. Day Trading Portfolio'
                : accountType === 'asset'
                ? 'e.g. Crypto Portfolio'
                : 'e.g. Primary Everyday Checking'
            }
          />
        </div>
        <div className="form-group">
          <label htmlFor="account-desc">Description</label>
          <textarea
            id="account-desc"
            required
            rows={3}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            placeholder={
              accountType === 'savings'
                ? 'e.g. Emergency reserve and long-term savings fund'
                : accountType === 'credit card'
                ? 'e.g. Dining, travel, and rewards card'
                : accountType === 'snapshot'
                ? 'e.g. Periodic manual valuation tracking of trading portfolio'
                : accountType === 'asset'
                ? 'e.g. Cryptocurrency holdings including Bitcoin, Ethereum, and Solana'
                : 'e.g. Household bills and everyday purchases'
            }
          />
        </div>
        {accountType === 'credit card' && (
          <div className="form-group">
            <label style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', cursor: 'pointer' }}>
              <input
                id="account-alert-enabled"
                type="checkbox"
                checked={alertEnabled}
                onChange={(e) => setAlertEnabled(e.target.checked)}
              />
              <span>Enable monthly payment reminder</span>
            </label>
            {alertEnabled && (
              <div style={{ marginTop: '0.5rem' }}>
                <label htmlFor="account-alert-day">Payment alert day of month (1–31)</label>
                <input
                  id="account-alert-day"
                  type="number"
                  min={1}
                  max={31}
                  required
                  value={alertDayInput}
                  onChange={(e) => setAlertDayInput(e.target.value)}
                />
              </div>
            )}
          </div>
        )}
        <div className="form-actions">
          <button type="button" className="btn-secondary" onClick={onCancel}>
            Cancel
          </button>
          <button type="submit" className="btn-primary" disabled={loading}>
            {loading ? 'Creating...' : 'Create Account'}
          </button>
        </div>
      </form>
    </div>
  );
}
