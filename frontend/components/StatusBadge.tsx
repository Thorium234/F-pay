import type { NotificationStatus } from "@/types/api";
import { STATUS_LABELS } from "@/lib/format";

export default function StatusBadge({ status }: { status: NotificationStatus }) {
  return (
    <span className={`badge badge-${status.toLowerCase()}`}>{STATUS_LABELS[status] ?? status}</span>
  );
}
