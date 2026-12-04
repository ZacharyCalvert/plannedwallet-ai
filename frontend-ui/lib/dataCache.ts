import type {
  AccountRecord,
  AccountSnapshot,
  AccountSnapshotFlow,
  Asset,
  AssetAccountSummary,
  AssetAccountTrendPoint,
  AssetStore,
  AssetValue,
  LoanRecord,
  PerspectiveView,
} from './types';

export const DEFAULT_CACHE_TTL_MS = 3 * 60 * 1000; // 3 minutes

export interface CacheEntry<T> {
  data: T;
  updatedAt: number;
}

export interface FetchSWROptions<T> {
  force?: boolean;
  ttlMs?: number;
  onUpdate?: (data: T) => void;
  onError?: (err: unknown) => void;
}

export interface AssetAccountCacheBundle {
  stores: AssetStore[];
  summary: AssetAccountSummary | null;
  trendPoints: AssetAccountTrendPoint[];
  hasAnyAssetValue: boolean;
}

type CacheListener = (changedKey?: string) => void;

/**
 * Lightweight, session-scoped in-memory SWR cache with request deduplication
 * and epoch-guarded invalidation (never persisted to browser storage).
 */
export class SessionDataCache {
  private entries = new Map<string, CacheEntry<unknown>>();
  private inFlight = new Map<string, Promise<unknown>>();
  private keyEpochs = new Map<string, number>();
  private listeners = new Set<CacheListener>();
  private clearEpoch = 0;
  private readonly defaultTtlMs: number;
  private readonly now: () => number;

  constructor(options?: { defaultTtlMs?: number; now?: () => number }) {
    this.defaultTtlMs = options?.defaultTtlMs ?? DEFAULT_CACHE_TTL_MS;
    this.now = options?.now ?? (() => Date.now());
  }

  private bumpKeyEpoch(key: string): void {
    this.keyEpochs.set(key, (this.keyEpochs.get(key) ?? 0) + 1);
  }

  private getKeyEpoch(key: string): number {
    return this.keyEpochs.get(key) ?? 0;
  }

  private notify(changedKey?: string): void {
    for (const listener of this.listeners) {
      listener(changedKey);
    }
  }

  subscribe(listener: CacheListener): () => void {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  }

  peek<T>(key: string): CacheEntry<T> | undefined {
    return this.entries.get(key) as CacheEntry<T> | undefined;
  }

  isFresh(key: string, ttlMs = this.defaultTtlMs): boolean {
    const entry = this.entries.get(key);
    if (!entry) return false;
    return this.now() - entry.updatedAt < ttlMs;
  }

  set<T>(key: string, data: T): void {
    this.bumpKeyEpoch(key);
    this.entries.set(key, { data, updatedAt: this.now() });
    this.notify(key);
  }

  update<T>(key: string, updater: (prev: T) => T): T | undefined {
    const existing = this.peek<T>(key);
    if (!existing) return undefined;
    const next = updater(existing.data);
    this.set(key, next);
    return next;
  }

  invalidate(key: string): void {
    this.bumpKeyEpoch(key);
    this.inFlight.delete(key);
    const deleted = this.entries.delete(key);
    if (deleted) {
      this.notify(key);
    }
  }

  invalidatePrefix(prefix: string): void {
    let changed = false;
    for (const key of Array.from(this.entries.keys())) {
      if (key.startsWith(prefix)) {
        this.bumpKeyEpoch(key);
        this.entries.delete(key);
        changed = true;
      }
    }
    for (const key of Array.from(this.inFlight.keys())) {
      if (key.startsWith(prefix)) {
        this.bumpKeyEpoch(key);
        this.inFlight.delete(key);
      }
    }
    if (changed) {
      this.notify();
    }
  }

  clear(): void {
    this.clearEpoch += 1;
    this.entries.clear();
    this.inFlight.clear();
    this.keyEpochs.clear();
    this.notify();
  }

  private runNetworkFetch<T>(key: string, fetcher: () => Promise<T>, force: boolean): Promise<T> {
    if (!force) {
      const existingPromise = this.inFlight.get(key) as Promise<T> | undefined;
      if (existingPromise) {
        return existingPromise;
      }
    }

    const startClearEpoch = this.clearEpoch;
    const startKeyEpoch = this.getKeyEpoch(key);

    const promise = fetcher()
      .then((data) => {
        if (this.clearEpoch === startClearEpoch && this.getKeyEpoch(key) === startKeyEpoch) {
          this.entries.set(key, { data, updatedAt: this.now() });
          this.notify(key);
        }
        return data;
      })
      .finally(() => {
        if (this.inFlight.get(key) === promise) {
          this.inFlight.delete(key);
        }
      });

    this.inFlight.set(key, promise);
    return promise;
  }

