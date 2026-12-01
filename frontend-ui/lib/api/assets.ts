import type {
  AccountAsset,
  AddAccountAssetRequest,
  Asset,
  AssetAccountSummary,
  AssetAccountTrendPoint,
  AssetStore,
  AssetStoreRecord,
  AssetStoreTrendPoint,
  AssetValue,
  CreateAssetRequest,
  CreateAssetStoreRequest,
  CreateAssetValueRequest,
  CreateStoreRecordRequest,
  UpdateAccountAssetRequest,
  UpdateAssetStoreRequest,
  UpdateStoreRecordRequest,
} from '../types';
import {
  apiArrayRequest,
  apiRequest,
  apiVoidRequest,
  buildQueryString,
} from './client';

export async function fetchAssets(token: string, label?: string): Promise<Asset[]> {
  const qs = buildQueryString({ label });
  return apiArrayRequest<Asset>(`/api/v1/assets${qs}`, {
    token,
    fallbackError: 'Failed to load assets',
  });
}

export async function createAsset(
  token: string,
  data: CreateAssetRequest
): Promise<Asset> {
  return apiRequest<Asset>('/api/v1/assets', {
    method: 'POST',
    token,
    body: data,
    fallbackError: 'Failed to create asset',
  });
}

export async function updateAsset(
  token: string,
  assetId: string,
  data: CreateAssetRequest
): Promise<Asset> {
  return apiRequest<Asset>(`/api/v1/assets/${encodeURIComponent(assetId)}`, {
    method: 'PUT',
    token,
    body: data,
    fallbackError: 'Failed to update asset definition',
  });
}

export async function deleteAsset(token: string, assetId: string): Promise<void> {
  return apiVoidRequest(`/api/v1/assets/${encodeURIComponent(assetId)}`, {
    method: 'DELETE',
    token,
    fallbackError: 'Failed to delete asset definition',
  });
}

export async function fetchAssetValues(
  token: string,
  assetId: string,
  startDate?: string,
  endDate?: string
): Promise<AssetValue[]> {
  const qs = buildQueryString({ start_date: startDate, end_date: endDate });
  return apiArrayRequest<AssetValue>(
    `/api/v1/assets/${encodeURIComponent(assetId)}/values${qs}`,
    { token, fallbackError: 'Failed to load asset valuation history' }
  );
}

export async function createAssetValue(
  token: string,
  assetId: string,
  data: CreateAssetValueRequest
): Promise<AssetValue> {
  return apiRequest<AssetValue>(
    `/api/v1/assets/${encodeURIComponent(assetId)}/values`,
    {
      method: 'POST',
      token,
      body: data,
      fallbackError: 'Failed to record asset valuation',
    }
  );
}

export async function updateAssetValue(
  token: string,
  assetId: string,
  valueId: string,
  data: CreateAssetValueRequest
): Promise<AssetValue> {
  return apiRequest<AssetValue>(
    `/api/v1/assets/${encodeURIComponent(assetId)}/values/${encodeURIComponent(valueId)}`,
    {
      method: 'PUT',
      token,
      body: data,
      fallbackError: 'Failed to update asset valuation',
    }
  );
}

export async function deleteAssetValue(
  token: string,
  assetId: string,
  valueId: string
): Promise<void> {
  return apiVoidRequest(
    `/api/v1/assets/${encodeURIComponent(assetId)}/values/${encodeURIComponent(valueId)}`,
    {
      method: 'DELETE',
      token,
      fallbackError: 'Failed to delete asset valuation',
    }
  );
}

export async function fetchAccountAssets(
  token: string,
  accountId: string
): Promise<AccountAsset[]> {
  return apiArrayRequest<AccountAsset>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/assets`,
    { token, fallbackError: 'Failed to load account assets' }
  );
}

export async function fetchAssetAccountSummary(
  token: string,
  accountId: string
): Promise<AssetAccountSummary> {
  return apiRequest<AssetAccountSummary>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/assets/summary`,
    { token, fallbackError: 'Failed to load asset account summary' }
  );
}

