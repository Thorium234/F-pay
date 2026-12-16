import type { NotificationStatus } from "@/types/api";

export function formatDateTime(value: string | null | undefined): string {
  if (!value) {
    return "—";
  }
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return "—";
  }
  return new Intl.DateTimeFormat("en-KE", {
    day: "2-digit",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  }).format(date);
}

export const STATUS_LABELS: Record<NotificationStatus, string> = {
  QUEUED: "Queued",
  PROCESSING: "Processing",
  SENT: "Sent",
  DELIVERED: "Delivered",
  FAILED: "Failed",
  DEAD_LETTER: "Needs review",
};

export const STATUS_OPTIONS: NotificationStatus[] = [
  "QUEUED",
  "PROCESSING",
  "SENT",
  "DELIVERED",
  "FAILED",
  "DEAD_LETTER",
];

export function isPendingStatus(status: NotificationStatus): boolean {
  return status === "QUEUED" || status === "PROCESSING";
}

const ROLE_LABELS: Record<string, string> = {
  COMPANY_ADMIN: "Company admin",
  FINANCE_MANAGER: "Finance manager",
  FINANCE_APPROVER: "Finance approver",
  FARMER_REGISTRATION_OFFICER: "Farmer registration officer",
  DELIVERY_OFFICER: "Delivery officer",
  AUDITOR: "Auditor",
};

export function formatRole(role: string | undefined): string {
  if (!role) {
    return "";
  }
  return ROLE_LABELS[role] ?? role;
}
