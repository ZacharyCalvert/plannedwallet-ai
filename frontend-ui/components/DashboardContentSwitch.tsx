'use client';

import type { Dispatch, SetStateAction } from 'react';
import type {
  Account,
  Budget,
  Category,
  Perspective,
  PinnedBalanceRef,
  RecurringTransaction,
  RecurringTransactionRequest,
  UserSession,
} from '../lib/types';
import { isPinnedBalance } from '../lib/userSettings';
import { AccountRouteView } from './AccountRouteView';
import { BillsPane } from './BillsPane';
import { BudgetDetail } from './budgets/BudgetDetail';
import { BudgetForm } from './budgets/BudgetForm';
import { IncomesPane } from './IncomesPane';
import { NewAccountForm } from './NewAccountForm';
import { NewPerspectiveForm } from './NewPerspectiveForm';
import { PerspectiveDetail } from './PerspectiveDetail';
import { UserDetailsPane } from './UserDetailsPane';

export type DashboardView =
  | { kind: 'home' }
  | { kind: 'user' }
  | { kind: 'new-account' }
  | { kind: 'new-perspective' }
  | { kind: 'perspective'; perspectiveId: string }
  | { kind: 'new-budget' }
  | { kind: 'budget'; budgetId: string }
  | { kind: 'bills' }
  | { kind: 'incomes' }
  | { kind: 'account'; accountId: string; tab?: string };

interface DashboardContentSwitchProps {
  view: DashboardView;
  session: UserSession;
  accounts: Account[];
  accountsLoaded: boolean;
  perspectives: Perspective[];
  budgets: Budget[];
  recurringTransactions: RecurringTransaction[];
  bills: RecurringTransaction[];
  incomes: RecurringTransaction[];
  categories: Category[];
  applyingRecurringId: string | null;
  accountRefreshVersions: Record<string, number>;
  dailyUpdatesRefreshVersion: number;
  isSubscriber: boolean;
  pinnedBalances: PinnedBalanceRef[];
  onSetView: (next: DashboardView) => void;
  onSetPerspectives: Dispatch<SetStateAction<Perspective[]>>;
  onSetBudgets: Dispatch<SetStateAction<Budget[]>>;
  onSetCategories: Dispatch<SetStateAction<Category[]>>;
  onSessionTokenChange?: (nextToken: string) => void;
  onUserDeleted: () => void;
  onAccountCreated: (acc: Account) => void;
  onAccountUpdated: (acc: Account) => void;
  onAccountDeleted: (id: string) => void;
  onCancelCreate: () => void;
  onCreateRecurring: (payload: RecurringTransactionRequest) => Promise<void>;
  onUpdateRecurring: (id: string, payload: RecurringTransactionRequest) => Promise<void>;
  onDeleteRecurring: (id: string) => Promise<void>;
  onApplyRecurring: (tx: RecurringTransaction) => Promise<void>;
  onTogglePin: (ref: PinnedBalanceRef) => void;
}

