'use client';

import { useEffect, useMemo, useRef, useState } from 'react';
import {
  fetchAccountRecords,
  fetchAccountSnapshots,
  fetchAssetAccountSummary,
  fetchBudgetView,
  fetchPerspectiveView,
} from '../lib/api';
import {
  accountRecordsKey,
  accountSnapshotsKey,
  assetBundleKey,
  assetSummaryKey,
  budgetViewKey,
  peekAssetBundle,
  perspectiveViewKey,
  sessionDataCache,
} from '../lib/dataCache';
import { Account, Budget, Perspective, PinnedBalanceRef } from '../lib/types';
import { formatCurrency } from '../lib/formatters';

interface PinnedBalancesBarProps {
  token: string;
  pinnedBalances: PinnedBalanceRef[];
  accounts: Account[];
  perspectives: Perspective[];
  budgets?: Budget[];
  refreshVersion: number;
  onSelectAccount: (accountId: string) => void;
  onSelectPerspective: (perspectiveId: string) => void;
  onSelectBudget?: (budgetId: string) => void;
  onUnpin?: (ref: PinnedBalanceRef) => void;
}

interface ResolvedPinnedBalance {
  ref: PinnedBalanceRef;
  name: string;
  typeLabel: string;
  balance: number | null;
}

async function resolveAccountExpectedBalance(token: string, acc: Account): Promise<number> {
  const t = (acc.type || '').toLowerCase();
  if (t === 'snapshot') {
    const snaps = await sessionDataCache
      .fetchSWR(accountSnapshotsKey(acc.id), () => fetchAccountSnapshots(token, acc.id))
      .catch(() => []);
    if (snaps.length === 0) return 0;
    const latest = [...snaps].sort((a, b) => {
      const d = b.snapshot_date.slice(0, 10).localeCompare(a.snapshot_date.slice(0, 10));
      return d !== 0 ? d : b.created_at.localeCompare(a.created_at);
    })[0];
    return latest.value;
  }
  if (t === 'asset' || t === 'assets') {
    const cachedBundle = peekAssetBundle(acc.id);
    if (cachedBundle) {
      if (cachedBundle.summary && typeof cachedBundle.summary.total_value === 'number') {
        return cachedBundle.summary.total_value;
      }
      return cachedBundle.stores.reduce((sum, s) => sum + (s.total_value || 0), 0);
    }
    const summary = await sessionDataCache
      .fetchSWR(assetSummaryKey(acc.id), () => fetchAssetAccountSummary(token, acc.id))
      .catch(() => null);
    return summary ? summary.total_value : 0;
  }
  const records = await sessionDataCache
    .fetchSWR(accountRecordsKey(acc.id), () => fetchAccountRecords(token, acc.id))
    .catch(() => []);
  return records.reduce((sum, r) => sum + r.value, 0);
}

