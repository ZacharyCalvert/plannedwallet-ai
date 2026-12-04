'use client';

import { useState, useEffect, useRef } from 'react';
import { Account, Budget, Perspective } from '../lib/types';
import { reorderItems } from '../lib/userSettings';

interface AccountsPaneProps {
  accounts: Account[];
  selectedId: string | null;
  onSelectAccount: (account: Account) => void;
  onNewAccountClick: () => void;
  perspectives?: Perspective[];
  selectedPerspectiveId?: string | null;
  onSelectPerspective?: (perspective: Perspective) => void;
  onNewPerspectiveClick?: () => void;
  budgets?: Budget[];
  selectedBudgetId?: string | null;
  onSelectBudget?: (budget: Budget) => void;
  onNewBudgetClick?: () => void;
  showBills?: boolean;
  billsSelected?: boolean;
  billsCount?: number;
  onSelectBills?: () => void;
  onAddBillsClick?: () => void;
  showIncomes?: boolean;
  incomesSelected?: boolean;
  incomesCount?: number;
  onSelectIncomes?: () => void;
  onAddIncomesClick?: () => void;
  dailyUpdatesCount?: number;
  onDailyUpdatesClick?: () => void;
  canReorderAccounts?: boolean;
  onReorderAccounts?: (nextAccountOrder: string[]) => void;
  mobileOpen?: boolean;
  onMobileClose?: () => void;
}

