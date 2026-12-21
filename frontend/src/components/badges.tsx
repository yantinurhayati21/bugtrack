import { STATUS_LABEL, type Priority, type Severity, type Status } from "../lib/types";
import { capitalize } from "../lib/format";
import { cx } from "./ui";

const statusStyle: Record<Status, string> = {
  open: "bg-sky-50 text-sky-700 ring-sky-200",
  in_progress: "bg-violet-50 text-violet-700 ring-violet-200",
  reopened: "bg-rose-50 text-rose-700 ring-rose-200",
  resolved: "bg-emerald-50 text-emerald-700 ring-emerald-200",
  closed: "bg-slate-100 text-slate-600 ring-slate-200",
};

const statusDot: Record<Status, string> = {
  open: "bg-sky-500",
  in_progress: "bg-violet-500",
  reopened: "bg-rose-500",
  resolved: "bg-emerald-500",
  closed: "bg-slate-400",
};

export function StatusBadge({ status }: { status: Status }) {
  return (
    <span className={cx("inline-flex items-center gap-1.5 whitespace-nowrap rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset", statusStyle[status])}>
      <span className={cx("size-1.5 rounded-full", statusDot[status])} aria-hidden="true" />
      {STATUS_LABEL[status]}
    </span>
  );
}

const severityStyle: Record<Severity, string> = {
  critical: "bg-red-600 text-white ring-red-600",
  high: "bg-orange-50 text-orange-700 ring-orange-200",
  medium: "bg-amber-50 text-amber-800 ring-amber-200",
  low: "bg-slate-50 text-slate-600 ring-slate-200",
};

export function SeverityBadge({ severity }: { severity: Severity }) {
  return (
    <span className={cx("inline-flex whitespace-nowrap rounded-md px-1.5 py-0.5 text-xs font-medium ring-1 ring-inset", severityStyle[severity])}>
      {capitalize(severity)}
    </span>
  );
}

/** Priority shown as 1-3 bars plus text, so it does not rely on colour alone. */
export function PriorityLabel({ priority }: { priority: Priority }) {
  const level = { low: 1, medium: 2, high: 3 }[priority];
  return (
    <span className="inline-flex items-center gap-1.5 text-xs text-slate-600">
      <span className="flex items-end gap-0.5" aria-hidden="true">
        {[1, 2, 3].map((n) => (
          <span key={n} className={cx("w-1 rounded-sm", n <= level ? "bg-slate-700" : "bg-slate-200")} style={{ height: 4 + n * 3 }} />
        ))}
      </span>
      {capitalize(priority)}
    </span>
  );
}

export const statusDotClass = statusDot;
