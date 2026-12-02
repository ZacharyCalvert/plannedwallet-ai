import type { Account, RecurringTransaction } from './types';

export interface Budget {
  id: string;
  user_id: string;
  name: string;
  description: string;
  start_date: string;
  custom_daily_spend: number | null;
  daily_income: number;
  daily_bills: number;
  daily_spend_limit: number;
  account_ids: string[];
  recurring_transaction_ids: string[];
  created_at: string;
  updated_at: string;
}

export interface BudgetHistoryEntry {
  id: string;
  budget_id: string;
  start_date: string;
  end_date: string | null;
  daily_income: number;
  daily_bills: number;
  daily_spend_limit: number;
  created_at: string;
}

export interface BudgetDailyPoint {
  date: string;
  daily_limit: number;
  daily_income: number;
  daily_bills: number;
  spend: number;
  day_variance: number;
  cumulative_variance: number;
  cumulative_net_savings: number;
  under_budget_daily: boolean;
  under_budget_cumulative: boolean;
}

export interface BudgetView {
  budget: Budget;
  accounts: Account[];
  recurring_transactions: RecurringTransaction[];
  history: BudgetHistoryEntry[];
  daily_points: BudgetDailyPoint[];
  total_days: number;
  days_under_daily: number;
  days_failed_daily: number;
  days_under_cumulative: number;
  days_failed_cumulative: number;
  total_variance: number;
  total_net_savings: number;
}

export interface BudgetCreateRequest {
  name: string;
  description?: string;
  start_date?: string;
  custom_daily_spend?: number | null;
  account_ids: string[];
  recurring_transaction_ids: string[];
}

export interface BudgetUpdateRequest {
  name: string;
  description?: string;
  custom_daily_spend?: number | null;
}
