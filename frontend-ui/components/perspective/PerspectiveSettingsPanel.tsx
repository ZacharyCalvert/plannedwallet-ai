'use client';

import type { Account, RecurringTransaction } from '../../lib/types';
import { formatCurrency } from '../../lib/formatters';

interface PerspectiveSettingsPanelProps {
  editName: string;
  editDesc: string;
  showCategories: boolean;
  trackRuinedDate: boolean;
  showEarmarks: boolean;
  hasEarmarkedBills: boolean;
  dailySpendStr: string;
  savingSettings: boolean;
  settingsMsg: string;
  allAccounts: Account[];
  linkedAccountIds: Set<string>;
  linkedAccountCount: number;
  allRecurringTransactions: RecurringTransaction[];
  linkedRecurringIds: Set<string>;
  linkedRecurringCount: number;
  onEditNameChange: (v: string) => void;
  onEditDescChange: (v: string) => void;
  onShowCategoriesChange: (v: boolean) => void;
  onTrackRuinedDateChange: (v: boolean) => void;
  onShowEarmarksChange: (v: boolean) => void;
  onDailySpendChange: (v: string) => void;
  onSaveSettings: (e: React.FormEvent) => void;
  onToggleAccountLink: (accId: string) => void;
  onToggleRecurringLink: (recId: string) => void;
}

export function PerspectiveSettingsPanel({
  editName,
  editDesc,
  showCategories,
  trackRuinedDate,
  showEarmarks,
  hasEarmarkedBills,
  dailySpendStr,
  savingSettings,
  settingsMsg,
  allAccounts,
  linkedAccountIds,
  linkedAccountCount,
  allRecurringTransactions,
  linkedRecurringIds,
  linkedRecurringCount,
  onEditNameChange,
  onEditDescChange,
  onShowCategoriesChange,
  onTrackRuinedDateChange,
  onShowEarmarksChange,
  onDailySpendChange,
  onSaveSettings,
  onToggleAccountLink,
  onToggleRecurringLink,
}: PerspectiveSettingsPanelProps) {
  return (
    <div className="categories-tab-section">
      <section className="new-record-section">
        <h3>Perspective Settings</h3>
        {settingsMsg && <div className="alert-success mb-3">{settingsMsg}</div>}
        <form onSubmit={onSaveSettings}>
          <div className="form-group">
            <label htmlFor="edit-persp-name">Perspective Name</label>
            <input
              id="edit-persp-name"
              type="text"
              value={editName}
              maxLength={100}
              onChange={(e) => onEditNameChange(e.target.value)}
              required
            />
          </div>
          <div className="form-group">
            <label htmlFor="edit-persp-desc">Description</label>
            <input
              id="edit-persp-desc"
              type="text"
              value={editDesc}
              maxLength={255}
              onChange={(e) => onEditDescChange(e.target.value)}
            />
          </div>
          <div className="perspective-settings-checks">
            <label className="perspective-checkbox-item">
              <input
                type="checkbox"
                checked={showCategories}
                onChange={(e) => onShowCategoriesChange(e.target.checked)}
              />
              <span>Show Categories Pie Chart</span>
            </label>
            <label className="perspective-checkbox-item">
              <input
                type="checkbox"
                checked={trackRuinedDate}
                onChange={(e) => onTrackRuinedDateChange(e.target.checked)}
              />
              <span>Track Projected $0 Runway Date</span>
            </label>
            {hasEarmarkedBills && (
              <label className="perspective-checkbox-item">
                <input
                  type="checkbox"
                  checked={showEarmarks}
                  onChange={(e) => onShowEarmarksChange(e.target.checked)}
                />
                <span>Show with Earmarks</span>
              </label>
            )}
          </div>
          {trackRuinedDate && (
            <div className="form-group mt-3">
              <label htmlFor="edit-persp-spend">Custom Daily Spend ($/day)</label>
              <input
                id="edit-persp-spend"
                type="text"
                value={dailySpendStr}
                onChange={(e) => onDailySpendChange(e.target.value)}
                placeholder="e.g. 75.00"
              />
            </div>
          )}
          <div className="form-actions mt-4">
            <button type="submit" className="btn-primary" disabled={savingSettings}>
              {savingSettings ? 'Saving...' : 'Save Settings'}
            </button>
          </div>
        </form>
      </section>

      <div className="categories-lists-grid">
        <section className="categories-group-card">
          <div className="section-title-row">
            <h3>Linked Accounts</h3>
            <span className="records-count-badge">{linkedAccountCount}</span>
          </div>
          <div className="perspective-checkbox-grid">
            {allAccounts
              .filter((a) => a.type !== 'loan')
              .map((acc) => {
              const typeSlug = (acc.type || '').toLowerCase().replace(/\s+/g, '-');
              return (
                <label
                  key={acc.id}
                  className={`perspective-checkbox-item account-card-${typeSlug}`}
                >
                  <input
                    type="checkbox"
                    checked={linkedAccountIds.has(acc.id)}
                    onChange={() => onToggleAccountLink(acc.id)}
                  />
                  <span className="perspective-checkbox-name">{acc.name}</span>
                  <span className={`badge-account-type badge-${typeSlug}`}>{acc.type}</span>
                </label>
              );
            })}
          </div>
        </section>

        <section className="categories-group-card">
          <div className="section-title-row">
            <h3>Linked Bills &amp; Income</h3>
            <span className="records-count-badge">{linkedRecurringCount}</span>
          </div>
          {allRecurringTransactions.length === 0 ? (
            <p className="text-muted text-sm">No recurring bills or income created yet.</p>
          ) : (
            <div className="perspective-checkbox-grid">
              {allRecurringTransactions.map((tx) => (
                <label key={tx.id} className="perspective-checkbox-item">
                  <input
                    type="checkbox"
                    checked={linkedRecurringIds.has(tx.id)}
                    onChange={() => onToggleRecurringLink(tx.id)}
                  />
                  <span>{tx.entity}</span>
                  <span className="text-muted text-sm">
                    ({tx.amount < 0 ? 'Bill' : 'Income'} {formatCurrency(Math.abs(tx.amount))} /{' '}
                    {tx.frequency})
                  </span>
                </label>
              ))}
            </div>
          )}
        </section>
      </div>
    </div>
  );
}
