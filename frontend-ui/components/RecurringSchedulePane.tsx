'use client';

import { useState, useMemo } from 'react';
import {
  Account,
  Category,
  RecurringFrequency,
  RecurringSchedule,
  RecurringTransaction,
  RecurringTransactionRequest,
} from '../lib/types';
import {
  MAX_NOTIFY_DAYS,
  MIN_NOTIFY_DAYS,
  formatRecurringIntervalLabel,
  getAmountColorClass,
  getDefaultNotifyDays,
  isValidBillIntervalInput,
  normalizeNegativeBillAmountInput,
  normalizePositiveBillIntervalInput,
  normalizePositiveIncomeAmountInput,
  parseBillAmount,
  sortBillsForDisplay,
} from '../lib/bills';
import { DateInput } from './DateInput';
import {
  COPY_BY_KIND,
  isCashFlowAccount,
  isRecordSupportedAccount,
  type ScheduleMode,
} from './recurring/recurringCopy';
import { RecurringScheduleRuleFields } from './recurring/RecurringScheduleRuleFields';
import { RecurringScheduleTable } from './recurring/RecurringScheduleTable';

interface RecurringSchedulePaneProps {
  kind: 'bill' | 'income';
  items: RecurringTransaction[];
  accounts: Account[];
  categories: Category[];
  applyingId: string | null;
  allowTransfers?: boolean;
  onCreate: (payload: RecurringTransactionRequest) => Promise<void>;
  onUpdate: (id: string, payload: RecurringTransactionRequest) => Promise<void>;
  onDelete: (id: string) => Promise<void>;
  onApply: (item: RecurringTransaction) => Promise<void>;
}

