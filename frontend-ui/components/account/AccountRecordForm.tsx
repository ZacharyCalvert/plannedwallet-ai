'use client';

import { useEffect, useMemo, useRef, useState } from 'react';
import type { AccountRecord, Budget, Category } from '../../lib/types';
import {
  createAccountRecord,
  createBudgetLedgerEntry,
  deleteAccountRecord,
  patchAccountRecord,
  updateAccountRecord,
} from '../../lib/api';
import { findMatchingLedgerBudgets } from '../../lib/budgets';
import {
  findLastCategoryForRecipient,
  findRecipientSuggestions,
} from '../../lib/accountCategories';
import { getAmountColorClass } from '../../lib/bills';
import { formatCurrency, getTodayDateString, parseAmount } from '../../lib/formatters';
import { DateInput } from '../DateInput';
import { SplitTransactionModal } from '../SplitTransactionModal';
import { DeleteRecordModal } from './DeleteRecordModal';

interface AccountRecordFormProps {
  token: string;
  accountId: string;
  isCreditCard: boolean;
  records: AccountRecord[];
  categories: Category[];
  ledgerBudgets?: Budget[];
  selectedRecord: AccountRecord | null;
  focusTrigger: number;
  onRecordCreated: (rec: AccountRecord) => void;
  onRecordUpdated: (rec: AccountRecord) => void;
  onRecordDeleted: (recordId: string) => void;
  onPartialSplitCreated: (created: AccountRecord[]) => void;
  onSplitSaved: (result: { created: AccountRecord[]; updatedOriginal: AccountRecord }) => void;
  onClearSelection: () => void;
}

