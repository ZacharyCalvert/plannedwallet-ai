import type {
  Budget,
  BudgetCreateRequest,
  BudgetUpdateRequest,
  BudgetView,
} from '../budgetTypes';
import { getLocalTodayIso } from '../bills';
import { apiRequest, apiVoidRequest } from './client';

export async function fetchBudgets(token: string): Promise<Budget[]> {
  return apiRequest<Budget[]>('/api/v1/budgets', {
    token,
    fallbackError: 'Failed to load budgets',
  });
}

export async function createBudget(
  token: string,
  payload: BudgetCreateRequest
): Promise<Budget> {
  return apiRequest<Budget>('/api/v1/budgets', {
    method: 'POST',
    token,
    body: payload,
    fallbackError: 'Failed to create budget',
  });
}

export async function updateBudget(
  token: string,
  budgetId: string,
  payload: BudgetUpdateRequest
): Promise<Budget> {
  return apiRequest<Budget>(`/api/v1/budgets/${encodeURIComponent(budgetId)}`, {
    method: 'PUT',
    token,
    body: { ...payload, as_of_date: getLocalTodayIso() },
    fallbackError: 'Failed to update budget',
  });
}

export async function deleteBudget(token: string, budgetId: string): Promise<void> {
  return apiVoidRequest(`/api/v1/budgets/${encodeURIComponent(budgetId)}`, {
    method: 'DELETE',
    token,
    fallbackError: 'Failed to delete budget',
  });
}

export async function fetchBudgetView(
  token: string,
  budgetId: string,
  asOfDate: string = getLocalTodayIso()
): Promise<BudgetView> {
  const qs = asOfDate ? `?as_of_date=${encodeURIComponent(asOfDate)}` : '';
  return apiRequest<BudgetView>(`/api/v1/budgets/${encodeURIComponent(budgetId)}/view${qs}`, {
    token,
    fallbackError: 'Failed to load budget view',
  });
}

export async function linkBudgetAccount(
  token: string,
  budgetId: string,
  accountId: string
): Promise<void> {
  return apiVoidRequest(`/api/v1/budgets/${encodeURIComponent(budgetId)}/accounts`, {
    method: 'POST',
    token,
    body: { account_id: accountId },
    fallbackError: 'Failed to link account to budget',
  });
}

export async function unlinkBudgetAccount(
  token: string,
  budgetId: string,
  accountId: string
): Promise<void> {
  return apiVoidRequest(
    `/api/v1/budgets/${encodeURIComponent(budgetId)}/accounts/${encodeURIComponent(accountId)}`,
    {
      method: 'DELETE',
      token,
      fallbackError: 'Failed to unlink account from budget',
    }
  );
}

export async function linkBudgetRecurringTransaction(
  token: string,
  budgetId: string,
  recurringTransactionId: string,
  customDailySpend?: number | null
): Promise<void> {
  return apiVoidRequest(
    `/api/v1/budgets/${encodeURIComponent(budgetId)}/recurring-transactions`,
    {
      method: 'POST',
      token,
      body: {
        recurring_transaction_id: recurringTransactionId,
        as_of_date: getLocalTodayIso(),
        ...(customDailySpend !== undefined && customDailySpend !== null
          ? { custom_daily_spend: customDailySpend }
          : {}),
      },
      fallbackError: 'Failed to link recurring transaction to budget',
    }
  );
}

export async function unlinkBudgetRecurringTransaction(
  token: string,
  budgetId: string,
  recurringId: string,
  customDailySpend?: number | null
): Promise<void> {
  const params = new URLSearchParams({ as_of_date: getLocalTodayIso() });
  if (customDailySpend !== undefined && customDailySpend !== null) {
    params.set('custom_daily_spend', String(customDailySpend));
  }
  return apiVoidRequest(
    `/api/v1/budgets/${encodeURIComponent(budgetId)}/recurring-transactions/${encodeURIComponent(
      recurringId
    )}?${params.toString()}`,
    {
      method: 'DELETE',
      token,
      fallbackError: 'Failed to unlink recurring transaction from budget',
    }
  );
}
