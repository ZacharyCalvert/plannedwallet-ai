'use client';

import React, { useState, useEffect, useMemo, useRef } from 'react';
import {
  Account,
  AccountSnapshotFlow,
  Asset,
  AssetAccountSummary,
  AssetAccountTrendPoint,
  AssetStore,
} from '../lib/types';
import {
  AssetAccountCacheBundle,
  accountFlowsKey,
  assetBundleKey,
  assetsCatalogKey,
  invalidateAccountData,
  invalidateAllAssetAccounts,
  invalidateAllPerspectives,
  peekAccountFlows,
  peekAssetBundle,
  peekAssetsCatalog,
  sessionDataCache,
} from '../lib/dataCache';
import { AssetTrendGraph } from './AssetTrendGraph';
import { SnapshotCashFlowsTab } from './SnapshotCashFlowsTab';
import { formatCurrency } from '../lib/formatters';
import {
  fetchAssetStores,
  fetchAssetAccountSummary,
  fetchAssetAccountTrend,
  fetchAccountSnapshotFlows,
  fetchAssets,
  fetchAssetValues,
} from '../lib/api';
import { DeleteAccountModal } from './DeleteAccountModal';
import { AccountHeaderInfo } from './AccountHeaderInfo';
import { isJwtSubscriber } from '../lib/tokenRefresh';
import { computeWorthFlowSummary } from '../lib/snapshotFlows';
import { AssetClassesTab } from './asset/AssetClassesTab';
import { AssetValuesTab } from './asset/AssetValuesTab';
import { AssetStorageTab } from './asset/AssetStorageTab';
import { AssetQuantityRecordsTab } from './asset/AssetQuantityRecordsTab';

interface AssetAccountDetailProps {
  account: Account;
  token: string;
  urlTab?: string;
  onTabChange?: (tab: string, replace?: boolean) => void;
  onAccountUpdated?: (updated: Account) => void;
  onAccountDeleted?: (deletedId: string) => void;
  showPinToggle?: boolean;
  isPinned?: boolean;
  onTogglePin?: () => void;
}

type AssetTab = 'classes' | 'values' | 'storage' | 'records' | 'flows' | 'trend';

const VALID_ASSET_TABS: readonly AssetTab[] = [
  'classes',
  'values',
  'storage',
  'records',
  'flows',
  'trend',
];

function isValidAssetTab(tab?: string): tab is AssetTab {
  return Boolean(tab && (VALID_ASSET_TABS as readonly string[]).includes(tab));
}

