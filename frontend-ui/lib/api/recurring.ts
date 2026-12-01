import type {
  RecurringTransaction,
  RecurringTransactionApplyRequest,
  RecurringTransactionApplyResponse,
  RecurringTransactionRequest,
} from '../types';
import { apiArrayRequest, apiRequest, apiVoidRequest } from './client';

export async function fetchRecurringTransactions(
  token: string
): Promise<RecurringTransaction[]> {
  return apiArrayRequest<RecurringTransaction>('/api/v1/recurring-transactions', {
    token,
    fallbackError: 'Failed to load recurring transactions',
  });
}

export async function createRecurringTransaction(
  token: string,
  data: RecurringTransactionRequest
): Promise<RecurringTransaction> {
  return apiRequest<RecurringTransaction>('/api/v1/recurring-transactions', {
    method: 'POST',
    token,
    body: data,
    fallbackError: 'Failed to create recurring transaction',
  });
}

export async function updateRecurringTransaction(
  token: string,
  recurringId: string,
  data: RecurringTransactionRequest
): Promise<RecurringTransaction> {
  return apiRequest<RecurringTransaction>(
    `/api/v1/recurring-transactions/${encodeURIComponent(recurringId)}`,
    {
      method: 'PUT',
      token,
      body: data,
      fallbackError: 'Failed to update recurring transaction',
    }
  );
}

export async function deleteRecurringTransaction(
  token: string,
  recurringId: string
): Promise<void> {
  return apiVoidRequest(
    `/api/v1/recurring-transactions/${encodeURIComponent(recurringId)}`,
    {
      method: 'DELETE',
      token,
      fallbackError: 'Failed to delete recurring transaction',
    }
  );
}

export async function applyRecurringTransactionToAccount(
  token: string,
  recurringId: string,
  data: RecurringTransactionApplyRequest = {}
): Promise<RecurringTransactionApplyResponse> {
  return apiRequest<RecurringTransactionApplyResponse>(
    `/api/v1/recurring-transactions/${encodeURIComponent(recurringId)}/apply`,
    {
      method: 'POST',
      token,
      body: data,
      fallbackError: 'Failed to apply recurring transaction to account',
    }
  );
}
