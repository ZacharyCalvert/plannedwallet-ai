import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import {
  DEFAULT_CACHE_TTL_MS,
  SessionDataCache,
  accountFlowsKey,
  accountRecordsKey,
  accountSnapshotsKey,
  assetBundleKey,
  assetsCatalogKey,
  clearSessionCache,
  invalidateAccountData,
  invalidateAllAssetAccounts,
  invalidateCashFlows,
  perspectiveViewKey,
} from './dataCache.ts';

describe('SessionDataCache (3-minute SWR)', () => {
  it('defaults freshness TTL to 3 minutes and serves fresh cache hits with zero fetches', async () => {
    assert.equal(DEFAULT_CACHE_TTL_MS, 180_000);
    let clock = 1_000_000;
    const cache = new SessionDataCache({ now: () => clock });

    let fetchCount = 0;
    const fetcher = async () => {
      fetchCount += 1;
      return [{ id: 'r1', value: 100 }];
    };

    const first = await cache.fetchSWR(accountRecordsKey('acc-1'), fetcher);
    assert.equal(fetchCount, 1);
    assert.deepEqual(first, [{ id: 'r1', value: 100 }]);

    // Advance 2m 59s -> still within 3-minute freshness window
    clock += 179_000;
    const second = await cache.fetchSWR(accountRecordsKey('acc-1'), fetcher);
    assert.equal(fetchCount, 1);
    assert.deepEqual(second, [{ id: 'r1', value: 100 }]);
  });

  it('serves stale cached data immediately after 3 minutes and silently revalidates in background', async () => {
    let clock = 1_000_000;
    const cache = new SessionDataCache({ now: () => clock });
    const key = accountSnapshotsKey('snap-1');

    let fetchCount = 0;
    const first = await cache.fetchSWR(key, async () => {
      fetchCount += 1;
      return [{ id: 's1', value: 500 }];
    });
    assert.deepEqual(first, [{ id: 's1', value: 500 }]);
    assert.equal(fetchCount, 1);

    // Advance past 3-minute TTL
    clock += DEFAULT_CACHE_TTL_MS + 1;

    let backgroundUpdated: unknown = null;
    let resolveBg!: (val: { id: string; value: number }[]) => void;
    const bgPromise = new Promise<{ id: string; value: number }[]>((resolve) => {
      resolveBg = resolve;
    });

    const staleReturn = await cache.fetchSWR(
      key,
      () => {
        fetchCount += 1;
        return bgPromise;
      },
      {
        onUpdate: (fresh) => {
          backgroundUpdated = fresh;
        },
      }
    );

    // Immediate return is stale cached data while background fetch is still pending
    assert.deepEqual(staleReturn, [{ id: 's1', value: 500 }]);
    assert.equal(fetchCount, 2);
    assert.equal(backgroundUpdated, null);

    // Resolve background revalidation and verify cache + onUpdate callback receive fresh data
    resolveBg([
      { id: 's1', value: 500 },
      { id: 's2', value: 750 },
    ]);
    await new Promise((r) => setTimeout(r, 0));

    assert.deepEqual(backgroundUpdated, [
      { id: 's1', value: 500 },
      { id: 's2', value: 750 },
    ]);
    assert.deepEqual(cache.peek(key)?.data, [
      { id: 's1', value: 500 },
      { id: 's2', value: 750 },
    ]);
    assert.equal(cache.isFresh(key), true);
  });

  it('deduplicates concurrent in-flight fetches for the same key and allows force refresh', async () => {
    let clock = 500_000;
    const cache = new SessionDataCache({ now: () => clock });
    const key = accountRecordsKey('acc-dedupe');

    let fetchCount = 0;
    let resolveFetch!: (val: string[]) => void;
    const fetcher = () => {
      fetchCount += 1;
      return new Promise<string[]>((resolve) => {
        resolveFetch = resolve;
      });
    };

    const p1 = cache.fetchSWR(key, fetcher);
    const p2 = cache.fetchSWR(key, fetcher);
    assert.equal(fetchCount, 1);

    resolveFetch(['row-1']);
    const [r1, r2] = await Promise.all([p1, p2]);
    assert.deepEqual(r1, ['row-1']);
    assert.deepEqual(r2, ['row-1']);

    // Manual force refresh bypasses 3-minute freshness window
    const forced = await cache.fetchSWR(
      key,
      async () => {
        fetchCount += 1;
        return ['row-1', 'row-2'];
      },
      { force: true }
    );
    assert.equal(fetchCount, 2);
    assert.deepEqual(forced, ['row-1', 'row-2']);
  });

  it('prevents stale in-flight fetches from repopulating cache after clear or invalidate', async () => {
    const cache = new SessionDataCache();
    const key = accountFlowsKey('snap-2');

    let resolveSlow!: (val: number[]) => void;
    const slowPromise = cache.fetchSWR(
      key,
      () =>
        new Promise<number[]>((resolve) => {
          resolveSlow = resolve;
        })
    );

    // Clear session (e.g. sign-out or downgrade) before slow fetch finishes
    clearSessionCache(cache);
    resolveSlow([1000, -250]);
    await slowPromise;

    assert.equal(cache.peek(key), undefined);
  });

  it('supports in-place updates, subscriptions, and domain invalidation helpers', () => {
    const cache = new SessionDataCache();
    const notifiedKeys: Array<string | undefined> = [];
    const unsubscribe = cache.subscribe((key) => {
      notifiedKeys.push(key);
    });

    cache.set(accountRecordsKey('acc-1'), [1, 2]);
    assert.equal(notifiedKeys[notifiedKeys.length - 1], accountRecordsKey('acc-1'));
    cache.set(accountSnapshotsKey('acc-1'), [10]);
    cache.set(accountFlowsKey('acc-1'), [500]);
    cache.set(assetBundleKey('asset-1'), { stores: [], summary: null, trendPoints: [], hasAnyAssetValue: false });
    cache.set(assetsCatalogKey(), [{ id: 'gold' }]);
    cache.set(perspectiveViewKey('persp-1'), { current_total_value: 100 });

    cache.update<number[]>(accountRecordsKey('acc-1'), (prev) => [...prev, 3]);
    assert.deepEqual(cache.peek(accountRecordsKey('acc-1'))?.data, [1, 2, 3]);
    assert.ok(notifiedKeys.length > 0);

    // Invalidating acc-1 clears acc-1 entries + perspectives, leaves asset-1 intact
    invalidateAccountData('acc-1', cache);
    assert.equal(cache.peek(accountRecordsKey('acc-1')), undefined);
    assert.equal(cache.peek(accountSnapshotsKey('acc-1')), undefined);
    assert.equal(cache.peek(accountFlowsKey('acc-1')), undefined);
    assert.equal(cache.peek(perspectiveViewKey('persp-1')), undefined);
    assert.ok(cache.peek(assetBundleKey('asset-1')));

    // Invalidating cash flows clears flows:* only
    cache.set(accountFlowsKey('snap-9'), [99]);
    invalidateCashFlows(cache);
    assert.equal(cache.peek(accountFlowsKey('snap-9')), undefined);
    assert.ok(cache.peek(assetBundleKey('asset-1')));

    // Invalidating all asset accounts clears catalog, asset bundles, and perspectives
    cache.set(perspectiveViewKey('persp-2'), { current_total_value: 200 });
    invalidateAllAssetAccounts(cache);
    assert.equal(cache.peek(assetsCatalogKey()), undefined);
    assert.equal(cache.peek(assetBundleKey('asset-1')), undefined);
    assert.equal(cache.peek(perspectiveViewKey('persp-2')), undefined);

    unsubscribe();
  });
});
