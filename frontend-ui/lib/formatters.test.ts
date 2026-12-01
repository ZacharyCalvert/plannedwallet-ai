import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import {
  formatCurrency,
  formatDateDisplay,
  formatQuantity,
  formatUnitValue,
  formatYAxisCurrency,
  getTodayDateString,
  parseAmount,
  parsePositiveAmount,
} from './formatters.ts';

describe('formatters', () => {
  it('formats USD currency for positive, negative, and zero values', () => {
    assert.strictEqual(formatCurrency(0), '$0.00');
    assert.strictEqual(formatCurrency(-0), '$0.00');
    assert.strictEqual(formatCurrency(1234.5), '$1,234.50');
    assert.strictEqual(formatCurrency(-9876.54), '-$9,876.54');
  });

  it('formats whole-dollar Y-axis labels', () => {
    assert.strictEqual(formatYAxisCurrency(0), '$0');
    assert.strictEqual(formatYAxisCurrency(1500), '$1,500');
    assert.strictEqual(formatYAxisCurrency(-250), '-$250');
  });

  it('formats unit values with extra precision under $1', () => {
    assert.strictEqual(formatUnitValue(0), '$0.00');
    assert.strictEqual(formatUnitValue(12.5), '$12.50');
    assert.strictEqual(formatUnitValue(0.0045), '$0.0045');
  });

  it('formats quantities cleanly', () => {
    assert.strictEqual(formatQuantity(10), '10');
    assert.strictEqual(formatQuantity(0.125), '0.125');
  });

  it('formats local YYYY-MM-DD date strings', () => {
    const sample = new Date(2026, 2, 7); // March 7, 2026
    assert.strictEqual(getTodayDateString(sample), '2026-03-07');
  });

  it('formats ISO date strings for display', () => {
    assert.strictEqual(formatDateDisplay(''), '');
    assert.strictEqual(formatDateDisplay('2026-01-15'), 'Jan 15, 2026');
    assert.strictEqual(formatDateDisplay('invalid'), 'invalid');
  });

  it('parses valid and invalid numeric amounts', () => {
    assert.strictEqual(parseAmount('1,234.56'), 1234.56);
    assert.strictEqual(parseAmount('$42.50'), 42.5);
    assert.strictEqual(parseAmount('-15.25'), -15.25);
    assert.ok(Number.isNaN(parseAmount('')));
    assert.ok(Number.isNaN(parseAmount('-')));
    assert.ok(Number.isNaN(parseAmount('.')));
    assert.ok(Number.isNaN(parseAmount('abc')));
  });

  it('parses strictly positive amounts', () => {
    assert.strictEqual(parsePositiveAmount('100.25'), 100.25);
    assert.ok(Number.isNaN(parsePositiveAmount('0')));
    assert.ok(Number.isNaN(parsePositiveAmount('-5')));
    assert.ok(Number.isNaN(parsePositiveAmount('bad')));
  });
});
