'use client';

import React, { useRef, useState } from 'react';
import type { Asset } from '../../lib/types';
import { createAsset, deleteAsset, updateAsset } from '../../lib/api';

interface AssetClassesTabProps {
  token: string;
  allAssets: Asset[];
  onRefresh: () => Promise<void>;
  onMessage: (msg: string) => void;
  onError: (msg: string) => void;
  onManageValues: (assetId: string) => void;
}

export function AssetClassesTab({
  token,
  allAssets,
  onRefresh,
  onMessage,
  onError,
  onManageValues,
}: AssetClassesTabProps) {
  const [newAssetLabel, setNewAssetLabel] = useState('');
  const [newAssetDesc, setNewAssetDesc] = useState('');
  const [creatingAsset, setCreatingAsset] = useState(false);
  const [createAssetError, setCreateAssetError] = useState('');

  const [editingAsset, setEditingAsset] = useState<Asset | null>(null);
  const [editAssetLabel, setEditAssetLabel] = useState('');
  const [editAssetDesc, setEditAssetDesc] = useState('');
  const [updatingAsset, setUpdatingAsset] = useState(false);
  const [editAssetError, setEditAssetError] = useState('');

  const editAssetInputRef = useRef<HTMLInputElement>(null);

  const handleCreateAsset = async (e: React.FormEvent) => {
    e.preventDefault();
    setCreateAssetError('');
    const label = newAssetLabel.trim();
    if (!label) {
      setCreateAssetError('Asset label / symbol is required.');
      return;
    }
    setCreatingAsset(true);
    try {
      await createAsset(token, { label, description: newAssetDesc.trim() });
      setNewAssetLabel('');
      setNewAssetDesc('');
      onMessage(`Asset class "${label}" created successfully.`);
      await onRefresh();
    } catch (err: unknown) {
      setCreateAssetError(err instanceof Error ? err.message : 'Failed to create asset class.');
    } finally {
      setCreatingAsset(false);
    }
  };

  const handleUpdateAsset = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!editingAsset) return;
    setEditAssetError('');
    const label = editAssetLabel.trim();
    if (!label) {
      setEditAssetError('Asset label is required.');
      return;
    }
    setUpdatingAsset(true);
    try {
      await updateAsset(token, editingAsset.id, { label, description: editAssetDesc.trim() });
      setEditingAsset(null);
      onMessage(`Asset class updated to "${label}".`);
      await onRefresh();
    } catch (err: unknown) {
      setEditAssetError(err instanceof Error ? err.message : 'Failed to update asset class.');
    } finally {
      setUpdatingAsset(false);
    }
  };

  const handleDeleteAsset = async (asset: Asset) => {
    if (!window.confirm(`Are you sure you want to delete asset "${asset.label}"?`)) return;
    try {
      await deleteAsset(token, asset.id);
      onMessage(`Asset class "${asset.label}" removed.`);
      await onRefresh();
    } catch (err: unknown) {
      onError(err instanceof Error ? err.message : 'Failed to delete asset class.');
    }
  };

  return (
    <div className="asset-tab-content">
      <div className="card">
        <div className="card-header-flex">
          <div>
            <h3>Asset Classes Catalog</h3>
            <p className="accounts-empty" style={{ textAlign: 'left', padding: '0.2rem 0' }}>
              Define and manage the asset classes / definitions (e.g. Silver, Gold, Precious Metals, Digital Tokens) tracked across your portfolios.
            </p>
          </div>
        </div>

        <form onSubmit={handleCreateAsset} className="form-grid mb-4">
          <div className="form-row-2">
            <div className="form-group">
              <label htmlFor="new-asset-label">Symbol / Class Label *</label>
              <input
                id="new-asset-label"
                type="text"
                placeholder="e.g. SLV-oz, Gold-oz, Token-Alpha"
                value={newAssetLabel}
                onChange={(e) => setNewAssetLabel(e.target.value)}
                required
              />
            </div>
            <div className="form-group">
              <label htmlFor="new-asset-desc">Description</label>
              <input
                id="new-asset-desc"
                type="text"
                placeholder="e.g. Decentralized digital currency"
                value={newAssetDesc}
                onChange={(e) => setNewAssetDesc(e.target.value)}
              />
            </div>
          </div>

          {createAssetError && <p className="text-danger font-sm">{createAssetError}</p>}

          <div className="form-actions" style={{ marginTop: '0.75rem' }}>
            <button type="submit" className="btn-primary" disabled={creatingAsset}>
              {creatingAsset ? 'Defining Class...' : 'Define Asset Class'}
            </button>
          </div>
        </form>

        {(allAssets || []).length === 0 ? (
          <p className="accounts-empty">No asset classes in catalog yet.</p>
        ) : (
          <div className="table-responsive">
            <table className="holdings-table">
              <thead>
                <tr>
                  <th>Class / Symbol</th>
                  <th>Description</th>
                  <th>Type</th>
                  <th className="text-center">Actions</th>
                </tr>
              </thead>
              <tbody>
                {(allAssets || []).map((asset) => (
                  <tr key={asset.id}>
                    <td>
                      <span className="asset-tag">{asset.label}</span>
                    </td>
                    <td>{asset.description || '—'}</td>
                    <td>
                      {asset.user_id ? (
                        <span className="badge-user-asset">Custom</span>
                      ) : (
                        <span className="badge-system-asset">System</span>
                      )}
                    </td>
                    <td className="text-center">
                      <div className="table-actions-row">
                        <button
                          type="button"
                          className="btn-table-action"
                          onClick={() => {
                            setEditingAsset(asset);
                            setEditAssetLabel(asset.label);
                            setEditAssetDesc(asset.description);
                            setEditAssetError('');
                          }}
                        >
                          Rename / Edit
                        </button>
                        <button
                          type="button"
                          className="btn-table-action"
                          onClick={() => onManageValues(asset.id)}
                        >
                          Manage Values
                        </button>
                        {asset.user_id && (
                          <button
                            type="button"
                            className="btn-table-action btn-table-action-danger"
                            onClick={() => handleDeleteAsset(asset)}
                          >
                            Delete
                          </button>
                        )}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {editingAsset && (
        <div className="modal-backdrop">
          <div className="modal-content">
            <div className="modal-header">
              <h3>Rename / Edit Asset Class</h3>
              <button
                type="button"
                className="btn-close"
                onClick={() => setEditingAsset(null)}
              >
                ×
              </button>
            </div>
            <form onSubmit={handleUpdateAsset}>
              <div className="form-group mb-3">
                <label htmlFor="edit-asset-label">Class Symbol / Label *</label>
                <input
                  id="edit-asset-label"
                  ref={editAssetInputRef}
                  type="text"
                  value={editAssetLabel}
                  onChange={(e) => setEditAssetLabel(e.target.value)}
                  required
                />
              </div>
              <div className="form-group mb-3">
                <label htmlFor="edit-asset-desc">Description</label>
                <input
                  id="edit-asset-desc"
                  type="text"
                  value={editAssetDesc}
                  onChange={(e) => setEditAssetDesc(e.target.value)}
                />
              </div>

              {editAssetError && <p className="text-danger font-sm mb-3">{editAssetError}</p>}

              <div className="modal-actions">
                <button
                  type="button"
                  className="btn-secondary"
                  onClick={() => setEditingAsset(null)}
                >
                  Cancel
                </button>
                <button type="submit" className="btn-primary" disabled={updatingAsset}>
                  {updatingAsset ? 'Saving...' : 'Save Changes'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}
