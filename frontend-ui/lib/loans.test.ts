import test from 'node:test';
import assert from 'node:assert/strict';
import {
  buildLoanLedgerRows,
  buildLoanTrendSeries,
  computeLoanSummary,
  parseNonNegativeCurrency,
  parsePositiveCurrency,
  resolveLoanBaseline,
  resolveLoanCurrentPrincipal,
} from './loans.ts';
import type { LoanDetails, LoanRecord } from './loanTypes.ts';

function makeRecord(overrides: Partial<LoanRecord>): LoanRecord {
  return {
    id: 'rec-1',
    account_id: 'acc-1',
    payment_date: '2026-02-01',
    payment_amount: 550,
    principal_remaining: 29550,
    description: 'Monthly payment',
    created_at: '2026-02-01T12:00:00Z',
    updated_at: '2026-02-01T12:00:00Z',
    ...overrides,
  };
}

test('computeLoanSummary calculates observed interest from loan origination', () => {
  const details: LoanDetails = {
    start_date: '2026-01-01',
    original_principal: 30000,
    last_paid_date: '2026-03-01',
  };
  const records = [
    makeRecord({ id: 'r1', payment_date: '2026-02-01', payment_amount: 550, principal_remaining: 29550 }),
    makeRecord({ id: 'r2', payment_date: '2026-03-01', payment_amount: 550, principal_remaining: 29098 }),
  ];

  const summary = computeLoanSummary(details, records);
  assert.equal(summary.baseline.isMidTermTracking, false);
  assert.equal(summary.currentPrincipal, 29098);
  assert.equal(summary.principalPaidOffTotal, 902);
  assert.equal(summary.totalPaymentsSinceBaseline, 1100);
  assert.equal(summary.principalReducedSinceBaseline, 902);
  assert.equal(summary.observedInterestPaid, 198);
  assert.equal(summary.hasScopedPayments, true);
});

test('computeLoanSummary scopes observed interest to mid-term tracking baseline', () => {
  const details: LoanDetails = {
    start_date: '2023-01-01',
    original_principal: 30000,
    tracking_start_date: '2026-01-01',
    tracking_start_principal: 20000,
    last_paid_date: '2026-02-01',
  };
  const records = [
    makeRecord({ id: 'r0', payment_date: '2025-12-01', payment_amount: 500, principal_remaining: 20400 }),
    makeRecord({ id: 'r1', payment_date: '2026-02-01', payment_amount: 550, principal_remaining: 19550 }),
  ];

  const summary = computeLoanSummary(details, records);
  assert.equal(summary.baseline.isMidTermTracking, true);
  assert.equal(summary.baseline.principal, 20000);
  assert.equal(summary.currentPrincipal, 19550);
  assert.equal(summary.principalPaidOffTotal, 10450);
  assert.equal(summary.totalPaymentsAllTime, 1050);
  assert.equal(summary.totalPaymentsSinceBaseline, 550);
  assert.equal(summary.principalReducedSinceBaseline, 450);
  assert.equal(summary.observedInterestPaid, 100);
});

test('resolveLoanCurrentPrincipal falls back to tracking baseline then original principal', () => {
  const midTerm: LoanDetails = {
    start_date: '2023-01-01',
    original_principal: 30000,
    tracking_start_date: '2026-01-01',
    tracking_start_principal: 18500,
  };
  assert.equal(resolveLoanCurrentPrincipal(midTerm, []), 18500);
  assert.equal(resolveLoanBaseline(midTerm).isMidTermTracking, true);

  const fresh: LoanDetails = {
    start_date: '2026-01-01',
    original_principal: 25000,
  };
  assert.equal(resolveLoanCurrentPrincipal(fresh, []), 25000);
  assert.equal(resolveLoanBaseline(fresh).isMidTermTracking, false);
});

test('buildLoanLedgerRows computes per-record principal delta and implied interest newest-first', () => {
  const details: LoanDetails = {
    start_date: '2026-01-01',
    original_principal: 10000,
  };
  const records = [
    makeRecord({ id: 'r1', payment_date: '2026-02-01', payment_amount: 400, principal_remaining: 9650 }),
    makeRecord({ id: 'r2', payment_date: '2026-02-15', payment_amount: 0, principal_remaining: 9650, description: 'Balance check' }),
    makeRecord({ id: 'r3', payment_date: '2026-03-01', payment_amount: 400, principal_remaining: 9298 }),
  ];

  const rows = buildLoanLedgerRows(details, records);
  assert.equal(rows.length, 3);
  assert.equal(rows[0].record.id, 'r3');
  assert.equal(rows[0].principalDelta, -352);
  assert.equal(rows[0].impliedInterest, 48);

  assert.equal(rows[1].record.id, 'r2');
  assert.equal(rows[1].principalDelta, 0);
  assert.equal(rows[1].impliedInterest, null);

  assert.equal(rows[2].record.id, 'r1');
  assert.equal(rows[2].previousPrincipal, 10000);
  assert.equal(rows[2].principalDelta, -350);
  assert.equal(rows[2].impliedInterest, 50);
});

test('buildLoanTrendSeries inserts origination, baseline, and cumulative record points', () => {
  const details: LoanDetails = {
    start_date: '2024-01-01',
    original_principal: 25000,
    tracking_start_date: '2026-01-01',
    tracking_start_principal: 18000,
  };
  const records = [
    makeRecord({ id: 'r1', payment_date: '2026-02-01', payment_amount: 500, principal_remaining: 17580 }),
  ];

  const series = buildLoanTrendSeries(details, records);
  assert.equal(series.length, 3);
  assert.equal(series[0].kind, 'origination');
  assert.equal(series[0].principalRemaining, 25000);
  assert.equal(series[1].kind, 'baseline');
  assert.equal(series[1].principalRemaining, 18000);
  assert.equal(series[2].kind, 'record');
  assert.equal(series[2].cumulativePayments, 500);
  assert.equal(series[2].cumulativeObservedInterest, 80);
});

test('currency parsers handle dollar signs, commas, zero, and reject invalid input', () => {
  assert.equal(parseNonNegativeCurrency('$0.00'), 0);
  assert.equal(parseNonNegativeCurrency('1,234.567'), 1234.57);
  assert.equal(parseNonNegativeCurrency('-10'), null);
  assert.equal(parseNonNegativeCurrency('abc'), null);
  assert.equal(parsePositiveCurrency('0'), null);
  assert.equal(parsePositiveCurrency('$24,500.50'), 24500.5);
});
