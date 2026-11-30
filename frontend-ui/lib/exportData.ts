import {
  fetchAccountRecords,
  fetchAccountSnapshotFlows,
  fetchAccountSnapshots,
  fetchAssetStoreRecords,
  fetchAssetStores,
  fetchCategories,
} from './api';
import {
  buildAccountCsvFilename,
  buildAccountZipFilename,
  buildCategoryNameMap,
  buildSnapshotFlowsCsvFilename,
  formatAssetStoresCsv,
  formatCheckingRecordsCsv,
  formatSnapshotFlowsCsv,
  formatSnapshotsCsv,
  sanitizeExportFilename,
} from './exportFormatters';
import { isJwtSubscriber } from './tokenRefresh';
import type { Account, AssetStoreRecord, Category } from './types';
import { createZipArchive, ZipEntry } from './zip';

/**
 * Fetches all entered data for a single account and formats it as a CSV string.
 */
export async function exportAccountCsvContent(
  token: string,
  account: Account,
  preloadedCategories?: Category[]
): Promise<string> {
  const normalizedType = (account.type || '').toLowerCase();
  if (normalizedType === 'snapshot') {
    const snapshots = await fetchAccountSnapshots(token, account.id);
    return formatSnapshotsCsv(snapshots);
  }
  if (normalizedType === 'asset' || normalizedType === 'assets') {
    const stores = await fetchAssetStores(token, account.id);
    const recordEntries = await Promise.all(
      stores.map(async (store) => ({
        id: store.id,
        records: await fetchAssetStoreRecords(token, account.id, store.id),
      }))
    );
    const recordsByStore: Record<string, AssetStoreRecord[]> = {};
    for (const entry of recordEntries) {
      recordsByStore[entry.id] = entry.records;
    }
    return formatAssetStoresCsv(stores, recordsByStore);
  }

  const [records, categories] = await Promise.all([
    fetchAccountRecords(token, account.id),
    preloadedCategories ? Promise.resolve(preloadedCategories) : fetchCategories(token),
  ]);
  return formatCheckingRecordsCsv(records, buildCategoryNameMap(categories));
}

function triggerBrowserDownload(blob: Blob, filename: string): void {
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  URL.revokeObjectURL(url);
}

function downloadZipEntries(entries: ZipEntry[], filename: string): void {
  const archive = createZipArchive(entries);
  const zipBytes = new Uint8Array(archive.byteLength);
  zipBytes.set(archive);
  triggerBrowserDownload(new Blob([zipBytes], { type: 'application/zip' }), filename);
}

/**
 * Downloads a single account's entered data.
 * For snapshot accounts owned/viewed by a premium subscriber with recorded cash flows,
 * delivers a ZIP containing both snapshots and cash flows CSVs; otherwise delivers CSV only.
 */
export async function downloadAccountCsv(token: string, account: Account): Promise<void> {
  const normalizedType = (account.type || '').toLowerCase();
  if (normalizedType === 'snapshot' && isJwtSubscriber(token)) {
    const [snapshots, flows] = await Promise.all([
      fetchAccountSnapshots(token, account.id),
      fetchAccountSnapshotFlows(token, account.id),
    ]);
    const snapshotsCsv = formatSnapshotsCsv(snapshots);
    if (flows.length > 0) {
      const stem = sanitizeExportFilename(account.name);
      downloadZipEntries(
        [
          { filename: `${stem}_snapshots.csv`, data: snapshotsCsv },
          { filename: `${stem}_cash_flows.csv`, data: formatSnapshotFlowsCsv(flows) },
        ],
        buildAccountZipFilename(account)
      );
      return;
    }
    triggerBrowserDownload(
      new Blob([snapshotsCsv], { type: 'text/csv;charset=utf-8' }),
      buildAccountCsvFilename(account)
    );
    return;
  }

  const csv = await exportAccountCsvContent(token, account);
  const filename = buildAccountCsvFilename(account);
  triggerBrowserDownload(new Blob([csv], { type: 'text/csv;charset=utf-8' }), filename);
}

/**
 * Downloads a ZIP archive containing CSV files for all accounts (including snapshot cash flows
 * when the user is a premium subscriber and a snapshot account has cash flows recorded).
 */
export async function downloadAllAccountsZip(
  token: string,
  accounts: Account[]
): Promise<void> {
  const categories = await fetchCategories(token);
  const subscriber = isJwtSubscriber(token);
  const usedNames = new Set<string>();
  const entryGroups = await Promise.all(
    accounts.map(async (account): Promise<ZipEntry[]> => {
      const normalizedType = (account.type || '').toLowerCase();
      if (normalizedType === 'snapshot' && subscriber) {
        const [snapshots, flows] = await Promise.all([
          fetchAccountSnapshots(token, account.id),
          fetchAccountSnapshotFlows(token, account.id),
        ]);
        const group: ZipEntry[] = [
          { filename: buildAccountCsvFilename(account, usedNames), data: formatSnapshotsCsv(snapshots) },
        ];
        if (flows.length > 0) {
          group.push({
            filename: buildSnapshotFlowsCsvFilename(account, usedNames),
            data: formatSnapshotFlowsCsv(flows),
          });
        }
        return group;
      }
      const csv = await exportAccountCsvContent(token, account, categories);
      const filename = buildAccountCsvFilename(account, usedNames);
      return [{ filename, data: csv }];
    })
  );
  const entries = entryGroups.flat();
  const dateSuffix = new Date().toISOString().slice(0, 10);
  downloadZipEntries(entries, `planned-wallet-export-${dateSuffix}.zip`);
}
