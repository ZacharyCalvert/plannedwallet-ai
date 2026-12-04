'use client';

import { useState, useEffect, useMemo, useRef } from 'react';
import {
  Account,
  AccountRecord,
  Budget,
  Category,
  PatchUserSettingsRequest,
  Perspective,
  PinnedBalanceRef,
  RecurringTransaction,
  RecurringTransactionRequest,
  UserSession,
  UserSettingsPayload,
} from '../lib/types';
import {
  applyRecurringTransactionToAccount,
  createRecurringTransaction,
  deleteRecurringTransaction,
  fetchAccounts,
  fetchBudgets,
  fetchCategories,
  fetchPerspectives,
  fetchRecurringTransactions,
  fetchUserSettings,
  patchUserSettings,
  updateRecurringTransaction,
} from '../lib/api';
import { getLocalTodayIso } from '../lib/bills';
import { DailyUpdateItem, sortDailyUpdateItems } from '../lib/dailyUpdates';
import { loadPendingDailyUpdates } from '../lib/dailyUpdatesApi';
import { isJwtSubscriber } from '../lib/tokenRefresh';
import { applyAccountOrder, isPinnedBalance, togglePinnedBalance } from '../lib/userSettings';
import {
  CACHE_PREFIX,
  invalidateAccountData,
  invalidateAllAssetAccounts,
  invalidateAllPerspectives,
  sessionDataCache,
} from '../lib/dataCache';
import { getMobileHeaderTitle, MOBILE_MEDIA_QUERY } from '../lib/mobileLayout';
import { AccountsPane } from './AccountsPane';
import { DailyUpdatesModal } from './DailyUpdatesModal';
import { PinnedBalancesBar } from './PinnedBalancesBar';
import { BillReminderBanners } from './BillReminderBanners';
import { CreditCardReminderBanners } from './CreditCardReminderBanners';
import { markAccountAlertPaid } from '../lib/api/accounts';
import { DashboardContentSwitch, type DashboardView } from './DashboardContentSwitch';

interface DashboardProps {
  session: UserSession;
  onSessionTokenChange?: (nextToken: string) => void;
  onUserDeleted: () => void;
  openUserTrigger?: number;
}

