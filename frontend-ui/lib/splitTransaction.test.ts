import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import {
  buildSplitSaveRequests,
  computeRemainingAmount,
  createInitialSplitRow,
  roundCents,
  validateSplitDraft,
} from './splitTransaction.ts';

describe('Split Transaction Helpers', () => {
  it('computes exact remaining balance without floating-point drift during incremental splits', () => {
    const row1 = createInitialSplitRow('r1', '2026-11-05');
    assert.equal(row1.amountStr, '0.00');
    assert.equal(computeRemainingAmount(-67.52, [row1]), -67.52);

    const updatedRow1 = { ...row1, amountStr: '-7.52', dateSent: '2026-11-06' };
    assert.equal(computeRemainingAmount(-67.52, [updatedRow1]), -60);

    const row2 = { ...createInitialSplitRow('r2', '2026-11-05'), amountStr: '-15.00', dateSent: '2026-11-06' };
    assert.equal(computeRemainingAmount(-67.52, [updatedRow1, row2]), -45);

    const validation = validateSplitDraft(-67.52, [updatedRow1, row2]);
    assert.equal(validation.valid, true);
    if (validation.valid) {
      assert.equal(validation.remainingValue, -45);
      assert.deepEqual(
        validation.parsedRows.map((r) => ({ value: r.value, dateSent: r.dateSent })),
        [
          { value: -7.52, dateSent: '2026-11-06' },
          { value: -15, dateSent: '2026-11-06' },
        ]
      );
    }
  });

  it('supports splitting positive deposits and validates matching signs', () => {
    const validPos = validateSplitDraft(100, [
      { id: '1', amountStr: '25.50', dateSent: '2026-11-06' },
    ]);
    assert.equal(validPos.valid, true);
    if (validPos.valid) {
      assert.equal(validPos.remainingValue, 74.5);
    }

    const wrongSign = validateSplitDraft(-67.52, [
      { id: '1', amountStr: '7.52', dateSent: '2026-11-06' },
    ]);
    assert.equal(wrongSign.valid, false);
  });

  it('rejects zero split rows or splits consuming the full original balance', () => {
    const zeroRow = validateSplitDraft(-67.52, [
      { id: '1', amountStr: '0.00', dateSent: '2026-11-06' },
    ]);
    assert.equal(zeroRow.valid, false);

    const fullConsume = validateSplitDraft(-67.52, [
      { id: '1', amountStr: '-67.52', dateSent: '2026-11-06' },
    ]);
    assert.equal(fullConsume.valid, false);

    const overSplit = validateSplitDraft(-67.52, [
      { id: '1', amountStr: '-70.00', dateSent: '2026-11-06' },
    ]);
    assert.equal(overSplit.valid, false);
  });

  it('builds create and update payloads preserving merchant, category, and descriptions', () => {
    const validation = validateSplitDraft(-67.52, [
      { id: 'r1', amountStr: '-7.52', dateSent: '2026-11-06', dateCleared: '' },
      { id: 'r2', amountStr: '-15.00', dateSent: '2026-11-06', dateCleared: '2026-11-07' },
    ]);
    assert.equal(validation.valid, true);
    if (!validation.valid) return;

    const payloads = buildSplitSaveRequests({
      originalRecord: {
        date_sent: '2026-11-05',
        date_cleared: null,
        category_id: 'cat-shopping',
        entity: 'Online Marketplace',
        description: 'Multi-shipment order',
      },
      parsedRows: validation.parsedRows,
      remainingValue: validation.remainingValue,
    });

    assert.equal(payloads.createPayloads.length, 2);
    assert.deepEqual(payloads.createPayloads[0], {
      value: -7.52,
      date_sent: '2026-11-06',
      date_cleared: null,
      category_id: 'cat-shopping',
      entity: 'Online Marketplace',
      description: 'Multi-shipment order',
    });
    assert.deepEqual(payloads.createPayloads[1], {
      value: -15,
      date_sent: '2026-11-06',
      date_cleared: '2026-11-07',
      category_id: 'cat-shopping',
      entity: 'Online Marketplace',
      description: 'Multi-shipment order',
    });
    assert.deepEqual(payloads.updateOriginalPayload, {
      value: -45,
      date_sent: '2026-11-05',
      date_cleared: null,
      category_id: 'cat-shopping',
      entity: 'Online Marketplace',
      description: 'Multi-shipment order',
    });
    assert.equal(roundCents(-0.0), 0);
  });
});
