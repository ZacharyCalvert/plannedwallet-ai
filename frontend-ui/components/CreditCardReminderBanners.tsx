'use client';

import type { Account } from '../lib/types';
import { formatOrdinalDay, getDueCreditCardAlerts } from '../lib/creditCardAlerts';

interface CreditCardReminderBannersProps {
  accounts: Account[];
  hiddenIds: Set<string>;
  payingAccountId: string | null;
  onMarkPaid: (account: Account) => void;
  onHide: (accountId: string) => void;
  onSelectAccount?: (accountId: string) => void;
}

export function CreditCardReminderBanners({
  accounts,
  hiddenIds,
  payingAccountId,
  onMarkPaid,
  onHide,
  onSelectAccount,
}: CreditCardReminderBannersProps) {
  const reminders = getDueCreditCardAlerts(accounts, hiddenIds);
  if (reminders.length === 0) return null;

  return (
    <div className="bill-reminders-stack" role="region" aria-label="Payment Reminders">
      {reminders.map((item) => {
        const isOverdue = item.daysOverdue > 0;
        const isCriticalOverdue = item.daysOverdue > 7;
        const isPaying = payingAccountId === item.account.id;
        const isLoan = item.account.type === 'loan';
        const pillLabel = isLoan
          ? isOverdue
            ? 'Loan Due'
            : 'Loan Payment Due'
          : isOverdue
          ? 'Credit Card Due'
          : 'Credit Card Payment Due';
        const statusText = isOverdue
          ? `Overdue by ${item.daysOverdue} day${item.daysOverdue === 1 ? '' : 's'} (since ${item.alertOn})`
          : `Due today (${item.alertOn})`;

        return (
          <div
            key={item.account.id}
            className={`bill-reminder-banner ${isCriticalOverdue ? 'bill-reminder-overdue' : 'bill-reminder-upcoming'}`}
          >
            <div className="bill-reminder-content">
              <span className={`bill-reminder-pill ${isCriticalOverdue ? 'overdue' : 'upcoming'}`}>
                {pillLabel}
              </span>
              {onSelectAccount ? (
                <button
                  type="button"
                  className="btn-secondary btn-sm"
                  onClick={() => onSelectAccount(item.account.id)}
                >
                  {item.account.name}
                </button>
              ) : (
                <strong>{item.account.name}</strong>
              )}
              <span className="bill-reminder-date">
                {statusText} &middot; Monthly on the {formatOrdinalDay(item.alertDay)}
              </span>
            </div>
            <div className="bill-reminder-actions">
              <button
                type="button"
                className="btn-paid btn-sm btn-reminder-action"
                onClick={() => onMarkPaid(item.account)}
                disabled={isPaying}
              >
                {isPaying ? 'Saving…' : 'Paid'}
              </button>
              <button
                type="button"
                className="btn-secondary btn-sm"
                onClick={() => onHide(item.account.id)}
                disabled={isPaying}
                title="Hide this reminder for this session"
              >
                Hide
              </button>
            </div>
          </div>
        );
      })}
    </div>
  );
}
