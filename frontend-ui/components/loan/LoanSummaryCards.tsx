'use client';

import type { LoanSummaryMetrics } from '../../lib/loans';
import { formatCurrency } from '../../lib/formatters';

interface LoanSummaryCardsProps {
  summary: LoanSummaryMetrics;
}

export function LoanSummaryCards({ summary }: LoanSummaryCardsProps) {
  const scopeLabel = summary.baseline.isMidTermTracking
    ? `Since ${summary.baseline.date} baseline (${formatCurrency(summary.baseline.principal)})`
    : `Since loan start (${summary.startDate})`;

  return (
    <div className="loan-summary-wrapper">
      {summary.baseline.isMidTermTracking && (
        <div className="loan-baseline-banner">
          <span className="loan-baseline-pill">Mid-Term Tracking</span>
          <span>
            Interest &amp; payment totals below are scoped to your{' '}
            <strong>{summary.baseline.date}</strong> baseline of{' '}
            <strong>{formatCurrency(summary.baseline.principal)}</strong>.
          </span>
        </div>
      )}

      <div className="loan-kpi-grid">
        <div className="loan-kpi-card loan-kpi-primary">
          <span className="loan-kpi-label">Current Principal</span>
          <strong className="loan-kpi-value">{formatCurrency(summary.currentPrincipal)}</strong>
          <span className="loan-kpi-sub">
            {summary.percentPaidOff.toFixed(1)}% paid down of{' '}
            {formatCurrency(summary.originalPrincipal)}
          </span>
          <div className="loan-progress-track" aria-hidden="true">
            <div
              className="loan-progress-fill"
              style={{ width: `${Math.min(100, Math.max(0, summary.percentPaidOff))}%` }}
            />
          </div>
        </div>

        <div className="loan-kpi-card">
          <span className="loan-kpi-label">Payments Logged</span>
          <strong className="loan-kpi-value">
            {formatCurrency(summary.totalPaymentsSinceBaseline)}
          </strong>
          <span className="loan-kpi-sub">{scopeLabel}</span>
        </div>

        <div className="loan-kpi-card">
          <span className="loan-kpi-label">Observed Interest Paid</span>
          <strong
            className={`loan-kpi-value ${
              summary.hasScopedPayments && summary.observedInterestPaid > 0 ? 'loan-interest-value' : ''
            }`}
          >
            {summary.hasScopedPayments ? formatCurrency(summary.observedInterestPaid) : '—'}
          </strong>
          <span className="loan-kpi-sub">
            {summary.hasScopedPayments
              ? `Payments minus ${formatCurrency(summary.principalReducedSinceBaseline)} principal reduction`
              : 'Log a payment to observe interest paid'}
          </span>
        </div>

        <div className="loan-kpi-card">
          <span className="loan-kpi-label">Last Paid</span>
          <strong className="loan-kpi-value">{summary.lastPaidDate || '—'}</strong>
          <span className="loan-kpi-sub">
            Started {summary.startDate} &middot; Orig. {formatCurrency(summary.originalPrincipal)}
          </span>
        </div>
      </div>

      <p className="loan-disclaimer-note">
        Observed interest is calculated strictly from your entered payment amounts and remaining
        principal balances. Always rely on your lender&apos;s official statements for payoff quotes,
        APR/APY, and amortization schedules.
      </p>
    </div>
  );
}