export function Dashboard({
  session,
  onSessionTokenChange,
  onUserDeleted,
  openUserTrigger = 0,
}: DashboardProps) {
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [accountsLoaded, setAccountsLoaded] = useState(false);
  const [perspectives, setPerspectives] = useState<Perspective[]>([]);
  const [budgets, setBudgets] = useState<Budget[]>([]);
  const [recurringTransactions, setRecurringTransactions] = useState<RecurringTransaction[]>([]);
  const [billsActivated, setBillsActivated] = useState(false);
  const [incomesActivated, setIncomesActivated] = useState(false);
  const [categories, setCategories] = useState<Category[]>([]);
  const [hiddenReminderIds, setHiddenReminderIds] = useState<Record<string, boolean>>({});
  const [hiddenCreditCardAlertIds, setHiddenCreditCardAlertIds] = useState<Set<string>>(() => new Set());
  const [payingCreditCardId, setPayingCreditCardId] = useState<string | null>(null);
  const [applyingRecurringId, setApplyingRecurringId] = useState<string | null>(null);
  const [reminderError, setReminderError] = useState('');
  const [accountRefreshVersions, setAccountRefreshVersions] = useState<Record<string, number>>({});
  const [dailyUpdateItems, setDailyUpdateItems] = useState<DailyUpdateItem[]>([]);
  const [dailyUpdatesOpen, setDailyUpdatesOpen] = useState(false);
  const [dailyUpdatesRefreshVersion, setDailyUpdatesRefreshVersion] = useState(0);
  const [userSettings, setUserSettings] = useState<UserSettingsPayload>({
    account_order: [],
    daily_update_order: [],
    pinned_balances: [],
  });
  const [view, setView] = useState<DashboardView>({ kind: 'home' });
  const [mobileDrawerOpen, setMobileDrawerOpen] = useState(false);
  const tokenRef = useRef(session.token);
  tokenRef.current = session.token;

  const selectedId = view.kind === 'account' ? view.accountId : null;
  const selectedPerspectiveId = view.kind === 'perspective' ? view.perspectiveId : null;
  const selectedBudgetId = view.kind === 'budget' ? view.budgetId : null;
  const billsMatch = view.kind === 'bills';
  const incomesMatch = view.kind === 'incomes';
  const bills = recurringTransactions.filter((tx) => tx.amount < 0);
  const incomes = recurringTransactions.filter((tx) => tx.amount > 0);
  const showBills = bills.length > 0 || billsActivated || billsMatch;
  const showIncomes = incomes.length > 0 || incomesActivated || incomesMatch;
  const isSubscriber = isJwtSubscriber(session.token);

  const orderedAccounts = useMemo(
    () => (isSubscriber ? applyAccountOrder(accounts, userSettings.account_order) : accounts),
    [isSubscriber, accounts, userSettings.account_order]
  );

  const orderedDailyUpdateItems = useMemo(
    () =>
      isSubscriber
        ? sortDailyUpdateItems(dailyUpdateItems, userSettings.daily_update_order)
        : [],
    [isSubscriber, dailyUpdateItems, userSettings.daily_update_order]
  );

  useEffect(() => {
    if (!isSubscriber) {
      setUserSettings({ account_order: [], daily_update_order: [], pinned_balances: [] });
      return;
    }
    let cancelled = false;
    fetchUserSettings(session.token, session.username)
      .then((res) => {
        if (!cancelled && res?.settings) {
          setUserSettings({
            account_order: res.settings.account_order || [],
            daily_update_order: res.settings.daily_update_order || [],
            pinned_balances: res.settings.pinned_balances || [],
          });
        }
      })
      .catch(() => {
        // Settings load failure handled gracefully
      });
    return () => {
      cancelled = true;
    };
  }, [isSubscriber, session.token, session.username]);

  const handlePatchSettings = (patch: PatchUserSettingsRequest) => {
    if (!isSubscriber) return;
    setUserSettings((prev) => ({
      account_order: patch.account_order ?? prev.account_order,
      daily_update_order: patch.daily_update_order ?? prev.daily_update_order,
      pinned_balances: patch.pinned_balances ?? prev.pinned_balances,
    }));
    patchUserSettings(session.token, session.username, patch)
      .then((res) => {
        if (res?.settings) {
          setUserSettings({
            account_order: res.settings.account_order || [],
            daily_update_order: res.settings.daily_update_order || [],
            pinned_balances: res.settings.pinned_balances || [],
          });
        }
      })
      .catch(() => {
        // Keep optimistic UI state on transient error
      });
  };

  const handleTogglePin = (ref: PinnedBalanceRef) => {
    const nextPinned = togglePinnedBalance(userSettings.pinned_balances, ref);
    handlePatchSettings({ pinned_balances: nextPinned });
  };

  useEffect(() => {
    if (openUserTrigger > 0) {
      setView({ kind: 'user' });
    }
  }, [openUserTrigger]);

  useEffect(() => {
    if (view.kind === 'home' && accountsLoaded && orderedAccounts.length > 0) {
      setView({ kind: 'account', accountId: orderedAccounts[0].id });
    }
  }, [view.kind, accountsLoaded, orderedAccounts]);

  useEffect(() => {
    if (typeof window !== 'undefined' && window.scrollY > 0) {
      window.scrollTo({ top: 0, behavior: 'auto' });
    }
  }, [view.kind, selectedId, selectedPerspectiveId, selectedBudgetId]);

  useEffect(() => {
    setMobileDrawerOpen(false);
  }, [view, dailyUpdatesOpen, openUserTrigger]);

  useEffect(() => {
    if (!mobileDrawerOpen) return;
    const prevOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    const mq = typeof window !== 'undefined' && window.matchMedia ? window.matchMedia(MOBILE_MEDIA_QUERY) : null;
    const handleViewportChange = (e: MediaQueryListEvent) => {
      if (!e.matches) {
        setMobileDrawerOpen(false);
      }
    };
    mq?.addEventListener('change', handleViewportChange);
    return () => {
      document.body.style.overflow = prevOverflow;
      mq?.removeEventListener('change', handleViewportChange);
    };
  }, [mobileDrawerOpen]);

  useEffect(() => {
    let cancelled = false;
    setBillsActivated(false);
    setIncomesActivated(false);
    setHiddenReminderIds({});
    setReminderError('');

    fetchAccounts(session.token)
      .then((list) => {
        if (!cancelled) setAccounts(list);
      })
      .catch(() => {
        // Network or empty load handled gracefully
      })
      .finally(() => {
        if (!cancelled) setAccountsLoaded(true);
      });

    fetchRecurringTransactions(session.token)
      .then((list) => {
        if (!cancelled) setRecurringTransactions(list);
      })
      .catch(() => {
        // Recurring transactions load failure handled gracefully
      });

    fetchCategories(session.token)
      .then((list) => {
        if (!cancelled) setCategories(list);
      })
      .catch(() => {
        // Categories load failure handled gracefully
      });

    fetchPerspectives(session.token)
      .then((list) => {
        if (!cancelled) setPerspectives(list);
      })
      .catch(() => {
        // Perspectives load failure handled gracefully
      });

    fetchBudgets(session.token)
      .then((list) => {
        if (!cancelled) setBudgets(list);
      })
      .catch(() => {
        // Budgets load failure handled gracefully
      });

    return () => {
      cancelled = true;
    };
  }, [session.username]);

  useEffect(() => {
    if (billsMatch) setBillsActivated(true);
    if (incomesMatch) setIncomesActivated(true);
    if (!billsMatch && !incomesMatch) return;
    let cancelled = false;
    fetchCategories(session.token)
      .then((list) => {
        if (!cancelled) setCategories(list);
      })
      .catch(() => {});
    return () => {
      cancelled = true;
    };
  }, [billsMatch, incomesMatch, session.username]);

  useEffect(() => {
    if (!accountsLoaded) return;
    if (!isSubscriber) {
      setDailyUpdateItems([]);
      setDailyUpdatesOpen(false);
      return;
    }
    let cancelled = false;
    loadPendingDailyUpdates(tokenRef.current, accounts, getLocalTodayIso())
      .then((items) => {
        if (!cancelled) setDailyUpdateItems(items);
      })
      .catch(() => {
        // Daily update check failure handled gracefully
      });
    return () => {
      cancelled = true;
    };
  }, [accountsLoaded, accounts, isSubscriber, dailyUpdatesRefreshVersion, session.username]);

  const handleCreated = (newAcc: Account) => {
    setAccounts((prev) => [newAcc, ...prev]);
    setView({ kind: 'account', accountId: newAcc.id });
  };

  const handleActivateBills = () => {
    setBillsActivated(true);
    setView({ kind: 'bills' });
  };

  const handleActivateIncomes = () => {
    setIncomesActivated(true);
    setView({ kind: 'incomes' });
  };

  const handleAccountUpdated = (updated: Account) => {
    setAccounts((prev) => prev.map((a) => (a.id === updated.id ? updated : a)));
  };

  const handleAccountDeleted = (deletedId: string) => {
    invalidateAccountData(deletedId);
    const remaining = accounts.filter((a) => a.id !== deletedId);
    setAccounts(remaining);
    setBudgets((prev) =>
      prev.map((b) =>
        b.account_ids.includes(deletedId)
          ? { ...b, account_ids: b.account_ids.filter((id) => id !== deletedId) }
          : b
      )
    );
    setRecurringTransactions((prev) =>
      prev.map((tx) =>
        tx.account_id === deletedId ? { ...tx, account_id: null, category_id: null } : tx
      )
    );
    setView(remaining.length > 0 ? { kind: 'account', accountId: remaining[0].id } : { kind: 'home' });
  };

  const handleCategoriesUpdated: typeof setCategories = (updater) => {
    setCategories((prev) => {
      const next = typeof updater === 'function' ? updater(prev) : updater;
      const validIds = new Set(next.map((c) => c.id));
      if (next.length < prev.length) {
        setBudgets((prevBudgets) =>
          prevBudgets.map((b) =>
            b.excluded_category_ids.some((id) => !validIds.has(id))
              ? { ...b, excluded_category_ids: b.excluded_category_ids.filter((id) => validIds.has(id)) }
              : b
          )
        );
      }
      return next;
    });
  };

  const handleCreateRecurring = async (payload: RecurringTransactionRequest) => {
    const created = await createRecurringTransaction(session.token, payload);
    setRecurringTransactions((prev) => [...prev, created]);
    invalidateAllPerspectives();
    if (created.amount < 0) {
      setBillsActivated(true);
    } else {
      setIncomesActivated(true);
    }
  };

  const handleUpdateRecurring = async (id: string, payload: RecurringTransactionRequest) => {
    const updated = await updateRecurringTransaction(session.token, id, payload);
    setRecurringTransactions((prev) => prev.map((tx) => (tx.id === id ? updated : tx)));
    invalidateAllPerspectives();
  };

  const handleDeleteRecurring = async (id: string) => {
    await deleteRecurringTransaction(session.token, id);
    setRecurringTransactions((prev) => prev.filter((tx) => tx.id !== id));
    invalidateAllPerspectives();
  };

  const handleApplyRecurring = async (tx: RecurringTransaction) => {
    setReminderError('');
    setApplyingRecurringId(tx.id);
    try {
      const targetDate = tx.next_due_date || getLocalTodayIso();
      const res = await applyRecurringTransactionToAccount(session.token, tx.id, {
        date: targetDate,
      });
      setRecurringTransactions((prev) =>
        prev.map((item) => (item.id === tx.id ? res.recurring_transaction : item))
      );
      const destId =
        res.transfer_record?.account_id || res.transfer_snapshot_flow?.account_id;
      invalidateAccountData(res.record.account_id);
      if (destId) {
        invalidateAccountData(destId);
      }
      setAccountRefreshVersions((prev) => {
        const next = {
          ...prev,
          [res.record.account_id]: (prev[res.record.account_id] || 0) + 1,
        };
        if (destId) {
          next[destId] = (next[destId] || 0) + 1;
        }
        return next;
      });
    } catch (err: unknown) {
      setReminderError(
        err instanceof Error ? err.message : 'Failed to apply recurring transaction'
      );
    } finally {
      setApplyingRecurringId(null);
    }
  };

  const handleHideReminder = (id: string) => {
    setHiddenReminderIds((prev) => ({ ...prev, [id]: true }));
  };

  const handleHideCreditCardAlert = (accountId: string) => {
    setHiddenCreditCardAlertIds((prev) => new Set(prev).add(accountId));
  };

  const handleMarkPaidCreditCardAlert = async (account: Account) => {
    setReminderError('');
    setPayingCreditCardId(account.id);
    try {
      const updated = await markAccountAlertPaid(session.token, account.id, getLocalTodayIso());
      setAccounts((prev) => prev.map((a) => (a.id === updated.id ? updated : a)));
    } catch (err) {
      setReminderError(err instanceof Error ? err.message : 'Failed to mark credit card payment alert as paid');
    } finally {
      setPayingCreditCardId(null);
    }
  };

  const handleMarkPaidRecurring = async (tx: RecurringTransaction) => {
    setReminderError('');
    setApplyingRecurringId(tx.id);
    try {
      const targetDate = tx.next_due_date || getLocalTodayIso();
      const updated = await updateRecurringTransaction(session.token, tx.id, {
        account_id: tx.account_id,
        transfer_account_id: tx.transfer_account_id,
        category_id: tx.category_id,
        amount: tx.amount,
        last_date_applied: targetDate,
        frequency: tx.frequency,
        interval: tx.interval,
        schedule: tx.schedule,
        name: tx.name,
        entity: tx.entity,
        description: tx.description,
        reminder: tx.reminder,
        notify_days: tx.notify_days,
        earmark: tx.earmark,
      });
      setRecurringTransactions((prev) =>
        prev.map((item) => (item.id === tx.id ? updated : item))
      );
    } catch (err: unknown) {
      setReminderError(
        err instanceof Error ? err.message : 'Failed to mark recurring transaction as paid'
      );
    } finally {
      setApplyingRecurringId(null);
    }
  };

  const handleCancelCreate = () => {
    if (accounts.length > 0) {
      setView({ kind: 'account', accountId: accounts[0].id });
    } else if (showBills) {
      setView({ kind: 'bills' });
    } else if (showIncomes) {
      setView({ kind: 'incomes' });
    } else {
      setView({ kind: 'home' });
    }
  };

  const mobileHeaderTitle = getMobileHeaderTitle(view, accounts, perspectives, budgets);

  return (
    <div className="dashboard-layout">
      <div className="mobile-nav-bar">
        <button
          type="button"
          className="btn-mobile-menu"
          onClick={() => setMobileDrawerOpen(true)}
          aria-label="Open finances menu"
          aria-expanded={mobileDrawerOpen}
        >
          <svg
            width="18"
            height="18"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2.2"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <line x1="3" y1="6" x2="21" y2="6" />
            <line x1="3" y1="12" x2="21" y2="12" />
            <line x1="3" y1="18" x2="21" y2="18" />
          </svg>
          <span>Finances</span>
          {isSubscriber && orderedDailyUpdateItems.length > 0 && (
            <span className="daily-updates-count">{orderedDailyUpdateItems.length}</span>
          )}
        </button>
        <span className="mobile-nav-title">{mobileHeaderTitle}</span>
      </div>
      <AccountsPane
        accounts={orderedAccounts}
        selectedId={selectedId}
        onSelectAccount={(acc) => setView({ kind: 'account', accountId: acc.id })}
        onNewAccountClick={() => setView({ kind: 'new-account' })}
        perspectives={perspectives}
        selectedPerspectiveId={selectedPerspectiveId}
        onSelectPerspective={(p) => setView({ kind: 'perspective', perspectiveId: p.id })}
        onNewPerspectiveClick={() => setView({ kind: 'new-perspective' })}
        budgets={budgets}
        selectedBudgetId={view.kind === 'budget' ? view.budgetId : null}
        onSelectBudget={(b) => setView({ kind: 'budget', budgetId: b.id })}
        onNewBudgetClick={() => setView({ kind: 'new-budget' })}
        showBills={showBills}
        billsSelected={billsMatch}
        billsCount={bills.length}
        onSelectBills={() => setView({ kind: 'bills' })}
        onAddBillsClick={handleActivateBills}
        showIncomes={showIncomes}
        incomesSelected={incomesMatch}
        incomesCount={incomes.length}
        onSelectIncomes={() => setView({ kind: 'incomes' })}
        onAddIncomesClick={handleActivateIncomes}
        dailyUpdatesCount={isSubscriber ? orderedDailyUpdateItems.length : 0}
        onDailyUpdatesClick={() => setDailyUpdatesOpen(true)}
        canReorderAccounts={isSubscriber}
        onReorderAccounts={(nextAccountOrder) => handlePatchSettings({ account_order: nextAccountOrder })}
        mobileOpen={mobileDrawerOpen}
        onMobileClose={() => setMobileDrawerOpen(false)}
      />
      <main className="dashboard-content">
        {isSubscriber && (
          <PinnedBalancesBar
            token={session.token}
            pinnedBalances={userSettings.pinned_balances}
            accounts={accounts}
            perspectives={perspectives}
            refreshVersion={dailyUpdatesRefreshVersion}
            onSelectAccount={(accountId) => setView({ kind: 'account', accountId })}
            onSelectPerspective={(perspectiveId) => setView({ kind: 'perspective', perspectiveId })}
            onUnpin={handleTogglePin}
          />
        )}
        {reminderError && <div className="alert-error">{reminderError}</div>}
        <BillReminderBanners
          transactions={recurringTransactions}
          accounts={accounts}
          hiddenIds={hiddenReminderIds}
          applyingId={applyingRecurringId}
          onApply={handleApplyRecurring}
          onMarkPaid={handleMarkPaidRecurring}
          onHide={handleHideReminder}
        />
        <CreditCardReminderBanners
          accounts={accounts}
          hiddenIds={hiddenCreditCardAlertIds}
          payingAccountId={payingCreditCardId}
          onMarkPaid={handleMarkPaidCreditCardAlert}
          onHide={handleHideCreditCardAlert}
          onSelectAccount={(accountId) => setView({ kind: 'account', accountId })}
        />
        <DashboardContentSwitch
          view={view}
          session={session}
          accounts={accounts}
          accountsLoaded={accountsLoaded}
          perspectives={perspectives}
          budgets={budgets}
          recurringTransactions={recurringTransactions}
          bills={bills}
          incomes={incomes}
          categories={categories}
          applyingRecurringId={applyingRecurringId}
          accountRefreshVersions={accountRefreshVersions}
          dailyUpdatesRefreshVersion={dailyUpdatesRefreshVersion}
          isSubscriber={isSubscriber}
          pinnedBalances={userSettings.pinned_balances}
          onSetView={setView}
          onSetPerspectives={setPerspectives}
          onSetBudgets={setBudgets}
          onSetCategories={handleCategoriesUpdated}
          onSessionTokenChange={onSessionTokenChange}
          onUserDeleted={onUserDeleted}
          onAccountCreated={handleCreated}
          onAccountUpdated={handleAccountUpdated}
          onAccountDeleted={handleAccountDeleted}
          onCancelCreate={handleCancelCreate}
          onCreateRecurring={handleCreateRecurring}
          onUpdateRecurring={handleUpdateRecurring}
          onDeleteRecurring={handleDeleteRecurring}
          onApplyRecurring={handleApplyRecurring}
          onTogglePin={handleTogglePin}
        />
      </main>
      <DailyUpdatesModal
        isOpen={isSubscriber && dailyUpdatesOpen}
        onClose={() => setDailyUpdatesOpen(false)}
        token={session.token}
        todayIso={getLocalTodayIso()}
        items={orderedDailyUpdateItems}
        canReorder={isSubscriber}
        onReorder={(nextDailyOrder) => handlePatchSettings({ daily_update_order: nextDailyOrder })}
        onSaved={() => {
          sessionDataCache.invalidatePrefix(CACHE_PREFIX.SNAPSHOTS);
          invalidateAllAssetAccounts();
          setDailyUpdatesRefreshVersion((v) => v + 1);
        }}
      />
    </div>
  );
}
