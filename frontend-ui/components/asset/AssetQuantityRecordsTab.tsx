'use client';

import React, { useEffect, useMemo, useState } from 'react';
import type { AssetStore, AssetStoreRecord } from '../../lib/types';
import {
  createAssetStoreRecord,
  deleteAssetStoreRecord,
  fetchAssetStoreRecords,
  updateAssetStoreRecord,
} from '../../lib/api';
import { DateInput, displayDateToIso, isoToDisplayDate } from '../DateInput';
import { formatQuantity, getTodayDateString, parseAmount } from '../../lib/formatters';

interface AssetQuantityRecordsTabProps {
  token: string;
  accountId: string;
  stores: AssetStore[];
  selectedStoreId: string;
  onSelectStore: (storeId: string) => void;
  onGoToStorage: () => void;
  onRefresh: () => Promise<void>;
  onMessage: (msg: string) => void;
  onHasRecordChange: (hasRec: boolean) => void;
}

export function AssetQuantityRecordsTab({
  token,
  accountId,
  stores,
  selectedStoreId,
  onSelectStore,
  onGoToStorage,
  onRefresh,
  onMessage,
  onHasRecordChange,
}: AssetQuantityRecordsTabProps) {
  const [records, setRecords] = useState<AssetStoreRecord[]>([]);
  const [loadingRecords, setLoadingRecords] = useState(false);
  const [newQtyStr, setNewQtyStr] = useState('');
  const [newDateStr, setNewDateStr] = useState(getTodayDateString());
  const [adding, setAdding] = useState(false);
  const [addError, setAddError] = useState('');

  const [editingRecord, setEditingRecord] = useState<AssetStoreRecord | null>(null);
  const [editQtyStr, setEditQtyStr] = useState('');
  const [editDateStr, setEditDateStr] = useState(getTodayDateString());
  const [updating, setUpdating] = useState(false);
  const [editError, setEditError] = useState('');

  useEffect(() => {
    if (!selectedStoreId) {
      setRecords([]);
      return;
    }
    setLoadingRecords(true);
    setAddError('');
    fetchAssetStoreRecords(token, accountId, selectedStoreId)
      .then((recs) => {
        const safe = Array.isArray(recs) ? recs : [];
        setRecords(safe);
        if (safe.length > 0) onHasRecordChange(true);
      })
      .catch((err) => {
        setAddError(err instanceof Error ? err.message : 'Failed to load store records.');
      })
      .finally(() => setLoadingRecords(false));
  }, [token, accountId, selectedStoreId]);

  const currentStore = useMemo(
    () => (stores || []).find((s) => s.id === selectedStoreId) || null,
    [stores, selectedStoreId]
  );

  const reloadRecords = async () => {
    const updated = await fetchAssetStoreRecords(token, accountId, selectedStoreId);
    setRecords(updated);
    if (updated.length > 0) onHasRecordChange(true);
    await onRefresh();
  };

  const handleAddRecord = async (e: React.FormEvent) => {
    e.preventDefault();
    setAddError('');
    if (!selectedStoreId) {
      setAddError('Please select a storage location.');
      return;
    }
    const qty = parseAmount(newQtyStr);
    if (isNaN(qty) || qty <= 0) {
      setAddError('Quantity must be greater than zero.');
      return;
    }
    const dateStr = displayDateToIso(newDateStr);
    if (!dateStr) {
      setAddError('Please select a valid date.');
      return;
    }
    setAdding(true);
    try {
      await createAssetStoreRecord(token, accountId, selectedStoreId, {
        quantity: qty,
        record_date: dateStr,
      });
      setNewQtyStr('');
      onMessage(`Recorded quantity of ${formatQuantity(qty)} on ${isoToDisplayDate(dateStr)}.`);
      await reloadRecords();
    } catch (err: unknown) {
      setAddError(err instanceof Error ? err.message : 'Failed to record quantity.');
    } finally {
      setAdding(false);
    }
  };

  const handleUpdateRecord = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!editingRecord || !selectedStoreId) return;
    setEditError('');
    const qty = parseAmount(editQtyStr);
    if (isNaN(qty) || qty <= 0) {
      setEditError('Quantity must be greater than zero.');
      return;
    }
    const dateStr = displayDateToIso(editDateStr);
    setUpdating(true);
    try {
      await updateAssetStoreRecord(token, accountId, selectedStoreId, editingRecord.id, {
        quantity: qty,
        record_date: dateStr,
      });
      setEditingRecord(null);
      onMessage('Quantity record updated.');
      await reloadRecords();
    } catch (err: unknown) {
      setEditError(err instanceof Error ? err.message : 'Failed to update record.');
    } finally {
      setUpdating(false);
    }
  };

  const handleDeleteRecord = async (recId: string) => {
    if (!selectedStoreId || !window.confirm('Delete this quantity record?')) return;
    try {
      await deleteAssetStoreRecord(token, accountId, selectedStoreId, recId);
      onMessage('Quantity record deleted.');
      await reloadRecords();
    } catch (err: unknown) {
      setAddError(err instanceof Error ? err.message : 'Failed to delete record.');
    }
  };

  return (
    <div className="asset-tab-content">
      <div className="card">
        <div className="card-header-flex">
          <div>
            <h3>Storage Quantity Records by Date</h3>
            <p className="accounts-empty" style={{ textAlign: 'left', padding: '0.2rem 0' }}>
              Track quantities over time for each storage location (e.g. buying or selling amounts across dates).
            </p>
          </div>
          {(stores || []).length > 0 && (
            <div className="asset-picker-box">
              <label htmlFor="select-store-for-recs">
                <strong>Storage Location:</strong>
              </label>
              <select
                id="select-store-for-recs"
                value={selectedStoreId}
                onChange={(e) => onSelectStore(e.target.value)}
              >
                {(stores || []).map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.label} ({s.asset_label})
                  </option>
                ))}
              </select>
            </div>
          )}
        </div>

        {(stores || []).length === 0 ? (
          <div className="empty-holdings-prompt">
            <p>
              No storage locations available. Please create a storage location in the Asset Storage tab first.
            </p>
            <button
              type="button"
              className="btn-primary"
              onClick={onGoToStorage}
              style={{ marginTop: '1rem' }}
            >
              Go to Asset Storage
            </button>
          </div>
        ) : currentStore ? (
          <>
            <form onSubmit={handleAddRecord} className="history-valuation-form mb-4">
              <h4>
                Record Quantity for {currentStore.label} ({currentStore.asset_label})
              </h4>
              <div className="form-row-2">
                <div className="form-group">
                  <label htmlFor="new-rec-qty">Held Quantity *</label>
                  <input
                    id="new-rec-qty"
                    type="text"
                    placeholder="e.g. 0.35, 12.5"
                    value={newQtyStr}
                    onChange={(e) => setNewQtyStr(e.target.value)}
                    required
                  />
                </div>
                <div className="form-group">
                  <label htmlFor="new-rec-date">Record Date *</label>
                  <DateInput
                    id="new-rec-date"
                    value={newDateStr}
                    onChange={setNewDateStr}
                  />
                </div>
              </div>

              {addError && <p className="text-danger font-sm">{addError}</p>}

              <div className="form-actions" style={{ marginTop: '0.75rem' }}>
                <button type="submit" className="btn-primary" disabled={adding}>
                  {adding ? 'Recording...' : 'Save Quantity Record'}
                </button>
              </div>
            </form>

            {loadingRecords ? (
              <div className="loading-state">Loading quantity records...</div>
            ) : records.length === 0 ? (
              <p className="accounts-empty">No quantity records for this storage location yet.</p>
            ) : (
              <div className="table-responsive">
                <table className="holdings-table">
                  <thead>
                    <tr>
                      <th>Record Date</th>
                      <th className="text-right">Quantity</th>
                      <th>Timestamp</th>
                      <th className="text-center">Actions</th>
                    </tr>
                  </thead>
                  <tbody>
                    {records.map((r) => (
                      <tr key={r.id}>
                        <td>
                          <span className="snapshot-date-badge font-mono">
                            {isoToDisplayDate(r.record_date)}
                          </span>
                        </td>
                        <td className="text-right font-mono font-bold">
                          {formatQuantity(r.quantity)}
                        </td>
                        <td className="text-muted font-sm">
                          {new Date(r.created_at).toLocaleString()}
                        </td>
                        <td className="text-center">
                          <div className="table-actions-row">
                            <button
                              type="button"
                              className="btn-table-action"
                              onClick={() => {
                                setEditingRecord(r);
                                setEditQtyStr(r.quantity.toString());
                                setEditDateStr(r.record_date);
                                setEditError('');
                              }}
                            >
                              Edit
                            </button>
                            <button
                              type="button"
                              className="btn-table-action btn-table-action-danger"
                              onClick={() => handleDeleteRecord(r.id)}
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
          </>
        ) : null}
      </div>

      {editingRecord && (
        <div className="modal-backdrop">
          <div className="modal-content">
            <div className="modal-header">
              <h3>Edit Quantity Record</h3>
              <button
                type="button"
                className="btn-close"
                onClick={() => setEditingRecord(null)}
              >
                ×
              </button>
            </div>
            <form onSubmit={handleUpdateRecord}>
              <div className="form-group mb-3">
                <label htmlFor="edit-rec-qty">Held Quantity *</label>
                <input
                  id="edit-rec-qty"
                  type="text"
                  value={editQtyStr}
                  onChange={(e) => setEditQtyStr(e.target.value)}
                  required
                />
              </div>
              <div className="form-group mb-3">
                <label htmlFor="edit-rec-date">Record Date *</label>
                <DateInput
                  id="edit-rec-date"
                  value={editDateStr}
                  onChange={setEditDateStr}
                />
              </div>

              {editError && <p className="text-danger font-sm mb-3">{editError}</p>}

              <div className="modal-actions">
                <button
                  type="button"
                  className="btn-secondary"
                  onClick={() => setEditingRecord(null)}
                >
                  Cancel
                </button>
                <button type="submit" className="btn-primary" disabled={updating}>
                  {updating ? 'Saving...' : 'Save Record'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}
