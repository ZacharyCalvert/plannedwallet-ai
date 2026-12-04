'use client';

import { useRef, useState, type FormEvent } from 'react';
import {
  createBudgetLedgerEntry,
  deleteBudgetLedgerEntry,
  updateBudgetLedgerEntry,
} from '../../lib/api';
import { getAmountColorClass, getLocalTodayIso } from '../../lib/bills';
import { formatCurrency, parseAmount } from '../../lib/formatters';
import type { Account, BudgetLedgerEntry, Category } from '../../lib/types';
import { DateInput } from '../DateInput';

interface BudgetLedgerTabProps {
  budgetId: string;
  token: string;
  entries: BudgetLedgerEntry[];
  totalEntryCount?: number;
  windowLabel?: string;
  budgetStartDate?: string | null;
  showOutsideWindow?: boolean;
  onShowAll?: () => void;
  onToggleShowOutsideWindow?: () => void;
  accounts: Account[];
  categories: Category[];
  excludedCategoryIds?: string[];
  onEntriesChanged: () => Promise<void>;
}

export function BudgetLedgerTab({
  budgetId,
  token,
  entries,
  totalEntryCount,
  windowLabel,
  budgetStartDate,
  showOutsideWindow = false,
  onShowAll,
  onToggleShowOutsideWindow,
  accounts,
  categories,
  excludedCategoryIds = [],
  onEntriesChanged,
}: BudgetLedgerTabProps) {
  const formSectionRef = useRef<HTMLElement>(null);
  const [editingEntry, setEditingEntry] = useState<BudgetLedgerEntry | null>(null);
  const [amount, setAmount] = useState('');
  const [entryDate, setEntryDate] = useState(getLocalTodayIso());
  const [entity, setEntity] = useState('');
  const [description, setDescription] = useState('');
  const [categoryId, setCategoryId] = useState('');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const accountNameById = new Map(accounts.map((a) => [a.id, a.name]));
  const categoryNameById = new Map(categories.map((c) => [c.id, c.name]));
  const excludedSet = new Set(excludedCategoryIds);
  const availableCategories = categories.filter((c) => !excludedSet.has(c.id));

  const parsedNum = parseAmount(amount);
  const amountColorClass = getAmountColorClass(amount);
  const todayIso = getLocalTodayIso();

  const resetForm = () => {
    setEditingEntry(null);
    setAmount('');
    setEntryDate(getLocalTodayIso());
    setEntity('');
    setDescription('');
    setCategoryId('');
    setError('');
  };

  const startEdit = (e: BudgetLedgerEntry) => {
    setEditingEntry(e);
    setAmount(String(e.amount));
    setEntryDate(e.entry_date);
    setEntity(e.entity);
    setDescription(e.description);
    setCategoryId(e.category_id && !excludedSet.has(e.category_id) ? e.category_id : '');
    setError('');
    formSectionRef.current?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
  };

  const handleSubmit = async (ev: FormEvent) => {
    ev.preventDefault();
    setError('');
    const parsedAmount = parseAmount(amount);
    if (!Number.isFinite(parsedAmount) || parsedAmount === 0) {
      setError('Amount must be a non-zero number (negative for spend, positive for savings credit).');
      return;
    }
    if (!entryDate) {
      setError('Date is required.');
      return;
    }
    if (budgetStartDate && entryDate < budgetStartDate) {
      setError(`Date cannot be earlier than the budget start date (${budgetStartDate}).`);
      return;
    }
    setSaving(true);
    try {
      const payload = {
        source_account_id: editingEntry?.source_account_id ?? null,
        category_id: categoryId || null,
        amount: parsedAmount,
        entry_date: entryDate,
        entity: entity.trim(),
        description: description.trim(),
      };
      if (editingEntry) {
        await updateBudgetLedgerEntry(token, budgetId, editingEntry.id, payload);
      } else {
        await createBudgetLedgerEntry(token, budgetId, payload);
      }
      resetForm();
      await onEntriesChanged();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save ledger entry');
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async (entryId: string) => {
    setError('');
    setSaving(true);
    try {
      await deleteBudgetLedgerEntry(token, budgetId, entryId);
      if (editingEntry?.id === entryId) resetForm();
      await onEntriesChanged();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete ledger entry');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div>
      <section ref={formSectionRef} className="new-record-section" style={{ marginBottom: '1rem' }}>
        <div className="section-title-row">
          <h3>{editingEntry ? 'Edit Ledger Entry' : 'New Ledger Entry'}</h3>
          <span className="section-subtitle">
            {editingEntry
              ? 'Update entry details without affecting any source account'
              : 'Add savings credit (+) or spending (-) to this budget ledger'}
          </span>
        </div>

        {error && <div className="alert-error mb-3">{error}</div>}

        <form onSubmit={handleSubmit} className="new-record-form">
          <div className="new-record-inputs-ledger">
            <div className="field-group field-amount">
              <label htmlFor="ledger-amount">Amount</label>
              <div className={`amount-input-wrapper ${amountColorClass}`}>
                <span className={`currency-prefix ${amountColorClass}`}>$</span>
                <input
                  id="ledger-amount"
                  type="text"
                  inputMode="decimal"
                  required
                  placeholder="0.00"
                  value={amount}
                  onChange={(e) => {
                    const val = e.target.value;
                    if (/^[$0-9.,-]*$/.test(val)) setAmount(val.replace(/\$/g, ''));
                  }}
                  className={`amount-input ${amountColorClass}`}
                />
              </div>
            </div>

            <div className="field-group field-sent">
              <label htmlFor="ledger-date">Date</label>
              <DateInput
                id="ledger-date"
                required
                defaultToday
                value={entryDate}
                onChange={setEntryDate}
                nextFieldId="ledger-entity"
              />
            </div>

            <div className="field-group field-recipient">
              <label htmlFor="ledger-entity">{!Number.isNaN(parsedNum) && parsedNum > 0 ? 'Source / Note' : 'Recipient'}</label>
              <input
                id="ledger-entity"
                type="text"
                maxLength={255}
                placeholder="e.g. Grocery Store, Electric Savings"
                value={entity}
                onChange={(e) => setEntity(e.target.value)}
              />
            </div>
          </div>

          <div className="new-record-inputs-secondary">
            <div className="field-group field-category">
              <label htmlFor="ledger-category">Category</label>
              <select
                id="ledger-category"
                value={categoryId}
                onChange={(e) => setCategoryId(e.target.value)}
              >
                <option value="">Uncategorized</option>
                <optgroup label="Default Categories">
                  {availableCategories
                    .filter((c) => c.is_default)
                    .map((c) => (
                      <option key={c.id} value={c.id}>
                        {c.name}
                      </option>
                    ))}
                </optgroup>
                {availableCategories.some((c) => !c.is_default) && (
                  <optgroup label="Custom Categories">
                    {availableCategories
                      .filter((c) => !c.is_default)
                      .map((c) => (
                        <option key={c.id} value={c.id}>
                          {c.name}
                        </option>
                      ))}
                  </optgroup>
                )}
              </select>
            </div>

            <div className="field-group field-description">
              <label htmlFor="ledger-desc">Description</label>
              <input
                id="ledger-desc"
                type="text"
                maxLength={255}
                placeholder="Optional memo or notes"
                value={description}
                onChange={(e) => setDescription(e.target.value)}
              />
            </div>
          </div>

          <div className="new-record-actions">
            <button type="submit" className="btn-primary btn-add-record" disabled={saving}>
              {saving ? (editingEntry ? 'Saving...' : 'Adding...') : editingEntry ? 'Apply Change' : 'Add Entry'}
            </button>
            {editingEntry && (
              <button
                type="button"
                className="btn-secondary btn-cancel-edit"
                onClick={resetForm}
                disabled={saving}
              >
                Cancel
              </button>
            )}
          </div>
        </form>
      </section>

      {entries.length === 0 ? (
        <p className="text-muted">
          {totalEntryCount && totalEntryCount > 0 && windowLabel ? (
            <>
              No ledger entries in this {windowLabel} window ({totalEntryCount} total across all dates).{' '}
              {onShowAll ? (
                <button type="button" className="btn-table-action" onClick={onShowAll}>
                  Show Since Start
                </button>
              ) : onToggleShowOutsideWindow ? (
                <button type="button" className="btn-table-action" onClick={onToggleShowOutsideWindow}>
                  Show all entries
                </button>
              ) : null}
            </>
          ) : (
            'No ledger entries yet. Add a standalone entry above or log spend from a linked account.'
          )}
        </p>
      ) : (
        <>
          {totalEntryCount !== undefined && (totalEntryCount > entries.length || showOutsideWindow) && windowLabel && (
            <p className="text-muted text-sm mb-2">
              {showOutsideWindow
                ? `Showing all ${entries.length} ledger entries (including entries outside ${windowLabel}). `
                : `Showing ${entries.length} entr${entries.length === 1 ? 'y' : 'ies'} in this ${windowLabel} window (${totalEntryCount} total). `}
              {!showOutsideWindow && onShowAll ? (
                <button type="button" className="btn-table-action" onClick={onShowAll}>
                  Show Since Start
                </button>
              ) : onToggleShowOutsideWindow ? (
                <button type="button" className="btn-table-action" onClick={onToggleShowOutsideWindow}>
                  {showOutsideWindow ? `Filter to ${windowLabel}` : 'Show all entries'}
                </button>
              ) : null}
            </p>
          )}
          <div className="records-table-container">
            <table className="records-table">
              <thead>
                <tr>
                  <th>Date</th>
                  <th>Source</th>
                  <th>Recipient</th>
                  <th>Category</th>
                  <th>Description</th>
                  <th style={{ textAlign: 'right' }}>Amount</th>
                  <th style={{ textAlign: 'right' }}>Actions</th>
                </tr>
              </thead>
              <tbody>
                {entries.map((e) => {
                  const isBeforeStart = Boolean(budgetStartDate && e.entry_date < budgetStartDate);
                  const isFuture = e.entry_date > todayIso;
                  return (
                    <tr key={e.id}>
                      <td>
                        {e.entry_date}
                        {isBeforeStart && (
                          <span className="badge-pending" style={{ marginLeft: '0.4rem' }}>
                            Before start
                          </span>
                        )}
                        {isFuture && (
                          <span className="badge-pending" style={{ marginLeft: '0.4rem' }}>
                            Scheduled
                          </span>
                        )}
                      </td>
                      <td>{e.source_account_id ? (accountNameById.get(e.source_account_id) ?? 'Deleted Account') : 'Standalone'}</td>
                      <td>{e.entity || '—'}</td>
                      <td>{e.category_id ? (categoryNameById.get(e.category_id) ?? 'Uncategorized') : 'Uncategorized'}</td>
                      <td>{e.description || '—'}</td>
                      <td style={{ textAlign: 'right', color: e.amount >= 0 ? '#15803d' : '#dc2626', fontWeight: 600 }}>
                        {e.amount >= 0 ? '+' : ''}
                        {formatCurrency(e.amount)}
                      </td>
                      <td style={{ textAlign: 'right' }}>
                        <div style={{ display: 'inline-flex', gap: '0.4rem' }}>
                          <button type="button" className="btn-table-action" onClick={() => startEdit(e)} disabled={saving}>
                            Edit
                          </button>
                          <button type="button" className="btn-table-action btn-table-action-danger" onClick={() => void handleDelete(e.id)} disabled={saving}>
                            Delete
                          </button>
                        </div>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </>
      )}
    </div>
  );
}
