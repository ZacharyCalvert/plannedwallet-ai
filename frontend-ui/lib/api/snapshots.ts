import type {
  AccountSnapshot,
  AccountSnapshotFlow,
  CreateSnapshotFlowRequest,
  CreateSnapshotRequest,
  UpdateSnapshotFlowRequest,
  UpdateSnapshotRequest,
} from '../types';
import { apiRequest, apiVoidRequest, buildQueryString } from './client';

export async function fetchAccountSnapshots(
  token: string,
  accountId: string,
  startDate?: string,
  endDate?: string
): Promise<AccountSnapshot[]> {
  const qs = buildQueryString({ start_date: startDate, end_date: endDate });
  return apiRequest<AccountSnapshot[]>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/snapshots${qs}`,
    { token, fallbackError: 'Failed to load snapshots' }
  );
}

export async function createAccountSnapshot(
  token: string,
  accountId: string,
  data: CreateSnapshotRequest
): Promise<AccountSnapshot> {
  return apiRequest<AccountSnapshot>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/snapshots`,
    {
      method: 'POST',
      token,
      body: data,
      fallbackError: 'Failed to record snapshot',
    }
  );
}

export async function updateAccountSnapshot(
  token: string,
  accountId: string,
  snapshotId: string,
  data: UpdateSnapshotRequest
): Promise<AccountSnapshot> {
  return apiRequest<AccountSnapshot>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/snapshots/${encodeURIComponent(snapshotId)}`,
    {
      method: 'PUT',
      token,
      body: data,
      fallbackError: 'Failed to update snapshot',
    }
  );
}

export async function deleteAccountSnapshot(
  token: string,
  accountId: string,
  snapshotId: string
): Promise<void> {
  return apiVoidRequest(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/snapshots/${encodeURIComponent(snapshotId)}`,
    {
      method: 'DELETE',
      token,
      fallbackError: 'Failed to delete snapshot',
    }
  );
}

export async function fetchAccountSnapshotFlows(
  token: string,
  accountId: string,
  startDate?: string,
  endDate?: string
): Promise<AccountSnapshotFlow[]> {
  const qs = buildQueryString({ start_date: startDate, end_date: endDate });
  return apiRequest<AccountSnapshotFlow[]>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/flows${qs}`,
    { token, fallbackError: 'Failed to load cash flows' }
  );
}

export async function createAccountSnapshotFlow(
  token: string,
  accountId: string,
  data: CreateSnapshotFlowRequest
): Promise<AccountSnapshotFlow> {
  return apiRequest<AccountSnapshotFlow>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/flows`,
    {
      method: 'POST',
      token,
      body: data,
      fallbackError: 'Failed to record cash flow',
    }
  );
}

export async function updateAccountSnapshotFlow(
  token: string,
  accountId: string,
  flowId: string,
  data: UpdateSnapshotFlowRequest
): Promise<AccountSnapshotFlow> {
  return apiRequest<AccountSnapshotFlow>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/flows/${encodeURIComponent(flowId)}`,
    {
      method: 'PUT',
      token,
      body: data,
      fallbackError: 'Failed to update cash flow',
    }
  );
}

export async function deleteAccountSnapshotFlow(
  token: string,
  accountId: string,
  flowId: string
): Promise<void> {
  return apiVoidRequest(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/flows/${encodeURIComponent(flowId)}`,
    {
      method: 'DELETE',
      token,
      fallbackError: 'Failed to delete cash flow',
    }
  );
}