export function AssetAccountDetail({
  account,
  token,
  urlTab,
  onTabChange,
  onAccountUpdated,
  onAccountDeleted,
  showPinToggle = false,
  isPinned = false,
  onTogglePin,
}: AssetAccountDetailProps) {
  const isSubscriber = isJwtSubscriber(token);
  const initialBundle = peekAssetBundle(account.id);
  const initialCatalog = peekAssetsCatalog();
  const initialFlows = isSubscriber ? peekAccountFlows(account.id) : undefined;
  const [stores, setStores] = useState<AssetStore[]>(() => initialBundle?.stores ?? []);
  const [summary, setSummary] = useState<AssetAccountSummary | null>(() => initialBundle?.summary ?? null);
  const [trendPoints, setTrendPoints] = useState<AssetAccountTrendPoint[]>(() => initialBundle?.trendPoints ?? []);
  const [flows, setFlows] = useState<AccountSnapshotFlow[]>(() => initialFlows ?? []);
  const [allAssets, setAllAssets] = useState<Asset[]>(() => initialCatalog ?? []);
  const [loading, setLoading] = useState(() => !initialBundle);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');
  const [deleteModalOpen, setDeleteModalOpen] = useState(false);

  const [activeTab, setActiveTab] = useState<AssetTab>(() =>
    isValidAssetTab(urlTab) ? urlTab : 'classes'
  );
  const [initialTabSet, setInitialTabSet] = useState(() => isValidAssetTab(urlTab));
  const [hasAnyAssetValue, setHasAnyAssetValue] = useState(() => initialBundle?.hasAnyAssetValue ?? false);
  const [hasAnyQuantityRecord, setHasAnyQuantityRecord] = useState(false);
  const [selectedAssetForValues, setSelectedAssetForValues] = useState(() => initialCatalog?.[0]?.id ?? '');
  const [selectedStoreIdForRecords, setSelectedStoreIdForRecords] = useState(() => initialBundle?.stores?.[0]?.id ?? '');
  const mountedRef = useRef(true);
  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
    };
  }, []);

  const updateFlows = (updater: (prev: AccountSnapshotFlow[]) => AccountSnapshotFlow[]) => {
    setFlows((prev) => {
      const next = updater(prev);
      sessionDataCache.set(accountFlowsKey(account.id), next);
      return next;
    });
  };

  const selectTab = (nextTab: AssetTab, replace = false) => {
    setActiveTab(nextTab);
    onTabChange?.(nextTab, replace);
  };

  useEffect(() => {
    if (isValidAssetTab(urlTab)) {
      setActiveTab(urlTab);
      setInitialTabSet(true);
    }
  }, [urlTab]);

  const applyLoadedState = (
    bundle: AssetAccountCacheBundle,
    safeCatalog: Asset[],
    safeFlows: AccountSnapshotFlow[]
  ) => {
    if (!mountedRef.current) return;
    setStores(bundle.stores);
    setSummary(bundle.summary);
    setTrendPoints(bundle.trendPoints);
    setHasAnyAssetValue(bundle.hasAnyAssetValue);
    setAllAssets(safeCatalog);
    setFlows(safeFlows);

    if (bundle.stores.length > 0 && !selectedStoreIdForRecords) {
      setSelectedStoreIdForRecords(bundle.stores[0].id);
    }
    if (safeCatalog.length > 0 && !selectedAssetForValues) {
      setSelectedAssetForValues(safeCatalog[0].id);
    }
    if (!initialTabSet) {
      const defaultTab: AssetTab =
        bundle.stores.length > 0 || safeCatalog.length > 0 ? 'storage' : 'classes';
      selectTab(defaultTab, true);
      setInitialTabSet(true);
    }
  };

  const fetchFreshAssetBundle = async (safeCatalog: Asset[]): Promise<AssetAccountCacheBundle> => {
    const [storesData, sumData, trendData] = await Promise.all([
      fetchAssetStores(token, account.id).catch(() => []),
      fetchAssetAccountSummary(token, account.id).catch(() => null),
      fetchAssetAccountTrend(token, account.id).catch(() => []),
    ]);
    const safeStores = Array.isArray(storesData) ? storesData : [];
    const safeTrend = Array.isArray(trendData) ? trendData : [];
    let anyValFound = safeStores.some(
      (s) => Boolean(s.latest_value_date) || (typeof s.latest_value === 'number' && s.latest_value > 0)
    );
    if (!anyValFound && safeCatalog.length > 0) {
      const valChecks = await Promise.all(
        safeCatalog.map((a) => fetchAssetValues(token, a.id).catch(() => []))
      );
      anyValFound = valChecks.some((history) => Array.isArray(history) && history.length > 0);
    }
    return { stores: safeStores, summary: sumData, trendPoints: safeTrend, hasAnyAssetValue: anyValFound };
  };

  const loadData = async (silent = false, force = false) => {
    const hasCached = Boolean(peekAssetBundle(account.id));
    if (force && !silent) {
      setRefreshing(true);
    } else if (!silent && !hasCached) {
      setLoading(true);
    }
    setError('');
    try {
      const safeCatalog = await sessionDataCache.fetchSWR(
        assetsCatalogKey(),
        () => fetchAssets(token).then((d) => (Array.isArray(d) ? d : [])),
        {
          force,
          onUpdate: (fresh) => {
            if (mountedRef.current) setAllAssets(fresh);
          },
        }
      );
      const [bundle, safeFlows] = await Promise.all([
        sessionDataCache.fetchSWR(
          assetBundleKey(account.id),
          () => fetchFreshAssetBundle(safeCatalog),
          {
            force,
            onUpdate: (fresh) => {
              if (!mountedRef.current) return;
              setStores(fresh.stores);
              setSummary(fresh.summary);
              setTrendPoints(fresh.trendPoints);
              setHasAnyAssetValue(fresh.hasAnyAssetValue);
            },
          }
        ),
        isSubscriber
          ? sessionDataCache.fetchSWR(
              accountFlowsKey(account.id),
              () => fetchAccountSnapshotFlows(token, account.id).then((d) => (Array.isArray(d) ? d : [])),
              {
                force,
                onUpdate: (fresh) => {
                  if (mountedRef.current) setFlows(fresh);
                },
              }
            )
          : Promise.resolve<AccountSnapshotFlow[]>([]),
      ]);
      applyLoadedState(bundle, safeCatalog, safeFlows);
      if (force) {
        invalidateAllPerspectives();
      }
    } catch (err: unknown) {
      if (mountedRef.current) {
        setError(err instanceof Error ? err.message : 'Failed to load asset account details.');
      }
    } finally {
      if (mountedRef.current) {
        setLoading(false);
        setRefreshing(false);
      }
    }
  };

  useEffect(() => {
    const allFresh =
      sessionDataCache.isFresh(assetsCatalogKey()) &&
      sessionDataCache.isFresh(assetBundleKey(account.id)) &&
      (!isSubscriber || sessionDataCache.isFresh(accountFlowsKey(account.id)));
    if (!allFresh) {
      void loadData(false, false);
    } else if (!initialTabSet) {
      const defaultTab: AssetTab =
        stores.length > 0 || allAssets.length > 0 ? 'storage' : 'classes';
      setActiveTab(defaultTab);
      setInitialTabSet(true);
    }
  }, [account.id, isSubscriber]);

  const totalCalculatedWorth = useMemo(() => {
    if (summary && typeof summary.total_value === 'number') {
      return summary.total_value;
    }
    return (stores || []).reduce((sum, s) => sum + (s.total_value || 0), 0);
  }, [summary, stores]);

  const flowSummary = useMemo(
    () => computeWorthFlowSummary(totalCalculatedWorth, null, flows),
    [totalCalculatedWorth, flows]
  );
  const showFlowMetrics = isSubscriber && flows.length > 0;

  // Tab Visibility Rules:
  // 1. If no Asset Classes: hide Values, Storage, Quantity Records, and Trend. Only Classes is shown.
  // 2. Once Asset Classes are defined: Show Asset Values and Asset Storage.
  // 3. Once an Asset Storage record is defined (non-empty): Show Quantity Records.
  // 4. Once at least one Asset Value and one Quantity Record are defined: Show Account Value Trend.
  const hasAssetClasses = allAssets.length > 0;
  const hasAssetStorage = stores.length > 0;
  const hasQuantityRecord =
    hasAnyQuantityRecord ||
    stores.some(
      (s) => Boolean(s.latest_record_date) || (typeof s.latest_quantity === 'number' && s.latest_quantity > 0)
    );
  const hasAssetValue =
    hasAnyAssetValue ||
    stores.some(
      (s) => Boolean(s.latest_value_date) || (typeof s.latest_value === 'number' && s.latest_value > 0)
    );

  const showValuesTab = hasAssetClasses;
  const showStorageTab = hasAssetClasses;
  const showRecordsTab = hasAssetClasses && hasAssetStorage;
  const showTrendTab = hasAssetClasses && hasAssetStorage && hasAssetValue && hasQuantityRecord;

  // Keep activeTab on an eligible visible tab
  useEffect(() => {
    if (loading) return;
    if (!showValuesTab && activeTab === 'values') {
      selectTab('classes', true);
    } else if (!showStorageTab && activeTab === 'storage') {
      selectTab('classes', true);
    } else if (!showRecordsTab && activeTab === 'records') {
      selectTab(showStorageTab ? 'storage' : 'classes', true);
    } else if (!isSubscriber && activeTab === 'flows') {
      selectTab(showStorageTab ? 'storage' : 'classes', true);
    } else if (!showTrendTab && activeTab === 'trend') {
      selectTab(showRecordsTab ? 'records' : showStorageTab ? 'storage' : 'classes', true);
    }
  }, [loading, isSubscriber, showValuesTab, showStorageTab, showRecordsTab, showTrendTab, activeTab]);

  const switchTab = (next: AssetTab) => {
    selectTab(next);
    setMessage('');
    setError('');
  };

  return (
    <div className="asset-account-detail">
      <div className="account-detail-header mb-4">
        <AccountHeaderInfo
          account={account}
          token={token}
          badgeClassName="badge-asset"
          onAccountUpdated={onAccountUpdated}
          onDeleteClick={() => setDeleteModalOpen(true)}
          onRefreshClick={() => void loadData(false, true)}
          refreshing={refreshing}
          showPinToggle={showPinToggle}
          isPinned={isPinned}
          onTogglePin={onTogglePin}
        />
      </div>

      <div className="asset-summary-grid">
        <div className="asset-summary-card">
          <span className="summary-label">Total Account Value</span>
          <span className="summary-value-large text-success">
            {formatCurrency(totalCalculatedWorth)}
          </span>
          <span className="summary-subtext">Cumulative worth across all storage locations</span>
        </div>

        {showFlowMetrics ? (
          <>
            <div className="asset-summary-card">
              <span className="summary-label">Net Contributed</span>
              <span
                className={`summary-value-medium ${
                  flowSummary.netInvested >= 0 ? 'balance-positive' : 'balance-negative'
                }`}
              >
                {formatCurrency(flowSummary.netInvested)}
              </span>
              <span className="summary-subtext">
                +{formatCurrency(flowSummary.totalIn)} in / −{formatCurrency(flowSummary.totalOut)} out
              </span>
            </div>

            <div className="asset-summary-card">
              <span className="summary-label">Net Gain / Loss</span>
              <span
                className={`summary-value-medium ${
                  flowSummary.netGain === null
                    ? ''
                    : flowSummary.netGain >= 0
                    ? 'balance-positive'
                    : 'balance-negative'
                }`}
              >
                {flowSummary.netGain === null
                  ? '—'
                  : `${flowSummary.netGain >= 0 ? '+' : ''}${formatCurrency(flowSummary.netGain)}`}
              </span>
              <span className="summary-subtext">
                {flowSummary.returnPct === null
                  ? 'No money-in basis'
                  : flowSummary.totalOut > 0 && flowSummary.totalAccountValue !== null
                  ? `${flowSummary.returnPct >= 0 ? '+' : ''}${flowSummary.returnPct.toFixed(1)}% (${formatCurrency(flowSummary.totalAccountValue)} total / ${formatCurrency(flowSummary.totalIn)} in)`
                  : `${flowSummary.returnPct >= 0 ? '+' : ''}${flowSummary.returnPct.toFixed(1)}% on ${formatCurrency(flowSummary.totalIn)} in`}
              </span>
            </div>
          </>
        ) : (
          <>
            <div className="asset-summary-card">
              <span className="summary-label">Storage Locations</span>
              <span className="summary-value-medium">{stores.length}</span>
              <span className="summary-subtext">Active holding locations / keys</span>
            </div>

            <div className="asset-summary-card">
              <span className="summary-label">Catalog Classes</span>
              <span className="summary-value-medium">{allAssets.length}</span>
              <span className="summary-subtext">Configured asset classes</span>
            </div>
          </>
        )}
      </div>

      <div className="snapshot-tabs-container">
        <div className="snapshot-tabs-bar asset-tabs-bar">
          <button
            type="button"
            className={`snapshot-tab-button ${activeTab === 'classes' ? 'active' : ''}`}
            onClick={() => switchTab('classes')}
          >
            Asset Classes
          </button>
          {showValuesTab && (
            <button
              type="button"
              className={`snapshot-tab-button ${activeTab === 'values' ? 'active' : ''}`}
              onClick={() => switchTab('values')}
            >
              Asset Values
            </button>
          )}
          {showStorageTab && (
            <button
              type="button"
              className={`snapshot-tab-button ${activeTab === 'storage' ? 'active' : ''}`}
              onClick={() => switchTab('storage')}
            >
              Asset Storage ({stores.length})
            </button>
          )}
          {showRecordsTab && (
            <button
              type="button"
              className={`snapshot-tab-button ${activeTab === 'records' ? 'active' : ''}`}
              onClick={() => switchTab('records')}
            >
              Quantity Records
            </button>
          )}
          {isSubscriber && (
            <button
              type="button"
              className={`snapshot-tab-button ${activeTab === 'flows' ? 'active' : ''}`}
              onClick={() => switchTab('flows')}
            >
              Cash Flows
              <span className="tab-count-pill">{flows.length}</span>
            </button>
          )}
          {showTrendTab && (
            <button
              type="button"
              className={`snapshot-tab-button ${activeTab === 'trend' ? 'active' : ''}`}
              onClick={() => switchTab('trend')}
            >
              Account Value Trend
            </button>
          )}
        </div>
      </div>

      {error && <div className="alert-box alert-box-error">{error}</div>}
      {message && <div className="alert-box alert-box-success">{message}</div>}

      {loading ? (
        <div className="loading-state">Loading portfolio data...</div>
      ) : (
        <>
          {activeTab === 'classes' && (
            <AssetClassesTab
              token={token}
              allAssets={allAssets}
              onRefresh={() => {
                invalidateAllAssetAccounts();
                return loadData(true, true);
              }}
              onMessage={setMessage}
              onError={setError}
              onManageValues={(assetId) => {
                setSelectedAssetForValues(assetId);
                selectTab('values');
              }}
            />
          )}

          {showValuesTab && activeTab === 'values' && (
            <AssetValuesTab
              token={token}
              allAssets={allAssets}
              selectedAssetId={selectedAssetForValues}
              onSelectAsset={setSelectedAssetForValues}
              onRefresh={() => {
                invalidateAllAssetAccounts();
                return loadData(true, true);
              }}
              onMessage={setMessage}
              onHasValuationChange={setHasAnyAssetValue}
            />
          )}

          {showStorageTab && activeTab === 'storage' && (
            <AssetStorageTab
              token={token}
              accountId={account.id}
              stores={stores}
              allAssets={allAssets}
              onRefresh={() => {
                invalidateAccountData(account.id);
                return loadData(true, true);
              }}
              onMessage={setMessage}
              onError={setError}
              onStoreCreated={setSelectedStoreIdForRecords}
              onOpenRecords={(storeId) => {
                setSelectedStoreIdForRecords(storeId);
                selectTab('records');
              }}
            />
          )}

          {showRecordsTab && activeTab === 'records' && (
            <AssetQuantityRecordsTab
              token={token}
              accountId={account.id}
              stores={stores}
              selectedStoreId={selectedStoreIdForRecords}
              onSelectStore={setSelectedStoreIdForRecords}
              onGoToStorage={() => selectTab('storage')}
              onRefresh={() => {
                invalidateAccountData(account.id);
                return loadData(true, true);
              }}
              onMessage={setMessage}
              onHasRecordChange={setHasAnyQuantityRecord}
            />
          )}

          {isSubscriber && activeTab === 'flows' && (
            <div className="asset-tab-content">
              <div className="card">
                <SnapshotCashFlowsTab
                  accountId={account.id}
                  token={token}
                  flows={flows}
                  loading={loading}
                  onFlowsChange={updateFlows}
                  onError={setError}
                />
              </div>
            </div>
          )}

          {showTrendTab && activeTab === 'trend' && (
            <div className="asset-tab-content">
              <div className="card">
                <AssetTrendGraph points={trendPoints} flows={isSubscriber ? flows : []} />
              </div>
            </div>
          )}
        </>
      )}

      <DeleteAccountModal
        isOpen={deleteModalOpen}
        onClose={() => setDeleteModalOpen(false)}
        token={token}
        account={account}
        onSuccess={(deletedId) => {
          setDeleteModalOpen(false);
          onAccountDeleted?.(deletedId);
        }}
      />
    </div>
  );
}
