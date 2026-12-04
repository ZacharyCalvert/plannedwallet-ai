'use client';

import { useState } from 'react';
import { createAccount, type CreateAccountOptions } from '../lib/api';
import { Account, LoanDetailsRequest } from '../lib/types';
import {
  ACCOUNT_DIGITS_WARNING_TEXT,
  hasAccountDigitsWarning,
} from '../lib/accountValidation';
import { getLocalTodayIso } from '../lib/bills';
import { isPaymentAlertAccountType, parseValidAlertDay } from '../lib/creditCardAlerts';
import { parseNonNegativeCurrency, parsePositiveCurrency } from '../lib/loans';
import { LoanCreateFields, type LoanCreateFieldsState } from './loan/LoanCreateFields';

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
  const [loanFields, setLoanFields] = useState<LoanCreateFieldsState>(() => {
    const today = getLocalTodayIso();
    return {
      startDate: today,
      originalPrincipal: '',
      useMidTermBaseline: false,
      trackingStartDate: today,
      trackingStartPrincipal: '',
      lastPaidDate: '',
    };
  });
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const buildLoanDetails = (): LoanDetailsRequest | string => {
    const origPrincipal = parsePositiveCurrency(loanFields.originalPrincipal);
    if (origPrincipal === null) {
      return 'Original principal must be greater than $0.00.';
    }
    if (!loanFields.startDate.trim()) {
      return 'Loan start date is required.';
    }
    const details: LoanDetailsRequest = {
      start_date: loanFields.startDate.trim(),
      original_principal: origPrincipal,
    };
    if (loanFields.useMidTermBaseline) {
      const trackPrincipal = parseNonNegativeCurrency(loanFields.trackingStartPrincipal);
      if (!loanFields.trackingStartDate.trim() || trackPrincipal === null) {
        return 'Both baseline date and non-negative baseline principal are required.';
      }
      if (loanFields.trackingStartDate.trim() < details.start_date) {
        return 'Baseline date cannot be earlier than the loan start date.';
      }
      details.tracking_start_date = loanFields.trackingStartDate.trim();
      details.tracking_start_principal = trackPrincipal;
    }
    if (loanFields.lastPaidDate.trim()) {
      details.last_paid_date = loanFields.lastPaidDate.trim();
    }
    return details;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    const options: CreateAccountOptions = {};
    if (isPaymentAlertAccountType(accountType) && alertEnabled) {
      const parsedDay = parseValidAlertDay(alertDayInput);
      if (parsedDay === null) {
        setError('Payment alert day must be a whole number from 1 to 31.');
        return;
      }
      options.alert_day = parsedDay;
      options.as_of_date = getLocalTodayIso();
    }
    if (accountType === 'loan') {
      const built = buildLoanDetails();
      if (typeof built === 'string') {
        setError(built);
        return;
      }
      options.loan_details = built;
    }
    setLoading(true);
    try {
      const hasOptions = Object.keys(options).length > 0;
      const created = await createAccount(
        token,
        name.trim(),
        accountType,
        description.trim(),
        hasOptions ? options : undefined
      );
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
            <option value="loan">Loan</option>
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
                : accountType === 'loan'
                ? 'e.g. Primary Home Mortgage or Auto Loan'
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
                : accountType === 'loan'
                ? 'e.g. Fixed-rate auto loan or residential mortgage tracking'
                : accountType === 'snapshot'
                ? 'e.g. Periodic manual valuation tracking of trading portfolio'
                : accountType === 'asset'
                ? 'e.g. Cryptocurrency holdings including Bitcoin, Ethereum, and Solana'
                : 'e.g. Household bills and everyday purchases'
            }
          />
        </div>
        {accountType === 'loan' && (
          <LoanCreateFields
            values={loanFields}
            onChange={setLoanFields}
            disabled={loading}
          />
        )}
        {isPaymentAlertAccountType(accountType) && (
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
