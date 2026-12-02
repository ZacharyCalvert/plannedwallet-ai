'use client';

import { useMemo, useState } from 'react';
import type { Account, Budget, RecurringTransaction } from '../lib/types';
import { createBudget } from '../lib/api';
import { computeBudgetDailyRates, isBudgetEligibleAccount } from '../lib/budgets';
import { getLocalTodayIso } from '../lib/bills';
import { formatCurrency, parsePositiveAmount } from '../lib/formatters';

interface NewBudgetFormProps {
  token: string;
  accounts: Account[];
  recurringTransactions: RecurringTransaction[];
  onSuccess: (created: Budget) => void;
  onCancel: () => void;
}

export function NewBudgetForm({
  token,
  accounts,
  recurringTransactions,
  onSuccess,
  onCancel,
}: NewBudgetFormProps) {
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [selectedAccountIds, setSelectedAccountIds] = useState<string[]>([]);
  const [selectedRecurringIds, setSelectedRecurringIds] = useState<string[]>([]);
  const [useCustomLimit, setUseCustomLimit] = useState(false);
  const [customDailyStr, setCustomDailyStr] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState('');

  const eligibleAccounts = useMemo(
    () => accounts.filter(isBudgetEligibleAccount),
    [accounts]
  );
  const incomes = useMemo(
    () => recurringTransactions.filter((r) => r.amount > 0),
    [recurringTransactions]
  );
  const bills = useMemo(
    () => recurringTransactions.filter((r) => r.amount < 0),
    [recurringTransactions]
  );

  const selectedRecurring = useMemo(
    () => recurringTransactions.filter((r) => selectedRecurringIds.includes(r.id)),
    [recurringTransactions, selectedRecurringIds]
  );
  const { dailyIncome, dailyBills } = useMemo(
    () => computeBudgetDailyRates(selectedRecurring),
    [selectedRecurring]
  );
  const autoSurplus = dailyIncome - dailyBills;
  const requiresCustomLimit = dailyIncome <= dailyBills;
  const effectiveCustomMode = useCustomLimit || requiresCustomLimit;

  const toggleId = (list: string[], id: string, setter: (next: string[]) => void) => {
    setter(list.includes(id) ? list.filter((x) => x !== id) : [...list, id]);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    const trimmedName = name.trim();
    if (!trimmedName) {
      setError('Budget name is required.');
      return;
    }

    let customDaily: number | null = null;
    if (effectiveCustomMode) {
      const parsed = parsePositiveAmount(customDailyStr);
      if (Number.isNaN(parsed)) {
        setError(
          requiresCustomLimit
            ? 'Linked bills exceed or equal income (or no income is selected). Enter a positive daily spend limit.'
            : 'Custom daily spend limit must be a positive number.'
        );
        return;
      }
      customDaily = parsed;
    }

    setSubmitting(true);
    try {
      const created = await createBudget(token, {
        name: trimmedName,
        description: description.trim(),
        start_date: getLocalTodayIso(),
        custom_daily_spend: customDaily,
        account_ids: selectedAccountIds,
        recurring_transaction_ids: selectedRecurringIds,
      });
      onSuccess(created);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to create budget');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="card account-detail-card">
      <div className="account-detail-header">
        <div className="account-detail-info">
          <div className="account-title-row">
            <h2>New Budget</h2>
            <span className="badge-account-type badge-budget">budget</span>
          </div>
          <p className="account-desc-text">
            Track daily spending against your bills, income, or an explicit daily spending target starting today.
          </p>
        </div>
      </div>

      {error && <div className="alert-error mt-3" role="alert">{error}</div>}

      <form className="auth-form mt-3" onSubmit={(e) => void handleSubmit(e)}>
        <div className="form-group">
          <label htmlFor="budget-name">Budget Name</label>
          <input
            id="budget-name"
            type="text"
            required
            maxLength={100}
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="e.g., Household Spending"
          />
        </div>

        <div className="form-group">
          <label htmlFor="budget-desc">Description (Optional)</label>
          <input
            id="budget-desc"
            type="text"
            maxLength={255}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            placeholder="Optional notes about this budget"
          />
        </div>

        <div className="form-group">
          <label>Transactional Accounts to Track (Checking, Savings, Credit Cards)</label>
          {eligibleAccounts.length === 0 ? (
            <p className="text-muted font-sm">No eligible accounts yet. You can still link accounts later.</p>
          ) : (
            <div className="perspective-checkbox-list">
              {eligibleAccounts.map((acc) => (
                <label key={acc.id} className="perspective-checkbox-item">
                  <input
                    type="checkbox"
                    checked={selectedAccountIds.includes(acc.id)}
                    onChange={() => toggleId(selectedAccountIds, acc.id, setSelectedAccountIds)}
                  />
                  <span>{acc.name}</span>
                  <span className="text-muted font-sm">({acc.type})</span>
                </label>
              ))}
            </div>
          )}
        </div>

        {incomes.length > 0 && (
          <div className="form-group">
            <label>Linked Income (Optional)</label>
            <div className="perspective-checkbox-list">
              {incomes.map((inc) => (
                <label key={inc.id} className="perspective-checkbox-item">
                  <input
                    type="checkbox"
                    checked={selectedRecurringIds.includes(inc.id)}
                    onChange={() => toggleId(selectedRecurringIds, inc.id, setSelectedRecurringIds)}
                  />
                  <span>{inc.name || inc.entity}</span>
                  <span className="text-success font-sm">
                    +{formatCurrency(inc.amount)} ({inc.frequency})
                  </span>
                </label>
              ))}
            </div>
          </div>
        )}

        {bills.length > 0 && (
          <div className="form-group">
            <label>Linked Bills (Optional)</label>
            <div className="perspective-checkbox-list">
              {bills.map((bill) => (
                <label key={bill.id} className="perspective-checkbox-item">
                  <input
                    type="checkbox"
                    checked={selectedRecurringIds.includes(bill.id)}
                    onChange={() => toggleId(selectedRecurringIds, bill.id, setSelectedRecurringIds)}
                  />
                  <span>{bill.name || bill.entity}</span>
                  <span className="text-danger font-sm">
                    {formatCurrency(bill.amount)} ({bill.frequency})
                  </span>
                </label>
              ))}
            </div>
          </div>
        )}

        <div className="user-security-zone" style={{ flexDirection: 'column', alignItems: 'stretch', gap: '0.6rem' }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', flexWrap: 'wrap', gap: '0.5rem' }}>
            <span className="font-sm">Daily Income: <strong>{formatCurrency(dailyIncome)}</strong></span>
            <span className="font-sm">Daily Bills: <strong>{formatCurrency(dailyBills)}</strong></span>
            <span className="font-sm">
              Calculated Surplus:{' '}
              <strong className={autoSurplus > 0 ? 'text-success' : 'text-danger'}>
                {formatCurrency(autoSurplus)}/day
              </strong>
            </span>
          </div>

          {!requiresCustomLimit ? (
            <label className="perspective-checkbox-item" style={{ padding: 0, border: 'none', background: 'transparent' }}>
              <input
                type="checkbox"
                checked={useCustomLimit}
                onChange={(e) => setUseCustomLimit(e.target.checked)}
              />
              <span>Set an explicit custom daily spend limit instead of auto-calculated surplus</span>
            </label>
          ) : (
            <p className="text-muted font-sm">
              {dailyIncome === 0
                ? 'No recurring income is linked. Enter an explicit daily spend limit to track spending from savings.'
                : 'Linked bills exceed or equal linked income. Enter an explicit daily spend limit or adjust your selections.'}
            </p>
          )}

          {effectiveCustomMode && (
            <div className="form-group" style={{ marginBottom: 0 }}>
              <label htmlFor="budget-custom-daily">Explicit Daily Spend Limit ($ / day)</label>
              <input
                id="budget-custom-daily"
                type="text"
                inputMode="decimal"
                required
                value={customDailyStr}
                onChange={(e) => setCustomDailyStr(e.target.value)}
                placeholder="e.g., 80.00"
              />
            </div>
          )}
        </div>

        <div className="form-actions">
          <button type="button" className="btn-secondary" onClick={onCancel} disabled={submitting}>
            Cancel
          </button>
          <button type="submit" className="btn-primary" disabled={submitting}>
            {submitting ? 'Creating...' : 'Create Budget'}
          </button>
        </div>
      </form>
    </div>
  );
}
