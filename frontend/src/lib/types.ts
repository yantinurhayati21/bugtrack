export type Status = "open" | "in_progress" | "resolved" | "closed" | "reopened";
export type Severity = "low" | "medium" | "high" | "critical";
export type Priority = "low" | "medium" | "high";

export const STATUSES: Status[] = ["open", "in_progress", "reopened", "resolved", "closed"];
export const SEVERITIES: Severity[] = ["critical", "high", "medium", "low"];
export const PRIORITIES: Priority[] = ["high", "medium", "low"];

export const STATUS_LABEL: Record<Status, string> = {
  open: "Open",
  in_progress: "In progress",
  resolved: "Resolved",
  closed: "Closed",
  reopened: "Reopened",
};

/** Button text for moving a bug into each status. */
export const TRANSITION_LABEL: Record<Status, string> = {
  open: "Back to open",
  in_progress: "Start progress",
  resolved: "Mark resolved",
  closed: "Close",
  reopened: "Reopen",
};

export interface UserRef {
  id: number;
  name: string;
}

export interface User extends UserRef {
  email: string;
  role: "admin" | "member";
  created_at: string;
}

export interface AuthResponse {
  token: string;
  expires_at: string;
  user: User;
}

export interface Project {
  id: number;
  key: string;
  name: string;
  description: string;
  created_at: string;
  active_bugs: number;
  total_bugs: number;
}

export interface Bug {
  id: number;
  key: string;
  number: number;
  project: { id: number; key: string; name: string };
  title: string;
  description: string;
  steps_to_reproduce: string;
  expected_result: string;
  actual_result: string;
  environment: string;
  severity: Severity;
  priority: Priority;
  status: Status;
  allowed_transitions: Status[];
  reporter: UserRef;
  assignee: UserRef | null;
  comment_count: number;
  created_at: string;
  updated_at: string;
  resolved_at: string | null;
}

export interface BugPage {
  items: Bug[];
  total: number;
  page: number;
  page_size: number;
}

export interface BugInput {
  project_id: number;
  title: string;
  description: string;
  steps_to_reproduce: string;
  expected_result: string;
  actual_result: string;
  environment: string;
  severity: Severity | "";
  priority: Priority;
  assignee_id: number | null;
}

export type BugPatch = Partial<Omit<BugInput, "project_id" | "severity">> & {
  severity?: Severity;
  status?: Status;
};

export interface Comment {
  id: number;
  bug_id: number;
  author: UserRef;
  body: string;
  created_at: string;
}

export interface Activity {
  id: number;
  bug_id: number;
  bug_key?: string;
  bug_title?: string;
  actor: UserRef;
  action: "created" | "status_changed" | "assigned" | "severity_changed" | "priority_changed" | "updated" | "commented";
  from_value: string | null;
  to_value: string | null;
  created_at: string;
}

export interface Stats {
  total: number;
  active: number;
  critical_active: number;
  resolved_last_7d: number;
  assigned_to_me: number;
  by_status: Record<Status, number>;
  active_by_severity: Record<Severity, number>;
  recent_activity: Activity[];
}

export interface BugFilters {
  project_id?: string;
  status?: string;
  severity?: string;
  priority?: string;
  assignee?: string;
  q?: string;
  sort?: string;
  page?: string;
  page_size?: string;
}