export function AccountsPane({
  accounts,
  selectedId,
  onSelectAccount,
  onNewAccountClick,
  perspectives = [],
  selectedPerspectiveId = null,
  onSelectPerspective,
  onNewPerspectiveClick,
  budgets = [],
  selectedBudgetId = null,
  onSelectBudget,
  onNewBudgetClick,
  showBills = false,
  billsSelected = false,
  billsCount = 0,
  onSelectBills,
  onAddBillsClick,
  showIncomes = false,
  incomesSelected = false,
  incomesCount = 0,
  onSelectIncomes,
  onAddIncomesClick,
  dailyUpdatesCount = 0,
  onDailyUpdatesClick,
  canReorderAccounts = false,
  onReorderAccounts,
  mobileOpen = false,
  onMobileClose,
}: AccountsPaneProps) {
  const [collapsed, setCollapsed] = useState(false);
  const isCollapsed = collapsed && !mobileOpen;
  const [accountsCollapsed, setAccountsCollapsed] = useState(false);
  const [recurringCollapsed, setRecurringCollapsed] = useState(false);
  const [perspectivesCollapsed, setPerspectivesCollapsed] = useState(false);
  const [budgetsCollapsed, setBudgetsCollapsed] = useState(false);
  const [addMenuOpen, setAddMenuOpen] = useState(false);
  const [draggedAccountIndex, setDraggedAccountIndex] = useState<number | null>(null);
  const [dragOverAccountIndex, setDragOverAccountIndex] = useState<number | null>(null);
  const expandedMenuRef = useRef<HTMLDivElement>(null);
  const railMenuRef = useRef<HTMLDivElement>(null);

  const canOfferBills = !showBills && Boolean(onAddBillsClick);
  const canOfferIncomes = !showIncomes && Boolean(onAddIncomesClick);
  const canOfferPerspective = Boolean(onNewPerspectiveClick);
  const canOfferBudget = Boolean(onNewBudgetClick);
  const hasMenuChoices = canOfferBills || canOfferIncomes || canOfferPerspective || canOfferBudget;

  useEffect(() => {
    if (!hasMenuChoices) {
      setAddMenuOpen(false);
    }
  }, [hasMenuChoices]);

  useEffect(() => {
    if (!addMenuOpen) return;
    const handlePointerDown = (e: MouseEvent) => {
      const target = e.target as Node;
      const inExpanded = expandedMenuRef.current?.contains(target);
      const inRail = railMenuRef.current?.contains(target);
      if (!inExpanded && !inRail) {
        setAddMenuOpen(false);
      }
    };
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setAddMenuOpen(false);
      }
    };
    document.addEventListener('mousedown', handlePointerDown);
    document.addEventListener('keydown', handleKeyDown);
    return () => {
      document.removeEventListener('mousedown', handlePointerDown);
      document.removeEventListener('keydown', handleKeyDown);
    };
  }, [addMenuOpen]);

  useEffect(() => {
    if (!mobileOpen || !onMobileClose) return;
    const handleEscape = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        onMobileClose();
      }
    };
    document.addEventListener('keydown', handleEscape);
    return () => document.removeEventListener('keydown', handleEscape);
  }, [mobileOpen, onMobileClose]);

  const handlePlusClick = () => {
    if (hasMenuChoices) {
      setAddMenuOpen((prev) => !prev);
      return;
    }
    setAddMenuOpen(false);
    onNewAccountClick();
  };

  const handleChooseAccount = () => {
    setAddMenuOpen(false);
    onNewAccountClick();
  };

  const handleChooseBills = () => {
    setAddMenuOpen(false);
    onAddBillsClick?.();
  };

  const handleChooseIncomes = () => {
    setAddMenuOpen(false);
    onAddIncomesClick?.();
  };

  const handleChoosePerspective = () => {
    setAddMenuOpen(false);
    onNewPerspectiveClick?.();
  };

  const handleChooseBudget = () => {
    setAddMenuOpen(false);
    onNewBudgetClick?.();
  };

  const plusTitle = hasMenuChoices ? 'Add Account, Perspective, Bills, or Income' : 'Create New Account';

  const renderAddPopup = (rail = false) =>
    addMenuOpen && hasMenuChoices ? (
      <div
        className={`add-choice-popup ${rail ? 'add-choice-popup-rail' : ''}`}
        role="menu"
        aria-label="Add item"
      >
        <button
          type="button"
          className="add-choice-item"
          role="menuitem"
          onClick={handleChooseAccount}
        >
          Account
        </button>
        {canOfferPerspective && (
          <button
            type="button"
            className="add-choice-item"
            role="menuitem"
            onClick={handleChoosePerspective}
          >
            Perspective
          </button>
        )}
        {canOfferBudget && (
          <button
            type="button"
            className="add-choice-item"
            role="menuitem"
            onClick={handleChooseBudget}
          >
            Budget
          </button>
        )}
        {canOfferBills && (
          <button
            type="button"
            className="add-choice-item"
            role="menuitem"
            onClick={handleChooseBills}
          >
            Bills
          </button>
        )}
        {canOfferIncomes && (
          <button
            type="button"
            className="add-choice-item"
            role="menuitem"
            onClick={handleChooseIncomes}
          >
            Income
          </button>
        )}
      </div>
    ) : null;

  return (
    <>
      {mobileOpen && (
        <div
          className="mobile-drawer-backdrop"
          onClick={onMobileClose}
          aria-hidden="true"
        />
      )}
      <aside
        className={`accounts-pane ${isCollapsed ? 'accounts-pane-collapsed' : ''} ${
          mobileOpen ? 'accounts-pane-mobile-open' : ''
        }`}
      >
        <div className="accounts-pane-header">
          {!isCollapsed && <h2 className="pane-title">Finances</h2>}
          <div className="accounts-pane-actions">
            <button
              type="button"
              className="btn-pane-toggle"
              onClick={() => setCollapsed((prev) => !prev)}
              title={isCollapsed ? 'Expand finances list' : 'Collapse finances list'}
              aria-label={isCollapsed ? 'Expand finances list' : 'Collapse finances list'}
              aria-expanded={!isCollapsed}
            >
              <svg
                width="16"
                height="16"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
                aria-hidden="true"
              >
                {isCollapsed ? (
                  <polyline points="13 17 18 12 13 7" />
                ) : (
                  <polyline points="11 17 6 12 11 7" />
                )}
                {isCollapsed ? (
                  <polyline points="6 17 11 12 6 7" />
                ) : (
                  <polyline points="18 17 13 12 18 7" />
                )}
              </svg>
            </button>
            {!isCollapsed && (
              <div className="plus-menu-anchor" ref={expandedMenuRef}>
                <button
                  type="button"
                  className="btn-plus"
                  onClick={handlePlusClick}
                  title={plusTitle}
                  aria-label={plusTitle}
                  aria-haspopup={hasMenuChoices ? 'menu' : undefined}
                  aria-expanded={hasMenuChoices ? addMenuOpen : undefined}
                >
                  +
                </button>
                {renderAddPopup(false)}
              </div>
            )}
            {onMobileClose && (
              <button
                type="button"
                className="btn-mobile-drawer-close"
                onClick={onMobileClose}
                aria-label="Close finances menu"
              >
                ×
              </button>
            )}
          </div>
        </div>

      {!isCollapsed && dailyUpdatesCount > 0 && onDailyUpdatesClick && (
        <div className="daily-updates-banner">
          <button
            type="button"
            className="btn-daily-updates"
            onClick={onDailyUpdatesClick}
          >
            <span>Today&apos;s Numbers</span>
            <span className="daily-updates-count">{dailyUpdatesCount}</span>
          </button>
        </div>
      )}

      {isCollapsed ? (
        <div className="accounts-collapsed-rail">
          <div className="plus-menu-anchor" ref={railMenuRef}>
            <button
              type="button"
              className="btn-plus"
              onClick={handlePlusClick}
              title={plusTitle}
              aria-label={plusTitle}
              aria-haspopup={!showBills && onAddBillsClick ? 'menu' : undefined}
              aria-expanded={!showBills && onAddBillsClick ? addMenuOpen : undefined}
            >
              +
            </button>
            {renderAddPopup(true)}
          </div>
          <button
            type="button"
            className="accounts-collapsed-expand-label"
            onClick={() => setCollapsed(false)}
            title="Show finances list"
          >
            Finances ({accounts.length})
          </button>
        </div>
      ) : (
        <div className="accounts-list">
          {accounts.length === 0 && !showBills && !showIncomes && perspectives.length === 0 ? (
            <p className="accounts-empty">No finances yet. Click + to add one.</p>
          ) : (
            <>
              {accounts.length > 0 && (
                <>
                  <button
                    type="button"
                    className="accounts-section-toggle"
                    onClick={() => setAccountsCollapsed((prev) => !prev)}
                    aria-expanded={!accountsCollapsed}
                  >
                    <span>Accounts ({accounts.length})</span>
                    <span className="accounts-section-chevron" aria-hidden="true">
                      {accountsCollapsed ? '▸' : '▾'}
                    </span>
                  </button>
                  {!accountsCollapsed &&
                    accounts.map((acc, idx) => {
                      const typeSlug = (acc.type || '').toLowerCase().replace(/\s+/g, '-');
                      const compactAccounts = accounts.length > 3;
                      const isDragOver = canReorderAccounts && dragOverAccountIndex === idx && draggedAccountIndex !== idx;
                      return (
                        <button
                          key={acc.id}
                          type="button"
                          draggable={canReorderAccounts}
                          onDragStart={() => {
                            if (!canReorderAccounts) return;
                            setDraggedAccountIndex(idx);
                            setDragOverAccountIndex(idx);
                          }}
                          onDragOver={(e) => {
                            if (!canReorderAccounts || draggedAccountIndex === null) return;
                            e.preventDefault();
                            if (dragOverAccountIndex !== idx) {
                              setDragOverAccountIndex(idx);
                            }
                          }}
                          onDrop={(e) => {
                            if (!canReorderAccounts || draggedAccountIndex === null) return;
                            e.preventDefault();
                            if (draggedAccountIndex !== idx) {
                              const reordered = reorderItems(accounts, draggedAccountIndex, idx);
                              onReorderAccounts?.(reordered.map((a) => a.id));
                            }
                            setDraggedAccountIndex(null);
                            setDragOverAccountIndex(null);
                          }}
                          onDragEnd={() => {
                            setDraggedAccountIndex(null);
                            setDragOverAccountIndex(null);
                          }}
                          className={`account-card account-card-${typeSlug} ${compactAccounts ? 'account-card-compact' : ''} ${selectedId === acc.id ? 'selected' : ''} ${isDragOver ? 'account-card-drag-over' : ''}`}
                          onClick={() => onSelectAccount(acc)}
                          title={compactAccounts && acc.description ? acc.description : undefined}
                        >
                          <div className="account-card-header">
                            <span className="account-card-title-group">
                              {canReorderAccounts && (
                                <span className="drag-handle" aria-hidden="true" title="Drag to reorder">
                                  ⋮⋮
                                </span>
                              )}
                              <span className="account-card-name">{acc.name}</span>
                            </span>
                            <span className={`badge-account-type badge-${typeSlug}`}>{acc.type}</span>
                          </div>
                          {!compactAccounts && <p className="account-card-desc">{acc.description}</p>}
                        </button>
                      );
                    })}
                </>
              )}
            </>
          )}
          {((showBills && onSelectBills) || (showIncomes && onSelectIncomes)) && (
            <>
              <button
                type="button"
                className="accounts-section-toggle"
                onClick={() => setRecurringCollapsed((prev) => !prev)}
                aria-expanded={!recurringCollapsed}
              >
                <span>Recurring Transactions</span>
                <span className="accounts-section-chevron" aria-hidden="true">
                  {recurringCollapsed ? '▸' : '▾'}
                </span>
              </button>
              {!recurringCollapsed && (
                <>
                  {showBills && onSelectBills && (
                    <button
                      type="button"
                      className={`account-card account-card-bills ${billsSelected ? 'selected' : ''}`}
                      onClick={onSelectBills}
                    >
                      <div className="account-card-header">
                        <span className="account-card-name">Bills</span>
                        <span className="badge-account-type badge-bills">
                          {billsCount} {billsCount === 1 ? 'bill' : 'bills'}
                        </span>
                      </div>
                      <p className="account-card-desc">Recurring bills &amp; reminders</p>
                    </button>
                  )}
                  {showIncomes && onSelectIncomes && (
                    <button
                      type="button"
                      className={`account-card account-card-incomes ${incomesSelected ? 'selected' : ''}`}
                      onClick={onSelectIncomes}
                    >
                      <div className="account-card-header">
                        <span className="account-card-name">Income</span>
                        <span className="badge-account-type badge-incomes">
                          {incomesCount} {incomesCount === 1 ? 'entry' : 'entries'}
                        </span>
                      </div>
                      <p className="account-card-desc">Recurring income &amp; reminders</p>
                    </button>
                  )}
                </>
              )}
            </>
          )}
          {perspectives.length > 0 && onSelectPerspective && (
            <>
              <button
                type="button"
                className="accounts-section-toggle"
                onClick={() => setPerspectivesCollapsed((prev) => !prev)}
                aria-expanded={!perspectivesCollapsed}
              >
                <span>Perspectives ({perspectives.length})</span>
                <span className="accounts-section-chevron" aria-hidden="true">
                  {perspectivesCollapsed ? '▸' : '▾'}
                </span>
              </button>
              {!perspectivesCollapsed &&
                perspectives.map((p) => (
                  <button
                    key={p.id}
                    type="button"
                    className={`account-card account-card-perspective ${selectedPerspectiveId === p.id ? 'selected' : ''}`}
                    onClick={() => onSelectPerspective(p)}
                  >
                    <div className="account-card-header">
                      <span className="account-card-name">{p.name}</span>
                      <span className="badge-account-type badge-perspective">perspective</span>
                    </div>
                    <p className="account-card-desc">{p.description || 'Aggregated viewing window'}</p>
                  </button>
                ))}
            </>
          )}
          {budgets.length > 0 && onSelectBudget && (
            <>
              <button
                type="button"
                className="accounts-section-toggle"
                onClick={() => setBudgetsCollapsed((prev) => !prev)}
                aria-expanded={!budgetsCollapsed}
              >
                <span>Budgets ({budgets.length})</span>
                <span className="accounts-section-chevron" aria-hidden="true">
                  {budgetsCollapsed ? '▸' : '▾'}
                </span>
              </button>
              {!budgetsCollapsed &&
                budgets.map((b) => (
                  <button
                    key={b.id}
                    type="button"
                    className={`account-card account-card-budget ${selectedBudgetId === b.id ? 'selected' : ''}`}
                    onClick={() => onSelectBudget(b)}
                  >
                    <div className="account-card-header">
                      <span className="account-card-name">{b.name}</span>
                      <span className="badge-account-type badge-budget">
                        {b.budget_type === 'ledger' ? 'ledger' : 'spend'}
                      </span>
                    </div>
                    <p className="account-card-desc">
                      {b.description || (b.budget_type === 'ledger' ? 'Budget by ledger' : 'Budget by spend')}
                    </p>
                  </button>
                ))}
            </>
          )}
        </div>
      )}
      </aside>
    </>
  );
}
