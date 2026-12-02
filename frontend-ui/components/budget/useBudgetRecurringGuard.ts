'use client';

import { useEffect, useMemo, useState } from 'react';
import type { Budget, RecurringTransaction, RecurringTransactionRequest } from '../../lib/types';
import { fetchBudgets, updateBudget } from '../../lib/api';
import {
  BudgetRecurringImpact,
  computeRecurringChangeBudgetImpacts,
} from '../../lib/budgets';
import { invalidateAllBudgets } from '../../lib/dataCache';

export interface PendingRecurringBudgetAction {
  title: string;
  impacts: BudgetRecurringImpact[];
  execute: (customLimitsByBudgetId: Record<string, number>) => Promise<void>;
}

export function useBudgetRecurringGuard(
  token: string,
  username: string,
  recurringTransactions: RecurringTransaction[]
) {
  const [budgets, setBudgets] = useState<Budget[]>([]);
  const [pendingImpact, setPendingImpact] = useState<PendingRecurringBudgetAction | null>(null);

  useEffect(() => {
    let cancelled = false;
    fetchBudgets(token)
      .then((list) => {
        if (!cancelled) setBudgets(list);
      })
      .catch(() => {
        // Budgets load failure handled gracefully
      });
    return () => {
      cancelled = true;
    };
  }, [username]);

  const budgetedAccountIds = useMemo(() => {
    const ids = new Set<string>();
    for (const b of budgets) {
      for (const accId of b.account_ids || []) {
        ids.add(accId);
      }
    }
    return ids;
  }, [budgets]);

  const refreshBudgets = async () => {
    invalidateAllBudgets();
    try {
      const fresh = await fetchBudgets(token);
      setBudgets(fresh);
    } catch {
      // ignore transient reload failure
    }
  };

  const applyCustomLimits = async (customLimitsByBudgetId: Record<string, number>) => {
    for (const [budgetId, limit] of Object.entries(customLimitsByBudgetId)) {
      const target = budgets.find((b) => b.id === budgetId);
      if (!target) continue;
      await updateBudget(token, budgetId, {
        name: target.name,
        description: target.description,
        custom_daily_spend: limit,
      });
    }
  };

  const guardRecurringChange = (
    title: string,
    targetId: string,
    replacement: Pick<RecurringTransactionRequest, 'amount' | 'frequency' | 'interval'> | null,
    runMutation: () => Promise<void>
  ): Promise<void> => {
    const impacts = computeRecurringChangeBudgetImpacts(
      budgets,
      recurringTransactions,
      targetId,
      replacement
    );
    const hasSignificantImpact = impacts.some(
      (imp) =>
        imp.requiresCustomLimit ||
        imp.billsExceedIncome ||
        (imp.newAutoLimit !== null &&
          imp.budget.custom_daily_spend === null &&
          Math.abs(imp.newAutoLimit - imp.oldDailyLimit) >= 0.01)
    );
    if (!hasSignificantImpact) {
      return runMutation().then(() => refreshBudgets());
    }

    return new Promise<void>((resolve) => {
      setPendingImpact({
        title,
        impacts,
        execute: async (customLimitsByBudgetId) => {
          await runMutation();
          await applyCustomLimits(customLimitsByBudgetId);
          await refreshBudgets();
          setPendingImpact(null);
          resolve();
        },
      });
    });
  };

  return {
    budgets,
    setBudgets,
    budgetedAccountIds,
    pendingImpact,
    setPendingImpact,
    guardRecurringChange,
    refreshBudgets,
  };
}
