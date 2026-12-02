'use client';

import { useState } from 'react';
import type { Account, Budget, RecurringTransaction } from '../../lib/types';
import { computeBudgetDailyRates, isBudgetEligibleAccount } from '../../lib/budgets';
import { formatCurrency, parsePositiveAmount } from '../../lib/formatters';

interface BudgetSettingsPanelProps {
  budget: Budget;
  allAccounts: Account[];
  allRecurringTransactions: RecurringTransaction[];
  linkedAccountIds: Set<string>;
  linkedRecurringIds: Set<string>;
  onSaveMetadata: (name: string, description: string, customDailySpend: number | null) => Promise<void>;
  onToggleAccount: (accountId: string) => Promise<void>;
  onToggleRecurring: (recurringId: string, customDailyOverride?: number | null) => Promise<void>;
}

export function BudgetSettingsPanel({
  budget,
  allAccounts,
  allRecurringTransactions,
  linkedAccountIds,
  linkedRecurringIds,
  onSaveMetadata,
  onToggleAccount,
  onToggleRecurring,
}: BudgetSettingsPanelProps) {
  const [name, setName] = useState(budget.name);
  const [description, setDescription] = useState(budget.description);
  const [useCustom, setUseCustom] = useState(budget.custom_daily_spend !== null);
  const [customStr, setCustomStr] = useState(
    budget.custom_daily_spend !== null ? String(budget.custom_daily_spend) : ''
  );
  const [saving, setSaving] = useState(false);
  const [msg, setMsg] = useState('');
  const [pendingRecurringPrompt, setPendingRecurringPrompt] = useState<{
    recurringId: string;
    label: string;
    dailyIncome: number;
    dailyBills: number;
    inputVal: string;
  } | null>(null);

  const eligibleAccounts = allAccounts.filter(isBudgetEligibleAccount);
  const billsExceedIncome = budget.daily_bills >= budget.daily_income;
  const effectiveCustom = useCustom || billsExceedIncome;

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    setMsg('');
    const trimmed = name.trim();
    if (!trimmed) {
      setMsg('Budget name is required.');
      return;
    }
    let nextCustom: number | null = null;
    if (effectiveCustom) {
      const parsed = parsePositiveAmount(customStr);
      if (Number.isNaN(parsed)) {
        setMsg('Enter a valid positive daily spend limit.');
        return;
      }
      nextCustom = parsed;
    }
    setSaving(true);
    try {
      await onSaveMetadata(trimmed, description.trim(), nextCustom);
      setMsg('Budget settings saved.');
    } catch (err: unknown) {
      setMsg(err instanceof Error ? err.message : 'Failed to save budget settings.');
    } finally {
      setSaving(false);
    }
  };

  const handleRecurringToggleClick = async (rt: RecurringTransaction) => {
    setMsg('');
    const currentlyLinked = linkedRecurringIds.has(rt.id);
    const nextList = currentlyLinked
      ? allRecurringTransactions.filter((r) => linkedRecurringIds.has(r.id) && r.id !== rt.id)
      : [...allRecurringTransactions.filter((r) => linkedRecurringIds.has(r.id)), rt];
    const { dailyIncome, dailyBills } = computeBudgetDailyRates(nextList);

    if (budget.custom_daily_spend === null && dailyBills >= dailyIncome) {
      setPendingRecurringPrompt({
        recurringId: rt.id,
        label: rt.name || rt.entity,
        dailyIncome,
        dailyBills,
        inputVal: String(budget.daily_spend_limit > 0 ? budget.daily_spend_limit : 50),
      });
      return;
    }
    await onToggleRecurring(rt.id);
  };

  const confirmPendingRecurring = async () => {
    if (!pendingRecurringPrompt) return;
    const parsed = parsePositiveAmount(pendingRecurringPrompt.inputVal);
    if (Number.isNaN(parsed)) {
      setMsg('Enter a valid positive daily spend limit to apply this change.');
      return;
    }
    await onToggleRecurring(pendingRecurringPrompt.recurringId, parsed);
    setUseCustom(true);
    setCustomStr(String(parsed));
    setPendingRecurringPrompt(null);
  };

  return (
    <div className="perspective-settings-grid">
      <form className="card auth-form" onSubmit={(e) => void handleSave(e)}>
        <h3>Budget Details &amp; Daily Limit</h3>
        {msg && <div className="alert-info font-sm">{msg}</div>}
        <div className="form-group">
          <label htmlFor="edit-budget-name">Name</label>
          <input
            id="edit-budget-name"
            type="text"
            maxLength={100}
            required
            value={name}
            onChange={(e) => setName(e.target.value)}
          />
        </div>
        <div className="form-group">
          <label htmlFor="edit-budget-desc">Description</label>
          <input
            id="edit-budget-desc"
            type="text"
            maxLength={255}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
          />
        </div>
        {!billsExceedIncome && (
          <label className="perspective-checkbox-item">
            <input
              type="checkbox"
              checked={useCustom}
              onChange={(e) => setUseCustom(e.target.checked)}
            />
            <span>
              Override auto daily limit ({formatCurrency(budget.daily_income - budget.daily_bills)}/day)
            </span>
          </label>
        )}
        {effectiveCustom && (
          <div className="form-group">
            <label htmlFor="edit-budget-custom">Explicit Daily Spend Limit ($ / day)</label>
            <input
              id="edit-budget-custom"
              type="text"
              inputMode="decimal"
              required
              value={customStr}
              onChange={(e) => setCustomStr(e.target.value)}
            />
          </div>
        )}
        <div className="form-actions">
          <button type="submit" className="btn-primary btn-sm" disabled={saving}>
            {saving ? 'Saving...' : 'Save Settings'}
          </button>
        </div>
      </form>

      <div className="card">
        <h3>Linked Accounts</h3>
        <p className="text-muted font-sm mb-2">
          Changing linked accounts recalculates tracked spending from {budget.start_date}.
        </p>
        <div className="perspective-checkbox-list">
          {eligibleAccounts.map((acc) => (
            <label key={acc.id} className="perspective-checkbox-item">
              <input
                type="checkbox"
                checked={linkedAccountIds.has(acc.id)}
                onChange={() => void onToggleAccount(acc.id)}
              />
              <span>{acc.name}</span>
              <span className="text-muted font-sm">({acc.type})</span>
            </label>
          ))}
        </div>

        <h3 className="mt-4">Linked Bills &amp; Income</h3>
        {pendingRecurringPrompt && (
          <div className="warning-banner mt-2" style={{ flexDirection: 'column', alignItems: 'stretch', gap: '0.5rem' }}>
            <div>
              <strong>Bills will exceed income</strong> ({formatCurrency(pendingRecurringPrompt.dailyBills)}/day vs{' '}
              {formatCurrency(pendingRecurringPrompt.dailyIncome)}/day) after updating{' '}
              <strong>{pendingRecurringPrompt.label}</strong>. Enter a new explicit daily spend limit:
            </div>
            <div style={{ display: 'flex', gap: '0.5rem', alignItems: 'center' }}>
              <input
                type="text"
                inputMode="decimal"
                value={pendingRecurringPrompt.inputVal}
                onChange={(e) =>
                  setPendingRecurringPrompt({ ...pendingRecurringPrompt, inputVal: e.target.value })
                }
                placeholder="Daily limit"
              />
              <button type="button" className="btn-primary btn-sm" onClick={() => void confirmPendingRecurring()}>
                Apply
              </button>
              <button type="button" className="btn-secondary btn-sm" onClick={() => setPendingRecurringPrompt(null)}>
                Cancel
              </button>
            </div>
          </div>
        )}
        <div className="perspective-checkbox-list mt-2">
          {allRecurringTransactions.map((rt) => (
            <label key={rt.id} className="perspective-checkbox-item">
              <input
                type="checkbox"
                checked={linkedRecurringIds.has(rt.id)}
                onChange={() => void handleRecurringToggleClick(rt)}
              />
              <span>{rt.name || rt.entity}</span>
              <span className={rt.amount > 0 ? 'text-success font-sm' : 'text-danger font-sm'}>
                {rt.amount > 0 ? '+' : ''}
                {formatCurrency(rt.amount)} ({rt.frequency})
              </span>
            </label>
          ))}
        </div>
      </div>
    </div>
  );
}