  /**
   * Stale-While-Revalidate fetch:
   * - Fresh hit (< ttlMs) and !force: resolves cached data immediately with zero network call.
   * - Stale hit (>= ttlMs) and !force: resolves cached data immediately AND triggers a silent
   *   background revalidation (calling onUpdate when fresh data arrives).
   * - Cache miss or force: executes fetcher() (deduplicated across concurrent callers) and caches result.
   */
  fetchSWR<T>(
    key: string,
    fetcher: () => Promise<T>,
    options?: FetchSWROptions<T>
  ): Promise<T> {
    const force = options?.force ?? false;
    const ttlMs = options?.ttlMs ?? this.defaultTtlMs;
    const cached = this.peek<T>(key);

    if (!force && cached) {
      if (this.isFresh(key, ttlMs)) {
        return Promise.resolve(cached.data);
      }
      this.runNetworkFetch(key, fetcher, false)
        .then((fresh) => {
          options?.onUpdate?.(fresh);
        })
        .catch((err) => {
          options?.onError?.(err);
        });
      return Promise.resolve(cached.data);
    }

    return this.runNetworkFetch(key, fetcher, force);
  }
}

export const sessionDataCache = new SessionDataCache();

// Standardized cache keys
export const CACHE_PREFIX = {
  RECORDS: 'records:',
  SNAPSHOTS: 'snapshots:',
  FLOWS: 'flows:',
  ASSET_BUNDLE: 'asset-bundle:',
  ASSET_SUMMARY: 'asset-summary:',
  ASSET_VALUES: 'asset-values:',
  PERSPECTIVE_VIEW: 'perspective-view:',
  LOAN_RECORDS: 'loan-records:',
} as const;

export const accountRecordsKey = (accountId: string) => `${CACHE_PREFIX.RECORDS}${accountId}`;
export const accountSnapshotsKey = (accountId: string) => `${CACHE_PREFIX.SNAPSHOTS}${accountId}`;
export const accountFlowsKey = (accountId: string) => `${CACHE_PREFIX.FLOWS}${accountId}`;
export const assetBundleKey = (accountId: string) => `${CACHE_PREFIX.ASSET_BUNDLE}${accountId}`;
export const assetSummaryKey = (accountId: string) => `${CACHE_PREFIX.ASSET_SUMMARY}${accountId}`;
export const assetsCatalogKey = () => 'assets-catalog';
export const assetValuesKey = (assetId: string) => `${CACHE_PREFIX.ASSET_VALUES}${assetId}`;
export const perspectiveViewKey = (perspectiveId: string) =>
  `${CACHE_PREFIX.PERSPECTIVE_VIEW}${perspectiveId}`;
export const loanRecordsKey = (accountId: string) => `${CACHE_PREFIX.LOAN_RECORDS}${accountId}`;

// Typed peek helpers
export const peekAccountRecords = (accountId: string) =>
  sessionDataCache.peek<AccountRecord[]>(accountRecordsKey(accountId))?.data;
export const peekAccountSnapshots = (accountId: string) =>
  sessionDataCache.peek<AccountSnapshot[]>(accountSnapshotsKey(accountId))?.data;
export const peekAccountFlows = (accountId: string) =>
  sessionDataCache.peek<AccountSnapshotFlow[]>(accountFlowsKey(accountId))?.data;
export const peekAssetBundle = (accountId: string) =>
  sessionDataCache.peek<AssetAccountCacheBundle>(assetBundleKey(accountId))?.data;
export const peekAssetsCatalog = () =>
  sessionDataCache.peek<Asset[]>(assetsCatalogKey())?.data;
export const peekAssetValues = (assetId: string) =>
  sessionDataCache.peek<AssetValue[]>(assetValuesKey(assetId))?.data;
export const peekPerspectiveView = (perspectiveId: string) =>
  sessionDataCache.peek<PerspectiveView>(perspectiveViewKey(perspectiveId))?.data;
export const peekLoanRecords = (accountId: string) =>
  sessionDataCache.peek<LoanRecord[]>(loanRecordsKey(accountId))?.data;

// Domain invalidation helpers
export function invalidateAllPerspectives(cache: SessionDataCache = sessionDataCache): void {
  cache.invalidatePrefix(CACHE_PREFIX.PERSPECTIVE_VIEW);
}

export function invalidateAccountData(
  accountId: string,
  cache: SessionDataCache = sessionDataCache
): void {
  cache.invalidate(accountRecordsKey(accountId));
  cache.invalidate(accountSnapshotsKey(accountId));
  cache.invalidate(accountFlowsKey(accountId));
  cache.invalidate(assetBundleKey(accountId));
  cache.invalidate(assetSummaryKey(accountId));
  cache.invalidate(loanRecordsKey(accountId));
  invalidateAllPerspectives(cache);
}

export function invalidateAllAssetAccounts(cache: SessionDataCache = sessionDataCache): void {
  cache.invalidate(assetsCatalogKey());
  cache.invalidatePrefix(CACHE_PREFIX.ASSET_VALUES);
  cache.invalidatePrefix(CACHE_PREFIX.ASSET_BUNDLE);
  cache.invalidatePrefix(CACHE_PREFIX.ASSET_SUMMARY);
  invalidateAllPerspectives(cache);
}

export function invalidateCashFlows(cache: SessionDataCache = sessionDataCache): void {
  cache.invalidatePrefix(CACHE_PREFIX.FLOWS);
}

export function clearSessionCache(cache: SessionDataCache = sessionDataCache): void {
  cache.clear();
}
