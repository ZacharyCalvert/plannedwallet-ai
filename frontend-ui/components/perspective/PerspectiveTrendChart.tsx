'use client';

import { useEffect, useMemo, useState } from 'react';
import type { Asset, AssetValue, PerspectiveView, RecurringTransaction } from '../../lib/types';
import { fetchAssets, fetchAssetValues } from '../../lib/api';
import {
  assetsCatalogKey,
  assetValuesKey,
  peekAssetsCatalog,
  peekAssetValues,
  sessionDataCache,
} from '../../lib/dataCache';
import { formatCurrency, formatYAxisCurrency } from '../../lib/formatters';
import {
  BalanceRange,
  RollupPeriod,
  computeBalanceMetrics,
  computeYAxisScale,
  formatRollupXAxisLabel,
  rollupValuesByPeriod,
  selectHighlightPoints,
} from '../../lib/accountTrend';
import {
  buildNonOverlappingXAxisLabels,
  computeEffectiveRunwayStartBalance,
  computeRunwayProjection,
  filterPerspectiveTrendByRange,
  resolveRunwayStartDate,
} from '../../lib/perspectives';
import {
  computeAssetYAxisScale,
  convertRunwayToAssetUnits,
  convertTrendToAssetUnits,
  formatAssetUnitAmount,
  formatAssetYAxisTick,
} from '../../lib/perspectiveAssets';

interface PerspectiveTrendChartProps {
  perspectiveId: string;
  token: string;
  isSubscriber: boolean;
  view: PerspectiveView;
  linkedRecurring: RecurringTransaction[];
  disabledRecurringIds: Set<string>;
  hasEarmarkedBills: boolean;
  showEarmarks: boolean;
  togglingEarmarks: boolean;
  onQuickToggleEarmarks: (nextVal: boolean) => void;
  onToggleWhatIfRecurring: (id: string) => void;
}

const RANGE_OPTIONS: { value: BalanceRange; label: string }[] = [
  { value: 'all', label: 'All Time' },
  { value: '1y', label: '1 Year' },
  { value: '90d', label: '90 Days' },
  { value: '60d', label: '60 Days' },
  { value: '30d', label: '30 Days' },
];

const ROLLUP_OPTIONS: { value: RollupPeriod; label: string }[] = [
  { value: 'daily', label: 'Daily' },
  { value: 'weekly', label: 'Weekly' },
  { value: 'monthly', label: 'Monthly' },
  { value: 'yearly', label: 'Yearly' },
];

const SVG_WIDTH = 840;
const SVG_HEIGHT = 340;
const PAD_LEFT = 85;
const PAD_RIGHT = 45;
const PAD_TOP = 30;
const PAD_BOTTOM = 45;
const PLOT_WIDTH = SVG_WIDTH - PAD_LEFT - PAD_RIGHT;
const PLOT_HEIGHT = SVG_HEIGHT - PAD_TOP - PAD_BOTTOM;

