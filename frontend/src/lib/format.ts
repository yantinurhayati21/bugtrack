import { STATUS_LABEL, type Activity, type Status } from "./types";

const rtf = new Intl.RelativeTimeFormat("en", { numeric: "auto" });
const dateFmt = new Intl.DateTimeFormat("en-GB", { day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit" });

/** "5 minutes ago", "yesterday", "3 days ago"... */
export function timeAgo(iso: string): string {
  const seconds = Math.round((new Date(iso).getTime() - Date.now()) / 1000);
  const units: [Intl.RelativeTimeFormatUnit, number][] = [
    ["year", 31536000],
    ["month", 2592000],
    ["week", 604800],
    ["day", 86400],
    ["hour", 3600],
    ["minute", 60],
  ];
  for (const [unit, size] of units) {
    if (Math.abs(seconds) >= size) return rtf.format(Math.round(seconds / size), unit);
  }
  return "just now";
}

export const formatDate = (iso: string) => dateFmt.format(new Date(iso));

export const capitalize = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);

export function initials(name: string): string {
  return name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((p) => p[0]!.toUpperCase())
    .join("");
}

const statusLabel = (v: string | null) => (v ? (STATUS_LABEL[v as Status] ?? v) : "");

/** Human sentence for an activity row, without the actor's name. */
export function describeActivity(a: Activity): string {
  switch (a.action) {
    case "created":
      return "reported this bug";
    case "status_changed":
      return `changed status from ${statusLabel(a.from_value)} to ${statusLabel(a.to_value)}`;
    case "assigned":
      if (a.to_value && a.from_value) return `reassigned from ${a.from_value} to ${a.to_value}`;
      if (a.to_value) return `assigned it to ${a.to_value}`;
      return `unassigned ${a.from_value ?? "it"}`;
    case "severity_changed":
      return `changed severity from ${a.from_value} to ${a.to_value}`;
    case "priority_changed":
      return `changed priority from ${a.from_value} to ${a.to_value}`;
    case "updated":
      return "edited the details";
    case "commented":
      return "commented";
    default:
      return a.action;
  }
}
