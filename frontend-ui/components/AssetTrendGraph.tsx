'use client';

import { useMemo } from 'react';
import type { AccountSnapshotFlow, AssetAccountTrendPoint } from '../lib/types';
import {
  PerformanceTrendChart,
  type PerformanceChartCopy,
} from './PerformanceTrendChart';
import type { PerformanceRangeFilter } from '../lib/performanceChart';

interface AssetTrendGraphProps {
  points: AssetAccountTrendPoint[];
  flows?: AccountSnapshotFlow[];
}

const ASSET_RANGE_OPTIONS: { value: PerformanceRangeFilter; label: string }[] = [
  { value: 'all', label: 'All Time' },
  { value: '1y', label: '1 Year' },
  { value: '90d', label: '90 Days' },
  { value: '30d', label: '30 Days' },
];

const ASSET_CHART_COPY: PerformanceChartCopy = {
  titleBase: 'Portfolio Valuation Trend',
  titleWithFlows: 'Portfolio Worth vs. Net Invested',
  subtitleBase: 'Timeline of account worth calculated from asset quantities and valuations over time',
  subtitleWithFlows: 'Portfolio valuation compared against cumulative net cash contributed',
  subtitleGainLoss:
    'Cumulative gain or loss evaluated at each portfolio valuation date (including withdrawals)',
  initialLabel: 'Starting Portfolio Value',
  latestLabel: 'Current Portfolio Value',
  netTrendLabel: 'Net Value Change',
  recordedRangeLabel: 'Valuation Range',
  worthLegendLabel: 'Portfolio Worth',
  pointUnitLabel: 'timeline points',
  emptyTitle: 'No Valuation History Recorded',
  emptyMessage:
    'Add asset holdings and asset valuations across dates to generate a continuous valuation trend.',
  singleDailyHint:
    'Record holdings or valuations across multiple dates to view your continuous trend line.',
};

export function AssetTrendGraph({ points, flows = [] }: AssetTrendGraphProps) {
  const datedPoints = useMemo(() => {
    const list = Array.isArray(points) ? points : [];
    return list.map((p) => ({ date: p.date, value: p.total_value }));
  }, [points]);

  return (
    <PerformanceTrendChart
      points={datedPoints}
      flows={flows}
      accentColor="#0284c7"
      investedColor="#7c3aed"
      gradientPrefix="asset"
      rangeOptions={ASSET_RANGE_OPTIONS}
      copy={ASSET_CHART_COPY}
    />
  );
}
