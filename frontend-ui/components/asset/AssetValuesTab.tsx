'use client';

import React, { useEffect, useMemo, useState } from 'react';
import type { Asset, AssetValue } from '../../lib/types';
import {
  createAssetValue,
  deleteAssetValue,
  fetchAssetValues,
  updateAssetValue,
} from '../../lib/api';
import { DateInput, displayDateToIso, isoToDisplayDate } from '../DateInput';
import { formatUnitValue, getTodayDateString, parseAmount } from '../../lib/formatters';

interface AssetValuesTabProps {
  token: string;
  allAssets: Asset[];
  selectedAssetId: string;
  onSelectAsset: (assetId: string) => void;
  onRefresh: () => Promise<void>;
  onMessage: (msg: string) => void;
  onHasValuationChange: (hasVal: boolean) => void;
}

export function AssetValuesTab({
  token,
  allAssets,
  selectedAssetId,
  onSelectAsset,
  onRefresh,
  onMessage,
  onHasValuationChange,
}: AssetValuesTabProps) {
  const [history, setHistory] = useState<AssetValue[]>([]);
  const [loadingHistory, setLoadingHistory] = useState(false);
  const [historyValueStr, setHistoryValueStr] = useState('');
  const [historyDateStr, setHistoryDateStr] = useState(getTodayDateString());
  const [submitting, setSubmitting] = useState(false);
  const [historyError, setHistoryError] = useState('');

  const [editingVal, setEditingVal] = useState<AssetValue | null>(null);
  const [editValStr, setEditValStr] = useState('');
  const [editDateStr, setEditDateStr] = useState(getTodayDateString());

  useEffect(() => {
    if (!selectedAssetId) {
      setHistory([]);
      return;
    }
    setLoadingHistory(true);
    setHistoryError('');
    fetchAssetValues(token, selectedAssetId)
      .then((rows) => {
        const safe = Array.isArray(rows) ? rows : [];
        setHistory(safe);
        if (safe.length > 0) onHasValuationChange(true);
      })
      .catch((err) => {
        setHistoryError(err instanceof Error ? err.message : 'Failed to load valuations.');
      })
      .finally(() => setLoadingHistory(false));
  }, [token, selectedAssetId]);

  const currentAsset = useMemo(
    () => (allAssets || []).find((a) => a.id === selectedAssetId) || null,
    [allAssets, selectedAssetId]
  );

  const reloadHistory = async () => {
    const updated = await fetchAssetValues(token, selectedAssetId);
    setHistory(updated);
    if (updated.length > 0) onHasValuationChange(true);
    await onRefresh();
  };

  const handleAddValuation = async (e: React.FormEvent) => {
    e.preventDefault();
    setHistoryError('');
    if (!selectedAssetId) {
      setHistoryError('Please select an asset.');
      return;
    }
    const val = parseAmount(historyValueStr);
    if (isNaN(val) || val < 0) {
      setHistoryError('Please enter a valid non-negative valuation amount.');
      return;
    }
    const dateStr = displayDateToIso(historyDateStr);
    if (!dateStr) {
      setHistoryError('Please select a valid date.');
      return;
    }
    setSubmitting(true);
    try {
      await createAssetValue(token, selectedAssetId, { value: val, value_date: dateStr });
      setHistoryValueStr('');
      setHistoryDateStr(getTodayDateString());
      onMessage(`Valuation of ${formatUnitValue(val)} recorded.`);
      await reloadHistory();
    } catch (err: unknown) {
      setHistoryError(err instanceof Error ? err.message : 'Failed to record valuation.');
    } finally {
      setSubmitting(false);
    }
  };

  const handleUpdateValuation = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!editingVal || !selectedAssetId) return;
    setHistoryError('');
    const val = parseAmount(editValStr);
    if (isNaN(val) || val < 0) {
      setHistoryError('Please enter a valid non-negative valuation.');
      return;
    }
    const dateStr = displayDateToIso(editDateStr);
    try {
      await updateAssetValue(token, selectedAssetId, editingVal.id, {
        value: val,
        value_date: dateStr,
      });
      setEditingVal(null);
      onMessage('Valuation updated.');
      await reloadHistory();
    } catch (err: unknown) {
      setHistoryError(err instanceof Error ? err.message : 'Failed to update valuation.');
    }
  };

  const handleDeleteValuation = async (valId: string) => {
    if (!selectedAssetId || !window.confirm('Delete this valuation record?')) return;
    try {
      await deleteAssetValue(token, selectedAssetId, valId);
      onMessage('Valuation deleted.');
      await reloadHistory();
    } catch (err: unknown) {
      setHistoryError(err instanceof Error ? err.message : 'Failed to delete valuation.');
    }
  };

  return (
    <div className="asset-tab-content">
      <div className="card">
        <div className="card-header-flex">
          <div>
            <h3>Asset Values Over Time</h3>
            <p className="accounts-empty" style={{ textAlign: 'left', padding: '0.2rem 0' }}>
              Record and track date-keyed unit valuations for each asset class.
            </p>
          </div>
          <div className="asset-picker-box">
            <label htmlFor="select-asset-for-vals">
              <strong>Asset Class:</strong>
            </label>
            <select
              id="select-asset-for-vals"
              value={selectedAssetId}
              onChange={(e) => onSelectAsset(e.target.value)}
            >
              {(allAssets || []).map((a) => (
                <option key={a.id} value={a.id}>
                  {a.label} {a.description ? `(${a.description})` : ''}
                </option>
              ))}
            </select>
          </div>
        </div>

        {currentAsset && (
          <form onSubmit={handleAddValuation} className="history-valuation-form mb-4">
            <h4>Record Unit Price for {currentAsset.label}</h4>
            <div className="form-row-2">
              <div className="form-group">
                <label htmlFor="history-val-amt">Unit Price (USD) *</label>
                <div className="amount-input-wrapper">
                  <span className="currency-prefix">$</span>
                  <input
                    id="history-val-amt"
                    type="text"
                    className="amount-input"
                    placeholder="e.g. 65,000.00"
                    value={historyValueStr}
                    onChange={(e) => setHistoryValueStr(e.target.value)}
                    required
                  />
                </div>
              </div>
              <div className="form-group">
                <label htmlFor="history-val-date">Valuation Date *</label>
                <DateInput
                  id="history-val-date"
                  value={historyDateStr}
                  onChange={setHistoryDateStr}
                />
              </div>
            </div>

            {historyError && <p className="text-danger font-sm">{historyError}</p>}

            <div className="form-actions" style={{ marginTop: '0.75rem' }}>
              <button type="submit" className="btn-primary" disabled={submitting}>
                {submitting ? 'Recording...' : 'Record Valuation'}
              </button>
            </div>
          </form>
        )}

        {loadingHistory ? (
          <div className="loading-state">Loading valuations...</div>
        ) : history.length === 0 ? (
          <p className="accounts-empty">No valuation history recorded for this asset class yet.</p>
        ) : (
          <div className="table-responsive">
            <table className="holdings-table">
              <thead>
                <tr>
                  <th>Valuation Date</th>
                  <th className="text-right">Unit Price (USD)</th>
                  <th>Recorded Timestamp</th>
                  <th className="text-center">Actions</th>
                </tr>
              </thead>
              <tbody>
                {history.map((v) => (
                  <tr key={v.id}>
                    <td>
                      <span className="snapshot-date-badge font-mono">
                        {isoToDisplayDate(v.value_date)}
                      </span>
                    </td>
                    <td className="text-right font-mono font-bold">
                      {formatUnitValue(v.value)}
                    </td>
                    <td className="text-muted font-sm">
                      {new Date(v.created_at).toLocaleString()}
                    </td>
                    <td className="text-center">
                      <div className="table-actions-row">
                        <button
                          type="button"
                          className="btn-table-action"
                          onClick={() => {
                            setEditingVal(v);
                            setEditValStr(v.value.toString());
                            setEditDateStr(v.value_date);
                          }}
                        >
                          Edit
                        </button>
                        <button
                          type="button"
                          className="btn-table-action btn-table-action-danger"
                          onClick={() => handleDeleteValuation(v.id)}
                        >
                          Delete
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {editingVal && (
        <div className="modal-backdrop">
          <div className="modal-content">
            <div className="modal-header">
              <h3>Edit Valuation</h3>
              <button
                type="button"
                className="btn-close"
                onClick={() => setEditingVal(null)}
              >
                ×
              </button>
            </div>
            <form onSubmit={handleUpdateValuation}>
              <div className="form-group mb-3">
                <label htmlFor="edit-history-val-amt">Unit Price (USD) *</label>
                <div className="amount-input-wrapper">
                  <span className="currency-prefix">$</span>
                  <input
                    id="edit-history-val-amt"
                    type="text"
                    className="amount-input"
                    value={editValStr}
                    onChange={(e) => setEditValStr(e.target.value)}
                    required
                  />
                </div>
              </div>
              <div className="form-group mb-3">
                <label htmlFor="edit-history-val-date">Valuation Date *</label>
                <DateInput
                  id="edit-history-val-date"
                  value={editDateStr}
                  onChange={setEditDateStr}
                />
              </div>

              <div className="modal-actions">
                <button
                  type="button"
                  className="btn-secondary"
                  onClick={() => setEditingVal(null)}
                >
                  Cancel
                </button>
                <button type="submit" className="btn-primary">
                  Save Valuation
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}
