import type {
  LoanRecord,
  LoanRecordCreateResponse,
  LoanRecordRequest,
} from '../loanTypes';
import { apiRequest, apiVoidRequest, buildQueryString } from './client';

export async function fetchLoanRecords(
  token: string,
  accountId: string,
  params?: { start_date?: string; end_date?: string }
): Promise<LoanRecord[]> {
  const qs = buildQueryString({
    start_date: params?.start_date,
    end_date: params?.end_date,
  });
  return apiRequest<LoanRecord[]>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/loan-records${qs}`,
    { token, fallbackError: 'Failed to load loan records' }
  );
}

export async function createLoanRecord(
  token: string,
  accountId: string,
  data: LoanRecordRequest
): Promise<LoanRecordCreateResponse> {
  return apiRequest<LoanRecordCreateResponse>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/loan-records`,
    {
      method: 'POST',
      token,
      body: data,
      fallbackError: 'Failed to create loan record',
    }
  );
}

export async function updateLoanRecord(
  token: string,
  accountId: string,
  recordId: string,
  data: LoanRecordRequest
): Promise<LoanRecord> {
  return apiRequest<LoanRecord>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/loan-records/${encodeURIComponent(recordId)}`,
    {
      method: 'PUT',
      token,
      body: data,
      fallbackError: 'Failed to update loan record',
    }
  );
}

export async function deleteLoanRecord(
  token: string,
  accountId: string,
  recordId: string
): Promise<void> {
  return apiVoidRequest(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/loan-records/${encodeURIComponent(recordId)}`,
    {
      method: 'DELETE',
      token,
      fallbackError: 'Failed to delete loan record',
    }
  );
}
