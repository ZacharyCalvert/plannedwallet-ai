'use client';

import { useState, useMemo, useRef, useEffect } from 'react';
import { AccountSnapshotFlow } from '../lib/types';
import { DateInput, displayDateToIso } from './DateInput';
import {
  createAccountSnapshotFlow,
  updateAccountSnapshotFlow,
  deleteAccountSnapshotFlow,
} from '../lib/api';
import {
  computeRunningNetInvestedByFlowId,
  sortSnapshotFlows,
} from '../lib/snapshotFlows';

interface SnapshotCashFlowsTabProps {
  accountId: string;
  token: string;
  flows: AccountSnapshotFlow[];
  loading: boolean;
  onFlowsChange: (updater: (prev: AccountSnapshotFlow[]) => AccountSnapshotFlow[]) => void;
  onError: (msg: string) => void;
}

type FlowDirection = 'in' | 'out';

function getTodayDateString(): string {
  const d = new Date();
  const year = d.getFullYear();
  const month = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

function formatCurrency(val: number): string {
  const isNegative = val < 0;
  const abs = Math.abs(val);
  const formatted = new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
  }).format(abs);
  return isNegative ? `-${formatted}` : formatted;
}

function parsePositiveAmount(amtStr: string): number {
  const clean = amtStr.replace(/,/g, '').trim();
  if (!/^\d*(\.\d+)?$/.test(clean) || clean === '') {
    return NaN;
  }
  const num = parseFloat(clean);
  return num > 0 ? num : NaN;
}

