import type { AccountRecord, CreateRecordRequest } from './types.ts';

export interface SplitRowDraft {
  id: string;
  amountStr: string;
  dateSent: string;
  dateCleared?: string;
}

export interface ParsedSplitRow {
  value: number;
  dateSent: string;
  dateCleared: string | null;
}

export type SplitValidationResult =
  | {
      valid: true;
      parsedRows: ParsedSplitRow[];
      remainingValue: number;
    }
  | {
      valid: false;
      error: string;
    };

export function roundCents(value: number): number {
  if (!Number.isFinite(value)) return NaN;
  const sign = value < 0 ? -1 : 1;
  const rounded = (sign * Math.round(Math.abs(value) * 100 + Number.EPSILON)) / 100;
  return Object.is(rounded, -0) ? 0 : rounded;
}

export function parseSplitAmount(amtStr: string): number {
  const clean = amtStr.replace(/[$,\s]/g, '').trim();
  if (!/^-?\d*(\.\d+)?$/.test(clean) || clean === '' || clean === '-' || clean === '.') {
    return NaN;
  }
  return roundCents(parseFloat(clean));
}

export function createInitialSplitRow(
  id: string,
  defaultDateSent: string,
  defaultDateCleared = ''
): SplitRowDraft {
  return {
    id,
    amountStr: '0.00',
    dateSent: defaultDateSent,
    dateCleared: defaultDateCleared,
  };
}

export function computeRemainingAmount(
  originalValue: number,
  rows: Pick<SplitRowDraft, 'amountStr'>[]
): number {
  let splitSum = 0;
  for (const row of rows) {
    const parsed = parseSplitAmount(row.amountStr);
    if (!Number.isNaN(parsed)) {
      splitSum += parsed;
    }
  }
  return roundCents(originalValue - roundCents(splitSum));
}

export function validateSplitDraft(
  originalValue: number,
  rows: SplitRowDraft[]
): SplitValidationResult {
  const normalizedOriginal = roundCents(originalValue);
  if (!Number.isFinite(normalizedOriginal) || normalizedOriginal === 0) {
    return { valid: false, error: 'Original transaction amount must be non-zero.' };
  }
  if (rows.length === 0) {
    return { valid: false, error: 'Add at least one split row.' };
  }

  const expectNegative = normalizedOriginal < 0;
  const parsedRows: ParsedSplitRow[] = [];
  let splitSum = 0;

  for (let i = 0; i < rows.length; i += 1) {
    const row = rows[i];
    const amt = parseSplitAmount(row.amountStr);
    if (Number.isNaN(amt) || amt === 0) {
      return {
        valid: false,
        error: `Split row ${i + 1} requires a valid non-zero amount.`,
      };
    }
    if (expectNegative ? amt > 0 : amt < 0) {
      return {
        valid: false,
        error: `Split row ${i + 1} must be ${expectNegative ? 'negative' : 'positive'} to match the original transaction.`,
      };
    }
    const dateSent = row.dateSent.trim();
    if (!dateSent) {
      return {
        valid: false,
        error: `Split row ${i + 1} requires a sent date.`,
      };
    }
    const cleared = row.dateCleared?.trim() || '';
    parsedRows.push({
      value: amt,
      dateSent,
      dateCleared: cleared || null,
    });
    splitSum = roundCents(splitSum + amt);
  }

  const remainingValue = roundCents(normalizedOriginal - splitSum);
  if (remainingValue === 0 || (expectNegative ? remainingValue > 0 : remainingValue < 0)) {
    return {
      valid: false,
      error: `Split total leaves ${remainingValue.toFixed(2)} on the original record. Adjust split amounts so the remaining balance stays ${expectNegative ? 'negative' : 'positive'}.`,
    };
  }

  return {
    valid: true,
    parsedRows,
    remainingValue,
  };
}

export function buildSplitSaveRequests(params: {
  originalRecord: Pick<
    AccountRecord,
    'date_sent' | 'date_cleared' | 'category_id' | 'entity' | 'description'
  >;
  parsedRows: ParsedSplitRow[];
  remainingValue: number;
}): {
  createPayloads: CreateRecordRequest[];
  updateOriginalPayload: CreateRecordRequest;
} {
  const { originalRecord, parsedRows, remainingValue } = params;
  const sharedMeta = {
    category_id: originalRecord.category_id ?? null,
    entity: originalRecord.entity.trim(),
    description: originalRecord.description?.trim() || undefined,
  };

  const createPayloads: CreateRecordRequest[] = parsedRows.map((row) => ({
    value: row.value,
    date_sent: row.dateSent,
    date_cleared: row.dateCleared,
    ...sharedMeta,
  }));

  const updateOriginalPayload: CreateRecordRequest = {
    value: remainingValue,
    date_sent: originalRecord.date_sent,
    date_cleared: originalRecord.date_cleared?.trim() ? originalRecord.date_cleared.trim() : null,
    ...sharedMeta,
  };

  return {
    createPayloads,
    updateOriginalPayload,
  };
}
