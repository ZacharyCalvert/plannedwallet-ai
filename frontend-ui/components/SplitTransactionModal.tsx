'use client';

import React, { useEffect, useState } from 'react';
import { createAccountRecord, updateAccountRecord } from '../lib/api';
import { getAmountColorClass } from '../lib/bills';
import {
  buildSplitSaveRequests,
  computeRemainingAmount,
  createInitialSplitRow,
  SplitRowDraft,
  validateSplitDraft,
} from '../lib/splitTransaction';
import type { AccountRecord, Category } from '../lib/types';
import { DateInput, isoToDisplayDate } from './DateInput';

interface SplitTransactionModalProps {
  isOpen: boolean;
  token: string;
  accountId: string;
  originalRecord: AccountRecord | null;
  categories: Category[];
  overrideDraft?: {
    value: number;
    dateSent: string;
    dateCleared: string;
    entity: string;
    categoryId: string;
    description: string;
  };
  onClose: () => void;
  onSaved: (result: { created: AccountRecord[]; updatedOriginal: AccountRecord }) => void;
  onPartialCreated?: (created: AccountRecord[]) => void;
}

function formatCurrency(val: number): string {
  const isNegative = val < 0;
  const formatted = new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
  }).format(Math.abs(val));
  return isNegative ? `-${formatted}` : formatted;
}