export function DashboardContentSwitch({
  view,
  session,
  accounts,
  accountsLoaded,
  perspectives,
  budgets,
  recurringTransactions,
  bills,
  incomes,
  categories,
  applyingRecurringId,
  accountRefreshVersions,
  dailyUpdatesRefreshVersion,
  isSubscriber,
  pinnedBalances,
  onSetView,
  onSetPerspectives,
  onSetBudgets,
  onSetCategories,
  onSessionTokenChange,
  onUserDeleted,
  onAccountCreated,
  onAccountUpdated,
  onAccountDeleted,
  onCancelCreate,
  onCreateRecurring,
  onUpdateRecurring,
  onDeleteRecurring,
  onApplyRecurring,
  onTogglePin,
}: DashboardContentSwitchProps) {
  if (view.kind === 'home') {
    return accountsLoaded ? (
      <div className="card empty-prompt">
        <p>Select an account from the left pane or click <strong>+</strong> to create an account.</p>
      </div>
    ) : (
      <div className="card empty-prompt"><p>Loading accounts...</p></div>
    );
  }
  if (view.kind === 'user') {
    return (
      <UserDetailsPane
        session={session}
        accounts={accounts}
        onSessionTokenChange={onSessionTokenChange}
        onUserDeleted={onUserDeleted}
        onBackToAccounts={onCancelCreate}
      />
    );
  }
  if (view.kind === 'new-account') {
    return <NewAccountForm token={session.token} onSuccess={onAccountCreated} onCancel={onCancelCreate} />;
  }
  if (view.kind === 'new-perspective') {
    return (
      <NewPerspectiveForm
        token={session.token}
        accounts={accounts}
        recurringTransactions={recurringTransactions}
        onSuccess={(created) => {
          onSetPerspectives((prev) => [created, ...prev]);
          onSetView({ kind: 'perspective', perspectiveId: created.id });
        }}
        onCancel={onCancelCreate}
      />
    );
  }
  if (view.kind === 'perspective') {
    return (
      <PerspectiveDetail
        perspectiveId={view.perspectiveId}
        token={session.token}
        allAccounts={accounts}
        allRecurringTransactions={recurringTransactions}
        categories={categories}
        onPerspectiveUpdated={(updated) =>
          onSetPerspectives((prev) => prev.map((p) => (p.id === updated.id ? updated : p)))
        }
        onPerspectiveDeleted={(deletedId) => {
          const remaining = perspectives.filter((p) => p.id !== deletedId);
          onSetPerspectives(remaining);
          if (remaining.length > 0) {
            onSetView({ kind: 'perspective', perspectiveId: remaining[0].id });
          } else {
            onCancelCreate();
          }
        }}
        showPinToggle={isSubscriber}
        isSubscriber={isSubscriber}
        isPinned={isPinnedBalance(pinnedBalances, 'perspective', view.perspectiveId)}
        onTogglePin={() => onTogglePin({ kind: 'perspective', id: view.perspectiveId })}
      />
    );
  }
  if (view.kind === 'new-budget') {
    return (
      <BudgetForm
        token={session.token}
        accounts={accounts}
        categories={categories}
        recurringTransactions={recurringTransactions}
        onSuccess={(created) => {
          onSetBudgets((prev) => [...prev, created]);
          onSetView({ kind: 'budget', budgetId: created.id });
        }}
        onCancel={onCancelCreate}
      />
    );
  }
  if (view.kind === 'budget') {
    const selectedBudget = budgets.find((b) => b.id === view.budgetId);
    if (!selectedBudget) {
      return (
        <div className="card empty-prompt">
          <p>Budget not found.</p>
        </div>
      );
    }
    return (
      <BudgetDetail
        key={selectedBudget.id}
        budget={selectedBudget}
        token={session.token}
        accounts={accounts}
        categories={categories}
        recurringTransactions={recurringTransactions}
        onBudgetUpdated={(updated) =>
          onSetBudgets((prev) => prev.map((b) => (b.id === updated.id ? updated : b)))
        }
        onBudgetDeleted={(deletedId) => {
          const remaining = budgets.filter((b) => b.id !== deletedId);
          onSetBudgets(remaining);
          if (remaining.length > 0) {
            onSetView({ kind: 'budget', budgetId: remaining[0].id });
          } else {
            onCancelCreate();
          }
        }}
      />
    );
  }
  if (view.kind === 'bills') {
    return (
      <BillsPane
        bills={bills}
        accounts={accounts}
        categories={categories}
        applyingId={applyingRecurringId}
        allowTransfers={isSubscriber}
        onCreateBill={onCreateRecurring}
        onUpdateBill={onUpdateRecurring}
        onDeleteBill={onDeleteRecurring}
        onApplyBill={onApplyRecurring}
      />
    );
  }
  if (view.kind === 'incomes') {
    return (
      <IncomesPane
        incomes={incomes}
        accounts={accounts}
        categories={categories}
        applyingId={applyingRecurringId}
        onCreateIncome={onCreateRecurring}
        onUpdateIncome={onUpdateRecurring}
        onDeleteIncome={onDeleteRecurring}
        onApplyIncome={onApplyRecurring}
      />
    );
  }
  return (
    <AccountRouteView
      accountId={view.accountId}
      tab={view.tab}
      accounts={accounts}
      accountsLoaded={accountsLoaded}
      token={session.token}
      categories={categories}
      recurringTransactions={recurringTransactions}
      onCategoriesChange={onSetCategories}
      onAccountUpdated={onAccountUpdated}
      onAccountDeleted={onAccountDeleted}
      onTabChange={(accountId, nextTab) => onSetView({ kind: 'account', accountId, tab: nextTab })}
      onGoHome={() => onSetView({ kind: 'home' })}
      accountRefreshVersion={(accountRefreshVersions[view.accountId] || 0) + dailyUpdatesRefreshVersion}
      showPinToggle={isSubscriber}
      isPinned={isPinnedBalance(pinnedBalances, 'account', view.accountId)}
      onTogglePin={() => onTogglePin({ kind: 'account', id: view.accountId })}
      ledgerBudgets={budgets.filter((b) => b.budget_type === 'ledger')}
    />
  );
}
