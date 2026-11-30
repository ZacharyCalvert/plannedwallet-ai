'use client';

import { useState, useMemo, useRef, useEffect } from 'react';
import { AccountSnapshot, AccountSnapshotFlow } from '../lib/types';
import {
  RollupPeriod,
  selectHighlightPoints,
  formatRollupXAxisLabel,
} from '../lib/accountTrend';
import {
  buildSnapshotPerformanceSeries,
  sortAccountSnapshots,
} from '../lib/snapshotFlows';

interface SnapshotTrendGraphProps {
  snapshots: AccountSnapshot[];
  flows?: AccountSnapshotFlow[];
}

type ChartMode = 'worth_vs_invested' | 'gain_loss';

const ROLLUP_OPTIONS: { value: RollupPeriod; label: string }[] = [
  { value: 'daily', label: 'Daily' },
  { value: 'weekly', label: 'Weekly' },
  { value: 'monthly', label: 'Monthly' },
  { value: 'yearly', label: 'Yearly' },
];

function formatCurrency(val: number): string {
  const isNegative = val < 0;
  const abs = Math.abs(val);
  const formatted = new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
  }).format(abs);
  return isNegative ? `-${formatted}` : formatted;
}

function formatDateDisplay(isoDate: string): string {
  if (!isoDate) return '';
  const [y, m, d] = isoDate.split('-');
  const dateObj = new Date(parseInt(y, 10), parseInt(m, 10) - 1, parseInt(d, 10));
  return dateObj.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
}

