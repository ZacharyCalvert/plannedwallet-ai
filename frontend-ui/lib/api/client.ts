import { createTraceparent, logTraceError, logTraceInfo } from '../trace';
import {
  MAINTENANCE_EDIT_WARNING,
  isReadOnlyErrorResponse,
  notifyMaintenanceWarning,
} from '../maintenance';
import {
  isPolicyApprovalRequiredResponse,
  notifyPolicyRequired,
} from '../policyAgreement';

export interface ApiRequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';
  token?: string;
  body?: unknown;
  fallbackError: string;
}

export async function tracedFetch(url: string, init: RequestInit = {}): Promise<Response> {
  const traceparent = createTraceparent();
  const headers = new Headers(init.headers || {});
  if (!headers.has('traceparent')) {
    headers.set('traceparent', traceparent);
  }
  if (!headers.has('X-Client-ID')) {
    headers.set('X-Client-ID', 'nextjs-static');
  }
  logTraceInfo(traceparent, `Request: ${init.method || 'GET'} ${url}`);

  try {
    const res = await fetch(url, { ...init, headers });
    const resTraceparent = res.headers.get('traceparent') || traceparent;
    if (!res.ok) {
      logTraceError(resTraceparent, `Response error ${res.status} for ${url}`);
      const errBody = await res.clone().json().catch(() => ({}));
      if (isPolicyApprovalRequiredResponse(res.status, errBody)) {
        notifyPolicyRequired();
      }
      const method = (init.method || 'GET').toUpperCase();
      if (method !== 'GET' && method !== 'HEAD' && method !== 'OPTIONS') {
        if (isReadOnlyErrorResponse(res.status, errBody)) {
          notifyMaintenanceWarning(MAINTENANCE_EDIT_WARNING);
        }
      }
    } else {
      logTraceInfo(resTraceparent, `Response success ${res.status} for ${url}`);
    }
    return res;
  } catch (err) {
    logTraceError(traceparent, `Network failure for ${url}:`, err);
    throw err;
  }
}

export function buildQueryString(
  params: Record<string, string | boolean | undefined>
): string {
  const query = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '') {
      query.set(key, String(value));
    }
  }
  const serialized = query.toString();
  return serialized ? `?${serialized}` : '';
}

function buildRequestInit(opts: ApiRequestOptions): RequestInit {
  const headers: Record<string, string> = {};
  if (opts.body !== undefined) {
    headers['Content-Type'] = 'application/json';
  }
  if (opts.token) {
    headers.Authorization = `Bearer ${opts.token}`;
  }
  return {
    method: opts.method,
    headers,
    body: opts.body !== undefined ? JSON.stringify(opts.body) : undefined,
  };
}

async function assertOk(res: Response, fallbackError: string): Promise<void> {
  if (!res.ok) {
    const err = await res.json().catch(() => ({}));
    throw new Error(err.message || fallbackError);
  }
}

export async function apiRequest<T>(
  url: string,
  opts: ApiRequestOptions
): Promise<T> {
  const res = await tracedFetch(url, buildRequestInit(opts));
  await assertOk(res, opts.fallbackError);
  return res.json() as Promise<T>;
}

export async function apiArrayRequest<T>(
  url: string,
  opts: ApiRequestOptions
): Promise<T[]> {
  const data = await apiRequest<unknown>(url, opts);
  return Array.isArray(data) ? (data as T[]) : [];
}

export async function apiVoidRequest(
  url: string,
  opts: ApiRequestOptions
): Promise<void> {
  const res = await tracedFetch(url, buildRequestInit(opts));
  await assertOk(res, opts.fallbackError);
}
