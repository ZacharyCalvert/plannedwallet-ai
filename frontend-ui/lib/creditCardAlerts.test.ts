import { describe, it } from 'node:test';
import assert from 'node:assert';
import type { Account } from './types.ts';
import {
  formatOrdinalDay,
  getCreditCardAlertDaysOverdue,
  getDueCreditCardAlerts,
  parseValidAlertDay,
} from './creditCardAlerts.ts';

function makeAccount(overrides: Partial<Account>): Account {
  return {
    id: 'acc-1',
    admin_id: 'u-1',
    name: 'Rewards Card',
    type: 'credit card',
    description: 'Monthly credit card',
    alert_on: null,
    alert_day: null,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    ...overrides,
  };
}

describe('creditCardAlerts', () => {
  it('filters due and overdue credit card alerts while ignoring hidden, future, and non-credit-card accounts', () => {
    const accounts: Account[] = [
      makeAccount({ id: 'due-today', name: 'Card B', alert_on: '2026-04-15', alert_day: 15 }),
      makeAccount({ id: 'overdue', name: 'Card A', alert_on: '2026-04-10', alert_day: 10 }),
      makeAccount({ id: 'future', name: 'Card Future', alert_on: '2026-04-20', alert_day: 20 }),
      makeAccount({ id: 'hidden', name: 'Card Hidden', alert_on: '2026-04-01', alert_day: 1 }),
      makeAccount({ id: 'disabled', name: 'Card Disabled', alert_on: null, alert_day: null }),
      makeAccount({ id: 'loan-due', name: 'Auto Loan', type: 'loan', alert_on: '2026-04-12', alert_day: 12 }),
      makeAccount({ id: 'checking', name: 'Checking', type: 'checking', alert_on: '2026-04-01', alert_day: 1 }),
    ];

    const due = getDueCreditCardAlerts(accounts, new Set(['hidden']), '2026-04-15');
    assert.strictEqual(due.length, 3);
    assert.strictEqual(due[0].account.id, 'overdue');
    assert.strictEqual(due[0].daysOverdue, 5);
    assert.strictEqual(due[1].account.id, 'loan-due');
    assert.strictEqual(due[1].daysOverdue, 3);
    assert.strictEqual(due[2].account.id, 'due-today');
    assert.strictEqual(due[2].daysOverdue, 0);
  });

  it('computes days overdue and ordinal day labels accurately', () => {
    assert.strictEqual(getCreditCardAlertDaysOverdue('2026-04-15', '2026-04-15'), 0);
    assert.strictEqual(getCreditCardAlertDaysOverdue('2026-04-12', '2026-04-15'), 3);
    assert.strictEqual(formatOrdinalDay(1), '1st');
    assert.strictEqual(formatOrdinalDay(2), '2nd');
    assert.strictEqual(formatOrdinalDay(3), '3rd');
    assert.strictEqual(formatOrdinalDay(11), '11th');
    assert.strictEqual(formatOrdinalDay(21), '21st');
    assert.strictEqual(formatOrdinalDay(31), '31st');
  });

  it('validates alert day input strictly between 1 and 31', () => {
    assert.strictEqual(parseValidAlertDay('1'), 1);
    assert.strictEqual(parseValidAlertDay(' 31 '), 31);
    assert.strictEqual(parseValidAlertDay('0'), null);
    assert.strictEqual(parseValidAlertDay('32'), null);
    assert.strictEqual(parseValidAlertDay('15.5'), null);
    assert.strictEqual(parseValidAlertDay('abc'), null);
  });
});
