'use client';

import { useMemo, useState, type FormEvent } from 'react';
import { createBudget, updateBudget } from '../../lib/api';
import { ACCOUNT_DIGITS_WARNING_TEXT, hasAccountDigitsWarning } from '../../lib/accountValidation';
import { getLocalTodayIso } from '../../lib/bills';
import { computeLedgerExclusionImpact, computeRecommendedDailySpend } from '../../lib/budgets';
import { formatCurrency, parsePositiveAmount } from '../../lib/formatters';
import type { Account, Budget, BudgetLedgerEntry, Category, RecurringTransaction } from '../../lib/types';
import { DateInput } from '../DateInput';
import { ConfirmLedgerExclusionModal } from './ConfirmLedgerExclusionModal';

interface BudgetFormProps {
  token: string;
  accounts: Account[];
  categories: Category[];
  recurringTransactions?: RecurringTransaction[];
  initialBudget?: Budget;
  existingLedgerEntries?: BudgetLedgerEntry[];
  onSuccess: (budget: Budget) => void | Promise<void>;
  onCancel: () => void;
}

function isBudgetableAccount(acc: Account): boolean {
  return acc.type === 'checking' || acc.type === 'savings' || acc.type === 'credit card';
}

export function BudgetForm({
  token,
  accounts,
  categories,
  recurringTransactions = [],
  initialBudget,
  existingLedgerEntries = [],
  onSuccess,
  onCancel,
}: BudgetFormProps) {
  const recommended = useMemo(
    () => computeRecommendedDailySpend(recurringTransactions),
    [recurringTransactions]
  );
  const eligibleAccounts = useMemo(() => accounts.filter(isBudgetableAccount), [accounts]);
  const validAccountIds = useMemo(() => new Set(eligibleAccounts.map((a) => a.id)), [eligibleAccounts]);
  const validCategoryIds = useMemo(() => new Set(categories.map((c) => c.id)), [categories]);

  const [name, setName] = useState(initialBudget?.name ?? '');
  const [description, setDescription] = useState(initialBudget?.description ?? '');
  const [budgetType, setBudgetType] = useState<'spend' | 'ledger'>(initialBudget?.budget_type ?? 'spend');
  const todayIso = getLocalTodayIso();
  const [startDate, setStartDate] = useState(initialBudget?.start_date ?? todayIso);
  const [dailyLimitInput, setDailyLimitInput] = useState(() => {
    if (initialBudget) return String(initialBudget.daily_spend_limit);
    return recommended.recommendedLimit > 0 ? recommended.recommendedLimit.toFixed(2) : '';
  });
  const [selectedAccountIds, setSelectedAccountIds] = useState<string[]>(() =>
    (initialBudget?.account_ids ?? []).filter((id) => validAccountIds.has(id))
  );
  const [selectedExcludedCatIds, setSelectedExcludedCatIds] = useState<string[]>(() =>
    (initialBudget?.excluded_category_ids ?? []).filter((id) => validCategoryIds.has(id))
  );
  const [saving, setSaving] = useState(false);
  const [confirmingExclusions, setConfirmingExclusions] = useState(false);
  const [error, setError] = useState('');

  const exclusionImpact = useMemo(() => {
    if (initialBudget?.budget_type !== 'ledger' || existingLedgerEntries.length === 0) {
      return computeLedgerExclusionImpact([], []);
    }
    return computeLedgerExclusionImpact(existingLedgerEntries, selectedExcludedCatIds, {
      startDate: startDate || initialBudget.start_date || null,
      endDate: getLocalTodayIso(),
    });
  }, [initialBudget?.budget_type, initialBudget?.start_date, existingLedgerEntries, selectedExcludedCatIds, startDate]);

  const affectedCategoryNames = useMemo(() => {
    const byId = new Map(categories.map((c) => [c.id, c.name]));
    return exclusionImpact.affectedCategoryIds
      .map((id) => byId.get(id) ?? 'Category')
      .sort((a, b) => a.localeCompare(b));
  }, [categories, exclusionImpact.affectedCategoryIds]);

  const defaultCategories = categories
    .filter((c) => c.is_default)
    .sort((a, b) => a.name.localeCompare(b.name));
  const customCategories = categories
    .filter((c) => !c.is_default)
    .sort((a, b) => a.name.localeCompare(b.name));

  const toggleItem = (id: string, list: string[], setter: (next: string[]) => void) => {
    setter(list.includes(id) ? list.filter((x) => x !== id) : [...list, id]);
  };

  const persistBudget = async (parsedLimit: number) => {
    setSaving(true);
    setError('');
    try {
      const payload = {
        name: name.trim(),
        description: description.trim(),
        budget_type: budgetType,
        daily_spend_limit: parsedLimit,
        ...(budgetType === 'ledger' ? { start_date: startDate || getLocalTodayIso(), as_of_date: getLocalTodayIso() } : {}),
        account_ids: selectedAccountIds.filter((id) => validAccountIds.has(id)),
        excluded_category_ids: selectedExcludedCatIds.filter((id) => validCategoryIds.has(id)),
      };
      const saved = initialBudget
        ? await updateBudget(token, initialBudget.id, payload)
        : await createBudget(token, payload);
      await onSuccess(saved);
      setConfirmingExclusions(false);
    } catch (err) {
      setConfirmingExclusions(false);
      setError(err instanceof Error ? err.message : 'Failed to save budget');
    } finally {
      setSaving(false);
    }
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError('');
    const parsedLimit = parsePositiveAmount(dailyLimitInput);
    if (Number.isNaN(parsedLimit)) {
      setError('Daily spend limit must be greater than $0.');
      return;
    }
    if (initialBudget?.budget_type === 'ledger' && exclusionImpact.removedCount > 0) {
      setConfirmingExclusions(true);
      return;
    }
    await persistBudget(parsedLimit);
  };

  const handleConfirmExclusions = async () => {
    const parsedLimit = parsePositiveAmount(dailyLimitInput);
    if (Number.isNaN(parsedLimit)) {
      setConfirmingExclusions(false);
      setError('Daily spend limit must be greater than $0.');
      return;
    }
    await persistBudget(parsedLimit);
  };

  return (
    <div className="card form-card" style={{ maxWidth: '1040px', width: '100%' }}>
      <div className="form-card-header">
        <h2>{initialBudget ? 'Edit Budget' : 'Create Budget'}</h2>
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
          <label htmlFor="budget-name">Budget Name</label>
          <input
            id="budget-name"
            type="text"
            required
            maxLength={100}
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="e.g. Daily Discretionary Spend"
          />
        </div>
        <div className="form-group">
          <label htmlFor="budget-desc">Description (optional)</label>
          <input
            id="budget-desc"
            type="text"
            maxLength={255}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            placeholder="e.g. Everyday spending excluding housing and utilities"
          />
        </div>
        <div className="form-group">
          <label htmlFor="budget-type">Budget Type</label>
          <select
            id="budget-type"
            value={budgetType}
            disabled={Boolean(initialBudget)}
            onChange={(e) => setBudgetType(e.target.value as 'spend' | 'ledger')}
          >
            <option value="spend">Budget by Spend (live window from linked accounts)</option>
            <option value="ledger">Budget by Ledger (mutable ledger with start date)</option>
          </select>
        </div>
        {budgetType === 'ledger' && (
          <div className="form-group">
            <label htmlFor="budget-start-date">Start Date</label>
            <DateInput
              id="budget-start-date"
              value={startDate}
              onChange={setStartDate}
              required
            />
            {startDate > todayIso && (
              <p className="text-muted text-sm" style={{ marginTop: '0.35rem' }}>
                Start date is in the future; 0 days will be tracked until {startDate}.
              </p>
            )}
          </div>
        )}
        <div className="form-group" style={{ marginBottom: '1.25rem' }}>
          <label htmlFor="budget-daily-limit">Daily Spend Limit</label>
          <div className="amount-input-wrapper">
            <span className="currency-prefix">$</span>
            <input
              id="budget-daily-limit"
              type="text"
              inputMode="decimal"
              required
              placeholder="0.00"
              value={dailyLimitInput}
              onChange={(e) => {
                const val = e.target.value;
                if (/^[$0-9.,]*$/.test(val)) setDailyLimitInput(val.replace(/\$/g, ''));
              }}
              className="amount-input"
            />
          </div>
          <p className="text-muted text-sm" style={{ marginTop: '0.35rem' }}>
            {recommended.recommendedLimit > 0 ? (
              <>
                Recommended from recurring schedule:{' '}
                <strong>{formatCurrency(recommended.recommendedLimit)}/day</strong>{' '}
                (Income {formatCurrency(recommended.dailyIncome)}/day &minus; Bills{' '}
                {formatCurrency(recommended.dailyBills)}/day)
              </>
            ) : recommended.dailyBills > recommended.dailyIncome ? (
              <>
                Bills per day ({formatCurrency(recommended.dailyBills)}/day) is greater than current income (
                {formatCurrency(recommended.dailyIncome)}/day).
              </>
            ) : recommended.dailyIncome === 0 && recommended.dailyBills === 0 ? (
              <>No recurring income or bills configured yet.</>
            ) : (
              <>
                Recurring income and bills break even ({formatCurrency(recommended.dailyIncome)}/day).
              </>
            )}
          </p>
        </div>
        <div className="categories-lists-grid" style={{ marginTop: '1.25rem', marginBottom: '1.25rem' }}>
          <section className="categories-group-card">
            <div className="section-title-row">
              <h3>Linked Accounts</h3>
              <span className="records-count-badge">{selectedAccountIds.length}</span>
            </div>
            {eligibleAccounts.length === 0 ? (
              <p className="text-muted text-sm">No checking, savings, or credit card accounts available.</p>
            ) : (
              <div className="perspective-checkbox-grid">
                {eligibleAccounts.map((acc) => {
                  const typeSlug = (acc.type || '').toLowerCase().replace(/\s+/g, '-');
                  return (
                    <label
                      key={acc.id}
                      className={`perspective-checkbox-item account-card-${typeSlug}`}
                    >
                      <input
                        type="checkbox"
                        checked={selectedAccountIds.includes(acc.id)}
                        onChange={() => toggleItem(acc.id, selectedAccountIds, setSelectedAccountIds)}
                      />
                      <span className="perspective-checkbox-name">{acc.name}</span>
                      <span className={`badge-account-type badge-${typeSlug}`}>{acc.type}</span>
                    </label>
                  );
                })}
              </div>
            )}
          </section>

          <section className="categories-group-card">
            <div className="section-title-row">
              <h3>Excluded Categories</h3>
              <span className="records-count-badge">{selectedExcludedCatIds.length}</span>
            </div>
            {initialBudget?.budget_type === 'ledger' && exclusionImpact.removedCount > 0 && (
              <div className="warning-banner mb-3" role="alert">
                <span className="warning-icon" aria-hidden="true">⚠️</span>
                <span>
                  Saving these exclusions will remove{' '}
                  <strong>
                    {exclusionImpact.removedCount} ledger{' '}
                    {exclusionImpact.removedCount === 1 ? 'record' : 'records'}
                  </strong>{' '}
                  (adjusted spend: <strong>{formatCurrency(exclusionImpact.adjustedTotalSpend)}</strong>).
                </span>
              </div>
            )}
            {categories.length === 0 ? (
              <p className="text-muted text-sm">No categories available.</p>
            ) : (
              <div style={{ display: 'flex', flexDirection: 'column', gap: '0.85rem' }}>
                {defaultCategories.length > 0 && (
                  <div>
                    <div style={{ fontSize: '0.78rem', fontWeight: 600, color: 'var(--muted)', marginBottom: '0.4rem', textTransform: 'uppercase', letterSpacing: '0.03em' }}>
                      Default Categories
                    </div>
                    <div className="perspective-checkbox-grid">
                      {defaultCategories.map((cat) => (
                        <label key={cat.id} className="perspective-checkbox-item">
                          <input
                            type="checkbox"
                            checked={selectedExcludedCatIds.includes(cat.id)}
                            onChange={() => toggleItem(cat.id, selectedExcludedCatIds, setSelectedExcludedCatIds)}
                          />
                          <span className="perspective-checkbox-name">{cat.name}</span>
                          <span className="badge-account-type badge-checking">Default</span>
                        </label>
                      ))}
                    </div>
                  </div>
                )}
                {customCategories.length > 0 && (
                  <div>
                    <div style={{ fontSize: '0.78rem', fontWeight: 600, color: 'var(--muted)', marginBottom: '0.4rem', textTransform: 'uppercase', letterSpacing: '0.03em' }}>
                      Custom Categories
                    </div>
                    <div className="perspective-checkbox-grid">
                      {customCategories.map((cat) => (
                        <label key={cat.id} className="perspective-checkbox-item">
                          <input
                            type="checkbox"
                            checked={selectedExcludedCatIds.includes(cat.id)}
                            onChange={() => toggleItem(cat.id, selectedExcludedCatIds, setSelectedExcludedCatIds)}
                          />
                          <span className="perspective-checkbox-name">{cat.name}</span>
                          <span className="badge-account-type badge-perspective">Custom</span>
                        </label>
                      ))}
                    </div>
                  </div>
                )}
              </div>
            )}
          </section>
        </div>
        <div className="form-actions">
          <button type="button" className="btn-secondary" onClick={onCancel} disabled={saving}>
            Cancel
          </button>
          <button type="submit" className="btn-primary" disabled={saving}>
            {saving ? 'Saving...' : initialBudget ? 'Save Changes' : 'Create Budget'}
          </button>
        </div>
      </form>
      <ConfirmLedgerExclusionModal
        isOpen={confirmingExclusions}
        saving={saving}
        impact={exclusionImpact}
        affectedCategoryNames={affectedCategoryNames}
        onCancel={() => setConfirmingExclusions(false)}
        onConfirm={() => void handleConfirmExclusions()}
      />
    </div>
  );
}
