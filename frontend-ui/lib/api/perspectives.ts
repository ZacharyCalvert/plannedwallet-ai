import type {
  Perspective,
  PerspectiveCreateRequest,
  PerspectiveSettings,
  PerspectiveSettingsInput,
  PerspectiveView,
} from '../types';
import { apiArrayRequest, apiRequest, apiVoidRequest } from './client';

export async function fetchPerspectives(token: string): Promise<Perspective[]> {
  return apiArrayRequest<Perspective>('/api/v1/perspectives', {
    token,
    fallbackError: 'Failed to fetch perspectives',
  });
}

export async function createPerspective(
  token: string,
  data: PerspectiveCreateRequest
): Promise<Perspective> {
  return apiRequest<Perspective>('/api/v1/perspectives', {
    method: 'POST',
    token,
    body: data,
    fallbackError: 'Failed to create perspective',
  });
}

export async function fetchPerspectiveView(
  token: string,
  perspectiveId: string
): Promise<PerspectiveView> {
  return apiRequest<PerspectiveView>(
    `/api/v1/perspectives/${encodeURIComponent(perspectiveId)}/view`,
    { token, fallbackError: 'Failed to fetch perspective view' }
  );
}

export async function updatePerspective(
  token: string,
  perspectiveId: string,
  data: { name: string; description: string }
): Promise<Perspective> {
  return apiRequest<Perspective>(
    `/api/v1/perspectives/${encodeURIComponent(perspectiveId)}`,
    {
      method: 'PUT',
      token,
      body: data,
      fallbackError: 'Failed to update perspective',
    }
  );
}

export async function updatePerspectiveSettings(
  token: string,
  perspectiveId: string,
  data: PerspectiveSettingsInput
): Promise<PerspectiveSettings> {
  return apiRequest<PerspectiveSettings>(
    `/api/v1/perspectives/${encodeURIComponent(perspectiveId)}/settings`,
    {
      method: 'PUT',
      token,
      body: data,
      fallbackError: 'Failed to update perspective settings',
    }
  );
}

export async function deletePerspective(
  token: string,
  perspectiveId: string
): Promise<void> {
  return apiVoidRequest(
    `/api/v1/perspectives/${encodeURIComponent(perspectiveId)}`,
    {
      method: 'DELETE',
      token,
      fallbackError: 'Failed to delete perspective',
    }
  );
}

export async function linkPerspectiveAccount(
  token: string,
  perspectiveId: string,
  accountId: string
): Promise<void> {
  return apiVoidRequest(
    `/api/v1/perspectives/${encodeURIComponent(perspectiveId)}/accounts`,
    {
      method: 'POST',
      token,
      body: { account_id: accountId },
      fallbackError: 'Failed to link account to perspective',
    }
  );
}

export async function unlinkPerspectiveAccount(
  token: string,
  perspectiveId: string,
  accountId: string
): Promise<void> {
  return apiVoidRequest(
    `/api/v1/perspectives/${encodeURIComponent(perspectiveId)}/accounts/${encodeURIComponent(accountId)}`,
    {
      method: 'DELETE',
      token,
      fallbackError: 'Failed to unlink account from perspective',
    }
  );
}

export async function linkPerspectiveRecurringTransaction(
  token: string,
  perspectiveId: string,
  recurringTransactionId: string
): Promise<void> {
  return apiVoidRequest(
    `/api/v1/perspectives/${encodeURIComponent(perspectiveId)}/recurring-transactions`,
    {
      method: 'POST',
      token,
      body: { recurring_transaction_id: recurringTransactionId },
      fallbackError: 'Failed to link recurring transaction to perspective',
    }
  );
}

export async function unlinkPerspectiveRecurringTransaction(
  token: string,
  perspectiveId: string,
  recurringId: string
): Promise<void> {
  return apiVoidRequest(
    `/api/v1/perspectives/${encodeURIComponent(perspectiveId)}/recurring-transactions/${encodeURIComponent(recurringId)}`,
    {
      method: 'DELETE',
      token,
      fallbackError: 'Failed to unlink recurring transaction from perspective',
    }
  );
}