export function SnapshotCashFlowsTab({
  accountId,
  token,
  flows,
  loading,
  onFlowsChange,
  onError,
}: SnapshotCashFlowsTabProps) {
  const [selectedFlowId, setSelectedFlowId] = useState<string | null>(null);
  const [direction, setDirection] = useState<FlowDirection>('in');
  const [amountStr, setAmountStr] = useState('');
  const [flowDate, setFlowDate] = useState(getTodayDateString());
  const [description, setDescription] = useState('');
  const [formError, setFormError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const amountInputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    setSelectedFlowId(null);
    setDirection('in');
    setAmountStr('');
    setFlowDate(getTodayDateString());
    setDescription('');
    setFormError('');
  }, [accountId]);

  const sortedFlows = useMemo(() => sortSnapshotFlows(flows), [flows]);
  const displayFlows = useMemo(() => [...sortedFlows].reverse(), [sortedFlows]);
  const runningNetMap = useMemo(
    () => computeRunningNetInvestedByFlowId(sortedFlows),
    [sortedFlows]
  );

  const handleSelectForEdit = (flow: AccountSnapshotFlow) => {
    setSelectedFlowId(flow.id);
    setDirection(flow.amount >= 0 ? 'in' : 'out');
    setAmountStr(Math.abs(flow.amount).toString());
    setFlowDate(flow.flow_date);
    setDescription(flow.description || '');
    setFormError('');
    amountInputRef.current?.focus();
  };

  const handleCancelEdit = () => {
    setSelectedFlowId(null);
    setDirection('in');
    setAmountStr('');
    setFlowDate(getTodayDateString());
    setDescription('');
    setFormError('');
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setFormError('');

    const magnitude = parsePositiveAmount(amountStr);
    if (isNaN(magnitude)) {
      setFormError('Please enter a valid positive amount.');
      amountInputRef.current?.focus();
      return;
    }
    const signedAmount = direction === 'in' ? magnitude : -magnitude;

    let dateToUse = flowDate;
    if (dateToUse && !/^\d{4}-\d{2}-\d{2}$/.test(dateToUse)) {
      const iso = displayDateToIso(dateToUse);
      if (/^\d{4}-\d{2}-\d{2}$/.test(iso)) {
        dateToUse = iso;
      }
    }
    if (!dateToUse || !/^\d{4}-\d{2}-\d{2}$/.test(dateToUse)) {
      setFormError('Please select a valid date (YYYY-MM-DD).');
      return;
    }

    setSubmitting(true);
    try {
      if (selectedFlowId) {
        const updated = await updateAccountSnapshotFlow(token, accountId, selectedFlowId, {
          amount: signedAmount,
          flow_date: dateToUse,
          description: description.trim(),
        });
        onFlowsChange((prev) => prev.map((f) => (f.id === selectedFlowId ? updated : f)));
        handleCancelEdit();
      } else {
        const created = await createAccountSnapshotFlow(token, accountId, {
          amount: signedAmount,
          flow_date: dateToUse,
          description: description.trim(),
        });
        onFlowsChange((prev) => [...prev, created]);
        handleCancelEdit();
      }
    } catch (err: unknown) {
      setFormError(err instanceof Error ? err.message : 'Failed to save cash flow');
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (e: React.MouseEvent, flowId: string) => {
    e.stopPropagation();
    if (!confirm('Are you sure you want to delete this cash flow entry?')) {
      return;
    }
    try {
      await deleteAccountSnapshotFlow(token, accountId, flowId);
      onFlowsChange((prev) => prev.filter((f) => f.id !== flowId));
      if (selectedFlowId === flowId) {
        handleCancelEdit();
      }
    } catch (err: unknown) {
      onError(err instanceof Error ? err.message : 'Failed to delete cash flow');
    }
  };

  const amountColorClass =
    amountStr.trim() === ''
      ? 'amount-text-zero'
      : direction === 'in'
      ? 'amount-text-positive'
      : 'amount-text-negative';

  return (
    <div className="tab-pane-flows">
      <section className="new-record-section">
        <div className="section-title-row">
          <h3>{selectedFlowId ? 'Edit Cash Flow' : 'Record Cash Flow'}</h3>
          <span className="section-subtitle">
            {selectedFlowId
              ? 'Update contribution or withdrawal details'
              : 'Track money moved into or out of this snapshot account to measure net gain/loss'}
          </span>
        </div>

        {formError && <div className="alert-error mb-3">{formError}</div>}

        <form onSubmit={handleSubmit} className="new-record-form">
          <div className="new-record-inputs snapshot-flow-inputs">
            <div className="field-group field-flow-direction">
              <label>Direction</label>
              <div className="flow-direction-toggle" role="group" aria-label="Cash flow direction">
                <button
                  type="button"
                  className={`flow-dir-btn flow-dir-in ${direction === 'in' ? 'active' : ''}`}
                  onClick={() => setDirection('in')}
                >
                  + Money In
                </button>
                <button
                  type="button"
                  className={`flow-dir-btn flow-dir-out ${direction === 'out' ? 'active' : ''}`}
                  onClick={() => setDirection('out')}
                >
                  − Money Out
                </button>
              </div>
            </div>

            <div className="field-group field-amount">
              <label htmlFor="snapshot-flow-amount">Amount</label>
              <div className={`amount-input-wrapper ${amountColorClass}`}>
                <span className={`currency-prefix ${amountColorClass}`}>$</span>
                <input
                  ref={amountInputRef}
                  id="snapshot-flow-amount"
                  type="text"
                  inputMode="decimal"
                  required
                  placeholder="e.g. 5,000.00"
                  value={amountStr}
                  onChange={(e) => {
                    const val = e.target.value;
                    if (val.startsWith('-')) {
                      setDirection('out');
                      const stripped = val.slice(1);
                      if (/^[0-9.,]*$/.test(stripped)) setAmountStr(stripped);
                      return;
                    }
                    if (/^[0-9.,]*$/.test(val)) {
                      setAmountStr(val);
                    }
                  }}
                  className={`amount-input ${amountColorClass}`}
                />
              </div>
            </div>

            <div className="field-group field-sent">
              <label htmlFor="snapshot-flow-date">Date</label>
              <DateInput
                id="snapshot-flow-date"
                required
                defaultToday
                value={flowDate}
                onChange={setFlowDate}
              />
            </div>

            <div className="field-group field-description">
              <label htmlFor="snapshot-flow-desc">Note (Optional)</label>
              <input
                id="snapshot-flow-desc"
                type="text"
                maxLength={255}
                placeholder="e.g. Initial deposit, Profit withdrawal"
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
                ? selectedFlowId
                  ? 'Saving...'
                  : 'Adding...'
                : selectedFlowId
                ? 'Apply Change'
                : direction === 'in'
                ? 'Record Money In'
                : 'Record Money Out'}
            </button>
            {selectedFlowId && (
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

      <section className="existing-records-section">
        <div className="section-title-row">
          <h3>Cash Flow History</h3>
          <span className="records-count-badge">
            {flows.length} entr{flows.length === 1 ? 'y' : 'ies'}
          </span>
        </div>

        {loading ? (
          <div className="records-loading">Loading cash flows...</div>
        ) : (
          <div className="records-table-container">
            <table className="records-table">
              <thead>
                <tr>
                  <th className="th-sent">Date</th>
                  <th>Type</th>
                  <th className="th-amount">Amount</th>
                  <th className="th-description">Note</th>
                  <th className="th-balance">Net Contributed</th>
                  <th className="th-action">Actions</th>
                </tr>
              </thead>
              <tbody>
                {displayFlows.length === 0 ? (
                  <tr>
                    <td colSpan={6} className="records-empty">
                      No cash flows recorded yet. Add money in or money out above to track net gain/loss over time.
                    </td>
                  </tr>
                ) : (
                  displayFlows.map((flow) => {
                    const isSelected = selectedFlowId === flow.id;
                    const isIn = flow.amount > 0;
                    const runningNet = runningNetMap.get(flow.id) ?? 0;
                    return (
                      <tr
                        key={flow.id}
                        className={`record-row ${isSelected ? 'record-row-selected' : ''}`}
                        onClick={() => handleSelectForEdit(flow)}
                      >
                        <td className="td-sent">
                          <span className="snapshot-date-badge">{flow.flow_date}</span>
                        </td>
                        <td>
                          <span className={`flow-type-badge ${isIn ? 'flow-type-in' : 'flow-type-out'}`}>
                            {isIn ? 'Money In' : 'Money Out'}
                          </span>
                        </td>
                        <td className="td-amount">
                          <span className={`amount-badge ${isIn ? 'amount-positive' : 'amount-negative'}`}>
                            {isIn ? '+' : ''}
                            {formatCurrency(flow.amount)}
                          </span>
                        </td>
                        <td className="td-description">
                          {flow.description ? (
                            <span>{flow.description}</span>
                          ) : (
                            <span className="snapshot-timestamp">—</span>
                          )}
                        </td>
                        <td className="td-balance">
                          <span
                            className={`balance-cell ${
                              runningNet > 0
                                ? 'balance-positive'
                                : runningNet < 0
                                ? 'balance-negative'
                                : 'balance-zero'
                            }`}
                          >
                            {formatCurrency(runningNet)}
                          </span>
                        </td>
                        <td className="td-action">
                          <div className="snapshot-action-buttons">
                            <button
                              type="button"
                              className="btn-edit-snapshot"
                              onClick={(e) => {
                                e.stopPropagation();
                                handleSelectForEdit(flow);
                              }}
                              title="Edit cash flow"
                            >
                              Edit
                            </button>
                            <button
                              type="button"
                              className="btn-delete-snapshot"
                              onClick={(e) => handleDelete(e, flow.id)}
                              title="Delete cash flow"
                            >
                              Delete
                            </button>
                          </div>
                        </td>
                      </tr>
                    );
                  })
                )}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  );
}