export async function fetchAssetAccountTrend(
  token: string,
  accountId: string,
  startDate?: string,
  endDate?: string
): Promise<AssetAccountTrendPoint[]> {
  const qs = buildQueryString({ start_date: startDate, end_date: endDate });
  return apiArrayRequest<AssetAccountTrendPoint>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/assets/trend${qs}`,
    { token, fallbackError: 'Failed to load asset account trend' }
  );
}

export async function addAccountAsset(
  token: string,
  accountId: string,
  data: AddAccountAssetRequest
): Promise<AccountAsset> {
  return apiRequest<AccountAsset>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/assets`,
    {
      method: 'POST',
      token,
      body: data,
      fallbackError: 'Failed to add asset to account',
    }
  );
}

export async function updateAccountAsset(
  token: string,
  accountId: string,
  assetId: string,
  data: UpdateAccountAssetRequest
): Promise<AccountAsset> {
  return apiRequest<AccountAsset>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/assets/${encodeURIComponent(assetId)}`,
    {
      method: 'PUT',
      token,
      body: data,
      fallbackError: 'Failed to update asset quantity',
    }
  );
}

export async function deleteAccountAsset(
  token: string,
  accountId: string,
  assetId: string
): Promise<void> {
  return apiVoidRequest(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/assets/${encodeURIComponent(assetId)}`,
    {
      method: 'DELETE',
      token,
      fallbackError: 'Failed to remove asset from account',
    }
  );
}

export async function fetchAssetStores(
  token: string,
  accountId: string
): Promise<AssetStore[]> {
  return apiArrayRequest<AssetStore>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/stores`,
    { token, fallbackError: 'Failed to load asset stores' }
  );
}

export async function createAssetStore(
  token: string,
  accountId: string,
  data: CreateAssetStoreRequest
): Promise<AssetStore> {
  return apiRequest<AssetStore>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/stores`,
    {
      method: 'POST',
      token,
      body: data,
      fallbackError: 'Failed to create asset store',
    }
  );
}

export async function updateAssetStore(
  token: string,
  accountId: string,
  storeId: string,
  data: UpdateAssetStoreRequest
): Promise<AssetStore> {
  return apiRequest<AssetStore>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/stores/${encodeURIComponent(storeId)}`,
    {
      method: 'PUT',
      token,
      body: data,
      fallbackError: 'Failed to update asset store',
    }
  );
}

export async function deleteAssetStore(
  token: string,
  accountId: string,
  storeId: string
): Promise<void> {
  return apiVoidRequest(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/stores/${encodeURIComponent(storeId)}`,
    {
      method: 'DELETE',
      token,
      fallbackError: 'Failed to delete asset store',
    }
  );
}

export async function fetchAssetStoreRecords(
  token: string,
  accountId: string,
  storeId: string
): Promise<AssetStoreRecord[]> {
  return apiArrayRequest<AssetStoreRecord>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/stores/${encodeURIComponent(storeId)}/records`,
    { token, fallbackError: 'Failed to load store records' }
  );
}

export async function createAssetStoreRecord(
  token: string,
  accountId: string,
  storeId: string,
  data: CreateStoreRecordRequest
): Promise<AssetStoreRecord> {
  return apiRequest<AssetStoreRecord>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/stores/${encodeURIComponent(storeId)}/records`,
    {
      method: 'POST',
      token,
      body: data,
      fallbackError: 'Failed to add store record',
    }
  );
}

export async function updateAssetStoreRecord(
  token: string,
  accountId: string,
  storeId: string,
  recordId: string,
  data: UpdateStoreRecordRequest
): Promise<AssetStoreRecord> {
  return apiRequest<AssetStoreRecord>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/stores/${encodeURIComponent(storeId)}/records/${encodeURIComponent(recordId)}`,
    {
      method: 'PUT',
      token,
      body: data,
      fallbackError: 'Failed to update store record',
    }
  );
}

export async function deleteAssetStoreRecord(
  token: string,
  accountId: string,
  storeId: string,
  recordId: string
): Promise<void> {
  return apiVoidRequest(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/stores/${encodeURIComponent(storeId)}/records/${encodeURIComponent(recordId)}`,
    {
      method: 'DELETE',
      token,
      fallbackError: 'Failed to delete store record',
    }
  );
}

export async function fetchAssetStoreTrend(
  token: string,
  accountId: string,
  storeId: string
): Promise<AssetStoreTrendPoint[]> {
  return apiArrayRequest<AssetStoreTrendPoint>(
    `/api/v1/accounts/${encodeURIComponent(accountId)}/stores/${encodeURIComponent(storeId)}/trend`,
    { token, fallbackError: 'Failed to load store trend' }
  );
}
