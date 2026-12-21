import { useEffect, useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { api } from "../lib/api";
import { capitalize, timeAgo } from "../lib/format";
import { PRIORITIES, SEVERITIES, STATUSES, STATUS_LABEL, type BugFilters } from "../lib/types";
import { Avatar, Button, Card, EmptyState, ErrorState, Input, PageLoader, Select } from "../components/ui";
import { PriorityLabel, SeverityBadge, StatusBadge } from "../components/badges";
import { PageHeader } from "../components/Layout";

const FILTER_KEYS = ["project_id", "status", "severity", "priority", "assignee", "q", "sort", "page"] as const;

export function BugsPage() {
  const [params, setParams] = useSearchParams();
  const navigate = useNavigate();
  const filters: BugFilters = Object.fromEntries(FILTER_KEYS.map((k) => [k, params.get(k) ?? ""]));
  const [search, setSearch] = useState(filters.q ?? "");

  const projects = useQuery({ queryKey: ["projects"], queryFn: api.projects });
  const users = useQuery({ queryKey: ["users"], queryFn: api.users });
  const bugs = useQuery({
    queryKey: ["bugs", filters],
    queryFn: () => api.bugs(filters),
    placeholderData: keepPreviousData,
  });

  // Filters live in the URL, so a filtered list can be bookmarked or shared.
  function update(key: string, value: string) {
    const next = new URLSearchParams(params);
    if (value) next.set(key, value);
    else next.delete(key);
    if (key !== "page") next.delete("page");
    setParams(next, { replace: true });
  }

  // Debounce the search box so we don't call the API on every keystroke.
  useEffect(() => {
    if (search === (filters.q ?? "")) return;
    const t = setTimeout(() => update("q", search.trim()), 300);
    return () => clearTimeout(t);
  }, [search]);

  const activeFilterCount = FILTER_KEYS.filter((k) => k !== "sort" && k !== "page" && params.get(k)).length;
  const page = bugs.data?.page ?? 1;
  const totalPages = bugs.data ? Math.max(1, Math.ceil(bugs.data.total / bugs.data.page_size)) : 1;

  return (
    <>
      <PageHeader
        title="Bugs"
        subtitle={bugs.data ? `${bugs.data.total} ${bugs.data.total === 1 ? "bug" : "bugs"} found` : " "}
        actions={
          <Link to="/bugs/new" className="inline-flex items-center gap-2 rounded-lg bg-slate-900 px-3.5 py-2 text-sm font-medium text-white hover:bg-slate-800">
            Report a bug
          </Link>
        }
      />

      <Card className="mb-4 p-4">
        <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-6">
          <div className="sm:col-span-2">
            <label htmlFor="bug-search" className="sr-only">
              Search bugs
            </label>
            <Input id="bug-search" type="search" placeholder="Search by title or key (e.g. WEB-3)" value={search} onChange={(e) => setSearch(e.target.value)} />
          </div>
          <Select aria-label="Project" value={filters.project_id} onChange={(e) => update("project_id", e.target.value)}>
            <option value="">All projects</option>
            {projects.data?.map((p) => (
              <option key={p.id} value={p.id}>
                {p.key} · {p.name}
              </option>
            ))}
          </Select>
          <Select aria-label="Status" value={filters.status} onChange={(e) => update("status", e.target.value)}>
            <option value="">Any status</option>
            <option value="active">Active (not resolved)</option>
            {STATUSES.map((s) => (
              <option key={s} value={s}>
                {STATUS_LABEL[s]}
              </option>
            ))}
          </Select>
          <Select aria-label="Severity" value={filters.severity} onChange={(e) => update("severity", e.target.value)}>
            <option value="">Any severity</option>
            {SEVERITIES.map((s) => (
              <option key={s} value={s}>
                {capitalize(s)}
              </option>
            ))}
          </Select>
          <Select aria-label="Assignee" value={filters.assignee} onChange={(e) => update("assignee", e.target.value)}>
            <option value="">Anyone</option>
            <option value="me">Assigned to me</option>
            <option value="none">Unassigned</option>
            {users.data?.map((u) => (
              <option key={u.id} value={u.id}>
                {u.name}
              </option>
            ))}
          </Select>
        </div>
        <div className="mt-3 flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-3">
            <Select aria-label="Priority" className="w-auto" value={filters.priority} onChange={(e) => update("priority", e.target.value)}>
              <option value="">Any priority</option>
              {PRIORITIES.map((p) => (
                <option key={p} value={p}>
                  {capitalize(p)} priority
                </option>
              ))}
            </Select>
            {activeFilterCount > 0 && (
              <Button
                variant="ghost"
                className="whitespace-nowrap"
                onClick={() => {
                  setSearch("");
                  setParams(new URLSearchParams(), { replace: true });
                }}
              >
                Clear filters ({activeFilterCount})
              </Button>
            )}
          </div>
          <label className="flex items-center gap-2 text-sm whitespace-nowrap text-slate-500">
            Sort by
            <Select aria-label="Sort by" className="w-auto" value={filters.sort || "updated"} onChange={(e) => update("sort", e.target.value === "updated" ? "" : e.target.value)}>
              <option value="updated">Last updated</option>
              <option value="created">Newest</option>
              <option value="severity">Severity</option>
            </Select>
          </label>
        </div>
      </Card>

      {bugs.isPending ? (
        <PageLoader />
      ) : bugs.isError ? (
        <ErrorState message={bugs.error.message} onRetry={() => bugs.refetch()} />
      ) : bugs.data.items.length === 0 ? (
        <Card>
          <EmptyState
            title="No bugs match these filters"
            text={activeFilterCount ? "Try removing a filter or searching for something else." : "Nothing reported yet."}
            action={
              <Link to="/bugs/new" className="text-sm font-medium text-brand-700 hover:underline">
                Report a bug
              </Link>
            }
          />
        </Card>
      ) : (
        <Card className={`overflow-hidden ${bugs.isPlaceholderData ? "opacity-60" : ""}`}>
          {/* Table on wide screens */}
          <table className="hidden w-full text-left text-sm lg:table">
            <thead className="border-b border-slate-200 bg-slate-50 text-xs font-medium uppercase tracking-wide text-slate-500">
              <tr>
                <th scope="col" className="py-3 pr-3 pl-5 font-medium">Key</th>
                <th scope="col" className="px-3 py-3 font-medium">Title</th>
                <th scope="col" className="px-3 py-3 font-medium">Severity</th>
                <th scope="col" className="hidden px-3 py-3 font-medium xl:table-cell">Priority</th>
                <th scope="col" className="px-3 py-3 font-medium">Status</th>
                <th scope="col" className="px-3 py-3 font-medium">Assignee</th>
                <th scope="col" className="hidden py-3 pr-5 pl-3 text-right font-medium xl:table-cell">Updated</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {bugs.data.items.map((b) => (
                <tr key={b.id} className="cursor-pointer hover:bg-slate-50" onClick={() => navigate(`/bugs/${b.id}`)}>
                  <td className="py-3 pr-3 pl-5 font-mono text-xs whitespace-nowrap text-slate-500">{b.key}</td>
                  <td className="min-w-64 px-3 py-3">
                    <Link to={`/bugs/${b.id}`} className="line-clamp-1 font-medium text-slate-900 hover:underline" onClick={(e) => e.stopPropagation()}>
                      {b.title}
                    </Link>
                    {b.comment_count > 0 && <span className="text-xs text-slate-400">{b.comment_count} comment{b.comment_count > 1 ? "s" : ""}</span>}
                  </td>
                  <td className="px-3 py-3">
                    <SeverityBadge severity={b.severity} />
                  </td>
                  <td className="hidden px-3 py-3 xl:table-cell">
                    <PriorityLabel priority={b.priority} />
                  </td>
                  <td className="px-3 py-3">
                    <StatusBadge status={b.status} />
                  </td>
                  <td className="px-3 py-3">
                    {b.assignee ? (
                      <span className="flex items-center gap-2 whitespace-nowrap text-slate-700">
                        <Avatar name={b.assignee.name} id={b.assignee.id} />
                        {b.assignee.name}
                      </span>
                    ) : (
                      <span className="text-slate-400">Unassigned</span>
                    )}
                  </td>
                  <td className="hidden py-3 pr-5 pl-3 text-right text-xs whitespace-nowrap text-slate-500 xl:table-cell">
                    <time dateTime={b.updated_at}>{timeAgo(b.updated_at)}</time>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>

          {/* Cards on phones */}
          <ul className="divide-y divide-slate-100 lg:hidden">
            {bugs.data.items.map((b) => (
              <li key={b.id}>
                <Link to={`/bugs/${b.id}`} className="block px-4 py-3.5 hover:bg-slate-50">
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-mono text-xs text-slate-500">{b.key}</span>
                    <StatusBadge status={b.status} />
                  </div>
                  <p className="mt-1 font-medium text-slate-900">{b.title}</p>
                  <div className="mt-2 flex items-center gap-3">
                    <SeverityBadge severity={b.severity} />
                    <PriorityLabel priority={b.priority} />
                    <span className="ml-auto text-xs text-slate-500">{b.assignee?.name ?? "Unassigned"}</span>
                  </div>
                </Link>
              </li>
            ))}
          </ul>

          {totalPages > 1 && (
            <nav className="flex items-center justify-between border-t border-slate-200 px-5 py-3 text-sm" aria-label="Pagination">
              <span className="text-slate-500">
                Page {page} of {totalPages}
              </span>
              <div className="flex gap-2">
                <Button variant="secondary" disabled={page <= 1} onClick={() => update("page", String(page - 1))}>
                  Previous
                </Button>
                <Button variant="secondary" disabled={page >= totalPages} onClick={() => update("page", String(page + 1))}>
                  Next
                </Button>
              </div>
            </nav>
          )}
        </Card>
      )}
    </>
  );
}