export function SplitTransactionModal({
  isOpen,
  token,
  accountId,
  originalRecord,
  categories,
  overrideDraft,
  onClose,
  onSaved,
  onPartialCreated,
}: SplitTransactionModalProps) {
  const [rows, setRows] = useState<SplitRowDraft[]>([]);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const baseValue = overrideDraft?.value ?? originalRecord?.value ?? 0;
  const baseDateSent = overrideDraft?.dateSent ?? originalRecord?.date_sent ?? '';
  const baseDateCleared = overrideDraft?.dateCleared ?? originalRecord?.date_cleared ?? '';
  const baseEntity = overrideDraft?.entity ?? originalRecord?.entity ?? '';
  const baseCategoryId = overrideDraft?.categoryId ?? originalRecord?.category_id ?? '';
  const baseDescription = overrideDraft?.description ?? originalRecord?.description ?? '';

  useEffect(() => {
    if (!isOpen || !originalRecord) return;
    const initialRow = createInitialSplitRow(
      `split-${Date.now()}-0`,
      baseDateSent,
      baseDateCleared
    );
    setRows([initialRow]);
    setError('');
    setSaving(false);
  }, [isOpen, originalRecord?.id]);

  useEffect(() => {
    if (!isOpen) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !saving) {
        onClose();
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [isOpen, saving, onClose]);

  if (!isOpen || !originalRecord) {
    return null;
  }

  const categoryName =
    categories.find((c) => c.id === baseCategoryId)?.name || 'Uncategorized';
  const remainingValue = computeRemainingAmount(baseValue, rows);
  const remainingColorClass = getAmountColorClass(remainingValue.toFixed(2));

  const handleAddSplitRow = () => {
    setError('');
    setRows((prev) => [
      ...prev,
      createInitialSplitRow(
        `split-${Date.now()}-${prev.length}`,
        baseDateSent,
        baseDateCleared
      ),
    ]);
  };

  const handleRemoveSplitRow = (rowId: string) => {
    if (rows.length <= 1) return;
    setError('');
    setRows((prev) => prev.filter((r) => r.id !== rowId));
  };

  const handleRowChange = (rowId: string, patch: Partial<SplitRowDraft>) => {
    setError('');
    setRows((prev) => prev.map((r) => (r.id === rowId ? { ...r, ...patch } : r)));
  };

  const handleSaveSplit = async (e: React.FormEvent) => {
    e.preventDefault();
    const validation = validateSplitDraft(baseValue, rows);
    if (!validation.valid) {
      setError(validation.error);
      return;
    }

    const { createPayloads, updateOriginalPayload } = buildSplitSaveRequests({
      originalRecord: {
        date_sent: baseDateSent,
        date_cleared: baseDateCleared || null,
        category_id: baseCategoryId || null,
        entity: baseEntity,
        description: baseDescription,
      },
      parsedRows: validation.parsedRows,
      remainingValue: validation.remainingValue,
    });

    setSaving(true);
    setError('');
    const createdRecords: AccountRecord[] = [];
    try {
      for (const payload of createPayloads) {
        const created = await createAccountRecord(token, accountId, payload);
        createdRecords.push(created);
      }
      const updatedOriginal = await updateAccountRecord(
        token,
        accountId,
        originalRecord.id,
        updateOriginalPayload
      );
      onSaved({ created: createdRecords, updatedOriginal });
    } catch (err: unknown) {
      if (createdRecords.length > 0) {
        onPartialCreated?.(createdRecords);
      }
      setError(
        err instanceof Error
          ? err.message
          : 'Failed to save split transaction.'
      );
    } finally {
      setSaving(false);
    }
  };

  return (
    <div
      className="modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="split-transaction-modal-title"
      onClick={() => !saving && onClose()}
    >
      <div
        className="modal-content"
        style={{ maxWidth: '680px' }}
        onClick={(e) => e.stopPropagation()}
      >
        <div className="modal-header">
          <div>
            <h3 id="split-transaction-modal-title">Split Transaction</h3>
            <p className="text-muted text-sm mt-1">
              {baseEntity} &middot; {categoryName} &middot; Original:{' '}
              <strong>{formatCurrency(baseValue)}</strong>
            </p>
          </div>
          <button
            type="button"
            className="btn-close"
            onClick={onClose}
            disabled={saving}
            aria-label="Close"
          >
            &times;
          </button>
        </div>

        <form onSubmit={handleSaveSplit}>
          {error && <div className="alert-error mb-3">{error}</div>}

          <div style={{ display: 'flex', flexDirection: 'column', gap: '0.75rem' }}>
            {rows.map((row, idx) => {
              const rowAmountClass = getAmountColorClass(row.amountStr);
              return (
                <div
                  key={row.id}
                  style={{
                    display: 'flex',
                    flexWrap: 'wrap',
                    gap: '0.6rem',
                    alignItems: 'flex-end',
                    padding: '0.65rem',
                    backgroundColor: '#f8fafc',
                    border: '1px solid var(--border)',
                    borderRadius: '6px',
                  }}
                >
                  <div className="field-group" style={{ flex: '1 1 150px' }}>
                    <label htmlFor={`split-amount-${row.id}`}>
                      New Record {idx + 1} Amount
                    </label>
                    <div className={`amount-input-wrapper ${rowAmountClass}`}>
                      <span className={`currency-prefix ${rowAmountClass}`}>$</span>
                      <input
                        id={`split-amount-${row.id}`}
                        type="text"
                        inputMode="decimal"
                        required
                        disabled={saving}
                        value={row.amountStr}
                        onFocus={(e) => e.target.select()}
                        onChange={(e) => {
                          const val = e.target.value;
                          if (/^[0-9.,-]*$/.test(val)) {
                            handleRowChange(row.id, { amountStr: val });
                          }
                        }}
                        className={`amount-input ${rowAmountClass}`}
                      />
                    </div>
                  </div>

                  <div className="field-group" style={{ flex: '0 1 135px' }}>
                    <label htmlFor={`split-sent-${row.id}`}>Sent</label>
                    <DateInput
                      id={`split-sent-${row.id}`}
                      required
                      disabled={saving}
                      value={row.dateSent}
                      onChange={(val) => handleRowChange(row.id, { dateSent: val })}
                    />
                  </div>

                  <div className="field-group" style={{ flex: '0 1 135px' }}>
                    <label htmlFor={`split-cleared-${row.id}`}>Cleared</label>
                    <DateInput
                      id={`split-cleared-${row.id}`}
                      disabled={saving}
                      value={row.dateCleared || ''}
                      onChange={(val) => handleRowChange(row.id, { dateCleared: val })}
                    />
                  </div>

                  {rows.length > 1 && (
                    <button
                      type="button"
                      className="btn-secondary btn-sm"
                      onClick={() => handleRemoveSplitRow(row.id)}
                      disabled={saving}
                      title="Remove split row"
                      aria-label={`Remove split row ${idx + 1}`}
                      style={{ height: '38px' }}
                    >
                      &times;
                    </button>
                  )}
                </div>
              );
            })}

            <div
              data-testid="split-remaining-row"
              style={{
                display: 'flex',
                flexWrap: 'wrap',
                gap: '0.6rem',
                alignItems: 'center',
                padding: '0.75rem',
                backgroundColor: '#f1f5f9',
                border: '1px dashed var(--border)',
                borderRadius: '6px',
              }}
            >
              <div style={{ flex: '1 1 150px' }}>
                <div className="text-xs text-muted">
                  Original Record Remaining (Read-Only)
                </div>
                <div
                  className={`font-semibold ${remainingColorClass}`}
                  style={{ fontSize: '1rem', marginTop: '0.15rem' }}
                >
                  {formatCurrency(remainingValue)}
                </div>
              </div>
              <div style={{ flex: '0 1 135px' }}>
                <div className="text-xs text-muted">Sent</div>
                <div className="text-sm">{isoToDisplayDate(baseDateSent)}</div>
              </div>
              <div style={{ flex: '0 1 135px' }}>
                <div className="text-xs text-muted">Cleared</div>
                <div className="text-sm">
                  {baseDateCleared ? isoToDisplayDate(baseDateCleared) : 'Pending'}
                </div>
              </div>
            </div>
          </div>

          <div
            className="modal-actions mt-4"
            style={{
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'center',
              gap: '0.75rem',
            }}
          >
            <button
              type="button"
              className="btn-secondary"
              onClick={handleAddSplitRow}
              disabled={saving}
            >
              Split
            </button>

            <div style={{ display: 'flex', gap: '0.75rem' }}>
              <button
                type="button"
                className="btn-secondary"
                onClick={onClose}
                disabled={saving}
              >
                Cancel
              </button>
              <button
                type="submit"
                className="btn-primary"
                disabled={saving}
              >
                {saving ? 'Saving...' : 'Save Split'}
              </button>
            </div>
          </div>
        </form>
      </div>
    </div>
  );
}
