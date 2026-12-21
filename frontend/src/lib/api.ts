import type {
  Activity,
  AuthResponse,
  Bug,
  BugFilters,
  BugInput,
  BugPage,
  BugPatch,
  Comment,
  Project,
  Stats,
  User,
} from "./types";

const BASE = (import.meta.env.VITE_API_URL ?? "").replace(/\/$/, "");
const TOKEN_KEY = "bugtrack.token";

/** Error thrown for any failed request; `fields` holds per-field validation messages. */
export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
    public fields: Record<string, string> = {},
  ) {
    super(message);
  }
}

let token: string | null = localStorage.getItem(TOKEN_KEY);
let onUnauthorized: (() => void) | null = null;

export function setToken(t: string | null) {
  token = t;
  if (t) localStorage.setItem(TOKEN_KEY, t);
  else localStorage.removeItem(TOKEN_KEY);
}

export const hasToken = () => token !== null;

/** Called when the API rejects our token, so the app can send the user to sign in. */
export function setUnauthorizedHandler(fn: () => void) {
  onUnauthorized = fn;
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = {};
  if (body !== undefined) headers["Content-Type"] = "application/json";
  if (token) headers.Authorization = `Bearer ${token}`;

  let res: Response;
  try {
    res = await fetch(BASE + path, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new ApiError(0, "network", "Cannot reach the server. Check your connection and try again.");
  }

  if (res.status === 204) return undefined as T;
  const data = await res.json().catch(() => null);
  if (!res.ok) {
    const e = data?.error;
    if (res.status === 401 && token) onUnauthorized?.();
    throw new ApiError(res.status, e?.code ?? "error", e?.message ?? res.statusText, e?.fields ?? {});
  }
  return data as T;
}

function query(params: object): string {
  const qs = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== null && v !== "") qs.set(k, String(v));
  }
  const s = qs.toString();
  return s ? `?${s}` : "";
}

export const api = {
  login: (email: string, password: string) =>
    request<AuthResponse>("POST", "/api/auth/login", { email, password }),
  register: (name: string, email: string, password: string) =>
    request<AuthResponse>("POST", "/api/auth/register", { name, email, password }),
  me: () => request<User>("GET", "/api/auth/me"),
  users: () => request<User[]>("GET", "/api/users"),

  stats: (projectId?: number) => request<Stats>("GET", `/api/stats${query({ project_id: projectId })}`),

  projects: () => request<Project[]>("GET", "/api/projects"),
  createProject: (p: { key: string; name: string; description: string }) =>
    request<Project>("POST", "/api/projects", p),

  bugs: (f: BugFilters) => request<BugPage>("GET", `/api/bugs${query(f)}`),
  bug: (id: number) => request<Bug>("GET", `/api/bugs/${id}`),
  createBug: (b: BugInput) => request<Bug>("POST", "/api/bugs", b),
  updateBug: (id: number, patch: BugPatch) => request<Bug>("PATCH", `/api/bugs/${id}`, patch),
  deleteBug: (id: number) => request<void>("DELETE", `/api/bugs/${id}`),

  comments: (id: number) => request<Comment[]>("GET", `/api/bugs/${id}/comments`),
  addComment: (id: number, body: string) => request<Comment>("POST", `/api/bugs/${id}/comments`, { body }),
  activity: (id: number) => request<Activity[]>("GET", `/api/bugs/${id}/activity`),
};
