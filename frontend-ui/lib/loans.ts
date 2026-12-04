import type { LoanDetails, LoanRecord } from './loanTypes.ts';

export interface LoanBaseline {
  isMidTermTracking: boolean;
  date: string;
  principal: number;
}

export interface LoanSummaryMetrics {
  originalPrincipal: number;
  startDate: string;
  baseline: LoanBaseline;
  currentPrincipal: number;
  principalPaidOffTotal: number;
  percentPaidOff: number;
  principalReducedSinceBaseline: number;
  totalPaymentsAllTime: number;
  totalPaymentsSinceBaseline: number;
  observedInterestPaid: number;
  scopedRecordCount: number;
  hasScopedPayments: boolean;
  lastPaidDate: string | null;
}

export interface LoanLedgerRow {
  record: LoanRecord;
  previousPrincipal: number;
  principalDelta: number;
  impliedInterest: number | null;
  inTrackingScope: boolean;
}

export interface LoanTrendPoint {
  date: string;
  principalRemaining: number;
  paymentAmount: number;
  cumulativePayments: number;
  cumulativeObservedInterest: number;
  kind: 'origination' | 'baseline' | 'record';
  label: string;
}

function roundCents(val: number): number {
  return Math.round(val * 100) / 100;
}

export function sortLoanRecordsChronological(records: LoanRecord[]): LoanRecord[] {
  return [...records].sort((a, b) => {
    const cmp = a.payment_date.localeCompare(b.payment_date);
    if (cmp !== 0) return cmp;
    return (a.created_at || '').localeCompare(b.created_at || '');
  });
}

export function sortLoanRecordsNewestFirst(records: LoanRecord[]): LoanRecord[] {
  return sortLoanRecordsChronological(records).reverse();
}

export function resolveLoanBaseline(details: LoanDetails): LoanBaseline {
  const hasTrackingDate = Boolean(details.tracking_start_date);
  const hasTrackingPrincipal =
    details.tracking_start_principal !== null && details.tracking_start_principal !== undefined;
  if (hasTrackingDate && hasTrackingPrincipal) {
    return {
      isMidTermTracking: true,
      date: details.tracking_start_date as string,
      principal: details.tracking_start_principal as number,
    };
  }
  return {
    isMidTermTracking: false,
    date: details.start_date,
    principal: details.original_principal,
  };
}

export function resolveLoanCurrentPrincipal(
  details: LoanDetails | null | undefined,
  records: LoanRecord[]
): number {
  const sorted = sortLoanRecordsChronological(records);
  if (sorted.length > 0) {
    return sorted[sorted.length - 1].principal_remaining;
  }
  if (!details) return 0;
  return resolveLoanBaseline(details).principal;
}

export function computeLoanSummary(
  details: LoanDetails,
  records: LoanRecord[]
): LoanSummaryMetrics {
  const sorted = sortLoanRecordsChronological(records);
  const baseline = resolveLoanBaseline(details);
  const currentPrincipal = resolveLoanCurrentPrincipal(details, sorted);
  const scopedRecords = sorted.filter((r) => r.payment_date >= baseline.date);

  const totalPaymentsAllTime = roundCents(
    sorted.reduce((sum, r) => sum + r.payment_amount, 0)
  );
  const totalPaymentsSinceBaseline = roundCents(
    scopedRecords.reduce((sum, r) => sum + r.payment_amount, 0)
  );
  const principalReducedSinceBaseline = roundCents(baseline.principal - currentPrincipal);
  const hasScopedPayments = scopedRecords.some((r) => r.payment_amount > 0);
  const observedInterestPaid = hasScopedPayments
    ? roundCents(totalPaymentsSinceBaseline - principalReducedSinceBaseline)
    : 0;

  const principalPaidOffTotal = roundCents(details.original_principal - currentPrincipal);
  const percentPaidOff =
    details.original_principal > 0
      ? Math.max(0, Math.min(100, (principalPaidOffTotal / details.original_principal) * 100))
      : 0;

  return {
    originalPrincipal: details.original_principal,
    startDate: details.start_date,
    baseline,
    currentPrincipal,
    principalPaidOffTotal,
    percentPaidOff,
    principalReducedSinceBaseline,
    totalPaymentsAllTime,
    totalPaymentsSinceBaseline,
    observedInterestPaid,
    scopedRecordCount: scopedRecords.length,
    hasScopedPayments,
    lastPaidDate: details.last_paid_date ?? null,
  };
}

