'use client';

import { useState } from 'react';
import type { BudgetDailyPoint } from '../../lib/budgets';
import { formatCurrency, formatYAxisCurrency } from '../../lib/formatters';

interface BudgetSavingsChartProps {
  points: BudgetDailyPoint[];
}

export function BudgetSavingsChart({ points }: BudgetSavingsChartProps) {
  const [hoveredIdx, setHoveredIdx] = useState<number | null>(null);

  if (points.length === 0) {
    return <p className="text-muted">No days in selected window.</p>;
  }

  // Anchor at $0 start before Day 1 so the trend visibly starts from $0
  const chartValues = [0, ...points.map((p) => p.cumulativeSaved)];
  const minVal = Math.min(0, ...chartValues);
  const maxVal = Math.max(0, ...chartValues);
  const range = maxVal - minVal || 100;
  const padMin = minVal - range * 0.08;
  const padMax = maxVal + range * 0.08;
  const padRange = padMax - padMin || 1;

  const width = 760;
  const height = 240;
  const left = 68;
  const right = 20;
  const top = 16;
  const bottom = 32;
  const plotW = width - left - right;
  const plotH = height - top - bottom;

  const toX = (idx: number) => left + (idx / (chartValues.length - 1)) * plotW;
  const toY = (val: number) => top + ((padMax - val) / padRange) * plotH;

  const zeroY = toY(0);
  const topLabelY = top + 10;
  const bottomLabelY = height - bottom;
  const showTopLabel = Math.abs(zeroY - topLabelY) >= 16;
  const showBottomLabel = Math.abs(bottomLabelY - zeroY) >= 16;
  const colWidth = plotW / Math.max(1, chartValues.length - 1);

  const pathD = chartValues
    .map((val, i) => `${i === 0 ? 'M' : 'L'} ${toX(i).toFixed(1)} ${toY(val).toFixed(1)}`)
    .join(' ');

  const latestVal = chartValues[chartValues.length - 1];
  const lineColor = latestVal >= 0 ? '#15803d' : '#dc2626';
  const hoveredPoint = hoveredIdx !== null && hoveredIdx > 0 ? points[hoveredIdx - 1] : null;

  return (
    <div style={{ width: '100%' }}>
      <div style={{ minHeight: '1.5rem', marginBottom: '0.25rem', fontSize: '0.88rem', color: 'var(--muted)' }}>
        {hoveredPoint ? (
          <span>
            <strong>{hoveredPoint.date}</strong> &middot;{' '}
            {hoveredPoint.spend >= 0
              ? `Spent ${formatCurrency(hoveredPoint.spend)}`
              : `Net Credit +${formatCurrency(Math.abs(hoveredPoint.spend))}`}{' '}
            &middot; Day{' '}
            <span style={{ color: hoveredPoint.dailyDelta >= 0 ? '#15803d' : '#dc2626', fontWeight: 600 }}>
              {hoveredPoint.dailyDelta >= 0 ? '+' : ''}
              {formatCurrency(hoveredPoint.dailyDelta)}
            </span>{' '}
            &middot; Cumulative{' '}
            <strong style={{ color: hoveredPoint.cumulativeSaved >= 0 ? '#15803d' : '#dc2626' }}>
              {hoveredPoint.cumulativeSaved >= 0 ? '+' : ''}
              {formatCurrency(hoveredPoint.cumulativeSaved)}
            </strong>
          </span>
        ) : (
          <span>Hover over the chart to inspect daily spend and cumulative savings from $0.</span>
        )}
      </div>
      <svg
        viewBox={`0 0 ${width} ${height}`}
        style={{ width: '100%', height: 'auto', display: 'block' }}
        role="img"
        aria-label="Cumulative spend saved starting from $0"
        onMouseLeave={() => setHoveredIdx(null)}
      >
        <line x1={left} y1={zeroY} x2={width - right} y2={zeroY} stroke="#94a3b8" strokeDasharray="4 4" strokeWidth={1} />
        {showTopLabel && (
          <text x={left - 8} y={topLabelY} textAnchor="end" fontSize={11} fill="#64748b">
            {formatYAxisCurrency(padMax)}
          </text>
        )}
        <text x={left - 8} y={zeroY + 4} textAnchor="end" fontSize={11} fill="#475569" fontWeight={600}>
          $0
        </text>
        {showBottomLabel && (
          <text x={left - 8} y={bottomLabelY} textAnchor="end" fontSize={11} fill="#64748b">
            {formatYAxisCurrency(padMin)}
          </text>
        )}

        <path d={pathD} fill="none" stroke={lineColor} strokeWidth={2.5} strokeLinejoin="round" />

        {chartValues.map((val, idx) => {
          const rectX = Math.max(left, toX(idx) - colWidth / 2);
          const rectRight = Math.min(width - right, toX(idx) + colWidth / 2);
          const rectW = Math.max(2, rectRight - rectX);
          return (
            <g key={idx}>
              {idx > 0 && (
                <rect
                  x={rectX}
                  y={top}
                  width={rectW}
                  height={plotH}
                  fill="transparent"
                  onMouseEnter={() => setHoveredIdx(idx)}
                  style={{ cursor: 'pointer' }}
                />
              )}
              {(points.length <= 31 || hoveredIdx === idx) && (
                <circle
                  cx={toX(idx)}
                  cy={toY(val)}
                  r={hoveredIdx === idx ? 5 : 3}
                  fill={val >= 0 ? '#15803d' : '#dc2626'}
                  style={{ pointerEvents: 'none' }}
                />
              )}
            </g>
          );
        })}

        <text x={left} y={height - 8} textAnchor="start" fontSize={11} fill="#64748b">
          {points[0].date}
        </text>
        {points.length > 1 && (
          <text x={width - right} y={height - 8} textAnchor="end" fontSize={11} fill="#64748b">
            {points[points.length - 1].date}
          </text>
        )}
      </svg>
    </div>
  );
}