export function RecurringSchedulePane({
  kind,
  items,
  accounts,
  categories,
  applyingId,
  allowTransfers = false,
  onCreate,
  onUpdate,
  onDelete,
  onApply,
}: RecurringSchedulePaneProps) {
  const copy = COPY_BY_KIND[kind];
  const isIncome = kind === 'income';

  const [editingId, setEditingId] = useState<string | null>(null);
  const [confirmDeleteId, setConfirmDeleteId] = useState<string | null>(null);
  const [deletingId, setDeletingId] = useState<string | null>(null);

  const [amountStr, setAmountStr] = useState('');
  const [name, setName] = useState('');
  const [counterparty, setCounterparty] = useState('');
  const [description, setDescription] = useState('');
  const [frequency, setFrequency] = useState<RecurringFrequency>('monthly');
  const [intervalStr, setIntervalStr] = useState('1');
  const [lastDate, setLastDate] = useState('');
  const [reminder, setReminder] = useState(true);
  const [notifyDaysStr, setNotifyDaysStr] = useState(() =>
    String(getDefaultNotifyDays('monthly'))
  );
  const [earmark, setEarmark] = useState(false);
  const [accountId, setAccountId] = useState('');
  const [transferAccountId, setTransferAccountId] = useState('');
  const [categoryId, setCategoryId] = useState('');

  const [scheduleMode, setScheduleMode] = useState<ScheduleMode>('none');
  const [weekday, setWeekday] = useState('monday');
  const [nthStr, setNthStr] = useState('1');
  const [dayStr, setDayStr] = useState('1');
  const [monthStr, setMonthStr] = useState('1');
  const [useYearlyNthMonth, setUseYearlyNthMonth] = useState(false);

  const [submitting, setSubmitting] = useState(false);
  const [formError, setFormError] = useState('');
  const [notice, setNotice] = useState('');

  const eligibleAccounts = useMemo(
    () => accounts.filter(isRecordSupportedAccount),
    [accounts]
  );

  const transferDestinationAccounts = useMemo(
    () =>
      allowTransfers
        ? accounts.filter((acc) => {
            if (acc.id === accountId) return false;
            return isRecordSupportedAccount(acc) || isCashFlowAccount(acc);
          })
        : [],
    [accounts, accountId, allowTransfers]
  );

  const accountById = useMemo(() => {
    const map = new Map<string, Account>();
    for (const a of accounts) map.set(a.id, a);
    return map;
  }, [accounts]);

  const accountNameById = useMemo(() => {
    const map = new Map<string, string>();
    for (const a of accounts) map.set(a.id, a.name);
    return map;
  }, [accounts]);

  const categoryNameById = useMemo(() => {
    const map = new Map<string, string>();
    for (const c of categories) map.set(c.id, c.name);
    return map;
  }, [categories]);

  const sortedItems = useMemo(() => sortBillsForDisplay(items), [items]);
  const amountColorClass = getAmountColorClass(amountStr);

  const resetForm = () => {
    setEditingId(null);
    setAmountStr('');
    setName('');
    setCounterparty('');
    setDescription('');
    setFrequency('monthly');
    setIntervalStr('1');
    setLastDate('');
    setReminder(true);
    setNotifyDaysStr(String(getDefaultNotifyDays('monthly')));
    setEarmark(false);
    setAccountId('');
    setTransferAccountId('');
    setCategoryId('');
    setScheduleMode('none');
    setWeekday('monday');
    setNthStr('1');
    setDayStr('1');
    setMonthStr('1');
    setUseYearlyNthMonth(false);
    setFormError('');
  };

  const handleFrequencyChange = (nextFreq: RecurringFrequency) => {
    const prevDefault = String(getDefaultNotifyDays(frequency));
    setFrequency(nextFreq);
    if (reminder && (notifyDaysStr.trim() === '' || notifyDaysStr.trim() === prevDefault)) {
      setNotifyDaysStr(String(getDefaultNotifyDays(nextFreq)));
    }
    if (nextFreq === 'bi-monthly') {
      if (scheduleMode !== 'first_fifteenth' && scheduleMode !== 'fifteenth_last') {
        setScheduleMode('first_fifteenth');
      }
      setUseYearlyNthMonth(false);
      return;
    }
    if (nextFreq === 'weekly' && scheduleMode !== 'none' && scheduleMode !== 'weekday') {
      setScheduleMode('none');
    } else if (
      nextFreq === 'monthly' &&
      scheduleMode !== 'none' &&
      scheduleMode !== 'day_of_period' &&
      scheduleMode !== 'nth_weekday'
    ) {
      setScheduleMode('none');
    } else if (
      nextFreq === 'yearly' &&
      (scheduleMode === 'weekday' ||
        scheduleMode === 'first_fifteenth' ||
        scheduleMode === 'fifteenth_last')
    ) {
      setScheduleMode('none');
    }
    if (nextFreq !== 'yearly') {
      setUseYearlyNthMonth(false);
    }
  };

  const startEdit = (item: RecurringTransaction) => {
    setEditingId(item.id);
    setAmountStr(String(item.amount));
    setName(item.name || '');
    setCounterparty(item.entity);
    setDescription(item.description || '');
    setFrequency(item.frequency);
    setIntervalStr(String(item.interval || 1));
    setLastDate(item.last_date_applied || '');
    setReminder(item.reminder);
    setNotifyDaysStr(
      item.reminder
        ? String(item.notify_days != null ? item.notify_days : getDefaultNotifyDays(item.frequency))
        : ''
    );
    setEarmark(!isIncome && Boolean(item.earmark));
    setAccountId(item.account_id || '');
    setTransferAccountId(!isIncome ? item.transfer_account_id || '' : '');
    setCategoryId(item.category_id || '');
    setFormError('');
    setNotice('');

    if (!item.schedule) {
      setScheduleMode('none');
      setWeekday('monday');
      setNthStr('1');
      setDayStr('1');
      setMonthStr('1');
      setUseYearlyNthMonth(false);
      return;
    }

    setScheduleMode(item.schedule.type);
    setWeekday(item.schedule.weekday || 'monday');
    setNthStr(item.schedule.nth != null ? String(item.schedule.nth) : '1');
    setDayStr(item.schedule.day != null ? String(item.schedule.day) : '1');
    setMonthStr(item.schedule.month != null ? String(item.schedule.month) : '1');
    setUseYearlyNthMonth(item.frequency === 'yearly' && item.schedule.month != null);
  };

  const buildSchedulePayload = (): RecurringSchedule | null => {
    if (frequency === 'bi-monthly') {
      return {
        type: scheduleMode === 'fifteenth_last' ? 'fifteenth_last' : 'first_fifteenth',
        scope: 'bi-monthly',
      };
    }
    if (scheduleMode === 'none') return null;
    if (frequency === 'weekly') {
      return { type: 'weekday', scope: 'week', weekday };
    }
    if (frequency === 'monthly') {
      if (scheduleMode === 'day_of_period') {
        return { type: 'day_of_period', scope: 'month', day: Number(dayStr) };
      }
      return { type: 'nth_weekday', scope: 'month', nth: Number(nthStr), weekday };
    }
    if (scheduleMode === 'day_of_period') {
      return { type: 'day_of_period', scope: 'year', day: Number(dayStr) };
    }
    if (scheduleMode === 'month_day') {
      return { type: 'month_day', scope: 'year', month: Number(monthStr), day: Number(dayStr) };
    }
    return {
      type: 'nth_weekday',
      scope: 'year',
      nth: Number(nthStr),
      weekday,
      month: useYearlyNthMonth ? Number(monthStr) : null,
    };
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setFormError('');
    setNotice('');

    const parsedAmt = parseBillAmount(amountStr);
    if (isNaN(parsedAmt) || parsedAmt === 0) {
      setFormError(copy.emptyAmountErr);
      return;
    }
    if (isIncome ? parsedAmt < 0 : parsedAmt > 0) {
      setFormError(copy.signAmountErr);
      return;
    }
    const parsedInt = parseInt(intervalStr, 10);
    if (isNaN(parsedInt) || parsedInt < 1) {
      setFormError('Interval must be at least 1.');
      return;
    }
    const trimmedName = name.trim();
    if (Array.from(trimmedName).length >= 20) {
      setFormError(copy.nameTooLongErr);
      return;
    }
    if (!counterparty.trim()) {
      setFormError(copy.missingCounterpartyErr);
      return;
    }

    let notifyDaysPayload: number | null = null;
    if (reminder) {
      const trimmedNotify = notifyDaysStr.trim();
      if (trimmedNotify !== '') {
        if (!/^\d+$/.test(trimmedNotify)) {
          setFormError(
            `Notify days must be a whole number between ${MIN_NOTIFY_DAYS} and ${MAX_NOTIFY_DAYS}.`
          );
          return;
        }
        const parsedNotify = parseInt(trimmedNotify, 10);
        if (parsedNotify < MIN_NOTIFY_DAYS || parsedNotify > MAX_NOTIFY_DAYS) {
          setFormError(
            `Notify days must be between ${MIN_NOTIFY_DAYS} and ${MAX_NOTIFY_DAYS} days.`
          );
          return;
        }
        notifyDaysPayload = parsedNotify;
      }
    }

    const payload: RecurringTransactionRequest = {
      account_id: accountId || null,
      transfer_account_id:
        !isIncome && accountId && transferAccountId && transferAccountId !== accountId
          ? transferAccountId
          : null,
      category_id: accountId && categoryId ? categoryId : null,
      amount: parsedAmt,
      last_date_applied: lastDate.trim() || null,
      frequency,
      interval: parsedInt,
      schedule: buildSchedulePayload(),
      name: trimmedName,
      entity: counterparty.trim(),
      description: description.trim(),
      reminder,
      notify_days: notifyDaysPayload,
      earmark: isIncome ? false : earmark,
    };

    const label = trimmedName || payload.entity;
    setSubmitting(true);
    try {
      if (editingId) {
        await onUpdate(editingId, payload);
        setNotice(copy.updatedNotice(label));
      } else {
        await onCreate(payload);
        setNotice(copy.addedNotice(label));
      }
      resetForm();
    } catch (err: unknown) {
      setFormError(err instanceof Error ? err.message : copy.saveFailedErr);
    } finally {
      setSubmitting(false);
    }
  };

  const handleConfirmDelete = async (id: string) => {
    setDeletingId(id);
    setFormError('');
    setNotice('');
    try {
      await onDelete(id);
      if (editingId === id) resetForm();
      setConfirmDeleteId(null);
      setNotice(copy.deletedNotice);
    } catch (err: unknown) {
      setFormError(err instanceof Error ? err.message : copy.deleteFailedErr);
    } finally {
      setDeletingId(null);
    }
  };

  const normalizeAmountOnBlur = () => {
    setAmountStr((prev) =>
      isIncome ? normalizePositiveIncomeAmountInput(prev) : normalizeNegativeBillAmountInput(prev)
    );
  };

  return (
    <div className="card account-detail-card">
      <div className="account-detail-header">
        <div className="account-detail-info">
          <div className="account-title-row">
            <h2>{copy.title}</h2>
          </div>
          <p className="account-desc-text">{copy.description}</p>
        </div>
        <div className="account-balances">
          <div className="balance-box current-balance-box">
            <span className="balance-label">{copy.countLabel}</span>
            <span className="balance-value balance-zero">{items.length}</span>
            <span className="balance-subtext">{copy.countSubtext}</span>
          </div>
        </div>
      </div>

      <section className="new-record-section">
        <div className="section-title-row">
          <h3>{editingId ? copy.editTitle : copy.newTitle}</h3>
          <span className="section-subtitle">
            {editingId ? copy.editSubtitle : copy.newSubtitle}
          </span>
        </div>

        {formError && <div className="alert-error mb-3">{formError}</div>}
        {notice && <div className="notice-banner mb-3">{notice}</div>}

        <form onSubmit={handleSubmit} className="new-record-form">
          <div className="bill-form-primary">
            <div className="field-group field-amount">
              <label htmlFor={`${kind}-amount`}>Amount</label>
              <div className={`amount-input-wrapper ${amountColorClass}`}>
                <span className={`currency-prefix ${amountColorClass}`}>$</span>
                <input
                  id={`${kind}-amount`}
                  type="text"
                  inputMode="decimal"
                  required
                  placeholder="0.00"
                  value={amountStr}
                  onChange={(e) => {
                    const val = e.target.value;
                    if (/^[0-9.,-]*$/.test(val)) setAmountStr(val);
                  }}
                  onBlur={normalizeAmountOnBlur}
                  className={`amount-input ${amountColorClass}`}
                />
              </div>
            </div>

            <div className="field-group">
              <label htmlFor={`${kind}-name`}>Name</label>
              <input
                id={`${kind}-name`}
                type="text"
                maxLength={19}
                placeholder={copy.namePlaceholder}
                value={name}
                onChange={(e) => setName(e.target.value)}
              />
            </div>

            <div className="field-group">
              <label htmlFor={`${kind}-counterparty`}>{copy.counterpartyLabel}</label>
              <input
                id={`${kind}-counterparty`}
                type="text"
                maxLength={255}
                required
                placeholder={copy.counterpartyPlaceholder}
                value={counterparty}
                onChange={(e) => setCounterparty(e.target.value)}
              />
            </div>

            <div className="field-group">
              <label htmlFor={`${kind}-frequency`}>Frequency</label>
              <select
                id={`${kind}-frequency`}
                value={frequency}
                onChange={(e) => handleFrequencyChange(e.target.value as RecurringFrequency)}
              >
                <option value="weekly">Weekly</option>
                <option value="bi-monthly">Bi-Monthly</option>
                <option value="monthly">Monthly</option>
                <option value="yearly">Yearly</option>
              </select>
            </div>

            <div className="field-group">
              <label
                htmlFor={`${kind}-interval`}
                title="Repeat interval (e.g., 1 = every period, 6 = every 6 periods)"
              >
                {formatRecurringIntervalLabel(frequency, intervalStr)}
              </label>
              <input
                id={`${kind}-interval`}
                type="number"
                min={1}
                step={1}
                required
                value={intervalStr}
                onKeyDown={(e) => {
                  if (['-', '+', 'e', 'E', '.', ','].includes(e.key)) e.preventDefault();
                }}
                onChange={(e) => {
                  const val = e.target.value;
                  if (isValidBillIntervalInput(val)) setIntervalStr(val);
                }}
                onBlur={() => setIntervalStr((prev) => normalizePositiveBillIntervalInput(prev))}
              />
            </div>

            <div className="field-group">
              <label htmlFor={`${kind}-last-date`}>{copy.lastDateLabel}</label>
              <DateInput id={`${kind}-last-date`} value={lastDate} onChange={setLastDate} />
            </div>
          </div>

          <RecurringScheduleRuleFields
            kind={kind}
            frequency={frequency}
            scheduleMode={scheduleMode}
            weekday={weekday}
            nthStr={nthStr}
            dayStr={dayStr}
            monthStr={monthStr}
            useYearlyNthMonth={useYearlyNthMonth}
            onScheduleModeChange={setScheduleMode}
            onWeekdayChange={setWeekday}
            onNthChange={setNthStr}
            onDayChange={setDayStr}
            onMonthChange={setMonthStr}
            onUseYearlyNthMonthChange={setUseYearlyNthMonth}
          />

          <div className="bill-form-grid mt-3">
            <div className="field-group">
              <label htmlFor={`${kind}-account`}>Linked Account (Optional)</label>
              <select
                id={`${kind}-account`}
                value={accountId}
                onChange={(e) => {
                  const nextAcc = e.target.value;
                  setAccountId(nextAcc);
                  if (!nextAcc) {
                    setCategoryId('');
                    setTransferAccountId('');
                  } else if (nextAcc === transferAccountId) {
                    setTransferAccountId('');
                  }
                }}
              >
                <option value="">Unlinked</option>
                {eligibleAccounts.map((acc) => (
                  <option key={acc.id} value={acc.id}>
                    {acc.name} ({acc.type})
                  </option>
                ))}
              </select>
            </div>

            {!isIncome && allowTransfers && (
              <div className="field-group">
                <label htmlFor={`${kind}-transfer-account`}>Transfer To (Optional)</label>
                <select
                  id={`${kind}-transfer-account`}
                  value={accountId ? transferAccountId : ''}
                  disabled={!accountId}
                  onChange={(e) => {
                    const nextDest = e.target.value;
                    setTransferAccountId(nextDest);
                    if (nextDest && !counterparty.trim()) {
                      const destAcc = accountById.get(nextDest);
                      if (destAcc) setCounterparty(destAcc.name);
                    }
                  }}
                >
                  <option value="">None (Standard bill)</option>
                  {transferDestinationAccounts.map((acc) => {
                    const isFlow = isCashFlowAccount(acc);
                    return (
                      <option key={acc.id} value={acc.id}>
                        {acc.name} ({isFlow ? `${acc.type} — Money In` : acc.type})
                      </option>
                    );
                  })}
                </select>
              </div>
            )}

            <div className="field-group">
              <label htmlFor={`${kind}-category`}>Category (Requires Account)</label>
              <select
                id={`${kind}-category`}
                value={accountId ? categoryId : ''}
                disabled={!accountId}
                onChange={(e) => setCategoryId(e.target.value)}
              >
                <option value="">Uncategorized</option>
                {categories.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                    {c.is_default ? ' (Default)' : ''}
                  </option>
                ))}
              </select>
            </div>

            <div className="field-group bill-form-span-2">
              <label htmlFor={`${kind}-description`}>Description</label>
              <input
                id={`${kind}-description`}
                type="text"
                maxLength={500}
                placeholder="Optional memo for created transaction records"
                value={description}
                onChange={(e) => setDescription(e.target.value)}
              />
            </div>

            <div className="field-group" style={{ justifyContent: 'flex-end' }}>
              <label className="uncategorized-toggle" style={{ height: '38px' }}>
                <input
                  type="checkbox"
                  checked={reminder}
                  onChange={(e) => {
                    const checked = e.target.checked;
                    setReminder(checked);
                    setNotifyDaysStr(checked ? String(getDefaultNotifyDays(frequency)) : '');
                  }}
                />
                <span>Reminder alert</span>
              </label>
            </div>

            {reminder && (
              <div className="field-group">
                <label htmlFor={`${kind}-notify-days`}>
                  Notify days in advance (1–{MAX_NOTIFY_DAYS})
                </label>
                <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
                  <input
                    id={`${kind}-notify-days`}
                    type="number"
                    min={MIN_NOTIFY_DAYS}
                    max={MAX_NOTIFY_DAYS}
                    step={1}
                    placeholder={String(getDefaultNotifyDays(frequency))}
                    value={notifyDaysStr}
                    style={{ width: '76px', minWidth: '76px', flex: '0 0 76px' }}
                    onKeyDown={(e) => {
                      if (['-', '+', 'e', 'E', '.', ','].includes(e.key)) e.preventDefault();
                    }}
                    onChange={(e) => {
                      const val = e.target.value;
                      if (val === '' || /^\d+$/.test(val)) setNotifyDaysStr(val);
                    }}
                  />
                  <span className="text-sm text-muted" style={{ whiteSpace: 'nowrap' }}>
                    days
                  </span>
                </div>
              </div>
            )}

            {!isIncome && (
              <div className="field-group" style={{ justifyContent: 'flex-end' }}>
                <label className="uncategorized-toggle" style={{ height: '38px' }}>
                  <input
                    type="checkbox"
                    checked={earmark}
                    onChange={(e) => setEarmark(e.target.checked)}
                  />
                  <span>Earmark toward balance</span>
                </label>
              </div>
            )}
          </div>

          <div className="new-record-actions">
            <button type="submit" className="btn-primary" disabled={submitting}>
              {submitting ? 'Saving...' : editingId ? copy.saveSubmitLabel : copy.addSubmitLabel}
            </button>
            {editingId && (
              <button
                type="button"
                className="btn-secondary"
                disabled={submitting}
                onClick={resetForm}
              >
                Cancel Edit
              </button>
            )}
          </div>
        </form>
      </section>

      <RecurringScheduleTable
        copy={copy}
        sortedItems={sortedItems}
        totalCount={items.length}
        editingId={editingId}
        applyingId={applyingId}
        confirmDeleteId={confirmDeleteId}
        deletingId={deletingId}
        allowTransfers={allowTransfers}
        accountById={accountById}
        accountNameById={accountNameById}
        categoryNameById={categoryNameById}
        onApply={onApply}
        onStartEdit={startEdit}
        onRequestDelete={setConfirmDeleteId}
        onCancelDelete={() => setConfirmDeleteId(null)}
        onConfirmDelete={handleConfirmDelete}
      />
    </div>
  );
}
