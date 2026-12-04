import type {
  Account,
  AccountCategorySummary,
  AccountRecord,
  Category,
  CreateReconcileReportRequest,
  CreateRecordRequest,
  LoanDetailsPatchRequest,
  LoanDetailsRequest,
  ReconcileReport,
} from '../types';
import { apiRequest, apiVoidRequest, buildQueryString } from './client';

export async function fetchAccounts(token: string): Promise<Account[]> {
  return apiRequest<Account[]>('/api/v1/accounts', {
    token,
    fallbackError: 'Failed to load accounts',
  });
}

export interface CreateAccountOptions {
  alert_on?: string;
  alert_day?: number;
  as_of_date?: string;
  loan_details?: LoanDetailsRequest;
}

export async function createAccount(
  token: string,
  name: string,
  type: string,
  description: string,
  options?: CreateAccountOptions
): Promise<Account> {
  return apiRequest<Account>('/api/v1/accounts', {
    method: 'POST',
    token,
    body: {
      name,
      type,
      description,
      ...(options?.alert_on ? { alert_on: options.alert_on } : {}),
      ...(options?.alert_day !== undefined ? { alert_day: options.alert_day } : {}),
      ...(options?.as_of_date ? { as_of_date: options.as_of_date } : {}),
      ...(options?.loan_details ? { loan_details: options.loan_details } : {}),
    },
    fallbackError: 'Failed to create account',
  });
}

export async function createCheckingAccount(
  token: string,
  name: string,
  description: string
): Promise<Account> {
  return createAccount(token, name, 'checking', description);
}

export async function deleteAccount(
  token: string,
  accountId: string
): Promise<void> {
  return apiVoidRequest(`/api/v1/accounts/${encodeURIComponent(accountId)}`, {
    method: 'DELETE',
    token,
    fallbackError: 'Failed to delete account',
  });
}

export interface PatchAccountPayload {
  name?: string;
  description?: string;
  alert_on?: string | null;
  alert_day?: number | null;
  as_of_date?: string;
  loan_details?: LoanDetailsPatchRequest;
}

export async function patchAccount(
  token: string,
  accountId: string,
  payload: PatchAccountPayload
): Promise<Account> {
  return apiRequest<Account>(`/api/v1/accounts/${encodeURIComponent(accountId)}`, {
    method: 'PATCH',
    token,
    body: payload,
    fallbackError: 'Failed to update account',
  });
}

export async function markAccountAlertPaid(
  token: string,
  accountId: string,
  asOfDate?: string
): Promise<Account> {
  return apiRequest<Account>(`/api/v1/accounts/${encodeURIComponent(accountId)}/alert/paid`, {
    method: 'POST',
    token,
    body: asOfDate ? { as_of_date: asOfDate } : {},
    fallbackError: 'Failed to mark payment alert as paid',
  });
}

export async function fetchAccountRecords(
  token: string,
  accountId: string
): Promise<AccountRecord[]> {
  return apiRequest<AccountRecord[]>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/records`,
    { token, fallbackError: 'Failed to load account records' }
  );
}

export async function createAccountRecord(
  token: string,
  accountId: string,
  data: CreateRecordRequest
): Promise<AccountRecord> {
  return apiRequest<AccountRecord>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/records`,
    {
      method: 'POST',
      token,
      body: data,
      fallbackError: 'Failed to create record',
    }
  );
}

export async function createAccountRecordsBulk(
  token: string,
  accountId: string,
  records: CreateRecordRequest[]
): Promise<{ created_count: number; records: AccountRecord[] }> {
  return apiRequest<{ created_count: number; records: AccountRecord[] }>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/records/bulk`,
    {
      method: 'POST',
      token,
      body: { records },
      fallbackError: 'Failed to bulk create records',
    }
  );
}

export async function updateAccountRecord(
  token: string,
  accountId: string,
  recordId: string,
  data: CreateRecordRequest
): Promise<AccountRecord> {
  return apiRequest<AccountRecord>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/records/${encodeURIComponent(recordId)}`,
    {
      method: 'PUT',
      token,
      body: data,
      fallbackError: 'Failed to update record',
    }
  );
}

export async function patchAccountRecord(
  token: string,
  accountId: string,
  recordId: string,
  data: {
    value?: number;
    date_cleared?: string | null;
    category_id?: string | null;
    description?: string;
  }
): Promise<AccountRecord> {
  return apiRequest<AccountRecord>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/records/${encodeURIComponent(recordId)}`,
    {
      method: 'PATCH',
      token,
      body: data,
      fallbackError: 'Failed to update record',
    }
  );
}

export async function deleteAccountRecord(
  token: string,
  accountId: string,
  recordId: string
): Promise<void> {
  return apiVoidRequest(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/records/${encodeURIComponent(recordId)}`,
    {
      method: 'DELETE',
      token,
      fallbackError: 'Failed to delete record',
    }
  );
}

export async function fetchReconcileReports(
  token: string,
  accountId: string
): Promise<ReconcileReport[]> {
  return apiRequest<ReconcileReport[]>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/reconcile-reports`,
    { token, fallbackError: 'Failed to load reconcile reports' }
  );
}

export async function createReconcileReport(
  token: string,
  accountId: string,
  data: CreateReconcileReportRequest
): Promise<ReconcileReport> {
  return apiRequest<ReconcileReport>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/reconcile-reports`,
    {
      method: 'POST',
      token,
      body: data,
      fallbackError: 'Failed to create reconcile report',
    }
  );
}

export async function deleteReconcileReport(
  token: string,
  accountId: string,
  reportId: string
): Promise<void> {
  return apiVoidRequest(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/reconcile-reports/${encodeURIComponent(reportId)}`,
    {
      method: 'DELETE',
      token,
      fallbackError: 'Failed to delete reconcile report',
    }
  );
}

export async function fetchCategories(token: string): Promise<Category[]> {
  return apiRequest<Category[]>('/api/v1/categories', {
    token,
    fallbackError: 'Failed to load categories',
  });
}

export async function createCategory(
  token: string,
  name: string
): Promise<Category> {
  return apiRequest<Category>('/api/v1/categories', {
    method: 'POST',
    token,
    body: { name },
    fallbackError: 'Failed to create category',
  });
}

export async function deleteCategory(
  token: string,
  categoryId: string
): Promise<void> {
  return apiVoidRequest(`/api/v1/categories/${encodeURIComponent(categoryId)}`, {
    method: 'DELETE',
    token,
    fallbackError: 'Failed to delete category',
  });
}

export async function fetchAccountCategorySummary(
  token: string,
  accountId: string,
  params?: { cleared?: boolean; start_date?: string; end_date?: string }
): Promise<AccountCategorySummary> {
  const qs = buildQueryString({
    cleared: params?.cleared,
    start_date: params?.start_date,
    end_date: params?.end_date,
  });
  return apiRequest<AccountCategorySummary>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/records/categories${qs}`,
    { token, fallbackError: 'Failed to load category summary' }
  );
}
