'use client';

import { useMemo, useState } from 'react';
import type { BudgetDailyPoint, BudgetHistoryEntry } from '../../lib/budgetTypes';
import { formatCurrency, formatDateDisplay, formatYAxisCurrency } from '../../lib/formatters';

interface BudgetTrendChartProps {
  points: BudgetDailyPoint[];
  history: BudgetHistoryEntry[];
}

export function BudgetTrendChart({ points, history }: BudgetTrendChartProps) {
  const [hoveredIdx, setHoveredIdx] = useState<number | null>(null);

  const width = 760;
  const height = 270;
  const padLeft = 72;
  const padRight = 24;
  const padTop = 20;
  const padBottom = 38;
  const chartW = width - padLeft - padRight;
  const chartH = height - padTop - padBottom;

  const { minY, maxY, yTicks, xTickIndices, historyChangeDates } = useMemo(() => {
    const vals = points.map((p) => p.cumulative_variance);
    vals.push(0);
    let rawMin = Math.min(...vals);
    let rawMax = Math.max(...vals);
    if (rawMin === rawMax) {
      rawMin -= 50;
      rawMax += 50;
    } else {
      const pad = (rawMax - rawMin) * 0.12;
      rawMin = Math.min(0, rawMin - pad);
      rawMax = Math.max(0, rawMax + pad);
    }
    const ticks: number[] = [];
    for (let i = 0; i <= 4; i++) {
      ticks.push(rawMin + ((rawMax - rawMin) * i) / 4);
    }
    const xIdx: number[] = [];
    if (points.length === 1) {
      xIdx.push(0);
    } else if (points.length > 1) {
      const count = Math.min(6, points.length);
      for (let i = 0; i < count; i++) {
        xIdx.push(Math.round((i * (points.length - 1)) / (count - 1)));
      }
    }
    const changeDates = new Set<string>();
    for (let i = 1; i < history.length; i++) {
      changeDates.add(history[i].start_date);
    }
    return {
      minY: rawMin,
      maxY: rawMax,
      yTicks: ticks,
      xTickIndices: Array.from(new Set(xIdx)),
      historyChangeDates: changeDates,
    };
  }, [points, history]);

  if (points.length === 0) {
    return (
      <div className="info-box">
        <p>No daily budget data available yet for this window.</p>
      </div>
    );
  }

  const getX = (idx: number) =>
    points.length === 1 ? padLeft + chartW / 2 : padLeft + (idx / (points.length - 1)) * chartW;
  const getY = (val: number) =>
    padTop + chartH - ((val - minY) / (maxY - minY || 1)) * chartH;

  const pathD = points
    .map((p, idx) => `${idx === 0 ? 'M' : 'L'} ${getX(idx).toFixed(1)} ${getY(p.cumulative_variance).toFixed(1)}`)
    .join(' ');
  const zeroY = getY(0);
  const latestVal = points[points.length - 1].cumulative_variance;
  const strokeColor = latestVal >= 0 ? '#16a34a' : '#dc2626';
  const hovered = hoveredIdx !== null ? points[hoveredIdx] : null;

  return (
    <div className="trend-graph-card">
      <div
        className="trend-graph-header"
        style={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'flex-start',
          gap: '1rem',
          minHeight: '4.5rem',
          marginBottom: '0.5rem',
        }}
      >
        <div>
          <h3>Cumulative Savings / Overspend Trend</h3>
          <p className="text-muted font-sm">
            Running cumulative budget balance starting at $0.00 on day 1 of this window.
          </p>
        </div>
        <div
          className="text-sm"
          style={{
            textAlign: 'right',
            minHeight: '3.75rem',
            minWidth: '14rem',
            flexShrink: 0,
            pointerEvents: 'none',
          }}
        >
          {hovered ? (
            <>
              <div>
                <strong>{formatDateDisplay(hovered.date)}</strong>
              </div>
              <div>
                Spent {formatCurrency(hovered.spend)} / Limit {formatCurrency(hovered.daily_limit)}
              </div>
              <div className={hovered.cumulative_variance >= 0 ? 'text-success' : 'text-danger'}>
                Cumulative: {hovered.cumulative_variance >= 0 ? '+' : ''}
                {formatCurrency(hovered.cumulative_variance)}
              </div>
            </>
          ) : (
            <div className="text-muted font-sm" style={{ paddingTop: '0.25rem' }}>
              Hover a point to inspect daily details
            </div>
          )}
        </div>
      </div>

      <div className="graph-canvas-wrapper">
        <svg
          viewBox={`0 0 ${width} ${height}`}
          className="trend-svg"
          role="img"
          aria-label="Budget cumulative trend graph"
          onMouseLeave={() => setHoveredIdx(null)}
        >
          {yTicks.map((tick, i) => {
            const y = getY(tick);
            return (
              <g key={i} style={{ pointerEvents: 'none' }}>
                <line x1={padLeft} y1={y} x2={width - padRight} y2={y} stroke="#e2e8f0" strokeWidth="1" />
                <text x={padLeft - 8} y={y + 4} textAnchor="end" fontSize="11" fill="#64748b">
                  {formatYAxisCurrency(tick)}
                </text>
              </g>
            );
          })}

          <line
            x1={padLeft}
            y1={zeroY}
            x2={width - padRight}
            y2={zeroY}
            stroke="#475569"
            strokeWidth="1.5"
            strokeDasharray="4 4"
            style={{ pointerEvents: 'none' }}
          />

          {points.map((pt, idx) =>
            historyChangeDates.has(pt.date) ? (
              <line
                key={`hist-${pt.date}`}
                x1={getX(idx)}
                y1={padTop}
                x2={getX(idx)}
                y2={padTop + chartH}
                stroke="#94a3b8"
                strokeWidth="1"
                strokeDasharray="2 3"
                style={{ pointerEvents: 'none' }}
              />
            ) : null
          )}

          <path
            d={pathD}
            fill="none"
            stroke={strokeColor}
            strokeWidth="2.5"
            strokeLinejoin="round"
            style={{ pointerEvents: 'none' }}
          />

          {points.map((pt, idx) => {
            const cx = getX(idx);
            const cy = getY(pt.cumulative_variance);
            const isHovered = hoveredIdx === idx;
            const showDot = points.length <= 45 || isHovered;
            const prevX = idx > 0 ? getX(idx - 1) : padLeft;
            const nextX = idx < points.length - 1 ? getX(idx + 1) : width - padRight;
            const bandLeft = idx === 0 ? padLeft : (prevX + cx) / 2;
            const bandRight = idx === points.length - 1 ? width - padRight : (cx + nextX) / 2;
            return (
              <g key={pt.date}>
                {showDot && (
                  <circle
                    cx={cx}
                    cy={cy}
                    r={isHovered ? 5 : 3}
                    fill={pt.cumulative_variance >= 0 ? '#16a34a' : '#dc2626'}
                    stroke="#ffffff"
                    strokeWidth="1.5"
                    style={{ pointerEvents: 'none' }}
                  />
                )}
                <rect
                  x={bandLeft}
                  y={padTop}
                  width={Math.max(4, bandRight - bandLeft)}
                  height={chartH}
                  fill="transparent"
                  className="point-hit-target"
                  onMouseEnter={() => setHoveredIdx(idx)}
                />
              </g>
            );
          })}

          {xTickIndices.map((idx) => (
            <text
              key={idx}
              x={getX(idx)}
              y={height - 10}
              textAnchor="middle"
              fontSize="11"
              fill="#64748b"
              style={{ pointerEvents: 'none' }}
            >
              {points[idx].date.slice(5)}
            </text>
          ))}
        </svg>
      </div>
    </div>
  );
}