export function SnapshotTrendGraph({ snapshots, flows = [] }: SnapshotTrendGraphProps) {
  const [hoveredIndex, setHoveredIndex] = useState<number | null>(null);
  const [rangeFilter, setRangeFilter] = useState<'all' | '30d' | '60d' | '90d' | '1y'>('all');
  const [rollupPeriod, setRollupPeriod] = useState<RollupPeriod>('daily');
  const [chartMode, setChartMode] = useState<ChartMode>('worth_vs_invested');
  const [svgRenderedWidth, setSvgRenderedWidth] = useState<number>(840);
  const svgRef = useRef<SVGSVGElement>(null);

  const hasFlows = flows.length > 0;
  const effectiveMode: ChartMode = hasFlows ? chartMode : 'worth_vs_invested';

  useEffect(() => {
    const el = svgRef.current;
    if (!el || typeof ResizeObserver === 'undefined') return;
    const updateWidth = () => {
      if (el.clientWidth > 0) setSvgRenderedWidth(el.clientWidth);
    };
    updateWidth();
    const observer = new ResizeObserver(updateWidth);
    observer.observe(el);
    return () => observer.disconnect();
  }, [snapshots.length, flows.length, rangeFilter, rollupPeriod, effectiveMode]);

  const sorted = useMemo(() => sortAccountSnapshots(snapshots), [snapshots]);

  const rangeFiltered = useMemo(() => {
    if (rangeFilter === 'all' || sorted.length === 0) return sorted;
    const latestDate = new Date(sorted[sorted.length - 1].snapshot_date);
    let daysToSubtract = 30;
    if (rangeFilter === '60d') daysToSubtract = 60;
    if (rangeFilter === '90d') daysToSubtract = 90;
    if (rangeFilter === '1y') daysToSubtract = 365;

    const cutoff = new Date(latestDate);
    cutoff.setDate(cutoff.getDate() - daysToSubtract);
    const cutoffStr = cutoff.toISOString().split('T')[0];

    const result = sorted.filter((s) => s.snapshot_date >= cutoffStr);
    return result.length > 0 ? result : sorted;
  }, [sorted, rangeFilter]);

  // Cumulative flows include all flows on or before each snapshot date even when range-filtered
  const series = useMemo(
    () => buildSnapshotPerformanceSeries(rangeFiltered, flows, rollupPeriod),
    [rangeFiltered, flows, rollupPeriod]
  );

  const metrics = useMemo(() => {
    if (series.length === 0) return null;
    const first = series[0];
    const latest = series[series.length - 1];
    const change = latest.worth - first.worth;
    const pctChange = first.worth !== 0 ? (change / Math.abs(first.worth)) * 100 : 0;

    let minVal = effectiveMode === 'gain_loss' ? series[0].gainLoss : series[0].worth;
    let maxVal = minVal;
    for (const s of series) {
      const v = effectiveMode === 'gain_loss' ? s.gainLoss : s.worth;
      if (v < minVal) minVal = v;
      if (v > maxVal) maxVal = v;
    }

    return { first, latest, change, pctChange, minVal, maxVal };
  }, [series, effectiveMode]);

  const svgWidth = 840;
  const svgHeight = 340;
  const padLeft = 85;
  const padRight = 45;
  const padTop = 30;
  const padBottom = 45;
  const plotWidth = svgWidth - padLeft - padRight;
  const plotHeight = svgHeight - padTop - padBottom;

  const chartData = useMemo(() => {
    if (series.length === 0) return null;

    let minVal = effectiveMode === 'gain_loss' ? series[0].gainLoss : series[0].worth;
    let maxVal = minVal;
    for (const s of series) {
      if (effectiveMode === 'gain_loss') {
        if (s.gainLoss < minVal) minVal = s.gainLoss;
        if (s.gainLoss > maxVal) maxVal = s.gainLoss;
      } else {
        if (s.worth < minVal) minVal = s.worth;
        if (s.worth > maxVal) maxVal = s.worth;
        if (hasFlows) {
          if (s.netInvested < minVal) minVal = s.netInvested;
          if (s.netInvested > maxVal) maxVal = s.netInvested;
        }
      }
    }
    if (effectiveMode === 'gain_loss') {
      if (minVal > 0) minVal = 0;
      if (maxVal < 0) maxVal = 0;
    }

    let yMin = minVal;
    let yMax = maxVal;
    if (yMin === yMax) {
      yMin = minVal > 0 ? minVal * 0.9 : minVal - 100;
      yMax = maxVal > 0 ? maxVal * 1.1 : maxVal + 100;
    } else {
      const margin = (maxVal - minVal) * 0.12;
      yMin = minVal - margin;
      yMax = maxVal + margin;
    }

    const yRange = yMax - yMin;
    const toY = (val: number) => padTop + plotHeight - ((val - yMin) / (yRange || 1)) * plotHeight;

    const firstTime = new Date(series[0].date).getTime();
    const lastTime = new Date(series[series.length - 1].date).getTime();
    const timeSpan = lastTime - firstTime;

    const points = series.map((s, idx) => {
      let x = padLeft;
      if (series.length === 1) {
        x = padLeft + plotWidth / 2;
      } else if (timeSpan > 0) {
        const t = new Date(s.date).getTime();
        x = padLeft + ((t - firstTime) / timeSpan) * plotWidth;
      } else {
        x = padLeft + (idx / (series.length - 1)) * plotWidth;
      }

      const primaryVal = effectiveMode === 'gain_loss' ? s.gainLoss : s.worth;
      return {
        x,
        y: toY(primaryVal),
        investedY: toY(s.netInvested),
        primaryVal,
        point: s,
        index: idx,
      };
    });

    const linePath = points.reduce(
      (acc, pt, i) => `${acc} ${i === 0 ? 'M' : 'L'} ${pt.x.toFixed(1)} ${pt.y.toFixed(1)}`,
      ''
    );

    const investedPath =
      hasFlows && effectiveMode === 'worth_vs_invested'
        ? points.reduce(
            (acc, pt, i) =>
              `${acc} ${i === 0 ? 'M' : 'L'} ${pt.x.toFixed(1)} ${pt.investedY.toFixed(1)}`,
            ''
          )
        : '';

    const firstPt = points[0];
    const lastPt = points[points.length - 1];
    const zeroY = yMin <= 0 && yMax >= 0 ? toY(0) : null;
    const baselineY =
      effectiveMode === 'gain_loss' && zeroY !== null ? zeroY : padTop + plotHeight;
    const areaPath = `${linePath} L ${lastPt.x.toFixed(1)} ${baselineY.toFixed(1)} L ${firstPt.x.toFixed(1)} ${baselineY.toFixed(1)} Z`;

    const gridLines = [0, 0.333, 0.666, 1].map((ratio) => {
      const val = yMin + ratio * yRange;
      const y = padTop + plotHeight - ratio * plotHeight;
      return { y, val };
    });

    const latestGain = series[series.length - 1].gainLoss;
    const strokeColor =
      effectiveMode === 'gain_loss' ? (latestGain >= 0 ? '#10b981' : '#ef4444') : '#7c3aed';

    return { points, linePath, investedPath, areaPath, gridLines, zeroY, strokeColor };
  }, [series, effectiveMode, hasFlows, padLeft, padRight, padTop, padBottom, plotWidth, plotHeight]);

  const highlightPoints = useMemo(() => {
    if (!chartData) return [];
    const minGapSvgUnits = Math.max(10, 10 * (svgWidth / Math.max(svgRenderedWidth, 1)));
    return selectHighlightPoints(chartData.points, minGapSvgUnits, (pt) => pt.primaryVal);
  }, [chartData, svgRenderedWidth]);

  const activePoint = hoveredIndex !== null && chartData ? chartData.points[hoveredIndex] : null;
  const gradientId =
    effectiveMode === 'gain_loss'
      ? chartData && chartData.strokeColor === '#ef4444'
        ? 'snapshotLossGradient'
        : 'snapshotGainGradient'
      : 'trendGradient';

  return (
    <div className="trend-graph-section">
      {/* Header and Filter Buttons */}
      <div className="graph-controls-row">
        <div>
          <h3 className="graph-title">
            {effectiveMode === 'gain_loss'
              ? 'Net Gain / Loss Over Time'
              : hasFlows
              ? 'Account Worth vs. Net Invested'
              : 'Account Value Over Time'}
          </h3>
          <p className="graph-subtitle">
            {effectiveMode === 'gain_loss'
              ? 'Cumulative gain or loss evaluated at each snapshot date (including withdrawals)'
              : rollupPeriod === 'daily'
              ? hasFlows
                ? 'Point-in-time valuations compared against cumulative net cash contributed'
                : 'Visual progression of manual point-in-time valuations'
              : `Average valuation rolled up ${rollupPeriod}`}
          </p>
        </div>
        <div className="graph-pills-cluster">
          {hasFlows && (
            <div className="graph-range-pills" role="group" aria-label="Chart view mode">
              <button
                type="button"
                className={`pill-btn ${effectiveMode === 'worth_vs_invested' ? 'active' : ''}`}
                onClick={() => {
                  setHoveredIndex(null);
                  setChartMode('worth_vs_invested');
                }}
              >
                Worth vs. Invested
              </button>
              <button
                type="button"
                className={`pill-btn ${effectiveMode === 'gain_loss' ? 'active' : ''}`}
                onClick={() => {
                  setHoveredIndex(null);
                  setChartMode('gain_loss');
                }}
              >
                Net Gain / Loss
              </button>
            </div>
          )}

          <div className="graph-range-pills" role="group" aria-label="Rollup period">
            {ROLLUP_OPTIONS.map((opt) => (
              <button
                key={opt.value}
                type="button"
                className={`pill-btn ${rollupPeriod === opt.value ? 'active' : ''}`}
                onClick={() => {
                  setHoveredIndex(null);
                  setRollupPeriod(opt.value);
                }}
              >
                {opt.label}
              </button>
            ))}
          </div>

          <div className="graph-range-pills" role="group" aria-label="Timeframe filter">
            <button
              type="button"
              className={`pill-btn ${rangeFilter === 'all' ? 'active' : ''}`}
              onClick={() => {
                setHoveredIndex(null);
                setRangeFilter('all');
              }}
            >
              All Time
            </button>
            <button
              type="button"
              className={`pill-btn ${rangeFilter === '1y' ? 'active' : ''}`}
              onClick={() => {
                setHoveredIndex(null);
                setRangeFilter('1y');
              }}
            >
              1 Year
            </button>
            <button
              type="button"
              className={`pill-btn ${rangeFilter === '90d' ? 'active' : ''}`}
              onClick={() => {
                setHoveredIndex(null);
                setRangeFilter('90d');
              }}
            >
              90 Days
            </button>
            <button
              type="button"
              className={`pill-btn ${rangeFilter === '60d' ? 'active' : ''}`}
              onClick={() => {
                setHoveredIndex(null);
                setRangeFilter('60d');
              }}
            >
              60 Days
            </button>
            <button
              type="button"
              className={`pill-btn ${rangeFilter === '30d' ? 'active' : ''}`}
              onClick={() => {
                setHoveredIndex(null);
                setRangeFilter('30d');
              }}
            >
              30 Days
            </button>
          </div>
        </div>
      </div>

      {/* Metric Tiles */}
      {metrics && (
        <div className="graph-metrics-grid">
          {hasFlows ? (
            <>
              <div className="metric-tile">
                <span className="metric-label">Latest Valuation</span>
                <span className="metric-val">{formatCurrency(metrics.latest.worth)}</span>
                <span className="metric-sub">{metrics.latest.date}</span>
              </div>

              <div className="metric-tile">
                <span className="metric-label">Net Contributed</span>
                <span className="metric-val">{formatCurrency(metrics.latest.netInvested)}</span>
                <span className="metric-sub">
                  +{formatCurrency(metrics.latest.totalIn)} in / −{formatCurrency(metrics.latest.totalOut)} out
                </span>
              </div>

              <div className="metric-tile">
                <span className="metric-label">Net Gain / Loss</span>
                <span
                  className={`metric-val ${
                    metrics.latest.gainLoss >= 0 ? 'text-positive' : 'text-negative'
                  }`}
                >
                  {metrics.latest.gainLoss >= 0 ? '+' : ''}
                  {formatCurrency(metrics.latest.gainLoss)}
                </span>
                <span className="metric-sub">
                  {metrics.latest.returnPct !== null
                    ? `${metrics.latest.returnPct >= 0 ? '+' : ''}${metrics.latest.returnPct.toFixed(2)}% on ${formatCurrency(metrics.latest.totalIn)} in`
                    : 'No money-in basis'}
                </span>
              </div>

              <div className="metric-tile">
                <span className="metric-label">
                  {effectiveMode === 'gain_loss' ? 'Gain/Loss Range' : 'Valuation Range'}
                </span>
                <span className="metric-val">
                  {formatCurrency(metrics.minVal)} - {formatCurrency(metrics.maxVal)}
                </span>
                <span className="metric-sub">
                  {series.length} {rollupPeriod === 'daily' ? 'total points' : `${rollupPeriod} buckets`}
                </span>
              </div>
            </>
          ) : (
            <>
              <div className="metric-tile">
                <span className="metric-label">Initial Valuation</span>
                <span className="metric-val">{formatCurrency(metrics.first.worth)}</span>
                <span className="metric-sub">{metrics.first.date}</span>
              </div>

              <div className="metric-tile">
                <span className="metric-label">Latest Valuation</span>
                <span className="metric-val">{formatCurrency(metrics.latest.worth)}</span>
                <span className="metric-sub">{metrics.latest.date}</span>
              </div>

              <div className="metric-tile">
                <span className="metric-label">Net Trend</span>
                <span
                  className={`metric-val ${
                    metrics.change >= 0 ? 'text-positive' : 'text-negative'
                  }`}
                >
                  {metrics.change >= 0 ? '+' : ''}
                  {formatCurrency(metrics.change)}
                </span>
                <span className="metric-sub">
                  {metrics.pctChange >= 0 ? '+' : ''}
                  {metrics.pctChange.toFixed(2)}% over period
                </span>
              </div>

              <div className="metric-tile">
                <span className="metric-label">Recorded Range</span>
                <span className="metric-val">
                  {formatCurrency(metrics.minVal)} - {formatCurrency(metrics.maxVal)}
                </span>
                <span className="metric-sub">
                  {series.length} {rollupPeriod === 'daily' ? 'total points' : `${rollupPeriod} buckets`}
                </span>
              </div>
            </>
          )}
        </div>
      )}

      {/* Series Legend for Dual Overlay */}
      {hasFlows && series.length >= 2 && (
        <div className="snapshot-chart-legend">
          {effectiveMode === 'worth_vs_invested' ? (
            <>
              <span className="legend-item">
                <span className="legend-swatch legend-swatch-worth" />
                Account Worth
              </span>
              <span className="legend-item">
                <span className="legend-swatch legend-swatch-invested" />
                Net Invested
              </span>
            </>
          ) : (
            <>
              <span className="legend-item">
                <span
                  className={`legend-swatch ${
                    chartData && chartData.strokeColor === '#ef4444'
                      ? 'legend-swatch-loss'
                      : 'legend-swatch-gain'
                  }`}
                />
                Net Gain / Loss
              </span>
              <span className="legend-item">
                <span className="legend-swatch legend-swatch-zero" />
                Break-Even ($0)
              </span>
            </>
          )}
        </div>
      )}

      {/* Graph Area */}
      {sorted.length === 0 ? (
        <div className="graph-empty-card">
          <div className="graph-empty-icon">📈</div>
          <h4>No Valuations Recorded</h4>
          <p>Switch to the Snapshots tab to record account values and trend your portfolio over time.</p>
        </div>
      ) : series.length === 1 ? (
        <div className="graph-single-card">
          <div className="graph-single-callout">
            <span className="single-val">
              {effectiveMode === 'gain_loss'
                ? `${series[0].gainLoss >= 0 ? '+' : ''}${formatCurrency(series[0].gainLoss)}`
                : formatCurrency(series[0].worth)}
            </span>
            <span className="single-date">
              {rollupPeriod === 'daily'
                ? `Recorded on ${formatDateDisplay(series[0].date)}`
                : `${series[0].periodLabel} (avg of ${series[0].sampleCount})`}
            </span>
          </div>
          <p className="single-subtext">
            {rollupPeriod === 'daily'
              ? 'Add at least two snapshots on different dates to generate a continuous trend line.'
              : 'Need at least two rolled-up periods to generate a continuous trend line.'}
          </p>
        </div>
      ) : chartData ? (
        <div className="graph-canvas-wrapper">
          {/* Floating Tooltip Display */}
          {activePoint && (
            <div
              className={`graph-floating-tooltip ${activePoint.y < 110 ? 'tooltip-below' : ''}`}
              style={{
                left: `${(activePoint.x / svgWidth) * 100}%`,
                top: `${(activePoint.y / svgHeight) * 100}%`,
              }}
            >
              <div className="tooltip-date">
                {rollupPeriod === 'daily'
                  ? formatDateDisplay(activePoint.point.date)
                  : activePoint.point.periodLabel}
              </div>
              {effectiveMode === 'gain_loss' ? (
                <>
                  <div className="tooltip-value">
                    {activePoint.point.gainLoss >= 0 ? '+' : ''}
                    {formatCurrency(activePoint.point.gainLoss)}
                    {activePoint.point.returnPct !== null
                      ? ` (${activePoint.point.returnPct >= 0 ? '+' : ''}${activePoint.point.returnPct.toFixed(1)}%)`
                      : ''}
                  </div>
                  <div className="tooltip-diff">
                    Worth: {formatCurrency(activePoint.point.worth)} · Invested:{' '}
                    {formatCurrency(activePoint.point.netInvested)}
                  </div>
                </>
              ) : (
                <>
                  <div className="tooltip-value">{formatCurrency(activePoint.point.worth)}</div>
                  {hasFlows ? (
                    <>
                      <div className="tooltip-diff">
                        Net Invested: {formatCurrency(activePoint.point.netInvested)}
                      </div>
                      <div className="tooltip-diff">
                        Gain/Loss: {activePoint.point.gainLoss >= 0 ? '+' : ''}
                        {formatCurrency(activePoint.point.gainLoss)}
                        {activePoint.point.returnPct !== null
                          ? ` (${activePoint.point.returnPct >= 0 ? '+' : ''}${activePoint.point.returnPct.toFixed(1)}%)`
                          : ''}
                      </div>
                    </>
                  ) : rollupPeriod !== 'daily' ? (
                    <div className="tooltip-diff">
                      Avg of {activePoint.point.sampleCount}{' '}
                      {activePoint.point.sampleCount === 1 ? 'snapshot' : 'snapshots'}
                    </div>
                  ) : (
                    activePoint.index > 0 && (
                      <div className="tooltip-diff">
                        {(() => {
                          const prev = chartData.points[activePoint.index - 1].point;
                          const diff = activePoint.point.worth - prev.worth;
                          const sign = diff >= 0 ? '+' : '';
                          return `${sign}${formatCurrency(diff)} from ${prev.date}`;
                        })()}
                      </div>
                    )
                  )}
                </>
              )}
            </div>
          )}

          <svg
            ref={svgRef}
            className="trend-svg"
            viewBox={`0 0 ${svgWidth} ${svgHeight}`}
            preserveAspectRatio="none"
          >
            <defs>
              <linearGradient id="trendGradient" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor="#7c3aed" stopOpacity="0.28" />
                <stop offset="100%" stopColor="#7c3aed" stopOpacity="0.01" />
              </linearGradient>
              <linearGradient id="snapshotGainGradient" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor="#10b981" stopOpacity="0.25" />
                <stop offset="100%" stopColor="#10b981" stopOpacity="0.02" />
              </linearGradient>
              <linearGradient id="snapshotLossGradient" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor="#ef4444" stopOpacity="0.04" />
                <stop offset="100%" stopColor="#ef4444" stopOpacity="0.24" />
              </linearGradient>
            </defs>

            {/* Grid Lines and Y-Axis Labels */}
            {chartData.gridLines.map((gl, i) => (
              <g key={i}>
                <line
                  x1={padLeft}
                  y1={gl.y}
                  x2={svgWidth - padRight}
                  y2={gl.y}
                  stroke="#e2e8f0"
                  strokeWidth="1"
                  strokeDasharray="4 4"
                />
                <text
                  x={padLeft - 10}
                  y={gl.y + 4}
                  textAnchor="end"
                  fontSize="11"
                  fill="#64748b"
                  fontFamily="inherit"
                >
                  {formatCurrency(gl.val)}
                </text>
              </g>
            ))}

            {/* Zero Reference Line in Net Gain/Loss mode */}
            {effectiveMode === 'gain_loss' && chartData.zeroY !== null && (
              <line
                x1={padLeft}
                y1={chartData.zeroY}
                x2={svgWidth - padRight}
                y2={chartData.zeroY}
                stroke="#64748b"
                strokeWidth="1.5"
                strokeDasharray="6 4"
              />
            )}

            {/* Gradient Area Fill */}
            <path d={chartData.areaPath} fill={`url(#${gradientId})`} />

            {/* Dashed Net Invested Overlay Line */}
            {chartData.investedPath && (
              <path
                d={chartData.investedPath}
                fill="none"
                stroke="#0284c7"
                strokeWidth="2.5"
                strokeDasharray="6 5"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            )}

            {/* Main Trend Polyline */}
            <path
              d={chartData.linePath}
              fill="none"
              stroke={chartData.strokeColor}
              strokeWidth="3.5"
              strokeLinecap="round"
              strokeLinejoin="round"
            />

            {/* Interactive Data Points */}
            {highlightPoints.map((pt) => {
              const isHovered = hoveredIndex === pt.index;
              return (
                <g
                  key={pt.point.date}
                  className="point-interactive-group"
                  onMouseEnter={() => setHoveredIndex(pt.index)}
                  onMouseLeave={() => setHoveredIndex(null)}
                >
                  <circle
                    cx={pt.x}
                    cy={pt.y}
                    r="18"
                    fill="#000000"
                    opacity="0"
                    pointerEvents="all"
                    className="point-hit-target"
                  />
                  {hasFlows && effectiveMode === 'worth_vs_invested' && isHovered && (
                    <circle
                      cx={pt.x}
                      cy={pt.investedY}
                      r={5}
                      fill="#0284c7"
                      stroke="#ffffff"
                      strokeWidth={2}
                      pointerEvents="none"
                    />
                  )}
                  <circle
                    cx={pt.x}
                    cy={pt.y}
                    r={isHovered ? 7 : 4.5}
                    fill={isHovered ? chartData.strokeColor : '#ffffff'}
                    stroke={chartData.strokeColor}
                    strokeWidth={isHovered ? 3 : 2}
                    pointerEvents="none"
                    className="point-circle"
                  />
                </g>
              );
            })}

            {/* X-Axis Baseline */}
            <line
              x1={padLeft}
              y1={padTop + plotHeight}
              x2={svgWidth - padRight}
              y2={padTop + plotHeight}
              stroke="#cbd5e1"
              strokeWidth="1.5"
            />

            {/* X-Axis Date Labels */}
            {chartData.points.map((pt, i) => {
              const total = chartData.points.length;
              const shouldShow =
                total <= 6 ||
                i === 0 ||
                i === total - 1 ||
                i === Math.floor(total / 2) ||
                i === Math.floor(total / 4) ||
                i === Math.floor((3 * total) / 4);

              if (!shouldShow) return null;

              return (
                <text
                  key={pt.point.date}
                  x={pt.x}
                  y={padTop + plotHeight + 20}
                  textAnchor="middle"
                  fontSize="11"
                  fill="#64748b"
                  fontFamily="inherit"
                >
                  {formatRollupXAxisLabel(pt.point.date, rollupPeriod)}
                </text>
              );
            })}
          </svg>
        </div>
      ) : null}
    </div>
  );
}
