export type NotificationStatus =
  | "QUEUED"
  | "PROCESSING"
  | "SENT"
  | "DELIVERED"
  | "FAILED"
  | "DEAD_LETTER";

export interface Company {
  id: string;
  name: string;
}

export interface User {
  id: string;
  full_name: string;
  email: string;
}

export interface MeResponse {
  user: User;
  companies: Company[];
  current_company?: Company;
  role?: string;
}

export interface LoginResponse {
  user: User;
  companies: Company[];
  current_company: Company | null;
}

export interface NotificationTemplate {
  id: string;
  template_code: string;
  channel: string;
  message_template: string;
  is_active: boolean;
  version: number;
  created_at: string;
  updated_at: string;
}

export interface NotificationRecord {
  id: string;
  template_code: string | null;
  template_version: number | null;
  channel: string;
  recipient_masked: string;
  message: string;
  status: NotificationStatus;
  attempt_count: number;
  max_attempts: number;
  failure_reason: string | null;
  provider_reference: string | null;
  next_attempt_at: string;
  sent_at: string | null;
  delivered_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface Pagination {
  page: number;
  limit: number;
  total: number;
  total_pages: number;
}

export interface ApiErrorBody {
  code: string;
  details?: Record<string, string>;
  request_id?: string;
}

export interface ApiEnvelope<T> {
  success: boolean;
  message?: string;
  data?: T;
  error?: ApiErrorBody;
  pagination?: Pagination;
}
