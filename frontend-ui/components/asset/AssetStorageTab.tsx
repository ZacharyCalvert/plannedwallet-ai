'use client';

import React, { useEffect, useRef, useState } from 'react';
import type { Asset, AssetStore } from '../../lib/types';
import { createAssetStore, deleteAssetStore, updateAssetStore } from '../../lib/api';
import { DateInput, displayDateToIso, isoToDisplayDate } from '../DateInput';
import {
  formatCurrency,
  formatQuantity,
  formatUnitValue,
  getTodayDateString,
  parseAmount,
} from '../../lib/formatters';

interface AssetStorageTabProps {
  token: string;
  accountId: string;
  stores: AssetStore[];
  allAssets: Asset[];
  onRefresh: () => Promise<void>;
  onMessage: (msg: string) => void;
  onError: (msg: string) => void;
  onStoreCreated: (storeId: string) => void;
  onOpenRecords: (storeId: string) => void;
}

export function AssetStorageTab({
  token,
  accountId,
  stores,
  allAssets,
  onRefresh,
  onMessage,
  onError,
  onStoreCreated,
  onOpenRecords,
}: AssetStorageTabProps) {
  const [newStoreAssetId, setNewStoreAssetId] = useState(() => allAssets[0]?.id || '');
  const [newStoreLabel, setNewStoreLabel] = useState('');
  const [newStoreDesc, setNewStoreDesc] = useState('');
  const [newStoreInitQty, setNewStoreInitQty] = useState('');
  const [newStoreInitDate, setNewStoreInitDate] = useState(getTodayDateString());
  const [creatingStore, setCreatingStore] = useState(false);
  const [createStoreError, setCreateStoreError] = useState('');

  const [editingStore, setEditingStore] = useState<AssetStore | null>(null);
  const [editStoreLabel, setEditStoreLabel] = useState('');
  const [editStoreDesc, setEditStoreDesc] = useState('');
  const [editStoreAssetId, setEditStoreAssetId] = useState('');
  const [updatingStore, setUpdatingStore] = useState(false);
  const [editStoreError, setEditStoreError] = useState('');

  const [hideDescription, setHideDescription] = useState(false);
  const [hideActions, setHideActions] = useState(false);
  const holdingsContainerRef = useRef<HTMLDivElement>(null);
  const holdingsTableRef = useRef<HTMLTableElement>(null);
  const hideDescRef = useRef(false);
  const hideActionsRef = useRef(false);
  const descThresholdRef = useRef<number>(940);
  const actionsThresholdRef = useRef<number>(720);

  useEffect(() => {
    if (!newStoreAssetId && allAssets.length > 0) {
      setNewStoreAssetId(allAssets[0].id);
    }
  }, [allAssets, newStoreAssetId]);

  // Sync refs for dynamic overflow handling
  useEffect(() => {
    hideDescRef.current = hideDescription;
  }, [hideDescription]);

  useEffect(() => {
    hideActionsRef.current = hideActions;
  }, [hideActions]);

  // Dynamic auto-hiding of Description and Actions columns when storage table does not fit
  useEffect(() => {
    if (!Array.isArray(stores) || stores.length === 0) return;
    const container = holdingsContainerRef.current;
    const table = holdingsTableRef.current;
    if (!container || !table) return;

    descThresholdRef.current = 940;
    actionsThresholdRef.current = 720;

    const checkFit = () => {
      const containerWidth = container.clientWidth;
      if (containerWidth === 0) return;
      const tableWidth = table.scrollWidth;

      if (tableWidth > containerWidth + 2) {
        if (!hideDescRef.current) {
          descThresholdRef.current = Math.max(descThresholdRef.current, tableWidth);
          hideDescRef.current = true;
          setHideDescription(true);
          if (tableWidth - containerWidth > 150 && !hideActionsRef.current) {
            actionsThresholdRef.current = Math.max(actionsThresholdRef.current, containerWidth + 40);
            hideActionsRef.current = true;
            setHideActions(true);
          }
          return;
        }
        if (!hideActionsRef.current) {
          actionsThresholdRef.current = Math.max(actionsThresholdRef.current, tableWidth);
          hideActionsRef.current = true;
          setHideActions(true);
          return;
        }
      }

      if (containerWidth < actionsThresholdRef.current && !hideActionsRef.current) {
        hideActionsRef.current = true;
        setHideActions(true);
      } else if (containerWidth >= actionsThresholdRef.current + 20 && hideActionsRef.current) {
        hideActionsRef.current = false;
        setHideActions(false);
      }

      if (containerWidth < descThresholdRef.current && !hideDescRef.current) {
        hideDescRef.current = true;
        setHideDescription(true);
      } else if (
        containerWidth >= descThresholdRef.current + 20 &&
        hideDescRef.current &&
        containerWidth >= actionsThresholdRef.current + 20
      ) {
        hideDescRef.current = false;
        setHideDescription(false);
      }
    };

    checkFit();
    let resizeObserver: ResizeObserver | null = null;
    if (typeof ResizeObserver !== 'undefined') {
      resizeObserver = new ResizeObserver(checkFit);
      resizeObserver.observe(container);
    }
    window.addEventListener('resize', checkFit);
    return () => {
      if (resizeObserver) resizeObserver.disconnect();
      window.removeEventListener('resize', checkFit);
    };
  }, [stores]);

  const handleCreateStore = async (e: React.FormEvent) => {
    e.preventDefault();
    setCreateStoreError('');
    if (!newStoreAssetId) {
      setCreateStoreError('Please select an asset class.');
      return;
    }
    const label = newStoreLabel.trim();
    if (!label) {
      setCreateStoreError('Storage label is required (e.g., "red", "attic box").');
      return;
    }
    let qty: number | undefined;
    if (newStoreInitQty.trim()) {
      qty = parseAmount(newStoreInitQty);
      if (isNaN(qty) || qty <= 0) {
        setCreateStoreError('Initial quantity must be greater than zero.');
        return;
      }
    }
    const dateStr = newStoreInitDate ? displayDateToIso(newStoreInitDate) : undefined;
    setCreatingStore(true);
    try {
      const created = await createAssetStore(token, accountId, {
        asset_id: newStoreAssetId,
        label,
        description: newStoreDesc.trim(),
        quantity: qty,
        record_date: dateStr,
      });
      setNewStoreLabel('');
      setNewStoreDesc('');
      setNewStoreInitQty('');
      onMessage(`Asset storage "${label}" created successfully.`);
      onStoreCreated(created.id);
      await onRefresh();
    } catch (err: unknown) {
      setCreateStoreError(err instanceof Error ? err.message : 'Failed to create storage location.');
    } finally {
      setCreatingStore(false);
    }
  };

  const handleUpdateStore = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!editingStore) return;
    setEditStoreError('');
    const label = editStoreLabel.trim();
    if (!label) {
      setEditStoreError('Storage label is required.');
      return;
    }
    setUpdatingStore(true);
    try {
      await updateAssetStore(token, accountId, editingStore.id, {
        label,
        description: editStoreDesc.trim(),
        asset_id: editStoreAssetId || undefined,
      });
      setEditingStore(null);
      onMessage('Storage updated.');
      await onRefresh();
    } catch (err: unknown) {
      setEditStoreError(err instanceof Error ? err.message : 'Failed to update storage.');
    } finally {
      setUpdatingStore(false);
    }
  };

  const handleDeleteStore = async (s: AssetStore) => {
    if (!window.confirm(`Delete storage "${s.label}" and all its records?`)) return;
    try {
      await deleteAssetStore(token, accountId, s.id);
      onMessage(`Storage "${s.label}" removed.`);
      await onRefresh();
    } catch (err: unknown) {
      onError(err instanceof Error ? err.message : 'Failed to delete storage.');
    }
  };

  return (
    <div className="asset-tab-content">
      <div className="card new-holding-card">
        <h3>Add Asset Storage / Holding</h3>
        <p className="accounts-empty" style={{ textAlign: 'left', padding: '0.2rem 0' }}>
          Create a labeled storage location, hardware key, or vault in this account (e.g. &quot;Safe Deposit 1&quot;, &quot;Hardware Vault Red&quot;). The same storage label can be reused across different asset classes.
        </p>

        <form onSubmit={handleCreateStore} className="form-grid">
          <div className="form-row-2">
            <div className="form-group">
              <label htmlFor="new-store-asset">Asset Class *</label>
              <select
                id="new-store-asset"
                value={newStoreAssetId}
                onChange={(e) => setNewStoreAssetId(e.target.value)}
                required
              >
                {(allAssets || []).map((a) => (
                  <option key={a.id} value={a.id}>
                    {a.label} {a.description ? `(${a.description})` : ''}
                  </option>
                ))}
              </select>
            </div>
            <div className="form-group">
              <label htmlFor="new-store-label">Storage Label *</label>
              <input
                id="new-store-label"
                type="text"
                placeholder="e.g. red, blue, attic box, silver mattress"
                value={newStoreLabel}
                onChange={(e) => setNewStoreLabel(e.target.value)}
                required
              />
            </div>
          </div>

          <div className="form-row-2">
            <div className="form-group">
              <label htmlFor="new-store-desc">Description (Optional)</label>
              <input
                id="new-store-desc"
                type="text"
                placeholder="e.g. Cold storage private key in office safe"
                value={newStoreDesc}
                onChange={(e) => setNewStoreDesc(e.target.value)}
              />
            </div>
            <div className="form-row-2">
              <div className="form-group">
                <label htmlFor="new-store-init-qty">Initial Quantity (Optional)</label>
                <input
                  id="new-store-init-qty"
                  type="text"
                  placeholder="e.g. 0.2"
                  value={newStoreInitQty}
                  onChange={(e) => setNewStoreInitQty(e.target.value)}
                />
              </div>
              <div className="form-group">
                <label htmlFor="new-store-init-date">Initial Date</label>
                <DateInput
                  id="new-store-init-date"
                  value={newStoreInitDate}
                  onChange={setNewStoreInitDate}
                />
              </div>
            </div>
          </div>

          {createStoreError && <p className="text-danger font-sm">{createStoreError}</p>}

          <div className="form-actions" style={{ marginTop: '0.75rem' }}>
            <button type="submit" className="btn-primary" disabled={creatingStore}>
              {creatingStore ? 'Creating Storage...' : 'Create Storage Location'}
            </button>
          </div>
        </form>
      </div>

      <div className="card">
        <h3>Asset Storage Locations</h3>
        {(stores || []).length === 0 ? (
          <div className="empty-holdings-prompt">
            <p>No storage locations in this account yet.</p>
          </div>
        ) : (
          <div className="table-responsive holdings-table-container" ref={holdingsContainerRef}>
            <table
              className={`holdings-table current-holdings-table ${hideDescription ? 'hide-col-desc' : ''} ${hideActions ? 'hide-col-actions' : ''}`}
              ref={holdingsTableRef}
            >
              <thead>
                <tr>
                  <th>Storage Label</th>
                  <th>Asset Class</th>
                  <th className="col-description">Description</th>
                  <th className="text-right">Latest Quantity</th>
                  <th>Last Record Date</th>
                  <th className="text-right">Unit Value</th>
                  <th className="text-right">Total Worth</th>
                  <th className="text-center col-actions">Actions</th>
                </tr>
              </thead>
              <tbody>
                {(stores || []).map((s) => (
                  <tr key={s.id}>
                    <td>
                      <span
                        className="asset-tag"
                        style={{ backgroundColor: '#e0f2fe', color: '#0369a1', borderColor: '#bae6fd' }}
                      >
                        {s.label}
                      </span>
                    </td>
                    <td>
                      <span className="asset-tag">{s.asset_label}</span>
                    </td>
                    <td className="col-description" title={s.description || ''}>
                      {s.description || '—'}
                    </td>
                    <td className="text-right font-mono font-bold">
                      {formatQuantity(s.latest_quantity)}
                    </td>
                    <td>
                      {s.latest_record_date ? (
                        <span className="snapshot-date-badge font-mono">
                          {isoToDisplayDate(s.latest_record_date)}
                        </span>
                      ) : (
                        <span className="text-muted">No records</span>
                      )}
                    </td>
                    <td className="text-right font-mono">
                      {s.latest_value > 0 ? (
                        formatUnitValue(s.latest_value)
                      ) : (
                        <span className="text-muted">Unvalued</span>
                      )}
                    </td>
                    <td className="text-right font-mono font-bold text-success">
                      {formatCurrency(s.total_value)}
                    </td>
                    <td className="text-center col-actions">
                      <div className="table-actions-row">
                        <button
                          type="button"
                          className="btn-table-action"
                          title="Manage Quantity Records by Date"
                          onClick={() => onOpenRecords(s.id)}
                        >
                          Records
                        </button>
                        <button
                          type="button"
                          className="btn-table-action"
                          onClick={() => {
                            setEditingStore(s);
                            setEditStoreLabel(s.label);
                            setEditStoreDesc(s.description);
                            setEditStoreAssetId(s.asset_id);
                            setEditStoreError('');
                          }}
                        >
                          Edit
                        </button>
                        <button
                          type="button"
                          className="btn-table-action btn-table-action-danger"
                          onClick={() => handleDeleteStore(s)}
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

      {editingStore && (
        <div className="modal-backdrop">
          <div className="modal-content">
            <div className="modal-header">
              <h3>Edit Storage Location</h3>
              <button
                type="button"
                className="btn-close"
                onClick={() => setEditingStore(null)}
              >
                ×
              </button>
            </div>
            <form onSubmit={handleUpdateStore}>
              <div className="form-group mb-3">
                <label htmlFor="edit-store-label">Storage Label *</label>
                <input
                  id="edit-store-label"
                  type="text"
                  value={editStoreLabel}
                  onChange={(e) => setEditStoreLabel(e.target.value)}
                  required
                />
              </div>
              <div className="form-group mb-3">
                <label htmlFor="edit-store-asset">Asset Class</label>
                <select
                  id="edit-store-asset"
                  value={editStoreAssetId}
                  onChange={(e) => setEditStoreAssetId(e.target.value)}
                >
                  {allAssets.map((a) => (
                    <option key={a.id} value={a.id}>
                      {a.label} {a.description ? `(${a.description})` : ''}
                    </option>
                  ))}
                </select>
              </div>
              <div className="form-group mb-3">
                <label htmlFor="edit-store-desc">Description</label>
                <input
                  id="edit-store-desc"
                  type="text"
                  value={editStoreDesc}
                  onChange={(e) => setEditStoreDesc(e.target.value)}
                />
              </div>

              {editStoreError && <p className="text-danger font-sm mb-3">{editStoreError}</p>}

              <div className="modal-actions">
                <button
                  type="button"
                  className="btn-secondary"
                  onClick={() => setEditingStore(null)}
                >
                  Cancel
                </button>
                <button type="submit" className="btn-primary" disabled={updatingStore}>
                  {updatingStore ? 'Saving...' : 'Save Changes'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}
