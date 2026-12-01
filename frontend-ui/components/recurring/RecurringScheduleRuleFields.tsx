'use client';

import type { RecurringFrequency } from '../../lib/types';
import {
  MONTHS,
  WEEKDAYS,
  capitalize,
  type ScheduleMode,
} from './recurringCopy';

interface RecurringScheduleRuleFieldsProps {
  kind: 'bill' | 'income';
  frequency: RecurringFrequency;
  scheduleMode: ScheduleMode;
  weekday: string;
  nthStr: string;
  dayStr: string;
  monthStr: string;
  useYearlyNthMonth: boolean;
  onScheduleModeChange: (mode: ScheduleMode) => void;
  onWeekdayChange: (wd: string) => void;
  onNthChange: (nth: string) => void;
  onDayChange: (day: string) => void;
  onMonthChange: (month: string) => void;
  onUseYearlyNthMonthChange: (use: boolean) => void;
}

export function RecurringScheduleRuleFields({
  kind,
  frequency,
  scheduleMode,
  weekday,
  nthStr,
  dayStr,
  monthStr,
  useYearlyNthMonth,
  onScheduleModeChange,
  onWeekdayChange,
  onNthChange,
  onDayChange,
  onMonthChange,
  onUseYearlyNthMonthChange,
}: RecurringScheduleRuleFieldsProps) {
  return (
    <div className="bill-form-grid mt-3">
      <div className="field-group">
        <label htmlFor={`${kind}-schedule-mode`}>Schedule Rule</label>
        <select
          id={`${kind}-schedule-mode`}
          value={scheduleMode}
          onChange={(e) => onScheduleModeChange(e.target.value as ScheduleMode)}
        >
          {frequency === 'bi-monthly' ? (
            <>
              <option value="first_fifteenth">1st and 15th of month</option>
              <option value="fifteenth_last">15th and last day of month</option>
            </>
          ) : (
            <>
              <option value="none">None (use frequency + last date)</option>
              {frequency === 'weekly' && <option value="weekday">Day of week</option>}
              {frequency === 'monthly' && (
                <>
                  <option value="day_of_period">Day of month (e.g. 1st, 15th, 31st)</option>
                  <option value="nth_weekday">Nth weekday of month</option>
                </>
              )}
              {frequency === 'yearly' && (
                <>
                  <option value="month_day">Specific Month &amp; Day</option>
                  <option value="day_of_period">Day of year (1–366)</option>
                  <option value="nth_weekday">Nth weekday of year / month</option>
                </>
              )}
            </>
          )}
        </select>
      </div>

      {scheduleMode === 'weekday' && (
        <div className="field-group">
          <label htmlFor={`${kind}-weekday`}>Weekday</label>
          <select
            id={`${kind}-weekday`}
            value={weekday}
            onChange={(e) => onWeekdayChange(e.target.value)}
          >
            {WEEKDAYS.map((wd) => (
              <option key={wd} value={wd}>
                {capitalize(wd)}
              </option>
            ))}
          </select>
        </div>
      )}

      {scheduleMode === 'day_of_period' && (
        <div className="field-group">
          <label htmlFor={`${kind}-day-of-period`}>
            {frequency === 'yearly' ? 'Day of Year (1–366)' : 'Day of Month (1–31, 31 = Last)'}
          </label>
          <input
            id={`${kind}-day-of-period`}
            type="number"
            min={1}
            max={frequency === 'yearly' ? 366 : 31}
            required
            value={dayStr}
            onChange={(e) => onDayChange(e.target.value)}
          />
        </div>
      )}

      {scheduleMode === 'month_day' && (
        <>
          <div className="field-group">
            <label htmlFor={`${kind}-month`}>Month</label>
            <select
              id={`${kind}-month`}
              value={monthStr}
              onChange={(e) => onMonthChange(e.target.value)}
            >
              {MONTHS.map((mName, idx) => (
                <option key={mName} value={String(idx + 1)}>
                  {mName}
                </option>
              ))}
            </select>
          </div>
          <div className="field-group">
            <label htmlFor={`${kind}-month-day`}>Day</label>
            <input
              id={`${kind}-month-day`}
              type="number"
              min={1}
              max={31}
              required
              value={dayStr}
              onChange={(e) => onDayChange(e.target.value)}
            />
          </div>
        </>
      )}

      {scheduleMode === 'nth_weekday' && (
        <>
          <div className="field-group">
            <label htmlFor={`${kind}-nth`}>Occurrence</label>
            <select
              id={`${kind}-nth`}
              value={nthStr}
              onChange={(e) => onNthChange(e.target.value)}
            >
              <option value="1">1st</option>
              <option value="2">2nd</option>
              <option value="3">3rd</option>
              <option value="4">4th</option>
              <option value="5">5th</option>
              <option value="-1">Last</option>
            </select>
          </div>
          <div className="field-group">
            <label htmlFor={`${kind}-nth-weekday`}>Weekday</label>
            <select
              id={`${kind}-nth-weekday`}
              value={weekday}
              onChange={(e) => onWeekdayChange(e.target.value)}
            >
              {WEEKDAYS.map((wd) => (
                <option key={wd} value={wd}>
                  {capitalize(wd)}
                </option>
              ))}
            </select>
          </div>
          {frequency === 'yearly' && (
            <div className="field-group">
              <label htmlFor={`${kind}-yearly-month`}>Specific Month (Optional)</label>
              <select
                id={`${kind}-yearly-month`}
                value={useYearlyNthMonth ? monthStr : ''}
                onChange={(e) => {
                  if (!e.target.value) {
                    onUseYearlyNthMonthChange(false);
                  } else {
                    onUseYearlyNthMonthChange(true);
                    onMonthChange(e.target.value);
                  }
                }}
              >
                <option value="">Any month in year (1st..53rd)</option>
                {MONTHS.map((mName, idx) => (
                  <option key={mName} value={String(idx + 1)}>
                    {mName}
                  </option>
                ))}
              </select>
            </div>
          )}
        </>
      )}
    </div>
  );
}