export function AccountRecordForm({
  token,
  accountId,
  isCreditCard,
  records,
  categories,
  ledgerBudgets = [],
  selectedRecord,
  focusTrigger,
  onRecordCreated,
  onRecordUpdated,
  onRecordDeleted,
  onPartialSplitCreated,
  onSplitSaved,
  onClearSelection,
}: AccountRecordFormProps) {
  const amountInputRef = useRef<HTMLInputElement>(null);
  const [localFocusCounter, setLocalFocusCounter] = useState(0);

  const [amount, setAmount] = useState('');
  const [dateSent, setDateSent] = useState(getTodayDateString());
  const [dateCleared, setDateCleared] = useState('');
  const [recipient, setRecipient] = useState('');
  const [recipientFocused, setRecipientFocused] = useState(false);
  const [activeSuggestionIdx, setActiveSuggestionIdx] = useState(-1);
  const [showSenderLabel, setShowSenderLabel] = useState(false);
  const [categoryId, setCategoryId] = useState('');
  const [categoryManuallySelected, setCategoryManuallySelected] = useState(false);
  const [description, setDescription] = useState('');
  const [skipLedger, setSkipLedger] = useState(false);
  const [ledgerSyncWarning, setLedgerSyncWarning] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const matchingLedgerBudgets = useMemo(() => {
    if (selectedRecord || ledgerBudgets.length === 0 || !dateSent.trim()) return [];
    const parsedVal = parseAmount(amount);
    if (isNaN(parsedVal) || parsedVal >= 0) return [];
    return findMatchingLedgerBudgets(
      ledgerBudgets,
      accountId,
      parsedVal,
      dateSent.trim(),
      categoryId || null
    );
  }, [selectedRecord, ledgerBudgets, accountId, amount, dateSent, categoryId]);
  const [formError, setFormError] = useState('');
  const [splitModalOpen, setSplitModalOpen] = useState(false);
  const [deleteTxModalOpen, setDeleteTxModalOpen] = useState(false);
  const [deletingTx, setDeletingTx] = useState(false);
  const [deleteTxError, setDeleteTxError] = useState('');

  const selectedRecordId = selectedRecord?.id ?? null;
  const isEditingReconciled = Boolean(selectedRecord?.reconcile_report_id);

  const categoryNameById = useMemo(() => {
    const map = new Map<string, string>();
    for (const c of categories) {
      map.set(c.id, c.name);
    }
    return map;
  }, [categories]);

  const resetLocalFields = () => {
    setAmount('');
    setDateSent(getTodayDateString());
    setDateCleared('');
    setRecipient('');
    setRecipientFocused(false);
    setActiveSuggestionIdx(-1);
    setShowSenderLabel(false);
    setCategoryId('');
    setCategoryManuallySelected(false);
    setDescription('');
    setSkipLedger(false);
    setFormError('');
    setSplitModalOpen(false);
    setDeleteTxModalOpen(false);
    setDeleteTxError('');
  };

  useEffect(() => {
    if (selectedRecord) {
      setShowSenderLabel(false);
      setAmount(selectedRecord.value.toString());
      setDateSent(selectedRecord.date_sent);
      setDateCleared(selectedRecord.date_cleared || '');
      setRecipient(selectedRecord.entity);
      setCategoryId(selectedRecord.category_id || '');
      setCategoryManuallySelected(true);
      setDescription(selectedRecord.description || '');
      setFormError('');
      setLocalFocusCounter((c) => c + 1);
    } else {
      resetLocalFields();
    }
  }, [selectedRecord?.id, selectedRecord?.date_cleared, accountId]);

  useEffect(() => {
    if (categoryId && !categoryNameById.has(categoryId)) {
      setCategoryId('');
    }
  }, [categoryId, categoryNameById]);

  const focusAmountInput = () => {
    if (amountInputRef.current) {
      amountInputRef.current.focus();
      amountInputRef.current.select();
    }
  };

  useEffect(() => {
    const raf = requestAnimationFrame(focusAmountInput);
    return () => {
      cancelAnimationFrame(raf);
    };
  }, [accountId, focusTrigger, localFocusCounter]);

  const amountColorClass = getAmountColorClass(amount);
  const parsedEntryAmount = parseAmount(amount);
  const isPositiveNewRecord =
    !selectedRecordId && Number.isFinite(parsedEntryAmount) && parsedEntryAmount > 0;
  const counterpartyLabel = isPositiveNewRecord && showSenderLabel ? 'Sender' : 'Recipient';

  const recipientSuggestions = useMemo(() => {
    if (selectedRecordId || isEditingReconciled) return [];
    return findRecipientSuggestions(records, recipient, 5);
  }, [records, recipient, selectedRecordId, isEditingReconciled]);

  const showRecipientSuggestions =
    recipientFocused &&
    recipientSuggestions.length > 0 &&
    !(
      recipientSuggestions.length === 1 &&
      recipientSuggestions[0].trim().toLowerCase() === recipient.trim().toLowerCase()
    );

  const handleRecipientChange = (nextRecipient: string) => {
    setRecipient(nextRecipient);
    setActiveSuggestionIdx(-1);
    if (!selectedRecordId && !categoryManuallySelected) {
      const lastCatId = findLastCategoryForRecipient(records, nextRecipient);
      if (lastCatId && categoryNameById.has(lastCatId)) {
        setCategoryId(lastCatId);
      } else {
        setCategoryId('');
      }
    }
  };

  const handleSelectRecipientSuggestion = (suggestion: string) => {
    handleRecipientChange(suggestion);
    setRecipientFocused(false);
    setActiveSuggestionIdx(-1);
  };

  const handleCancelEdit = () => {
    resetLocalFields();
    onClearSelection();
    setLocalFocusCounter((c) => c + 1);
  };

  const handleConfirmRemoveTransaction = async () => {
    if (!selectedRecordId || isEditingReconciled) return;
    setDeleteTxError('');
    setDeletingTx(true);
    try {
      await deleteAccountRecord(token, accountId, selectedRecordId);
      onRecordDeleted(selectedRecordId);
      resetLocalFields();
      onClearSelection();
      setLocalFocusCounter((c) => c + 1);
    } catch (err: unknown) {
      setDeleteTxError(err instanceof Error ? err.message : 'Failed to remove transaction');
    } finally {
      setDeletingTx(false);
    }
  };

  const handleFormSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setFormError('');

    if (selectedRecordId && isEditingReconciled) {
      setSubmitting(true);
      try {
        const updated = await patchAccountRecord(token, accountId, selectedRecordId, {
          category_id: categoryId ? categoryId : null,
          description: description.trim(),
        });
        onRecordUpdated(updated);
        resetLocalFields();
        onClearSelection();
        setLocalFocusCounter((c) => c + 1);
      } catch (err: unknown) {
        setFormError(err instanceof Error ? err.message : 'Failed to update reconciled record');
      } finally {
        setSubmitting(false);
      }
      return;
    }

    const parsedAmount = parseAmount(amount);
    if (isNaN(parsedAmount) || parsedAmount === 0) {
      setFormError(
        isCreditCard
          ? 'Please enter a valid non-zero amount (positive for payment, negative for purchase, e.g. 1,250.00 or -45.50).'
          : 'Please enter a valid non-zero amount (positive for income, negative for spending, e.g. 1,250.00 or -45.50).'
      );
      setLocalFocusCounter((c) => c + 1);
      return;
    }
    if (!recipient.trim()) {
      setFormError('Recipient is required.');
      return;
    }
    if (!dateSent.trim()) {
      setFormError('Sent date is required.');
      return;
    }

    setSubmitting(true);
    try {
      const payload = {
        value: parsedAmount,
        date_sent: dateSent.trim(),
        date_cleared: dateCleared.trim() ? dateCleared.trim() : null,
        category_id: categoryId ? categoryId : null,
        entity: recipient.trim(),
        description: description.trim() || undefined,
      };
      if (selectedRecordId) {
        const updated = await updateAccountRecord(token, accountId, selectedRecordId, payload);
        onRecordUpdated(updated);
        resetLocalFields();
        onClearSelection();
      } else {
        const newRecord = await createAccountRecord(token, accountId, payload);
        const shouldSyncLedger = !skipLedger && matchingLedgerBudgets.length > 0;
        const targetsToSync = matchingLedgerBudgets;
        // Prepend the new record and reset the form immediately so a ledger sync error cannot trigger duplicate account records
        onRecordCreated(newRecord);
        resetLocalFields();
        setLedgerSyncWarning('');
        if (shouldSyncLedger) {
          try {
            await Promise.all(
              targetsToSync.map((b) =>
                createBudgetLedgerEntry(token, b.id, {
                  source_account_id: accountId,
                  category_id: newRecord.category_id ?? null,
                  amount: newRecord.value,
                  entry_date: newRecord.date_sent,
                  entity: newRecord.entity,
                  description: newRecord.description ?? '',
                })
              )
            );
          } catch (ledgerErr: unknown) {
            setLedgerSyncWarning(
              `Record saved to account, but failed to sync to budget ledger: ${
                ledgerErr instanceof Error ? ledgerErr.message : 'Unknown error'
              }`
            );
          }
        }
      }
      // Move cursor focus back to Amount input box for the next new record
      setLocalFocusCounter((c) => c + 1);
    } catch (err: unknown) {
      setFormError(err instanceof Error ? err.message : 'Failed to save record');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <>
      <section className="new-record-section">
        <div className="section-title-row">
          <h3>{selectedRecordId ? 'Edit Record' : 'New Record'}</h3>
          <span className="section-subtitle">
            {isEditingReconciled
              ? 'This record is reconciled: only Category and Description can be updated'
              : selectedRecordId
              ? 'Update record details or set cleared date'
              : isCreditCard
              ? 'Add payment (+) or purchase (-) to this account'
              : 'Add income (+) or spending (-) to this account'}
          </span>
        </div>

        {formError && <div className="alert-error mb-3">{formError}</div>}
        {ledgerSyncWarning && <div className="warning-banner mb-3" role="alert">{ledgerSyncWarning}</div>}
        {isEditingReconciled && (
          <div className="notice-banner mb-3">
            <strong>Reconciled Record:</strong> Amount, Sent Date, Cleared Date, and Recipient are locked. Description and Category may still be edited.
          </div>
        )}

        <form onSubmit={handleFormSubmit} className="new-record-form">
          <div className="new-record-inputs">
            <div className="field-group field-amount">
              <label htmlFor="record-amount">Amount</label>
              <div className={`amount-input-wrapper ${amountColorClass}`}>
                <span className={`currency-prefix ${amountColorClass}`}>$</span>
                <input
                  ref={amountInputRef}
                  id="record-amount"
                  type="text"
                  inputMode="decimal"
                  required
                  disabled={isEditingReconciled}
                  placeholder="0.00"
                  value={amount}
                  onChange={(e) => {
                    const val = e.target.value;
                    if (/^[0-9.,-]*$/.test(val)) setAmount(val);
                  }}
                  onBlur={() => setShowSenderLabel(isPositiveNewRecord)}
                  className={`amount-input ${amountColorClass}`}
                />
              </div>
            </div>

            <div className="field-group field-sent">
              <label htmlFor="record-sent">Sent</label>
              <DateInput
                id="record-sent"
                required
                defaultToday
                disabled={isEditingReconciled}
                value={dateSent}
                onChange={setDateSent}
                nextFieldId="record-cleared"
              />
            </div>

            <div className="field-group field-cleared">
              <label htmlFor="record-cleared">Cleared</label>
              <DateInput
                id="record-cleared"
                disabled={isEditingReconciled}
                value={dateCleared}
                onChange={setDateCleared}
                nextFieldId="record-recipient"
              />
            </div>

            <div className="field-group field-recipient">
              <label htmlFor="record-recipient">{counterpartyLabel}</label>
              <input
                id="record-recipient"
                type="text"
                required
                autoComplete="off"
                role="combobox"
                aria-expanded={showRecipientSuggestions}
                aria-controls="recipient-suggestions-listbox"
                aria-autocomplete="list"
                disabled={isEditingReconciled}
                placeholder={
                  counterpartyLabel === 'Sender'
                    ? 'e.g. Employer Payroll, Refund'
                    : 'e.g. Grocery Store, Employer'
                }
                value={recipient}
                onFocus={() => {
                  setShowSenderLabel(isPositiveNewRecord);
                  setRecipientFocused(true);
                }}
                onBlur={() => {
                  setRecipientFocused(false);
                  setActiveSuggestionIdx(-1);
                }}
                onKeyDown={(e) => {
                  if (!showRecipientSuggestions) return;
                  if (e.key === 'ArrowDown') {
                    e.preventDefault();
                    setActiveSuggestionIdx((prev) =>
                      prev + 1 >= recipientSuggestions.length ? 0 : prev + 1
                    );
                  } else if (e.key === 'ArrowUp') {
                    e.preventDefault();
                    setActiveSuggestionIdx((prev) =>
                      prev <= 0 ? recipientSuggestions.length - 1 : prev - 1
                    );
                  } else if (e.key === 'Enter' && activeSuggestionIdx >= 0) {
                    e.preventDefault();
                    handleSelectRecipientSuggestion(recipientSuggestions[activeSuggestionIdx]);
                  } else if (e.key === 'Escape') {
                    setRecipientFocused(false);
                    setActiveSuggestionIdx(-1);
                  }
                }}
                onChange={(e) => {
                  setRecipientFocused(true);
                  handleRecipientChange(e.target.value);
                }}
              />
              {showRecipientSuggestions && (
                <ul
                  id="recipient-suggestions-listbox"
                  role="listbox"
                  className="recipient-suggestions-dropdown"
                >
                  {recipientSuggestions.map((match, idx) => (
                    <li
                      key={match.toLowerCase()}
                      role="option"
                      aria-selected={idx === activeSuggestionIdx}
                      className={`recipient-suggestion-item${
                        idx === activeSuggestionIdx ? ' active' : ''
                      }`}
                      onMouseDown={(e) => {
                        e.preventDefault();
                        handleSelectRecipientSuggestion(match);
                      }}
                    >
                      {match}
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </div>

          <div className="new-record-inputs-secondary">
            <div className="field-group field-category">
              <label htmlFor="record-category">Category</label>
              <select
                id="record-category"
                value={categoryId}
                onChange={(e) => {
                  setCategoryId(e.target.value);
                  setCategoryManuallySelected(true);
                }}
              >
                <option value="">Uncategorized</option>
                <optgroup label="Default Categories">
                  {categories
                    .filter((c) => c.is_default)
                    .map((c) => (
                      <option key={c.id} value={c.id}>
                        {c.name}
                      </option>
                    ))}
                </optgroup>
                {categories.some((c) => !c.is_default) && (
                  <optgroup label="Custom Categories">
                    {categories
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
              <label htmlFor="record-description">Description</label>
              <input
                id="record-description"
                type="text"
                placeholder="Optional memo or notes"
                value={description}
                onChange={(e) => setDescription(e.target.value)}
              />
            </div>
          </div>

          <div className="new-record-actions">
            <button
              type="submit"
              className="btn-primary btn-add-record"
              disabled={submitting}
              onMouseDown={(e) => e.preventDefault()}
            >
              {submitting
                ? selectedRecordId
                  ? 'Saving...'
                  : 'Adding...'
                : selectedRecordId
                ? 'Apply Change'
                : 'Add Record'}
            </button>
            {!selectedRecordId && matchingLedgerBudgets.length > 0 && (
              <label className="uncategorized-toggle" htmlFor="record-skip-ledger">
                <input
                  id="record-skip-ledger"
                  type="checkbox"
                  checked={skipLedger}
                  onChange={(e) => setSkipLedger(e.target.checked)}
                />
                <span>Skip ledger ({matchingLedgerBudgets.map((b) => b.name).join(', ')})</span>
              </label>
            )}
            {selectedRecordId && !isEditingReconciled && (
              <button
                type="button"
                className="btn-secondary btn-split-transaction"
                onClick={() => setSplitModalOpen(true)}
                onMouseDown={(e) => e.preventDefault()}
                disabled={submitting || deletingTx}
              >
                Split
              </button>
            )}
            {selectedRecordId && !isEditingReconciled && (
              <button
                type="button"
                className="btn-danger-outline btn-remove-transaction"
                onClick={() => {
                  setDeleteTxError('');
                  setDeleteTxModalOpen(true);
                }}
                onMouseDown={(e) => e.preventDefault()}
                disabled={submitting || deletingTx}
              >
                Remove Transaction
              </button>
            )}
            {selectedRecordId && (
              <button
                type="button"
                className="btn-secondary btn-cancel-edit"
                onClick={handleCancelEdit}
                onMouseDown={(e) => e.preventDefault()}
                disabled={submitting}
              >
                Cancel
              </button>
            )}
          </div>
        </form>
      </section>

      {deleteTxModalOpen && selectedRecord && !isEditingReconciled && (
        <DeleteRecordModal
          record={selectedRecord}
          deleting={deletingTx}
          error={deleteTxError}
          onClose={() => setDeleteTxModalOpen(false)}
          onConfirm={handleConfirmRemoveTransaction}
        />
      )}

      <SplitTransactionModal
        isOpen={splitModalOpen}
        token={token}
        accountId={accountId}
        originalRecord={selectedRecord}
        categories={categories}
        overrideDraft={
          selectedRecord
            ? {
                value:
                  !Number.isNaN(parseAmount(amount)) && parseAmount(amount) !== 0
                    ? parseAmount(amount)
                    : selectedRecord.value,
                dateSent: dateSent.trim() || selectedRecord.date_sent,
                dateCleared: dateCleared.trim(),
                entity: recipient.trim() || selectedRecord.entity,
                categoryId,
                description,
              }
            : undefined
        }
        onClose={() => setSplitModalOpen(false)}
        onPartialCreated={onPartialSplitCreated}
        onSaved={(result) => {
          onSplitSaved(result);
          resetLocalFields();
          onClearSelection();
          setLocalFocusCounter((c) => c + 1);
        }}
      />
    </>
  );
}
