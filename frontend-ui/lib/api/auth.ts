import type {
  AccountRecoveryRequest,
  AccountRecoveryResponse,
  CaptchaResponse,
  ChangePasswordRequest,
  ChangePasswordResponse,
  PatchUserSettingsRequest,
  PolicyAgreement,
  PolicyAgreementRequest,
  RotateRecoveryKeyResponse,
  UserProfile,
  UserRegistrationResponse,
  UserSettings,
} from '../types';
import { apiRequest, apiVoidRequest, tracedFetch } from './client';

export async function fetchFeatures(): Promise<string[]> {
  try {
    const res = await tracedFetch('/api/v1/features');
    if (!res.ok) {
      return [];
    }
    const data = await res.json().catch(() => ({}));
    return Array.isArray(data?.features) ? data.features : [];
  } catch {
    return [];
  }
}

export async function loginUser(
  username: string,
  password: string,
  totpCode: string
): Promise<string> {
  const data = await apiRequest<{ access_token: string }>(
    `/api/v1/users/${encodeURIComponent(username)}/token`,
    {
      method: 'POST',
      body: { password, totp_code: totpCode },
      fallbackError: 'Invalid username, password, or TOTP code',
    }
  );
  return data.access_token;
}

export async function refreshToken(
  username: string,
  token: string,
  options?: { downgrade?: boolean }
): Promise<string> {
  const data = await apiRequest<{ access_token: string }>(
    `/api/v1/users/${encodeURIComponent(username)}/token/refresh`,
    {
      method: 'POST',
      token,
      body: options?.downgrade ? { downgrade: true } : undefined,
      fallbackError: 'Failed to refresh access token',
    }
  );
  return data.access_token;
}

export async function downgradeSessionToBasic(
  username: string,
  token: string
): Promise<string> {
  return refreshToken(username, token, { downgrade: true });
}

export async function fetchUserProfile(
  token: string,
  username: string
): Promise<UserProfile> {
  return apiRequest<UserProfile>(
    `/api/v1/users/${encodeURIComponent(username)}`,
    { token, fallbackError: 'Failed to load user details' }
  );
}

export async function deleteUserAccount(
  token: string,
  username: string
): Promise<void> {
  return apiVoidRequest(`/api/v1/users/${encodeURIComponent(username)}`, {
    method: 'DELETE',
    token,
    fallbackError: 'Failed to delete user account',
  });
}

export async function submitPolicyAgreement(
  token: string,
  username: string,
  payload: PolicyAgreementRequest
): Promise<PolicyAgreement> {
  return apiRequest<PolicyAgreement>(
    `/api/v1/users/${encodeURIComponent(username)}/policy-agreements`,
    {
      method: 'POST',
      token,
      body: payload,
      fallbackError: 'Failed to record policy agreement',
    }
  );
}

export async function fetchCaptcha(): Promise<CaptchaResponse> {
  return apiRequest<CaptchaResponse>('/api/v1/captcha', {
    fallbackError: 'Failed to load CAPTCHA challenge',
  });
}

export async function registerUser(
  username: string,
  email: string,
  password: string,
  captchaId?: string,
  captchaSolution?: string
): Promise<UserRegistrationResponse> {
  const payload: Record<string, string> = { username, email, password };
  if (captchaId) payload.captcha_id = captchaId;
  if (captchaSolution) payload.captcha_solution = captchaSolution;
  return apiRequest<UserRegistrationResponse>('/api/v1/users', {
    method: 'POST',
    body: payload,
    fallbackError: 'Registration failed',
  });
}

export async function recoverAccount(
  username: string,
  payload: AccountRecoveryRequest
): Promise<AccountRecoveryResponse> {
  return apiRequest<AccountRecoveryResponse>(
    `/api/v1/users/${encodeURIComponent(username)}/recover`,
    {
      method: 'POST',
      body: payload,
      fallbackError: 'Account recovery failed',
    }
  );
}

export async function rotateRecoveryKey(
  token: string,
  username: string,
  password: string,
  totpCode: string
): Promise<RotateRecoveryKeyResponse> {
  return apiRequest<RotateRecoveryKeyResponse>(
    `/api/v1/users/${encodeURIComponent(username)}/recovery-key/rotate`,
    {
      method: 'POST',
      token,
      body: { password, totp_code: totpCode },
      fallbackError: 'Failed to rotate recovery phrase',
    }
  );
}

export async function fetchUserSettings(
  token: string,
  username: string
): Promise<UserSettings> {
  return apiRequest<UserSettings>(
    `/api/v1/users/${encodeURIComponent(username)}/settings`,
    { token, fallbackError: 'Failed to load user settings' }
  );
}

export async function patchUserSettings(
  token: string,
  username: string,
  data: PatchUserSettingsRequest
): Promise<UserSettings> {
  return apiRequest<UserSettings>(
    `/api/v1/users/${encodeURIComponent(username)}/settings`,
    {
      method: 'PATCH',
      token,
      body: data,
      fallbackError: 'Failed to update user settings',
    }
  );
}

export async function changePassword(
  token: string,
  username: string,
  data: ChangePasswordRequest
): Promise<ChangePasswordResponse> {
  return apiRequest<ChangePasswordResponse>(
    `/api/v1/users/${encodeURIComponent(username)}/password`,
    {
      method: 'POST',
      token,
      body: data,
      fallbackError: 'Failed to change password',
    }
  );
}
