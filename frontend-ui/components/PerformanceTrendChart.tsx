'use client';

import { useState, useMemo, useRef, useEffect } from 'react';
import type { AccountSnapshotFlow } from '../lib/types';
import {
  RollupPeriod,
  selectHighlightPoints,
  formatRollupXAxisLabel,
} from '../lib/accountTrend';
import { buildWorthPerformanceSeries } from '../lib/snapshotFlows';
import { formatCurrency, formatDateDisplay } from '../lib/formatters';
import {
  PERF_PAD_LEFT,
  PERF_PAD_RIGHT,
  PERF_PAD_TOP,
  PERF_PLOT_HEIGHT,
  PERF_SVG_HEIGHT,
  PERF_SVG_WIDTH,
  computePerformanceChartGeometry,
  computePerformanceMetrics,
  filterWorthPointsByRange,
  type DatedWorthPoint,
  type PerformanceChartMode,
  type PerformanceRangeFilter,
} from '../lib/performanceChart';

export interface PerformanceChartCopy {
  titleBase: string;
  titleWithFlows: string;
  subtitleBase: string;
  subtitleWithFlows: string;
  subtitleGainLoss: string;
  initialLabel: string;
  latestLabel: string;
  netTrendLabel: string;
  recordedRangeLabel: string;
  worthLegendLabel: string;
  pointUnitLabel: string;
  emptyTitle: string;
  emptyMessage: string;
  singleDailyHint: string;
}

export interface PerformanceTrendChartProps {
  points: DatedWorthPoint[];
  flows?: AccountSnapshotFlow[];
  accentColor: string;
  investedColor: string;
  gradientPrefix: string;
  enableRollup?: boolean;
  rangeOptions?: { value: PerformanceRangeFilter; label: string }[];
  copy: PerformanceChartCopy;
}

const ROLLUP_OPTIONS: { value: RollupPeriod; label: string }[] = [
  { value: 'daily', label: 'Daily' },
  { value: 'weekly', label: 'Weekly' },
  { value: 'monthly', label: 'Monthly' },
  { value: 'yearly', label: 'Yearly' },
];

const DEFAULT_RANGE_OPTIONS: { value: PerformanceRangeFilter; label: string }[] = [
  { value: 'all', label: 'All Time' },
  { value: '1y', label: '1 Year' },
  { value: '90d', label: '90 Days' },
  { value: '60d', label: '60 Days' },
  { value: '30d', label: '30 Days' },
];