export function PinnedBalancesBar({
  token,
  pinnedBalances,
  accounts,
  perspectives,
  budgets = [],
  refreshVersion,
  onSelectAccount,
  onSelectPerspective,
  onSelectBudget,
  onUnpin,
}: PinnedBalancesBarProps) {
  const [items, setItems] = useState<ResolvedPinnedBalance[]>([]);
  const [cacheVersion, setCacheVersion] = useState(0);
  const tokenRef = useRef(token);
  tokenRef.current = token;

  const watchedKeys = useMemo(() => {
    const keys = new Set<string>();
    for (const ref of pinnedBalances) {
      if (ref.kind === 'perspective') {
        keys.add(perspectiveViewKey(ref.id));
      } else if (ref.kind === 'budget') {
        keys.add(budgetViewKey(ref.id));
      } else {
        keys.add(accountRecordsKey(ref.id));
        keys.add(accountSnapshotsKey(ref.id));
        keys.add(assetBundleKey(ref.id));
        keys.add(assetSummaryKey(ref.id));
      }
    }
    return keys;
  }, [pinnedBalances]);

  const watchedKeysRef = useRef(watchedKeys);
  watchedKeysRef.current = watchedKeys;

  useEffect(() => {
    return sessionDataCache.subscribe((changedKey) => {
      if (watchedKeysRef.current.size === 0) return;
      if (changedKey !== undefined && !watchedKeysRef.current.has(changedKey)) {
        return;
      }
      setCacheVersion((v) => v + 1);
    });
  }, []);

  useEffect(() => {
    if (pinnedBalances.length === 0) {
      setItems([]);
      return;
    }
    const activeToken = tokenRef.current;
    let cancelled = false;
    Promise.all(
      pinnedBalances.map(async (ref): Promise<ResolvedPinnedBalance | null> => {
        if (ref.kind === 'account') {
          const acc = accounts.find((a) => a.id === ref.id);
          if (!acc) return null;
          const balance = await resolveAccountExpectedBalance(activeToken, acc);
          return { ref, name: acc.name, typeLabel: acc.type, balance };
        }
        if (ref.kind === 'budget') {
          const b = budgets.find((item) => item.id === ref.id);
          if (!b) return null;
          const view = await sessionDataCache
            .fetchSWR(budgetViewKey(b.id), () => fetchBudgetView(activeToken, b.id))
            .catch(() => null);
          return {
            ref,
            name: b.name,
            typeLabel: 'budget',
            balance: view ? view.total_variance : null,
          };
        }
        const p = perspectives.find((item) => item.id === ref.id);
        if (!p) return null;
        const view = await sessionDataCache
          .fetchSWR(perspectiveViewKey(p.id), () => fetchPerspectiveView(activeToken, p.id))
          .catch(() => null);
        return {
          ref,
          name: p.name,
          typeLabel: 'perspective',
          balance: view ? view.current_total_value : null,
        };
      })
    ).then((resolved) => {
      if (!cancelled) {
        setItems(resolved.filter((item): item is ResolvedPinnedBalance => item !== null));
      }
    });
    return () => {
      cancelled = true;
    };
  }, [pinnedBalances, accounts, perspectives, budgets, refreshVersion, cacheVersion]);

  if (items.length === 0) {
    return null;
  }

  return (
    <div className="pinned-balances-bar" aria-label="Pinned Expected Balances">
      {items.map((item) => {
        const key = `${item.ref.kind}:${item.ref.id}`;
        const bal = item.balance;
        const colorClass =
          bal === null ? 'text-muted' : bal < 0 ? 'text-danger' : bal > 0 ? 'text-success' : '';
        return (
          <div
            key={key}
            className="pinned-balance-chip"
            role="button"
            tabIndex={0}
            onClick={() =>
              item.ref.kind === 'account'
                ? onSelectAccount(item.ref.id)
                : item.ref.kind === 'budget'
                ? onSelectBudget?.(item.ref.id)
                : onSelectPerspective(item.ref.id)
            }
            onKeyDown={(e) => {
              if (e.key === 'Enter' || e.key === ' ') {
                e.preventDefault();
                if (item.ref.kind === 'account') {
                  onSelectAccount(item.ref.id);
                } else {
                  onSelectPerspective(item.ref.id);
                }
              }
            }}
          >
            <div className="pinned-balance-chip-meta">
              <span className="pinned-balance-name">{item.name}</span>
              <span className="pinned-balance-type">{item.typeLabel}</span>
            </div>
            <span className={`pinned-balance-value ${colorClass}`}>
              {bal === null ? '—' : formatCurrency(bal)}
            </span>
            {onUnpin && (
              <button
                type="button"
                className="pinned-balance-unpin"
                aria-label={`Unpin ${item.name}`}
                title={`Unpin ${item.name}`}
                onClick={(e) => {
                  e.stopPropagation();
                  onUnpin(item.ref);
                }}
              >
                ×
              </button>
            )}
          </div>
        );
      })}
    </div>
  );
}
