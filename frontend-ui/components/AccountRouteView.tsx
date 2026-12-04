'use client';

import type { Dispatch, SetStateAction } from 'react';
import { Account, Budget, Category, RecurringTransaction } from '../lib/types';
import { AccountDetail } from './AccountDetail';
import { SnapshotAccountDetail } from './SnapshotAccountDetail';
import { AssetAccountDetail } from './AssetAccountDetail';
import { LoanAccountDetail } from './loan/LoanAccountDetail';

export interface AccountRouteViewProps {
  accountId: string;
  tab?: string;
  accounts: Account[];
  accountsLoaded: boolean;
  token: string;
  categories: Category[];
  recurringTransactions: RecurringTransaction[];
  onCategoriesChange: Dispatch<SetStateAction<Category[]>>;
  onAccountUpdated: (updated: Account) => void;
  onAccountDeleted: (deletedId: string) => void;
  onTabChange: (accountId: string, nextTab: string) => void;
  onGoHome: () => void;
  accountRefreshVersion: number;
  showPinToggle?: boolean;
  isPinned?: boolean;
  onTogglePin?: () => void;
  ledgerBudgets?: Budget[];
}

export function AccountRouteView({
  accountId,
  tab,
  accounts,
  accountsLoaded,
  token,
  categories,
  recurringTransactions,
  onCategoriesChange,
  onAccountUpdated,
  onAccountDeleted,
  onTabChange,
  onGoHome,
  accountRefreshVersion,
  showPinToggle = false,
  isPinned = false,
  onTogglePin,
  ledgerBudgets = [],
}: AccountRouteViewProps) {
  const account = accounts.find((a) => a.id === accountId);

  if (!accountsLoaded) {
    return <div className="card empty-prompt"><p>Loading account...</p></div>;
  }

  if (!account) {
    return (
      <div className="card empty-prompt">
        <p>Account not found or you do not have access.</p>
        <button type="button" className="btn-secondary btn-sm" onClick={onGoHome}>
          Go to Accounts
        </button>
      </div>
    );
  }

  const handleTabChange = (nextTab: string) => {
    onTabChange(account.id, nextTab);
  };

  if (account.type === 'snapshot') {
    return (
      <SnapshotAccountDetail
        key={`${account.id}-${accountRefreshVersion}`}
        account={account}
        token={token}
        urlTab={tab}
        onTabChange={handleTabChange}
        onAccountUpdated={onAccountUpdated}
        onAccountDeleted={onAccountDeleted}
        showPinToggle={showPinToggle}
        isPinned={isPinned}
        onTogglePin={onTogglePin}
      />
    );
  }

  if (account.type === 'asset' || account.type === 'assets') {
    return (
      <AssetAccountDetail
        key={`${account.id}-${accountRefreshVersion}`}
        account={account}
        token={token}
        urlTab={tab}
        onTabChange={handleTabChange}
        onAccountUpdated={onAccountUpdated}
        onAccountDeleted={onAccountDeleted}
        showPinToggle={showPinToggle}
        isPinned={isPinned}
        onTogglePin={onTogglePin}
      />
    );
  }

  if (account.type === 'loan') {
    return (
      <LoanAccountDetail
        key={`${account.id}-${accountRefreshVersion}`}
        account={account}
        token={token}
        urlTab={tab}
        onTabChange={handleTabChange}
        onAccountUpdated={onAccountUpdated}
        onAccountDeleted={onAccountDeleted}
        showPinToggle={showPinToggle}
        isPinned={isPinned}
        onTogglePin={onTogglePin}
      />
    );
  }

  const accountEarmarkBills = recurringTransactions.filter(
    (tx) => tx.account_id === account.id && tx.earmark && tx.amount < 0
  );

  return (
    <AccountDetail
      key={account.id}
      account={account}
      token={token}
      categories={categories}
      earmarkedBills={accountEarmarkBills}
      onCategoriesChange={onCategoriesChange}
      urlTab={tab}
      onTabChange={handleTabChange}
      onAccountUpdated={onAccountUpdated}
      onAccountDeleted={onAccountDeleted}
      refreshVersion={accountRefreshVersion}
      showPinToggle={showPinToggle}
      isPinned={isPinned}
      onTogglePin={onTogglePin}
      ledgerBudgets={ledgerBudgets}
    />
  );
}