export function PerformanceTrendChart({
  points,
  flows = [],
  accentColor,
  investedColor,
  gradientPrefix,
  enableRollup = false,
  rangeOptions = DEFAULT_RANGE_OPTIONS,
  copy,
}: PerformanceTrendChartProps) {
  const [hoveredIndex, setHoveredIndex] = useState<number | null>(null);
  const [rangeFilter, setRangeFilter] = useState<PerformanceRangeFilter>('all');
  const [rollupPeriod, setRollupPeriod] = useState<RollupPeriod>('daily');
  const [chartMode, setChartMode] = useState<PerformanceChartMode>('worth_vs_invested');
  const [svgRenderedWidth, setSvgRenderedWidth] = useState<number>(PERF_SVG_WIDTH);
  const svgRef = useRef<SVGSVGElement>(null);

  const hasFlows = flows.length > 0;
  const effectiveMode: PerformanceChartMode = hasFlows ? chartMode : 'worth_vs_invested';
  const effectiveRollup: RollupPeriod = enableRollup ? rollupPeriod : 'daily';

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
  }, [points.length, flows.length, rangeFilter, effectiveRollup, effectiveMode]);

  const sorted = useMemo(
    () => [...points].sort((a, b) => a.date.localeCompare(b.date)),
    [points]
  );

  const rangeFiltered = useMemo(
    () => filterWorthPointsByRange(sorted, rangeFilter),
    [sorted, rangeFilter]
  );

  // Cumulative flows include all flows on or before each valuation date even when range-filtered
  const series = useMemo(
    () => buildWorthPerformanceSeries(rangeFiltered, flows, effectiveRollup),
    [rangeFiltered, flows, effectiveRollup]
  );

  const metrics = useMemo(
    () => computePerformanceMetrics(series, effectiveMode),
    [series, effectiveMode]
  );

  const chartData = useMemo(
    () => computePerformanceChartGeometry(series, effectiveMode, hasFlows, accentColor),
    [series, effectiveMode, hasFlows, accentColor]
  );

  const highlightPoints = useMemo(() => {
    if (!chartData) return [];
    const minGapSvgUnits = Math.max(10, 10 * (PERF_SVG_WIDTH / Math.max(svgRenderedWidth, 1)));
    return selectHighlightPoints(chartData.points, minGapSvgUnits, (pt) => pt.primaryVal);
  }, [chartData, svgRenderedWidth]);

  const activePoint = hoveredIndex !== null && chartData ? chartData.points[hoveredIndex] : null;
  const gradientId =
    effectiveMode === 'gain_loss'
      ? chartData && chartData.strokeColor === '#ef4444'
        ? `${gradientPrefix}LossGradient`
        : `${gradientPrefix}GainGradient`
      : `${gradientPrefix}TrendGradient`;

  const subtitle =
    effectiveMode === 'gain_loss'
      ? copy.subtitleGainLoss
      : effectiveRollup === 'daily'
      ? hasFlows
        ? copy.subtitleWithFlows
        : copy.subtitleBase
      : `Average valuation rolled up ${effectiveRollup}`;

  const bucketCaption =
    effectiveRollup === 'daily'
      ? `${series.length} ${copy.pointUnitLabel}`
      : `${series.length} ${effectiveRollup} buckets`;

  return (
    <div className="trend-graph-section">
      <div className="graph-controls-row">
        <div>
          <h3 className="graph-title">
            {effectiveMode === 'gain_loss'
              ? 'Net Gain / Loss Over Time'
              : hasFlows
              ? copy.titleWithFlows
              : copy.titleBase}
          </h3>
          <p className="graph-subtitle">{subtitle}</p>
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

          {enableRollup && (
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
          )}

          <div className="graph-range-pills" role="group" aria-label="Timeframe filter">
            {rangeOptions.map((opt) => (
              <button
                key={opt.value}
                type="button"
                className={`pill-btn ${rangeFilter === opt.value ? 'active' : ''}`}
                onClick={() => {
                  setHoveredIndex(null);
                  setRangeFilter(opt.value);
                }}
              >
                {opt.label}
              </button>
            ))}
          </div>
        </div>
      </div>

      {metrics && (
        <div className="graph-metrics-grid">
          {hasFlows ? (
            <>
              <div className="metric-tile">
                <span className="metric-label">{copy.latestLabel}</span>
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
                <span className="metric-sub">{bucketCaption}</span>
              </div>
            </>
          ) : (
            <>
              <div className="metric-tile">
                <span className="metric-label">{copy.initialLabel}</span>
                <span className="metric-val">{formatCurrency(metrics.first.worth)}</span>
                <span className="metric-sub">{metrics.first.date}</span>
              </div>

              <div className="metric-tile">
                <span className="metric-label">{copy.latestLabel}</span>
                <span className="metric-val">{formatCurrency(metrics.latest.worth)}</span>
                <span className="metric-sub">{metrics.latest.date}</span>
              </div>

              <div className="metric-tile">
                <span className="metric-label">{copy.netTrendLabel}</span>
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
                <span className="metric-label">{copy.recordedRangeLabel}</span>
                <span className="metric-val">
                  {formatCurrency(metrics.minVal)} - {formatCurrency(metrics.maxVal)}
                </span>
                <span className="metric-sub">{bucketCaption}</span>
              </div>
            </>
          )}
        </div>
      )}

      {hasFlows && series.length >= 2 && (
        <div className="snapshot-chart-legend">
          {effectiveMode === 'worth_vs_invested' ? (
            <>
              <span className="legend-item">
                <span className="legend-swatch" style={{ borderTopColor: accentColor }} />
                {copy.worthLegendLabel}
              </span>
              <span className="legend-item">
                <span
                  className="legend-swatch"
                  style={{ borderTopColor: investedColor, borderTopStyle: 'dashed' }}
                />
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

      {sorted.length === 0 ? (
        <div className="graph-empty-card">
          <div className="graph-empty-icon">📈</div>
          <h4>{copy.emptyTitle}</h4>
          <p>{copy.emptyMessage}</p>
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
              {effectiveRollup === 'daily'
                ? `Recorded on ${formatDateDisplay(series[0].date)}`
                : `${series[0].periodLabel} (avg of ${series[0].sampleCount})`}
            </span>
          </div>
          <p className="single-subtext">
            {effectiveRollup === 'daily'
              ? copy.singleDailyHint
              : 'Need at least two rolled-up periods to generate a continuous trend line.'}
          </p>
        </div>
      ) : chartData ? (
        <div className="graph-canvas-wrapper">
          {activePoint && (
            <div
              className={`graph-floating-tooltip ${activePoint.y < 110 ? 'tooltip-below' : ''}`}
              style={{
                left: `${(activePoint.x / PERF_SVG_WIDTH) * 100}%`,
                top: `${(activePoint.y / PERF_SVG_HEIGHT) * 100}%`,
              }}
            >
              <div className="tooltip-date">
                {effectiveRollup === 'daily'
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
                  ) : effectiveRollup !== 'daily' ? (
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
            viewBox={`0 0 ${PERF_SVG_WIDTH} ${PERF_SVG_HEIGHT}`}
            preserveAspectRatio="none"
          >
            <defs>
              <linearGradient id={`${gradientPrefix}TrendGradient`} x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor={accentColor} stopOpacity="0.28" />
                <stop offset="100%" stopColor={accentColor} stopOpacity="0.01" />
              </linearGradient>
              <linearGradient id={`${gradientPrefix}GainGradient`} x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor="#10b981" stopOpacity="0.25" />
                <stop offset="100%" stopColor="#10b981" stopOpacity="0.02" />
              </linearGradient>
              <linearGradient id={`${gradientPrefix}LossGradient`} x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor="#ef4444" stopOpacity="0.04" />
                <stop offset="100%" stopColor="#ef4444" stopOpacity="0.24" />
              </linearGradient>
            </defs>

            {chartData.gridLines.map((gl, i) => (
              <g key={i}>
                <line
                  x1={PERF_PAD_LEFT}
                  y1={gl.y}
                  x2={PERF_SVG_WIDTH - PERF_PAD_RIGHT}
                  y2={gl.y}
                  stroke="#e2e8f0"
                  strokeWidth="1"
                  strokeDasharray="4 4"
                />
                <text
                  x={PERF_PAD_LEFT - 10}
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

            {effectiveMode === 'gain_loss' && chartData.zeroY !== null && (
              <line
                x1={PERF_PAD_LEFT}
                y1={chartData.zeroY}
                x2={PERF_SVG_WIDTH - PERF_PAD_RIGHT}
                y2={chartData.zeroY}
                stroke="#64748b"
                strokeWidth="1.5"
                strokeDasharray="6 4"
              />
            )}

            <path d={chartData.areaPath} fill={`url(#${gradientId})`} />

            {chartData.investedPath && (
              <path
                d={chartData.investedPath}
                fill="none"
                stroke={investedColor}
                strokeWidth="2.5"
                strokeDasharray="6 5"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            )}

            <path
              d={chartData.linePath}
              fill="none"
              stroke={chartData.strokeColor}
              strokeWidth="3.5"
              strokeLinecap="round"
              strokeLinejoin="round"
            />

            {highlightPoints.map((pt) => {
              const isHovered = hoveredIndex === pt.index;
              return (
                <g
                  key={`${pt.point.date}-${pt.index}`}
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
                      fill={investedColor}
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

            <line
              x1={PERF_PAD_LEFT}
              y1={PERF_PAD_TOP + PERF_PLOT_HEIGHT}
              x2={PERF_SVG_WIDTH - PERF_PAD_RIGHT}
              y2={PERF_PAD_TOP + PERF_PLOT_HEIGHT}
              stroke="#cbd5e1"
              strokeWidth="1.5"
            />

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
                  key={`lbl-${pt.point.date}-${i}`}
                  x={pt.x}
                  y={PERF_PAD_TOP + PERF_PLOT_HEIGHT + 20}
                  textAnchor="middle"
                  fontSize="11"
                  fill="#64748b"
                  fontFamily="inherit"
                >
                  {enableRollup
                    ? formatRollupXAxisLabel(pt.point.date, effectiveRollup)
                    : pt.point.date.slice(5)}
                </text>
              );
            })}
          </svg>
        </div>
      ) : null}
    </div>
  );
}
