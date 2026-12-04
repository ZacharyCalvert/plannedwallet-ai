import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import {
  buildAccountCsvFilename,
  buildAccountNameMap,
  buildAccountZipFilename,
  buildBudgetLedgerCsvFilename,
  buildSnapshotFlowsCsvFilename,
  csvEscapeCell,
  formatAssetStoresCsv,
  formatBudgetLedgerCsv,
  formatCheckingRecordsCsv,
  formatLoanRecordsCsv,
  formatSnapshotFlowsCsv,
  formatSnapshotsCsv,
} from './exportFormatters.ts';
import type {
  Account,
  AccountRecord,
  AccountSnapshot,
  AccountSnapshotFlow,
  AssetStore,
  AssetStoreRecord,
  Budget,
  BudgetLedgerEntry,
} from './types.ts';

describe('Data Export CSV Helpers', () => {
  it('escapes RFC 4180 CSV cells properly', () => {
    assert.strictEqual(csvEscapeCell('plain'), 'plain');
    assert.strictEqual(csvEscapeCell('a,b'), '"a,b"');
    assert.strictEqual(csvEscapeCell('say "hi"'), '"say ""hi"""');
    assert.strictEqual(csvEscapeCell(null), '');
  });

  it('deduplicates account CSV filenames cleanly', () => {
    const used = new Set<string>();
    const a1: Account = {
      id: '11111111-1111-1111-1111-111111111111',
      admin_id: 'u1',
      name: 'Everyday Checking',
      type: 'checking',
      description: 'Main',
      created_at: '',
      updated_at: '',
    };
    const a2: Account = { ...a1, id: '22222222-2222-2222-2222-222222222222' };
    assert.strictEqual(buildAccountCsvFilename(a1, used), 'Everyday_Checking.csv');
    assert.strictEqual(buildAccountCsvFilename(a2, used), 'Everyday_Checking_222222.csv');
  });

  it('formats checking records CSV with resolved category names', () => {
    const records: AccountRecord[] = [
      {
        id: 'r2',
        account_id: 'a1',
        category_id: 'c1',
        value: -42.5,
        date_sent: '2026-11-10',
        date_cleared: '2026-11-11',
        entity: 'Corner Grocery',
        description: 'Weekly run, snacks',
        created_at: '',
        updated_at: '',
      },
      {
        id: 'r1',
        account_id: 'a1',
        value: 1500,
        date_sent: '2026-11-01',
        date_cleared: null,
        entity: 'Employer Payroll',
        description: '',
        created_at: '',
        updated_at: '',
      },
    ];
    const csv = formatCheckingRecordsCsv(records, new Map([['c1', 'Groceries']]));
    const lines = csv.trim().split('\n');
    assert.strictEqual(lines[0], 'date_sent,date_cleared,value,entity,description,category,reconcile_report_id');
    assert.strictEqual(lines[1], '2026-11-01,,1500,Employer Payroll,,,');
    assert.strictEqual(lines[2], '2026-11-10,2026-11-11,-42.5,Corner Grocery,"Weekly run, snacks",Groceries,');
  });

  it('formats snapshot valuations CSV chronologically', () => {
    const snaps: AccountSnapshot[] = [
      { id: 's2', account_id: 'a2', value: 12000, snapshot_date: '2026-11-15', created_at: 'c2', updated_at: 'u2' },
      { id: 's1', account_id: 'a2', value: 10000, snapshot_date: '2026-11-01', created_at: 'c1', updated_at: 'u1' },
    ];
    const csv = formatSnapshotsCsv(snaps);
    const lines = csv.trim().split('\n');
    assert.strictEqual(lines[0], 'snapshot_date,value,created_at,updated_at');
    assert.strictEqual(lines[1], '2026-11-01,10000,c1,u1');
    assert.strictEqual(lines[2], '2026-11-15,12000,c2,u2');
  });

  it('formats snapshot cash flows CSV chronologically with direction labels and bundle filenames', () => {
    const flows: AccountSnapshotFlow[] = [
      {
        id: 'f2',
        account_id: 'a2',
        amount: -2500,
        flow_date: '2026-11-15',
        description: 'Profit withdrawal',
        created_at: 'c2',
        updated_at: 'u2',
      },
      {
        id: 'f1',
        account_id: 'a2',
        amount: 10000,
        flow_date: '2026-11-01',
        description: 'Initial deposit, wire',
        created_at: 'c1',
        updated_at: 'u1',
      },
    ];
    const csv = formatSnapshotFlowsCsv(flows);
    const lines = csv.trim().split('\n');
    assert.strictEqual(lines[0], 'flow_date,direction,amount,description,created_at,updated_at');
    assert.strictEqual(lines[1], '2026-11-01,money_in,10000,"Initial deposit, wire",c1,u1');
    assert.strictEqual(lines[2], '2026-11-15,money_out,-2500,Profit withdrawal,c2,u2');

    const snapAccount: Account = {
      id: '33333333-3333-3333-3333-333333333333',
      admin_id: 'u1',
      name: 'Trading Portfolio',
      type: 'snapshot',
      description: 'Snapshot account',
      created_at: '',
      updated_at: '',
    };
    const used = new Set<string>();
    assert.strictEqual(buildAccountZipFilename(snapAccount), 'Trading_Portfolio.zip');
    assert.strictEqual(buildSnapshotFlowsCsvFilename(snapAccount, used), 'Trading_Portfolio_cash_flows.csv');
    assert.strictEqual(
      buildSnapshotFlowsCsvFilename(snapAccount, used),
      'Trading_Portfolio_333333_cash_flows.csv'
    );
  });

  it('formats asset stores and store quantity records CSV', () => {
    const stores: AssetStore[] = [
      {
        id: 'st1',
        account_id: 'a3',
        asset_id: 'as1',
        label: 'Home Safe',
        description: 'Physical bullion',
        asset_label: 'Gold',
        latest_quantity: 2,
        latest_value: 2500,
        total_value: 5000,
        created_at: '',
        updated_at: '',
      },
    ];
    const records: Record<string, AssetStoreRecord[]> = {
      st1: [
        { id: 'sr1', asset_store_id: 'st1', quantity: 2, record_date: '2026-11-05', created_at: '', updated_at: '' },
      ],
    };
    const csv = formatAssetStoresCsv(stores, records);
    const lines = csv.trim().split('\n');
    assert.strictEqual(lines[0], 'store_label,store_description,asset_label,record_date,quantity,latest_unit_value,latest_total_value');
    assert.strictEqual(lines[1], 'Home Safe,Physical bullion,Gold,2026-11-05,2,2500,5000');
  });

  it('formats budget ledger entries CSV chronologically with resolved account and category names', () => {
    const accounts: Account[] = [
      {
        id: 'a1',
        admin_id: 'u1',
        name: 'Everyday Checking',
        type: 'checking',
        description: '',
        created_at: '',
        updated_at: '',
      },
    ];
    const entries: BudgetLedgerEntry[] = [
      {
        id: 'e2',
        budget_id: 'b1',
        source_account_id: null,
        category_id: null,
        amount: 40,
        entry_date: '2026-11-12',
        entity: 'Electric Bill Savings',
        description: 'Under budget credit, bonus',
        created_at: 'c2',
        updated_at: 'u2',
      },
      {
        id: 'e1',
        budget_id: 'b1',
        source_account_id: 'a1',
        category_id: 'c1',
        amount: -32.75,
        entry_date: '2026-11-10',
        entity: 'Corner Grocery #10482',
        description: 'Weekly staples',
        created_at: 'c1',
        updated_at: 'u1',
      },
    ];
    const csv = formatBudgetLedgerCsv(
      entries,
      buildAccountNameMap(accounts),
      new Map([['c1', 'Groceries']])
    );
    const lines = csv.trim().split('\n');
    assert.strictEqual(
      lines[0],
      'entry_date,amount,entity,source_account,category,description,created_at,updated_at'
    );
    assert.strictEqual(
      lines[1],
      '2026-11-10,-32.75,Corner Grocery #10482,Everyday Checking,Groceries,Weekly staples,c1,u1'
    );
    assert.strictEqual(
      lines[2],
      '2026-11-12,40,Electric Bill Savings,,,"Under budget credit, bonus",c2,u2'
    );

    const b1: Budget = {
      id: '44444444-4444-4444-4444-444444444444',
      user_id: 'u1',
      name: 'Daily Ledger',
      description: '',
      budget_type: 'ledger',
      daily_spend_limit: 80,
      start_date: '2026-11-01',
      account_ids: ['a1'],
      excluded_category_ids: [],
      created_at: '',
      updated_at: '',
    };
    const b2: Budget = { ...b1, id: '55555555-5555-5555-5555-555555555555' };
    const used = new Set<string>();
    assert.strictEqual(buildBudgetLedgerCsvFilename(b1, used), 'budget_ledger_Daily_Ledger.csv');
    assert.strictEqual(
      buildBudgetLedgerCsvFilename(b2, used),
      'budget_ledger_Daily_Ledger_555555.csv'
    );
  });

  it('formats loan account details and payment records chronologically into CSV', () => {
    const loanAccount: Account = {
      id: 'loan-1',
      admin_id: 'u1',
      name: 'Auto Loan',
      type: 'loan',
      description: 'Vehicle financing',
      alert_day: 15,
      alert_on: '2026-04-15',
      loan_details: {
        start_date: '2024-01-01',
        original_principal: 25000,
        tracking_start_date: '2026-01-01',
        tracking_start_principal: 18000,
        last_paid_date: '2026-02-15',
      },
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-02-15T00:00:00Z',
    };

    const emptyCsv = formatLoanRecordsCsv(loanAccount, []);
    const emptyLines = emptyCsv.trim().split('\n');
    assert.strictEqual(emptyLines.length, 2);
    assert.ok(emptyLines[1].includes('2024-01-01,25000,2026-01-01,18000,2026-02-15,15,2026-04-15'));

    const csv = formatLoanRecordsCsv(loanAccount, [
      {
        id: 'lr-2',
        account_id: 'loan-1',
        payment_date: '2026-02-15',
        payment_amount: 550,
        principal_remaining: 17100,
        description: 'February payment',
        created_at: 'c2',
        updated_at: 'u2',
      },
      {
        id: 'lr-1',
        account_id: 'loan-1',
        payment_date: '2026-01-15',
        payment_amount: 550,
        principal_remaining: 17550,
        description: 'January payment',
        created_at: 'c1',
        updated_at: 'u1',
      },
    ]);
    const lines = csv.trim().split('\n');
    assert.strictEqual(lines.length, 3);
    assert.ok(lines[0].startsWith('payment_date,payment_amount,principal_remaining,description,loan_start_date'));
    assert.ok(lines[1].startsWith('2026-01-15,550,17550,January payment,2024-01-01,25000,2026-01-01,18000'));
    assert.ok(lines[2].startsWith('2026-02-15,550,17100,February payment,2024-01-01,25000,2026-01-01,18000'));
  });
});