export function PerspectiveTrendChart({
  perspectiveId,
  token,
  isSubscriber,
  view,
  linkedRecurring,
  disabledRecurringIds,
  hasEarmarkedBills,
  showEarmarks,
  togglingEarmarks,
  onQuickToggleEarmarks,
  onToggleWhatIfRecurring,
}: PerspectiveTrendChartProps) {
  const [rangeFilter, setRangeFilter] = useState<BalanceRange>('all');
  const [rollupPeriod, setRollupPeriod] = useState<RollupPeriod>('daily');
  const [hoveredIndex, setHoveredIndex] = useState<number | null>(null);
  const [assets, setAssets] = useState<Asset[]>(() => (isSubscriber ? peekAssetsCatalog() ?? [] : []));
  const [selectedAssetId, setSelectedAssetId] = useState<string>('');
  const [assetValues, setAssetValues] = useState<AssetValue[]>([]);
  const [loadingAssetValues, setLoadingAssetValues] = useState(false);

  useEffect(() => {
    if (!isSubscriber) {
      setSelectedAssetId('');
      setAssetValues([]);
      return;
    }
    let cancelled = false;
    void sessionDataCache
      .fetchSWR(assetsCatalogKey(), () => fetchAssets(token), {
        onUpdate: (fresh) => {
          if (!cancelled) setAssets(fresh);
        },
      })
      .then((list) => {
        if (!cancelled) setAssets(list);
      })
      .catch(() => {
        /* ignore asset catalog errors in dropdown */
      });
    return () => {
      cancelled = true;
    };
  }, [isSubscriber, token]);

  useEffect(() => {
    if (!isSubscriber || !selectedAssetId) {
      setAssetValues([]);
      setLoadingAssetValues(false);
      return;
    }
    const cached = peekAssetValues(selectedAssetId);
    if (cached) setAssetValues(cached);
    else setLoadingAssetValues(true);

    let cancelled = false;
    void sessionDataCache
      .fetchSWR(assetValuesKey(selectedAssetId), () => fetchAssetValues(token, selectedAssetId), {
        onUpdate: (fresh) => {
          if (!cancelled) setAssetValues(fresh);
        },
      })
      .then((vals) => {
        if (!cancelled) setAssetValues(vals);
      })
      .catch(() => {
        if (!cancelled) setAssetValues([]);
      })
      .finally(() => {
        if (!cancelled) setLoadingAssetValues(false);
      });
    return () => {
      cancelled = true;
    };
  }, [isSubscriber, selectedAssetId, token, view]);

  const sortedAssets = useMemo(
    () => [...assets].sort((a, b) => a.label.localeCompare(b.label, undefined, { sensitivity: 'base' })),
    [assets]
  );
  const selectedAsset = useMemo(
    () => (isSubscriber && selectedAssetId ? sortedAssets.find((a) => a.id === selectedAssetId) ?? null : null),
    [isSubscriber, selectedAssetId, sortedAssets]
  );

  const filteredUsdTrend = useMemo(
    () => filterPerspectiveTrendByRange(view.trend || [], rangeFilter),
    [view.trend, rangeFilter]
  );

  const denominatedTrend = useMemo(() => {
    if (!selectedAsset) return filteredUsdTrend;
    return convertTrendToAssetUnits(filteredUsdTrend, assetValues);
  }, [filteredUsdTrend, selectedAsset, assetValues]);

  const rolledUpTrend = useMemo(() => {
    const rolled = rollupValuesByPeriod(
      denominatedTrend,
      rollupPeriod,
      (p) => p.date,
      (p) => p.total_value
    );
    return rolled.map((r) => ({
      date: r.date,
      balance: r.value,
      delta: 0,
      transactionCount: r.sampleCount,
      periodLabel: r.periodLabel,
    }));
  }, [denominatedTrend, rollupPeriod]);

  const trendMetrics = useMemo(() => computeBalanceMetrics(rolledUpTrend), [rolledUpTrend]);

  const runwayProjection = useMemo(() => {
    if (!view.settings.track_ruined_date) return null;
    const customSpend = view.settings.custom_daily_spend ?? 0;
    const useEarmarks = Boolean(view.settings.show_earmarks);
    const effectiveStart = computeEffectiveRunwayStartBalance(
      view.current_total_value,
      linkedRecurring,
      disabledRecurringIds,
      useEarmarks
    );
    const knownDates = [
      ...(view.trend || []).map((p) => p.date),
      ...rolledUpTrend.map((p) => p.date),
    ];
    const runwayStartDate = resolveRunwayStartDate(knownDates);
    return computeRunwayProjection(
      effectiveStart,
      customSpend,
      linkedRecurring,
      disabledRecurringIds,
      runwayStartDate,
      useEarmarks
    );
  }, [view, linkedRecurring, disabledRecurringIds, rolledUpTrend]);

  const displayRunwayPoints = useMemo(() => {
    if (!runwayProjection) return [];
    if (!selectedAsset) return runwayProjection.points;
    return convertRunwayToAssetUnits(runwayProjection.points, assetValues);
  }, [runwayProjection, selectedAsset, assetValues]);

  const svgGeometry = useMemo(() => {
    const hist = rolledUpTrend;
    const proj = displayRunwayPoints;
    const allVals = [...hist.map((p) => p.balance), ...proj.map((p) => p.totalValue)];
    if (allVals.length === 0) return null;

    let minVal = allVals[0];
    let maxVal = allVals[0];
    for (const v of allVals) {
      if (v < minVal) minVal = v;
      if (v > maxVal) maxVal = v;
    }

    const { yMin, yMax, ticks } = selectedAsset
      ? computeAssetYAxisScale(minVal, maxVal)
      : computeYAxisScale(minVal, maxVal);
    const yRange = yMax - yMin || 1;

    const allDates = [
      ...hist.map((p) => new Date(p.date).getTime()),
      ...proj.map((p) => new Date(p.date).getTime()),
    ];
    const firstTime = Math.min(...allDates);
    const lastTime = Math.max(...allDates);
    const timeSpan = lastTime - firstTime;

    const xForTime = (isoDate: string, fallbackIdx: number, totalCount: number) => {
      if (totalCount <= 1 && timeSpan <= 0) return PAD_LEFT + PLOT_WIDTH / 2;
      if (timeSpan > 0) {
        return PAD_LEFT + ((new Date(isoDate).getTime() - firstTime) / timeSpan) * PLOT_WIDTH;
      }
      return PAD_LEFT + (fallbackIdx / Math.max(1, totalCount - 1)) * PLOT_WIDTH;
    };
    const yForValue = (val: number) =>
      PAD_TOP + PLOT_HEIGHT - ((val - yMin) / yRange) * PLOT_HEIGHT;

    const plottedHist = hist.map((pt, idx) => ({
      x: xForTime(pt.date, idx, hist.length),
      y: yForValue(pt.balance),
      point: pt,
      index: idx,
    }));

    const linePath = plottedHist.reduce(
      (acc, pt, i) => `${acc} ${i === 0 ? 'M' : 'L'} ${pt.x.toFixed(1)} ${pt.y.toFixed(1)}`,
      ''
    );

    const clampedZeroNorm = Math.min(1, Math.max(0, (0 - yMin) / yRange));
    const zeroY = PAD_TOP + PLOT_HEIGHT - clampedZeroNorm * PLOT_HEIGHT;
    const areaPath =
      plottedHist.length > 0
        ? `${linePath} L ${plottedHist[plottedHist.length - 1].x.toFixed(1)} ${zeroY.toFixed(1)} L ${plottedHist[0].x.toFixed(1)} ${zeroY.toFixed(1)} Z`
        : '';

    const projPath =
      proj.length > 1
        ? proj
            .map(
              (pt, i) =>
                `${i === 0 ? 'M' : 'L'} ${xForTime(pt.date, i, proj.length).toFixed(1)} ${yForValue(pt.totalValue).toFixed(1)}`
            )
            .join(' ')
        : '';

    const crossesZero = yMin < 0 && yMax > 0;
    const gridLines = ticks.map((val) => ({
      y: yForValue(val),
      val,
      isZeroCross: crossesZero && val === 0,
    }));

    const highlightPoints = selectHighlightPoints(plottedHist, 10);
    const xLabels = buildNonOverlappingXAxisLabels(
      firstTime,
      lastTime,
      PAD_LEFT,
      PLOT_WIDTH,
      (iso) => formatRollupXAxisLabel(iso, rollupPeriod),
      90
    );

    return { plottedHist, linePath, areaPath, projPath, gridLines, highlightPoints, xLabels };
  }, [rolledUpTrend, displayRunwayPoints, rollupPeriod, selectedAsset]);

  const formatDisplayVal = (val: number) =>
    selectedAsset ? formatAssetUnitAmount(val, selectedAsset.label) : formatCurrency(val);
  const formatAxisVal = (val: number) =>
    selectedAsset ? formatAssetYAxisTick(val) : formatYAxisCurrency(val);

  const activePoint =
    hoveredIndex !== null && svgGeometry ? svgGeometry.plottedHist[hoveredIndex] ?? null : null;

  return (
    <div className="trend-graph-section">
      <div className="graph-controls-row">
        <div>
          <h3 className="graph-title">
            {selectedAsset ? `Aggregate Value Trend (${selectedAsset.label})` : 'Aggregate Value Trend'}
          </h3>
          <p className="graph-subtitle">
            Combined balance {selectedAsset ? `in ${selectedAsset.label} ` : ''}across {view.accounts.length}{' '}
            {view.accounts.length === 1 ? 'account' : 'accounts'}
          </p>
        </div>
        <div className="graph-controls-right">
          {isSubscriber && (
            <label className="uncategorized-toggle" style={{ gap: '0.4rem', marginRight: '0.35rem' }}>
              <span>Trend in</span>
              <select
                aria-label="Trend in asset"
                className="form-input"
                style={{ width: 'auto', minWidth: '8.5rem', padding: '0.28rem 0.5rem', fontSize: '0.82rem' }}
                value={selectedAssetId}
                onChange={(e) => {
                  setHoveredIndex(null);
                  setSelectedAssetId(e.target.value);
                }}
              >
                <option value="">USD ($)</option>
                {sortedAssets.map((a) => (
                  <option key={a.id} value={a.id}>
                    {a.description ? `${a.label} — ${a.description}` : a.label}
                  </option>
                ))}
              </select>
            </label>
          )}
          {hasEarmarkedBills && (
            <label className="uncategorized-toggle" style={{ marginRight: '0.35rem' }}>
              <input
                type="checkbox"
                checked={showEarmarks}
                disabled={togglingEarmarks}
                onChange={(e) => onQuickToggleEarmarks(e.target.checked)}
              />
              <span>Show with Earmarks</span>
            </label>
          )}
          <div className="graph-range-pills" role="group" aria-label="Perspective rollup granularity">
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
          <div className="graph-range-pills" role="group" aria-label="Perspective timeframe filter">
            {RANGE_OPTIONS.map((opt) => (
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

      {trendMetrics && (
        <div className="graph-metrics-grid">
          <div className="metric-tile">
            <span className="metric-label">Starting Value</span>
            <span className="metric-val">{formatDisplayVal(trendMetrics.first.balance)}</span>
            <span className="metric-sub">{trendMetrics.first.date}</span>
          </div>
          <div className="metric-tile">
            <span className="metric-label">Ending Value</span>
            <span className="metric-val">{formatDisplayVal(trendMetrics.latest.balance)}</span>
            <span className="metric-sub">{trendMetrics.latest.date}</span>
          </div>
          <div className="metric-tile">
            <span className="metric-label">Net Change</span>
            <span className={`metric-val ${trendMetrics.change >= 0 ? 'text-positive' : 'text-negative'}`}>
              {trendMetrics.change >= 0 ? '+' : ''}
              {formatDisplayVal(trendMetrics.change)}
            </span>
            <span className="metric-sub">
              {trendMetrics.pctChange >= 0 ? '+' : ''}
              {trendMetrics.pctChange.toFixed(2)}% over period
            </span>
          </div>
          <div className="metric-tile">
            <span className="metric-label">Value Range (Min - Max)</span>
            <span className="metric-val">
              {formatDisplayVal(trendMetrics.minVal)} - {formatDisplayVal(trendMetrics.maxVal)}
            </span>
            <span className="metric-sub">
              {rolledUpTrend.length}{' '}
              {rollupPeriod === 'daily' ? 'daily points' : `${rollupPeriod} buckets`}
            </span>
          </div>
        </div>
      )}

      {!svgGeometry ? (
        <div className="graph-empty-card">
          <h4>{selectedAsset ? `No Valuation Data for ${selectedAsset.label}` : 'No Trend Data Yet'}</h4>
          <p>
            {loadingAssetValues
              ? `Loading ${selectedAsset?.label ?? 'asset'} valuations...`
              : selectedAsset
                ? `No positive valuation datapoints for ${selectedAsset.label} overlap this perspective's dates yet.`
                : 'Link accounts with records, snapshots, or asset valuations to view the aggregate trend.'}
          </p>
        </div>
      ) : (
        <div className="graph-canvas-wrapper">
          {activePoint && (
            <div
              className={`graph-floating-tooltip ${activePoint.y < 95 ? 'tooltip-below' : ''}`}
              style={{
                left: `${(activePoint.x / SVG_WIDTH) * 100}%`,
                top: `${(activePoint.y / SVG_HEIGHT) * 100}%`,
              }}
            >
              <div className="tooltip-date">
                {activePoint.point.periodLabel || activePoint.point.date}
              </div>
              <div className="tooltip-value">{formatDisplayVal(activePoint.point.balance)}</div>
            </div>
          )}

          <svg
            className="trend-svg"
            viewBox={`0 0 ${SVG_WIDTH} ${SVG_HEIGHT}`}
            preserveAspectRatio="none"
            role="img"
            aria-label="Perspective aggregate value and runway chart"
          >
            <defs>
              <linearGradient id={`persp-grad-${perspectiveId}`} x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor="#2563eb" stopOpacity="0.24" />
                <stop offset="100%" stopColor="#2563eb" stopOpacity="0.02" />
              </linearGradient>
            </defs>

            {svgGeometry.gridLines.map((gl, i) => (
              <g key={i}>
                <line
                  x1={PAD_LEFT}
                  y1={gl.y}
                  x2={SVG_WIDTH - PAD_RIGHT}
                  y2={gl.y}
                  stroke={gl.isZeroCross ? '#94a3b8' : '#e2e8f0'}
                  strokeWidth={gl.isZeroCross ? '1.5' : '1'}
                  strokeDasharray={gl.isZeroCross ? undefined : '4 4'}
                />
                <text
                  x={PAD_LEFT - 10}
                  y={gl.y + 4}
                  textAnchor="end"
                  fontSize="11"
                  fontWeight={gl.isZeroCross ? '600' : undefined}
                  fill={gl.isZeroCross ? '#334155' : '#64748b'}
                  fontFamily="inherit"
                >
                  {formatAxisVal(gl.val)}
                </text>
              </g>
            ))}

            {svgGeometry.areaPath && (
              <path d={svgGeometry.areaPath} fill={`url(#persp-grad-${perspectiveId})`} />
            )}
            {svgGeometry.linePath && (
              <path
                d={svgGeometry.linePath}
                fill="none"
                stroke="#2563eb"
                strokeWidth="3"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            )}

            {svgGeometry.projPath && (
              <path
                d={svgGeometry.projPath}
                fill="none"
                stroke={runwayProjection?.isSustainable ? '#10b981' : '#dc2626'}
                strokeWidth="2.5"
                strokeDasharray="6 5"
              />
            )}

            {svgGeometry.highlightPoints.map((pt) => {
              const isHovered = hoveredIndex === pt.index;
              return (
                <g
                  key={`${pt.point.date}-${pt.index}`}
                  className="graph-point-group"
                  onMouseEnter={() => setHoveredIndex(pt.index)}
                  onMouseLeave={() => setHoveredIndex(null)}
                >
                  <circle cx={pt.x} cy={pt.y} r="10" fill="transparent" />
                  <circle
                    cx={pt.x}
                    cy={pt.y}
                    r={isHovered ? 6 : 3.5}
                    fill={isHovered ? '#ffffff' : '#2563eb'}
                    stroke="#2563eb"
                    strokeWidth={isHovered ? 3 : 1.5}
                  />
                </g>
              );
            })}

            {svgGeometry.xLabels.map((lbl, idx) => (
              <text
                key={`${lbl.label}-${idx}`}
                x={lbl.x}
                y={SVG_HEIGHT - 12}
                textAnchor={lbl.anchor}
                fontSize="11"
                fill="#64748b"
                fontFamily="inherit"
              >
                {lbl.label}
              </text>
            ))}
          </svg>
        </div>
      )}

      {view.settings.track_ruined_date && runwayProjection && (
        <div className="perspective-runway-card mt-4">
          <div className="perspective-runway-summary">
            <div>
              <h4>Zero-Balance Runway Trajectory</h4>
              <p className="text-muted text-sm">
                Combines custom daily spend ({formatCurrency(runwayProjection.dailyCustomSpend)}/day), linked bills (-{formatCurrency(runwayProjection.dailyBills)}/day), and linked income (+{formatCurrency(runwayProjection.dailyIncome)}/day).
              </p>
            </div>
            <div className="perspective-runway-badge">
              {runwayProjection.isSustainable ? (
                <span className="text-success font-semibold">
                  Sustainable (+{formatCurrency(runwayProjection.netDailyChange)}/day)
                </span>
              ) : (
                <span className="text-danger font-semibold">
                  Projected $0 Runway Date: {runwayProjection.projectedZeroDate} ({runwayProjection.daysUntilZero} days)
                </span>
              )}
            </div>
          </div>

          {linkedRecurring.length > 0 && (
            <div className="perspective-whatif-box mt-3">
              <div className="text-sm font-semibold mb-2">
                What-If Trajectory Controls (Toggle scheduled transactions in this projection):
              </div>
              <div className="perspective-checkbox-grid">
                {linkedRecurring.map((tx) => {
                  const enabled = !disabledRecurringIds.has(tx.id);
                  return (
                    <label key={tx.id} className="perspective-checkbox-item">
                      <input
                        type="checkbox"
                        checked={enabled}
                        onChange={() => onToggleWhatIfRecurring(tx.id)}
                      />
                      <span>{tx.entity}</span>
                      <span className={tx.amount < 0 ? 'text-danger text-sm' : 'text-success text-sm'}>
                        {tx.amount < 0 ? '-' : '+'}
                        {formatCurrency(Math.abs(tx.amount))} ({tx.frequency})
                      </span>
                    </label>
                  );
                })}
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
