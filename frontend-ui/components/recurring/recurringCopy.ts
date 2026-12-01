import type { Account } from '../../lib/types';

export type ScheduleMode =
  | 'none'
  | 'weekday'
  | 'day_of_period'
  | 'nth_weekday'
  | 'month_day'
  | 'first_fifteenth'
  | 'fifteenth_last';

export const WEEKDAYS = [
  'sunday',
  'monday',
  'tuesday',
  'wednesday',
  'thursday',
  'friday',
  'saturday',
];

export const MONTHS = [
  'January',
  'February',
  'March',
  'April',
  'May',
  'June',
  'July',
  'August',
  'September',
  'October',
  'November',
  'December',
];

export interface PaneCopyConfig {
  title: string;
  description: string;
  countLabel: string;
  countSubtext: string;
  newTitle: string;
  editTitle: string;
  newSubtitle: string;
  editSubtitle: string;
  namePlaceholder: string;
  counterpartyLabel: string;
  counterpartyPlaceholder: string;
  lastDateLabel: string;
  emptyAmountErr: string;
  signAmountErr: string;
  missingCounterpartyErr: string;
  nameTooLongErr: string;
  saveFailedErr: string;
  deleteFailedErr: string;
  deletedNotice: string;
  addSubmitLabel: string;
  saveSubmitLabel: string;
  tableHeading: string;
  firstColumnHeader: string;
  emptyTableText: string;
  addedNotice: (label: string) => string;
  updatedNotice: (label: string) => string;
}

export const COPY_BY_KIND: Record<'bill' | 'income', PaneCopyConfig> = {
  bill: {
    title: 'Bills',
    description:
      'Manage recurring bills, due-date schedules, reminder alerts, and one-click account application',
    countLabel: 'Active Bills',
    countSubtext: 'Scheduled & tracked',
    newTitle: 'New Bill',
    editTitle: 'Edit Bill',
    newSubtitle: 'Configure recurring schedule, reminder flag, and optional account link',
    editSubtitle: 'Update bill amount, cadence, schedule, or linked account',
    namePlaceholder: 'e.g. Electric',
    counterpartyLabel: 'Recipient',
    counterpartyPlaceholder: 'e.g. City Electric Utility',
    lastDateLabel: 'Last Date Paid',
    emptyAmountErr: 'Please enter a valid non-zero amount (e.g., -125.00).',
    signAmountErr: 'Bill amount must be negative (e.g., -125.00).',
    missingCounterpartyErr: 'Recipient is required.',
    nameTooLongErr: 'Bill Name must be under 20 characters.',
    saveFailedErr: 'Failed to save bill.',
    deleteFailedErr: 'Failed to delete bill.',
    deletedNotice: 'Bill deleted.',
    addSubmitLabel: 'Add Bill',
    saveSubmitLabel: 'Save Bill',
    tableHeading: 'Configured Bills',
    firstColumnHeader: 'Bill',
    emptyTableText: 'No bills configured yet. Use the form above to add your first bill.',
    addedNotice: (label) => `Added bill "${label}".`,
    updatedNotice: (label) => `Updated bill "${label}".`,
  },
  income: {
    title: 'Income',
    description:
      'Manage recurring income streams, deposit schedules, reminder alerts, and one-click account application',
    countLabel: 'Active Income',
    countSubtext: 'Scheduled & tracked',
    newTitle: 'New Income',
    editTitle: 'Edit Income',
    newSubtitle: 'Configure recurring schedule, reminder flag, and optional account link',
    editSubtitle: 'Update income amount, cadence, schedule, or linked account',
    namePlaceholder: 'e.g. Paycheck',
    counterpartyLabel: 'Source',
    counterpartyPlaceholder: 'e.g. Employer Payroll',
    lastDateLabel: 'Last Date Received',
    emptyAmountErr: 'Please enter a valid non-zero amount (e.g., 2,500.00).',
    signAmountErr: 'Income amount must be positive (e.g., 2,500.00).',
    missingCounterpartyErr: 'Source is required.',
    nameTooLongErr: 'Income Name must be under 20 characters.',
    saveFailedErr: 'Failed to save income.',
    deleteFailedErr: 'Failed to delete income.',
    deletedNotice: 'Income deleted.',
    addSubmitLabel: 'Add Income',
    saveSubmitLabel: 'Save Income',
    tableHeading: 'Configured Income',
    firstColumnHeader: 'Income',
    emptyTableText:
      'No income configured yet. Use the form above to add your first income entry.',
    addedNotice: (label) => `Added income "${label}".`,
    updatedNotice: (label) => `Updated income "${label}".`,
  },
};

export function isRecordSupportedAccount(acc: Account): boolean {
  const t = (acc.type || '').toLowerCase();
  return t === 'checking' || t === 'savings' || t === 'credit card' || t === 'credit_card';
}

export function isCashFlowAccount(acc: Account): boolean {
  const t = (acc.type || '').toLowerCase();
  return t === 'snapshot' || t === 'asset' || t === 'assets';
}

export function capitalize(s: string): string {
  return s ? s.charAt(0).toUpperCase() + s.slice(1) : '';
}