function resolvePreviousPrincipalForRecord(
  index: number,
  sorted: LoanRecord[],
  details: LoanDetails,
  baseline: LoanBaseline
): number {
  const current = sorted[index];
  if (index === 0) {
    return baseline.isMidTermTracking && current.payment_date >= baseline.date
      ? baseline.principal
      : details.original_principal;
  }
  const prev = sorted[index - 1];
  if (
    baseline.isMidTermTracking &&
    prev.payment_date < baseline.date &&
    current.payment_date >= baseline.date
  ) {
    return baseline.principal;
  }
  return prev.principal_remaining;
}

export function buildLoanLedgerRows(
  details: LoanDetails,
  records: LoanRecord[]
): LoanLedgerRow[] {
  const sorted = sortLoanRecordsChronological(records);
  const baseline = resolveLoanBaseline(details);
  const rows: LoanLedgerRow[] = sorted.map((record, index) => {
    const previousPrincipal = resolvePreviousPrincipalForRecord(index, sorted, details, baseline);
    const principalDelta = roundCents(record.principal_remaining - previousPrincipal);
    const principalReduction = previousPrincipal - record.principal_remaining;
    const impliedInterest =
      record.payment_amount > 0 ? roundCents(record.payment_amount - principalReduction) : null;
    const inTrackingScope = !baseline.isMidTermTracking || record.payment_date >= baseline.date;
    return {
      record,
      previousPrincipal,
      principalDelta,
      impliedInterest,
      inTrackingScope,
    };
  });
  return rows.reverse();
}

export function buildLoanTrendSeries(
  details: LoanDetails,
  records: LoanRecord[]
): LoanTrendPoint[] {
  const sorted = sortLoanRecordsChronological(records);
  const baseline = resolveLoanBaseline(details);
  const points: LoanTrendPoint[] = [];

  if (details.start_date) {
    points.push({
      date: details.start_date,
      principalRemaining: details.original_principal,
      paymentAmount: 0,
      cumulativePayments: 0,
      cumulativeObservedInterest: 0,
      kind: 'origination',
      label: 'Loan Start',
    });
  }

  let baselineInserted = !baseline.isMidTermTracking;
  let cumulativePayments = 0;

  for (const rec of sorted) {
    if (!baselineInserted && rec.payment_date >= baseline.date) {
      if (baseline.date !== details.start_date) {
        points.push({
          date: baseline.date,
          principalRemaining: baseline.principal,
          paymentAmount: 0,
          cumulativePayments: 0,
          cumulativeObservedInterest: 0,
          kind: 'baseline',
          label: 'Tracking Baseline',
        });
      }
      baselineInserted = true;
    }

    const inScope = !baseline.isMidTermTracking || rec.payment_date >= baseline.date;
    if (inScope) {
      cumulativePayments = roundCents(cumulativePayments + rec.payment_amount);
    }
    const cumulativeObservedInterest =
      inScope && cumulativePayments > 0
        ? roundCents(cumulativePayments - (baseline.principal - rec.principal_remaining))
        : 0;

    points.push({
      date: rec.payment_date,
      principalRemaining: rec.principal_remaining,
      paymentAmount: rec.payment_amount,
      cumulativePayments,
      cumulativeObservedInterest,
      kind: 'record',
      label: rec.description || 'Payment Record',
    });
  }

  if (!baselineInserted && baseline.date !== details.start_date) {
    points.push({
      date: baseline.date,
      principalRemaining: baseline.principal,
      paymentAmount: 0,
      cumulativePayments: 0,
      cumulativeObservedInterest: 0,
      kind: 'baseline',
      label: 'Tracking Baseline',
    });
  }

  return points;
}

export function parseNonNegativeCurrency(raw: string): number | null {
  const cleaned = raw.trim().replace(/[$,\s]/g, '');
  if (!cleaned) return null;
  const parsed = Number(cleaned);
  if (!Number.isFinite(parsed) || parsed < 0) return null;
  return roundCents(parsed);
}

export function parsePositiveCurrency(raw: string): number | null {
  const parsed = parseNonNegativeCurrency(raw);
  if (parsed === null || parsed <= 0) return null;
  return parsed;
}
