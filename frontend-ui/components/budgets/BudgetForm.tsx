'use client';

import { useState, type FormEvent } from 'react';
import { createBudget, updateBudget } from '../../lib/api';
import { ACCOUNT_DIGITS_WARNING_TEXT, hasAccountDigitsWarning } from '../../lib/accountValidation';
import { computeRecommendedDailySpend } from '../../lib/budgets';
import { formatCurrency } from '../../lib/formatters';
import type { Account, Budget, Category, RecurringTransaction } from '../../lib/types';

interface BudgetFormProps {
  token: string;
  accounts: Account[];
  categories: Category[];
  recurringTransactions?: RecurringTransaction[];
  initialBudget?: Budget;
  onSuccess: (budget: Budget) => void;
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
  onSuccess,
  onCancel,
}: BudgetFormProps) {
  const recommended = computeRecommendedDailySpend(recurringTransactions);
  const [name, setName] = useState(initialBudget?.name ?? '');
  const [description, setDescription] = useState(initialBudget?.description ?? '');
  const [dailyLimitInput, setDailyLimitInput] = useState(() => {
    if (initialBudget) return String(initialBudget.daily_spend_limit);
    return recommended.recommendedLimit > 0 ? recommended.recommendedLimit.toFixed(2) : '';
  });
  const [selectedAccountIds, setSelectedAccountIds] = useState<string[]>(
    initialBudget?.account_ids ?? []
  );
  const [selectedExcludedCatIds, setSelectedExcludedCatIds] = useState<string[]>(
    initialBudget?.excluded_category_ids ?? []
  );
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const eligibleAccounts = accounts.filter(isBudgetableAccount);
  const defaultCategories = categories
    .filter((c) => c.is_default)
    .sort((a, b) => a.name.localeCompare(b.name));
  const customCategories = categories
    .filter((c) => !c.is_default)
    .sort((a, b) => a.name.localeCompare(b.name));

  const toggleItem = (id: string, list: string[], setter: (next: string[]) => void) => {
    setter(list.includes(id) ? list.filter((x) => x !== id) : [...list, id]);
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError('');
    const parsedLimit = Number(dailyLimitInput);
    if (!Number.isFinite(parsedLimit) || parsedLimit <= 0) {
      setError('Daily spend limit must be greater than $0.');
      return;
    }
    setSaving(true);
    try {
      const payload = {
        name: name.trim(),
        description: description.trim(),
        budget_type: 'spend' as const,
        daily_spend_limit: parsedLimit,
        account_ids: selectedAccountIds,
        excluded_category_ids: selectedExcludedCatIds,
      };
      const saved = initialBudget
        ? await updateBudget(token, initialBudget.id, payload)
        : await createBudget(token, payload);
      onSuccess(saved);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save budget');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="card form-card" style={{ maxWidth: '1040px', width: '100%' }}>
      <div className="form-card-header">
        <h2>{initialBudget ? 'Edit Budget by Spend' : 'Create Budget by Spend'}</h2>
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
        <div className="form-group" style={{ marginBottom: '1.25rem' }}>
          <label htmlFor="budget-daily-limit">Daily Spend Limit ($)</label>
          <input
            id="budget-daily-limit"
            type="number"
            step="0.01"
            min="0.01"
            required
            placeholder="e.g. 50.00"
            value={dailyLimitInput}
            onChange={(e) => setDailyLimitInput(e.target.value)}
          />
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
            {categories.length === 0 ? (
              <p className="text-muted text-sm">No categories available.</p>
            ) : (
              <div style={{ display: 'flex', flexDirection: 'column', gap: '0.85rem' }}>
                {defaultCategories.length > 0 && (
                  <div>
                    <div style={{ fontSize: '0.78rem', fontWeight: 600, color: 'var(--text-muted)', marginBottom: '0.4rem', textTransform: 'uppercase', letterSpacing: '0.03em' }}>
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
                    <div style={{ fontSize: '0.78rem', fontWeight: 600, color: 'var(--text-muted)', marginBottom: '0.4rem', textTransform: 'uppercase', letterSpacing: '0.03em' }}>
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
    </div>
  );
}
