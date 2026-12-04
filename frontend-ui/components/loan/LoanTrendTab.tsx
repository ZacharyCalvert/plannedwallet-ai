'use client';

import { useMemo, useState } from 'react';
import { formatCurrency, formatDateDisplay, formatYAxisCurrency } from '../../lib/formatters';
import { buildLoanTrendSeries, type LoanTrendPoint } from '../../lib/loans';
import type { LoanDetails, LoanRecord } from '../../lib/types';

interface LoanTrendTabProps {
  details: LoanDetails;
  records: LoanRecord[];
}

const CHART_WIDTH = 760;
const CHART_HEIGHT = 310;
const PAD = { top: 24, right: 24, bottom: 44, left: 72 };

function parseDateMs(iso: string): number {
  const [y, m, d] = iso.slice(0, 10).split('-').map(Number);
  return Date.UTC(y, (m || 1) - 1, d || 1);
}

export function LoanTrendTab({ details, records }: LoanTrendTabProps) {
  const series = useMemo(() => buildLoanTrendSeries(details, records), [details, records]);
  const [showPayments, setShowPayments] = useState(true);
  const [showInterest, setShowInterest] = useState(true);
  const [hoveredIdx, setHoveredIdx] = useState<number | null>(null);

  if (series.length < 2) {
    return (
      <div className="loan-trend-empty card">
        <h4>Not Enough Data to Plot Yet</h4>
        <p className="text-muted">
          Log at least one loan payment or principal update on the Ledger tab to visualize your
          principal paydown and cumulative payments over time.
        </p>
      </div>
    );
  }

  const plotW = CHART_WIDTH - PAD.left - PAD.right;
  const plotH = CHART_HEIGHT - PAD.top - PAD.bottom;

  const times = series.map((p) => parseDateMs(p.date));
  const minTime = times[0];
  const maxTime = times[times.length - 1];
  const sameTime = maxTime === minTime;

  const allValues: number[] = [0];
  for (const pt of series) {
    allValues.push(pt.principalRemaining);
    if (showPayments) allValues.push(pt.cumulativePayments);
    if (showInterest) allValues.push(pt.cumulativeObservedInterest);
  }
  const minVal = Math.min(0, ...allValues);
  const maxValRaw = Math.max(...allValues, 1);
  const maxVal = maxValRaw * 1.08;
  const valRange = maxVal - minVal || 1;

  const xForIndex = (idx: number): number => {
    if (sameTime) {
      return PAD.left + (idx / Math.max(1, series.length - 1)) * plotW;
    }
    return PAD.left + ((times[idx] - minTime) / (maxTime - minTime)) * plotW;
  };

  const yForValue = (v: number): number =>
    PAD.top + plotH - ((v - minVal) / valRange) * plotH;

  const buildPath = (getter: (pt: LoanTrendPoint) => number): string =>
    series
      .map((pt, i) => `${i === 0 ? 'M' : 'L'} ${xForIndex(i).toFixed(1)} ${yForValue(getter(pt)).toFixed(1)}`)
      .join(' ');

  const principalPath = buildPath((p) => p.principalRemaining);
  const principalArea = `${principalPath} L ${xForIndex(series.length - 1).toFixed(1)} ${(PAD.top + plotH).toFixed(1)} L ${xForIndex(0).toFixed(1)} ${(PAD.top + plotH).toFixed(1)} Z`;
  const paymentsPath = buildPath((p) => p.cumulativePayments);
  const interestPath = buildPath((p) => p.cumulativeObservedInterest);

  const yTicks = [0, 0.25, 0.5, 0.75, 1].map((frac) => minVal + frac * valRange);
  const xTickIndices = Array.from(
    new Set([0, Math.floor((series.length - 1) / 2), series.length - 1])
  );
  const activePoint = hoveredIdx !== null ? series[hoveredIdx] : null;

  return (
    <section className="loan-trend-section">
      <div className="loan-trend-header">
        <div>
          <h3>Principal &amp; Payments Over Time</h3>
          <p className="text-muted">
            Tracks reported remaining principal alongside logged cumulative payments and observed
            interest.
          </p>
        </div>
        <div className="loan-trend-toggles">
          <span className="loan-legend-item">
            <span className="loan-legend-swatch" style={{ backgroundColor: '#78350f' }} />
            Principal Remaining
          </span>
          <label className="loan-legend-toggle">
            <input
              type="checkbox"
              checked={showPayments}
              onChange={(e) => setShowPayments(e.target.checked)}
            />
            <span className="loan-legend-swatch" style={{ backgroundColor: '#059669' }} />
            Cumulative Payments
          </label>
          <label className="loan-legend-toggle">
            <input
              type="checkbox"
              checked={showInterest}
              onChange={(e) => setShowInterest(e.target.checked)}
            />
            <span className="loan-legend-swatch" style={{ backgroundColor: '#d97706' }} />
            Observed Interest
          </label>
        </div>
      </div>

      <div className="loan-chart-frame">
        <svg
          viewBox={`0 0 ${CHART_WIDTH} ${CHART_HEIGHT}`}
          className="loan-trend-svg"
          role="img"
          aria-label="Loan principal and cumulative payments trend chart"
          onMouseLeave={() => setHoveredIdx(null)}
        >
          <defs>
            <linearGradient id="loanPrincipalFill" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="#78350f" stopOpacity="0.22" />
              <stop offset="100%" stopColor="#78350f" stopOpacity="0.02" />
            </linearGradient>
          </defs>

          {yTicks.map((tick, i) => {
            const y = yForValue(tick);
            return (
              <g key={i}>
                <line
                  x1={PAD.left}
                  y1={y}
                  x2={CHART_WIDTH - PAD.right}
                  y2={y}
                  stroke="#e2e8f0"
                  strokeDasharray={i === 0 ? undefined : '4 4'}
                />
                <text
                  x={PAD.left - 10}
                  y={y + 4}
                  textAnchor="end"
                  fontSize="11"
                  fill="#64748b"
                >
                  {formatYAxisCurrency(tick)}
                </text>
              </g>
            );
          })}

          {xTickIndices.map((idx) => (
            <text
              key={idx}
              x={xForIndex(idx)}
              y={CHART_HEIGHT - 14}
              textAnchor={
                idx === 0 ? 'start' : idx === series.length - 1 ? 'end' : 'middle'
              }
              fontSize="11"
              fill="#64748b"
            >
              {formatDateDisplay(series[idx].date)}
            </text>
          ))}

          <path d={principalArea} fill="url(#loanPrincipalFill)" />
          <path
            d={principalPath}
            fill="none"
            stroke="#78350f"
            strokeWidth="2.5"
            strokeLinejoin="round"
          />

          {showPayments && (
            <path
              d={paymentsPath}
              fill="none"
              stroke="#059669"
              strokeWidth="2"
              strokeDasharray="6 4"
              strokeLinejoin="round"
            />
          )}

          {showInterest && (
            <path
              d={interestPath}
              fill="none"
              stroke="#d97706"
              strokeWidth="2"
              strokeDasharray="3 3"
              strokeLinejoin="round"
            />
          )}

          {hoveredIdx !== null && (
            <line
              x1={xForIndex(hoveredIdx)}
              y1={PAD.top}
              x2={xForIndex(hoveredIdx)}
              y2={PAD.top + plotH}
              stroke="#94a3b8"
              strokeDasharray="3 3"
            />
          )}

          {series.map((pt, idx) => {
            const cx = xForIndex(idx);
            const cy = yForValue(pt.principalRemaining);
            const isHovered = hoveredIdx === idx;
            const prevX = idx === 0 ? PAD.left : (xForIndex(idx - 1) + cx) / 2;
            const nextX =
              idx === series.length - 1 ? PAD.left + plotW : (cx + xForIndex(idx + 1)) / 2;
            return (
              <g key={`${pt.date}-${pt.kind}-${idx}`}>
                <circle
                  cx={cx}
                  cy={cy}
                  r={isHovered ? 6 : pt.kind === 'baseline' ? 5 : 3.5}
                  fill={pt.kind === 'baseline' ? '#d97706' : '#78350f'}
                  stroke="#ffffff"
                  strokeWidth="1.5"
                />
                {showPayments && pt.cumulativePayments > 0 && (
                  <circle
                    cx={cx}
                    cy={yForValue(pt.cumulativePayments)}
                    r={isHovered ? 5 : 3}
                    fill="#059669"
                    stroke="#ffffff"
                    strokeWidth="1.5"
                  />
                )}
                <rect
                  x={prevX}
                  y={PAD.top}
                  width={Math.max(1, nextX - prevX)}
                  height={plotH}
                  fill="transparent"
                  style={{ cursor: 'pointer' }}
                  onMouseEnter={() => setHoveredIdx(idx)}
                />
              </g>
            );
          })}
        </svg>

        <div
          className={`loan-chart-tooltip ${activePoint ? '' : 'loan-chart-tooltip-idle'}`}
          aria-live="polite"
        >
          {activePoint ? (
            <>
              <div className="loan-tooltip-header">
                <strong>{activePoint.date}</strong>
                <span className="text-muted">{activePoint.label}</span>
              </div>
              <div className="loan-tooltip-metrics">
                <span>
                  Principal: <strong>{formatCurrency(activePoint.principalRemaining)}</strong>
                </span>
                {activePoint.paymentAmount > 0 && (
                  <span>
                    Payment: <strong>{formatCurrency(activePoint.paymentAmount)}</strong>
                  </span>
                )}
                {showPayments && (
                  <span>
                    Cumulative Paid: <strong>{formatCurrency(activePoint.cumulativePayments)}</strong>
                  </span>
                )}
                {showInterest && (
                  <span>
                    Observed Interest:{' '}
                    <strong>{formatCurrency(activePoint.cumulativeObservedInterest)}</strong>
                  </span>
                )}
              </div>
            </>
          ) : (
            <span className="text-muted">
              Hover over the chart to inspect principal, payments, and observed interest by date.
            </span>
          )}
        </div>
      </div>
    </section>
  );
}
