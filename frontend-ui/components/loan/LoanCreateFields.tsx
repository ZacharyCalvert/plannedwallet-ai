'use client';

import { DateInput } from '../DateInput';

export interface LoanCreateFieldsState {
  startDate: string;
  originalPrincipal: string;
  useMidTermBaseline: boolean;
  trackingStartDate: string;
  trackingStartPrincipal: string;
  lastPaidDate: string;
}

interface LoanCreateFieldsProps {
  values: LoanCreateFieldsState;
  onChange: (next: LoanCreateFieldsState) => void;
  disabled?: boolean;
}

export function LoanCreateFields({
  values,
  onChange,
  disabled = false,
}: LoanCreateFieldsProps) {
  const update = (patch: Partial<LoanCreateFieldsState>) => {
    onChange({ ...values, ...patch });
  };

  return (
    <div className="loan-create-section">
      <div className="loan-form-grid">
        <div className="form-group">
          <label htmlFor="loan-start-date">Loan Start Date</label>
          <DateInput
            id="loan-start-date"
            value={values.startDate}
            onChange={(val) => update({ startDate: val })}
            required
            disabled={disabled}
          />
        </div>
        <div className="form-group">
          <label htmlFor="loan-original-principal">Original Principal ($)</label>
          <input
            id="loan-original-principal"
            type="text"
            inputMode="decimal"
            required
            disabled={disabled}
            value={values.originalPrincipal}
            onChange={(e) => update({ originalPrincipal: e.target.value })}
            placeholder="e.g. 25000.00"
          />
        </div>
      </div>

      <div className="form-group">
        <label style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', cursor: 'pointer' }}>
          <input
            id="loan-midterm-toggle"
            type="checkbox"
            disabled={disabled}
            checked={values.useMidTermBaseline}
            onChange={(e) => update({ useMidTermBaseline: e.target.checked })}
          />
          <span>Set current principal baseline (started tracking mid-loan)</span>
        </label>
        <p className="loan-field-hint">
          Optional: If you already made payments before using Planned Wallet, set today&apos;s principal
          so observed interest paid is calculated from this point forward.
        </p>
      </div>

      {values.useMidTermBaseline && (
        <div className="loan-form-grid loan-baseline-box">
          <div className="form-group">
            <label htmlFor="loan-tracking-start-date">Baseline Date</label>
            <DateInput
              id="loan-tracking-start-date"
              value={values.trackingStartDate}
              onChange={(val) => update({ trackingStartDate: val })}
              required
              disabled={disabled}
            />
          </div>
          <div className="form-group">
            <label htmlFor="loan-tracking-start-principal">Principal on Baseline Date ($)</label>
            <input
              id="loan-tracking-start-principal"
              type="text"
              inputMode="decimal"
              required
              disabled={disabled}
              value={values.trackingStartPrincipal}
              onChange={(e) => update({ trackingStartPrincipal: e.target.value })}
              placeholder="e.g. 18450.00"
            />
          </div>
        </div>
      )}

      <div className="form-group">
        <label htmlFor="loan-last-paid-date">Last Paid Date (Optional)</label>
        <DateInput
          id="loan-last-paid-date"
          value={values.lastPaidDate}
          onChange={(val) => update({ lastPaidDate: val })}
          disabled={disabled}
        />
      </div>
    </div>
  );
}
