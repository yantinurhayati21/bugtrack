import { Link } from "react-router";
import { useQuery } from "@tanstack/react-query";
import { api } from "../lib/api";
import { useAuth } from "../lib/auth";
import { describeActivity, timeAgo } from "../lib/format";
import { SEVERITIES, STATUSES, STATUS_LABEL } from "../lib/types";
import { Avatar, Card, CardHeader, EmptyState, ErrorState, PageLoader } from "../components/ui";
import { PriorityLabel, SeverityBadge, StatusBadge, statusDotClass } from "../components/badges";
import { PageHeader } from "../components/Layout";
import { capitalize } from "../lib/format";

function greeting() {
  const h = new Date().getHours();
  return h < 11 ? "Good morning" : h < 15 ? "Good afternoon" : h < 19 ? "Good evening" : "Good night";
}

function Stat({ label, value, to, tone }: { label: string; value: number; to: string; tone?: "danger" }) {
  return (
    <Link to={to} className="group rounded-xl bg-white p-5 ring-1 ring-slate-200 transition hover:ring-slate-300">
      <p className="text-sm text-slate-500">{label}</p>
      <p className={`mt-2 text-3xl font-semibold tabular-nums tracking-tight ${tone === "danger" && value > 0 ? "text-red-600" : "text-slate-900"}`}>
        {value}
      </p>
      <p className="mt-2 text-xs font-medium text-brand-700 opacity-0 transition group-hover:opacity-100 group-focus-visible:opacity-100">View bugs →</p>
    </Link>
  );
}

export function DashboardPage() {
  const { user } = useAuth();
  const stats = useQuery({ queryKey: ["stats"], queryFn: () => api.stats() });
  const mine = useQuery({
    queryKey: ["bugs", { assignee: "me", status: "active", sort: "severity", page_size: "5" }],
    queryFn: () => api.bugs({ assignee: "me", status: "active", sort: "severity", page_size: "5" }),
  });

  if (stats.isPending) return <PageLoader />;
  if (stats.isError) return <ErrorState message={stats.error.message} onRetry={() => stats.refetch()} />;
  const s = stats.data;

  return (
    <>
      <PageHeader title={`${greeting()}, ${user?.name.split(" ")[0]}`} subtitle="Here's what is happening across your projects." />

      <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <Stat label="Active bugs" value={s.active} to="/bugs?status=active" />
        <Stat label="Critical & active" value={s.critical_active} to="/bugs?status=active&severity=critical" tone="danger" />
        <Stat label="Assigned to you" value={s.assigned_to_me} to="/bugs?status=active&assignee=me" />
        <Stat label="Resolved in last 7 days" value={s.resolved_last_7d} to="/bugs?status=resolved" />
      </div>

      <div className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-3">
        <Card className="lg:col-span-2">
          <CardHeader
            title="Assigned to you"
            action={
              <Link to="/bugs?status=active&assignee=me" className="text-sm font-medium text-brand-700 hover:underline">
                View all
              </Link>
            }
          />
          {mine.isPending ? (
            <PageLoader />
          ) : mine.isError ? (
            <div className="p-5">
              <ErrorState message={mine.error.message} />
            </div>
          ) : mine.data.items.length === 0 ? (
            <EmptyState title="Nothing assigned to you" text="Bugs assigned to you will show up here." />
          ) : (
            <ul className="divide-y divide-slate-100">
              {mine.data.items.map((b) => (
                <li key={b.id}>
                  <Link to={`/bugs/${b.id}`} className="flex items-center gap-3 px-5 py-3.5 hover:bg-slate-50 sm:gap-4">
                    <span className="w-14 shrink-0 font-mono text-xs text-slate-500">{b.key}</span>
                    <span className="min-w-0 flex-1 truncate text-sm font-medium text-slate-900">{b.title}</span>
                    <span className="hidden xl:block">
                      <PriorityLabel priority={b.priority} />
                    </span>
                    <SeverityBadge severity={b.severity} />
                    <span className="hidden sm:inline-flex">
                      <StatusBadge status={b.status} />
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </Card>

        <Card>
          <CardHeader title="Bugs by status" />
          <ul className="space-y-1 p-3">
            {STATUSES.map((st) => (
              <li key={st}>
                <Link to={`/bugs?status=${st}`} className="flex items-center justify-between rounded-lg px-2 py-2 text-sm hover:bg-slate-50">
                  <span className="flex items-center gap-2.5 text-slate-700">
                    <span className={`size-2 rounded-full ${statusDotClass[st]}`} aria-hidden="true" />
                    {STATUS_LABEL[st]}
                  </span>
                  <span className="font-medium tabular-nums text-slate-900">{s.by_status[st] ?? 0}</span>
                </Link>
              </li>
            ))}
          </ul>
          <div className="border-t border-slate-100 px-5 py-3.5">
            <p className="mb-2 text-xs font-medium uppercase tracking-wide text-slate-500">Active by severity</p>
            <div className="flex flex-wrap gap-2">
              {SEVERITIES.map((sev) => (
                <Link
                  key={sev}
                  to={`/bugs?status=active&severity=${sev}`}
                  className="flex items-center gap-1.5 rounded-md bg-slate-50 px-2 py-1 text-xs ring-1 ring-slate-200 hover:bg-slate-100"
                  aria-label={`${capitalize(sev)}: ${s.active_by_severity[sev] ?? 0} active`}
                >
                  <SeverityBadge severity={sev} />
                  <span className="font-medium tabular-nums">{s.active_by_severity[sev] ?? 0}</span>
                </Link>
              ))}
            </div>
          </div>
        </Card>
      </div>

      <Card className="mt-6">
        <CardHeader title="Recent activity" />
        {s.recent_activity.length === 0 ? (
          <EmptyState title="No activity yet" text="Report your first bug to get started." />
        ) : (
          <ul className="divide-y divide-slate-100">
            {s.recent_activity.map((a) => (
              <li key={a.id} className="flex items-start gap-3 px-5 py-3">
                <Avatar name={a.actor.name} id={a.actor.id} />
                <div className="min-w-0 flex-1">
                  <Link to={`/bugs/${a.bug_id}`} className="block truncate text-sm font-medium text-slate-900 hover:underline">
                    <span className="mr-1.5 font-mono text-xs font-normal text-slate-500">{a.bug_key}</span>
                    {a.bug_title}
                  </Link>
                  <p className="mt-0.5 text-sm text-slate-500">
                    {a.actor.name} {describeActivity(a)}
                  </p>
                </div>
                <time dateTime={a.created_at} className="shrink-0 text-xs text-slate-400">
                  {timeAgo(a.created_at)}
                </time>
              </li>
            ))}
          </ul>
        )}
      </Card>
    </>
  );
}
