/**
 * Shared formatting and parsing utilities for currency, quantities, and dates.
 */

const USD_FORMATTER = new Intl.NumberFormat('en-US', {
  style: 'currency',
  currency: 'USD',
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
});

const USD_WHOLE_FORMATTER = new Intl.NumberFormat('en-US', {
  style: 'currency',
  currency: 'USD',
  minimumFractionDigits: 0,
  maximumFractionDigits: 0,
});

/**
 * Formats a numeric value as USD currency with a leading minus sign for negative values.
 */
export function formatCurrency(val: number): string {
  const clean = Object.is(val, -0) ? 0 : val;
  const isNegative = clean < 0;
  const formatted = USD_FORMATTER.format(Math.abs(clean));
  return isNegative ? `-${formatted}` : formatted;
}

/**
 * Formats a numeric value as a whole-dollar USD label suitable for chart Y-axes.
 */
export function formatYAxisCurrency(val: number): string {
  const clean = val === 0 ? 0 : val;
  const isNegative = clean < 0;
  const formatted = USD_WHOLE_FORMATTER.format(Math.abs(clean));
  return isNegative ? `-${formatted}` : formatted;
}

/**
 * Formats an asset unit price, showing up to 6 decimal places for sub-dollar assets.
 */
export function formatUnitValue(val: number): string {
  if (val === 0) return '$0.00';
  if (Math.abs(val) >= 1) {
    return formatCurrency(val);
  }
  const isNegative = val < 0;
  const formatted = `$${Math.abs(val).toLocaleString('en-US', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 6,
  })}`;
  return isNegative ? `-${formatted}` : formatted;
}

/**
 * Formats an asset quantity cleanly without unnecessary trailing zeros.
 */
export function formatQuantity(qty: number): string {
  return Number.isInteger(qty)
    ? qty.toString()
    : qty.toLocaleString('en-US', { maximumFractionDigits: 8 });
}

/**
 * Returns a local YYYY-MM-DD date string for the given Date (defaults to today).
 */
export function getTodayDateString(now: Date = new Date()): string {
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, '0');
  const day = String(now.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

/**
 * Formats an ISO YYYY-MM-DD date string for human display (e.g. "Jan 5, 2026").
 */
export function formatDateDisplay(isoDate: string): string {
  if (!isoDate) return '';
  const parts = isoDate.split('-');
  if (parts.length !== 3) return isoDate;
  const [y, m, d] = parts.map((n) => parseInt(n, 10));
  if (Number.isNaN(y) || Number.isNaN(m) || Number.isNaN(d)) return isoDate;
  const dateObj = new Date(y, m - 1, d);
  return dateObj.toLocaleDateString('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
  });
}

/**
 * Parses a user-entered monetary/numeric string (allowing commas and currency symbols).
 * Returns NaN when empty or invalid.
 */
export function parseAmount(amtStr: string): number {
  if (!amtStr) return NaN;
  const clean = amtStr.replace(/[$€£,]/g, '').trim();
  if (!/^-?\d*(\.\d+)?$/.test(clean) || clean === '' || clean === '-' || clean === '.') {
    return NaN;
  }
  return parseFloat(clean);
}

/**
 * Parses a strictly positive user-entered numeric string. Returns NaN if <= 0 or invalid.
 */
export function parsePositiveAmount(amtStr: string): number {
  const parsed = parseAmount(amtStr);
  return !Number.isNaN(parsed) && parsed > 0 ? parsed : NaN;
}
