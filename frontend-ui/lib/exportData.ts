import {
  fetchAccountRecords,
  fetchAccountSnapshotFlows,
  fetchAccountSnapshots,
  fetchAssetStoreRecords,
  fetchAssetStores,
  fetchBudgetLedgerEntries,
  fetchBudgets,
  fetchCategories,
  fetchLoanRecords,
} from './api';
import {
  buildAccountCsvFilename,
  buildAccountNameMap,
  buildAccountZipFilename,
  buildBudgetLedgerCsvFilename,
  buildCategoryNameMap,
  buildSnapshotFlowsCsvFilename,
  formatAssetStoresCsv,
  formatBudgetLedgerCsv,
  formatCheckingRecordsCsv,
  formatLoanRecordsCsv,
  formatSnapshotFlowsCsv,
  formatSnapshotsCsv,
  sanitizeExportFilename,
} from './exportFormatters';
import { isJwtSubscriber } from './tokenRefresh';
import type { Account, AssetStoreRecord, Budget, Category } from './types';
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
  if (normalizedType === 'loan') {
    const loanRecords = await fetchLoanRecords(token, account.id);
    return formatLoanRecordsCsv(account, loanRecords);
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

function isCashFlowAccountType(normalizedType: string): boolean {
  return normalizedType === 'snapshot' || normalizedType === 'asset' || normalizedType === 'assets';
}

/**
 * Downloads a single account's entered data.
 * For snapshot and asset accounts owned/viewed by a premium subscriber with recorded cash flows,
 * delivers a ZIP containing both the primary CSV and cash flows CSV; otherwise delivers CSV only.
 */
export async function downloadAccountCsv(token: string, account: Account): Promise<void> {
  const normalizedType = (account.type || '').toLowerCase();
  if (isCashFlowAccountType(normalizedType) && isJwtSubscriber(token)) {
    const [primaryCsv, flows] = await Promise.all([
      exportAccountCsvContent(token, account),
      fetchAccountSnapshotFlows(token, account.id),
    ]);
    if (flows.length > 0) {
      const stem = sanitizeExportFilename(account.name);
      const primarySuffix = normalizedType === 'snapshot' ? 'snapshots' : 'assets';
      downloadZipEntries(
        [
          { filename: `${stem}_${primarySuffix}.csv`, data: primaryCsv },
          { filename: `${stem}_cash_flows.csv`, data: formatSnapshotFlowsCsv(flows) },
        ],
        buildAccountZipFilename(account)
      );
      return;
    }
    triggerBrowserDownload(
      new Blob([primaryCsv], { type: 'text/csv;charset=utf-8' }),
      buildAccountCsvFilename(account)
    );
    return;
  }

  const csv = await exportAccountCsvContent(token, account);
  const filename = buildAccountCsvFilename(account);
  triggerBrowserDownload(new Blob([csv], { type: 'text/csv;charset=utf-8' }), filename);
}

/**
 * Downloads all entries for a single Budget by Ledger as a CSV file.
 */
export async function downloadBudgetLedgerCsv(
  token: string,
  budget: Budget,
  accounts: Account[],
  preloadedCategories?: Category[]
): Promise<void> {
  const [entries, categories] = await Promise.all([
    fetchBudgetLedgerEntries(token, budget.id),
    preloadedCategories ? Promise.resolve(preloadedCategories) : fetchCategories(token),
  ]);
  const csv = formatBudgetLedgerCsv(
    entries,
    buildAccountNameMap(accounts),
    buildCategoryNameMap(categories)
  );
  triggerBrowserDownload(
    new Blob([csv], { type: 'text/csv;charset=utf-8' }),
    buildBudgetLedgerCsvFilename(budget)
  );
}

/**
 * Downloads a ZIP archive containing CSV files for all accounts (including snapshot/asset cash flows
 * when the user is a premium subscriber and an account has cash flows recorded) and all Budget by
 * Ledger entries.
 */
export async function downloadAllAccountsZip(
  token: string,
  accounts: Account[]
): Promise<void> {
  const [categories, budgets] = await Promise.all([
    fetchCategories(token),
    fetchBudgets(token),
  ]);
  const subscriber = isJwtSubscriber(token);
  const usedNames = new Set<string>();
  const entryGroups = await Promise.all(
    accounts.map(async (account): Promise<ZipEntry[]> => {
      const normalizedType = (account.type || '').toLowerCase();
      if (isCashFlowAccountType(normalizedType) && subscriber) {
        const [primaryCsv, flows] = await Promise.all([
          exportAccountCsvContent(token, account, categories),
          fetchAccountSnapshotFlows(token, account.id),
        ]);
        const group: ZipEntry[] = [
          { filename: buildAccountCsvFilename(account, usedNames), data: primaryCsv },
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

  const accountMap = buildAccountNameMap(accounts);
  const categoryMap = buildCategoryNameMap(categories);
  const ledgerBudgets = budgets.filter((b) => b.budget_type === 'ledger');
  const ledgerEntries = await Promise.all(
    ledgerBudgets.map(async (budget): Promise<ZipEntry> => {
      const budgetRows = await fetchBudgetLedgerEntries(token, budget.id);
      return {
        filename: buildBudgetLedgerCsvFilename(budget, usedNames),
        data: formatBudgetLedgerCsv(budgetRows, accountMap, categoryMap),
      };
    })
  );

  const entries = [...entryGroups.flat(), ...ledgerEntries];
  const dateSuffix = new Date().toISOString().slice(0, 10);
  downloadZipEntries(entries, `planned-wallet-export-${dateSuffix}.zip`);
}
