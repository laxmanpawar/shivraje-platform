const LABELS: Record<string, string> = {
  UNASSIGNED: "Unassigned",
  ASSIGNED: "Assigned",
  IN_PROGRESS: "In progress",
  BLOCKED: "Blocked",
  COMPLETED: "Pending approval",
  APPROVED: "Approved",
  CANCELLED: "Cancelled",
};

export function Badge({ status }: { status: string }) {
  const label = LABELS[status] ?? status.replace(/_/g, " ");
  return <span className={`badge badge-${status}`}>{label}</span>;
}
