import test from 'node:test';
import assert from 'node:assert/strict';
import { computeCategoryPieData } from './accountCategories.ts';
import { computeLoanSummary } from './loans.ts';
import {
  buildIntroCategoryDemoData,
  buildIntroCryptoDemoData,
  buildIntroLoanDemoData,
} from './introDemoData.ts';

test('buildIntroCategoryDemoData generates 30-day expenses across 6 categories', () => {
  const demo = buildIntroCategoryDemoData('2026-12-04');
  assert.equal(demo.categories.length, 6);
  assert.ok(demo.records.length >= 10);
  const pie = computeCategoryPieData(demo.records, demo.categories, '30d', true);
  assert.equal(pie.slices.length, 6);
  assert.ok(pie.totalExpenses > 2500);
});

test('buildIntroLoanDemoData generates positive principal paydown and observed interest', () => {
  const demo = buildIntroLoanDemoData('2026-12-04');
  const summary = computeLoanSummary(demo.details, demo.records);
  assert.equal(summary.originalPrincipal, 32000);
  assert.ok(summary.currentPrincipal < summary.originalPrincipal);
  assert.ok(summary.observedInterestPaid > 0);
  assert.equal(demo.records.length, 12);
});

test('buildIntroCryptoDemoData generates Bitcoin and Ethereum holdings matching latest trend valuation', () => {
  const demo = buildIntroCryptoDemoData('2026-12-04');
  assert.equal(demo.holdings.length, 2);
  assert.equal(demo.holdings[0].symbol, 'BTC');
  assert.equal(demo.holdings[1].symbol, 'ETH');
  const latestPoint = demo.points[demo.points.length - 1];
  assert.equal(latestPoint.date, '2026-12-04');
  assert.equal(latestPoint.total_value, demo.totalValue);
  assert.equal(demo.flows.length, 3);
});
