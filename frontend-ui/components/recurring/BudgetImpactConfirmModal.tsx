'use client';

import { useState } from 'react';
import type { BudgetRecurringImpact } from '../../lib/budgets';
import { formatCurrency, parsePositiveAmount } from '../../lib/formatters';

interface BudgetImpactConfirmModalProps {
  title: string;
  impacts: BudgetRecurringImpact[];
  onCancel: () => void;
  onConfirm: (customLimitsByBudgetId: Record<string, number>) => Promise<void>;
}

export function BudgetImpactConfirmModal({
  title,
  impacts,
  onCancel,
  onConfirm,
}: BudgetImpactConfirmModalProps) {
  const [inputs, setInputs] = useState<Record<string, string>>(() => {
    const initial: Record<string, string> = {};
    for (const imp of impacts) {
      if (imp.requiresCustomLimit) {
        initial[imp.budget.id] = String(imp.oldDailyLimit > 0 ? imp.oldDailyLimit : 50);
      }
    }
    return initial;
  });
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState('');

  const handleConfirm = async () => {
    setError('');
    const resolved: Record<string, number> = {};
    for (const imp of impacts) {
      const raw = (inputs[imp.budget.id] ?? '').trim();
      if (imp.requiresCustomLimit || raw !== '') {
        const parsed = parsePositiveAmount(raw);
        if (Number.isNaN(parsed)) {
          setError(`Enter a valid positive daily spend limit for "${imp.budget.name}".`);
          return;
        }
        resolved[imp.budget.id] = parsed;
      }
    }
    setSubmitting(true);
    try {
      await onConfirm(resolved);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to apply change.');
      setSubmitting(false);
    }
  };

  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="budget-impact-title">
      <div className="modal-content">
        <div className="modal-header">
          <h3 id="budget-impact-title">{title}</h3>
          <button type="button" className="btn-close" onClick={onCancel} disabled={submitting} aria-label="Close">
            ×
          </button>
        </div>

        <div className="modal-body">
          <p className="font-sm text-muted">
            This recurring change affects the following linked budget{impacts.length === 1 ? '' : 's'}:
          </p>

          <div style={{ display: 'flex', flexDirection: 'column', gap: '0.75rem', marginTop: '0.75rem' }}>
            {impacts.map((imp) => (
              <div key={imp.budget.id} className="user-security-zone" style={{ flexDirection: 'column', alignItems: 'stretch', gap: '0.5rem' }}>
                <strong>{imp.budget.name}</strong>
                {imp.requiresCustomLimit ? (
                  <>
                    <p className="font-sm text-danger">
                      Based on this change, bills ({formatCurrency(imp.newDailyBills)}/day) will exceed income (
                      {formatCurrency(imp.newDailyIncome)}/day). What should your new daily spend limit be?
                    </p>
                    <input
                      type="text"
                      inputMode="decimal"
                      value={inputs[imp.budget.id] ?? ''}
                      onChange={(e) => setInputs((prev) => ({ ...prev, [imp.budget.id]: e.target.value }))}
                      placeholder="New daily spend limit (e.g., 80.00)"
                      aria-label={`New daily spend limit for ${imp.budget.name}`}
                    />
                  </>
                ) : imp.newAutoLimit !== null && imp.budget.custom_daily_spend === null ? (
                  <p className="font-sm">
                    Daily spend limit will change from{' '}
                    <strong>{formatCurrency(imp.oldDailyLimit)}/day</strong> to{' '}
                    <strong>{formatCurrency(imp.newAutoLimit)}/day</strong>.
                  </p>
                ) : (
                  <p className="font-sm text-muted">
                    {imp.billsExceedIncome
                      ? `Bills (${formatCurrency(imp.newDailyBills)}/day) will exceed income (${formatCurrency(
                          imp.newDailyIncome
                        )}/day). Explicit daily limit stays ${formatCurrency(imp.oldDailyLimit)}/day.`
                      : `Explicit daily limit remains ${formatCurrency(imp.oldDailyLimit)}/day (new surplus: ${formatCurrency(
                          imp.newDailyIncome - imp.newDailyBills
                        )}/day).`}
                  </p>
                )}
              </div>
            ))}
          </div>

          {error && <p className="text-danger font-sm mt-3">{error}</p>}
        </div>

        <div className="modal-actions mt-4">
          <button type="button" className="btn-secondary" onClick={onCancel} disabled={submitting}>
            Cancel
          </button>
          <button type="button" className="btn-primary" onClick={() => void handleConfirm()} disabled={submitting}>
            {submitting ? 'Applying...' : 'Confirm Change'}
          </button>
        </div>
      </div>
    </div>
  );
}
