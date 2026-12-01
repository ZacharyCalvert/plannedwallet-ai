'use client';

import { useMemo } from 'react';
import type { AccountSnapshot, AccountSnapshotFlow } from '../lib/types';
import { sortAccountSnapshots } from '../lib/snapshotFlows';
import {
  PerformanceTrendChart,
  type PerformanceChartCopy,
} from './PerformanceTrendChart';

interface SnapshotTrendGraphProps {
  snapshots: AccountSnapshot[];
  flows?: AccountSnapshotFlow[];
}

const SNAPSHOT_CHART_COPY: PerformanceChartCopy = {
  titleBase: 'Account Value Over Time',
  titleWithFlows: 'Account Worth vs. Net Invested',
  subtitleBase: 'Visual progression of manual point-in-time valuations',
  subtitleWithFlows: 'Point-in-time valuations compared against cumulative net cash contributed',
  subtitleGainLoss: 'Cumulative gain or loss evaluated at each snapshot date (including withdrawals)',
  initialLabel: 'Initial Valuation',
  latestLabel: 'Latest Valuation',
  netTrendLabel: 'Net Trend',
  recordedRangeLabel: 'Recorded Range',
  worthLegendLabel: 'Account Worth',
  pointUnitLabel: 'total points',
  emptyTitle: 'No Valuations Recorded',
  emptyMessage:
    'Switch to the Snapshots tab to record account values and trend your portfolio over time.',
  singleDailyHint:
    'Add at least two snapshots on different dates to generate a continuous trend line.',
};

export function SnapshotTrendGraph({ snapshots, flows = [] }: SnapshotTrendGraphProps) {
  const points = useMemo(
    () =>
      sortAccountSnapshots(snapshots).map((s) => ({
        date: s.snapshot_date,
        value: s.value,
      })),
    [snapshots]
  );

  return (
    <PerformanceTrendChart
      points={points}
      flows={flows}
      accentColor="#7c3aed"
      investedColor="#0284c7"
      gradientPrefix="snapshot"
      enableRollup
      copy={SNAPSHOT_CHART_COPY}
    />
  );
}
