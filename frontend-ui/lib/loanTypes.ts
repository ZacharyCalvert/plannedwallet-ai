export interface LoanDetails {
  start_date: string;
  original_principal: number;
  tracking_start_date?: string | null;
  tracking_start_principal?: number | null;
  last_paid_date?: string | null;
}

export interface LoanDetailsRequest {
  start_date: string;
  original_principal: number;
  tracking_start_date?: string | null;
  tracking_start_principal?: number | null;
  last_paid_date?: string | null;
}

export interface LoanDetailsPatchRequest {
  start_date?: string;
  original_principal?: number;
  tracking_start_date?: string | null;
  tracking_start_principal?: number | null;
  last_paid_date?: string | null;
}

export interface LoanRecord {
  id: string;
  account_id: string;
  payment_date: string;
  payment_amount: number;
  principal_remaining: number;
  description: string;
  created_at: string;
  updated_at: string;
}

export interface LoanRecordRequest {
  payment_date: string;
  payment_amount: number;
  principal_remaining: number;
  description?: string;
  advance_alert?: boolean;
}

export interface LoanRecordCreateResponse {
  record: LoanRecord;
  account: import('./types').Account;
}
