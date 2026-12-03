import type { Budget, BudgetRequest } from '../types';
import { apiArrayRequest, apiRequest, apiVoidRequest } from './client';

export async function fetchBudgets(token: string): Promise<Budget[]> {
  return apiArrayRequest<Budget>('/api/v1/budgets', {
    token,
    fallbackError: 'Failed to fetch budgets',
  });
}

export async function createBudget(
  token: string,
  payload: BudgetRequest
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
  payload: BudgetRequest
): Promise<Budget> {
  return apiRequest<Budget>(`/api/v1/budgets/${encodeURIComponent(budgetId)}`, {
    method: 'PUT',
    token,
    body: payload,
    fallbackError: 'Failed to update budget',
  });
}

export async function deleteBudget(
  token: string,
  budgetId: string
): Promise<void> {
  return apiVoidRequest(`/api/v1/budgets/${encodeURIComponent(budgetId)}`, {
    method: 'DELETE',
    token,
    fallbackError: 'Failed to delete budget',
  });
}
