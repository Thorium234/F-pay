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
  is_platform_admin?: boolean;
  current_company?: Company;
  role?: string;
}

export interface LoginResponse {
  user: User;
  companies: Company[];
  is_platform_admin?: boolean;
  current_company: Company | null;
}

export interface RegisterCompanyResult {
  company_id: string;
  company_name: string;
  status: string;
  admin_email: string;
}

export type PlatformCompanyStatus = "PENDING" | "ACTIVE" | "SUSPENDED" | "INACTIVE";

export interface PlatformCompany {
  id: string;
  name: string;
  registration_number: string | null;
  email: string | null;
  phone: string | null;
  county: string | null;
  contact_person: string | null;
  status: PlatformCompanyStatus;
  rejection_reason: string | null;
  admin_name: string | null;
  admin_email: string | null;
  created_at: string;
  updated_at: string;
}

export interface Sector {
  id: string;
  code: string;
  name: string;
  enabled: boolean;
}

export interface CropCatalogItem {
  id: string;
  sector_id: string;
  sector_code: string;
  sector_name: string;
  code: string;
  name: string;
  default_unit: string;
  enabled: boolean;
}

export interface CompanySector {
  sector_id: string;
  code: string;
  name: string;
  created_at: string;
}

export interface CompanyCrop {
  id: string;
  crop_id: string;
  sector_id: string;
  sector_code: string;
  code: string;
  name: string;
  local_name: string | null;
  display_name: string;
  unit_of_measure: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export type LocationType = "FACTORY" | "COLLECTION_CENTER" | "HEADQUARTERS" | "OTHER";

export interface CompanyLocation {
  id: string;
  parent_id: string | null;
  code: string;
  name: string;
  location_type: LocationType;
  county: string | null;
  address: string | null;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface BankAccount {
  id: string;
  company_farmer_id: string;
  bank_name: string;
  bank_code: string | null;
  account_name: string;
  account_number_masked: string;
  branch_name: string | null;
  verification_status: "PENDING" | "VERIFIED";
  is_primary: boolean;
  verified_at: string | null;
  created_at: string;
  updated_at: string;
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

export type FarmerStatus = "ACTIVE" | "INACTIVE" | "SUSPENDED" | "PENDING_VERIFICATION";

export interface FarmerRecord {
  farmer_id: string;
  company_farmer_id: string;
  farmer_number: string;
  first_name: string;
  middle_name: string | null;
  last_name: string;
  full_name: string;
  primary_phone: string | null;
  secondary_phone: string | null;
  date_of_birth: string | null;
  gender: string | null;
  status: FarmerStatus;
  registration_date: string;
  assigned_officer_id: string | null;
  created_at: string;
  updated_at: string;
}

export interface DuplicateCheckResult {
  has_duplicate: boolean;
  matches: FarmerRecord[];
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
