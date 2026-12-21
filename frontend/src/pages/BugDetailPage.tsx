import { useState, type FormEvent, type ReactNode } from "react";
import { Link, useNavigate, useParams } from "react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, ApiError } from "../lib/api";
import { useAuth } from "../lib/auth";
import { capitalize, describeActivity, formatDate, timeAgo } from "../lib/format";
import { PRIORITIES, SEVERITIES, TRANSITION_LABEL, type Bug, type BugPatch, type Priority, type Severity } from "../lib/types";
import { Avatar, Button, Card, CardHeader, ErrorState, Field, PageLoader, Select, Textarea, cx } from "../components/ui";
import { SeverityBadge, StatusBadge } from "../components/badges";
import { BugTextFields, type BugText } from "../components/BugFields";
import { NotFoundPage } from "./NotFoundPage";

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section>
      <h2 className="mb-1.5 text-xs font-semibold uppercase tracking-wide text-slate-500">{title}</h2>
      <div className="text-sm leading-relaxed whitespace-pre-line text-slate-800">{children}</div>
    </section>
  );
}

const Muted = ({ children }: { children: ReactNode }) => <span className="text-slate-400 italic">{children}</span>;

export function BugDetailPage() {
  const id = Number(useParams().id);
  const qc = useQueryClient();
  const navigate = useNavigate();
  const { user } = useAuth();
  const [editing, setEditing] = useState(false);

  const bug = useQuery({ queryKey: ["bug", id], queryFn: () => api.bug(id), enabled: id > 0 });
  const comments = useQuery({ queryKey: ["bug", id, "comments"], queryFn: () => api.comments(id), enabled: id > 0 });
  const activity = useQuery({ queryKey: ["bug", id, "activity"], queryFn: () => api.activity(id), enabled: id > 0 });
  const users = useQuery({ queryKey: ["users"], queryFn: api.users });

  const refreshLists = () => {
    qc.invalidateQueries({ queryKey: ["bugs"] });
    qc.invalidateQueries({ queryKey: ["stats"] });
    qc.invalidateQueries({ queryKey: ["projects"] });
  };

  const update = useMutation({
    mutationFn: (patch: BugPatch) => api.updateBug(id, patch),
    onSuccess: (b) => {
      qc.setQueryData(["bug", id], b);
      qc.invalidateQueries({ queryKey: ["bug", id, "activity"] });
      refreshLists();
    },
  });

  const remove = useMutation({
    mutationFn: () => api.deleteBug(id),
    onSuccess: () => {
      qc.removeQueries({ queryKey: ["bug", id] });
      refreshLists();
      navigate("/bugs", { replace: true });
    },
  });

  if (!(id > 0) || (bug.isError && bug.error instanceof ApiError && bug.error.status === 404)) return <NotFoundPage />;
  if (bug.isPending) return <PageLoader />;
  if (bug.isError) return <ErrorState message={bug.error.message} onRetry={() => bug.refetch()} />;
  const b = bug.data;
  const canDelete = user && (user.id === b.reporter.id || user.role === "admin");

  return (
    <>
      <nav className="mb-4 text-sm text-slate-500" aria-label="Breadcrumb">
        <Link to="/bugs" className="hover:text-slate-900">
          Bugs
        </Link>
        <span className="mx-2" aria-hidden="true">/</span>
        <Link to={`/bugs?project_id=${b.project.id}`} className="hover:text-slate-900">
          {b.project.name}
        </Link>
        <span className="mx-2" aria-hidden="true">/</span>
        <span className="font-mono text-slate-700">{b.key}</span>
      </nav>

      <div className="grid gap-6 lg:grid-cols-3">
        <div className="space-y-6 lg:col-span-2">
          <Card className="p-6">
            {editing ? (
              <EditForm bug={b} onDone={() => setEditing(false)} />
            ) : (
              <>
                <div className="flex items-start justify-between gap-4">
                  <div>
                    <div className="mb-2 flex flex-wrap items-center gap-2">
                      <span className="font-mono text-sm text-slate-500">{b.key}</span>
                      <StatusBadge status={b.status} />
                      <SeverityBadge severity={b.severity} />
                    </div>
                    <h1 className="text-xl font-semibold tracking-tight text-slate-900">{b.title}</h1>
                  </div>
                  <Button variant="secondary" onClick={() => setEditing(true)}>
                    Edit
                  </Button>
                </div>
                <div className="mt-6 space-y-6">
                  <Section title="Description">{b.description || <Muted>No description</Muted>}</Section>
                  <Section title="Steps to reproduce">{b.steps_to_reproduce || <Muted>Not provided</Muted>}</Section>
                  <div className="grid gap-4 sm:grid-cols-2">
                    <div className="rounded-lg bg-emerald-50/60 p-4 ring-1 ring-emerald-100">
                      <Section title="Expected result">{b.expected_result || <Muted>Not provided</Muted>}</Section>
                    </div>
                    <div className="rounded-lg bg-red-50/60 p-4 ring-1 ring-red-100">
                      <Section title="Actual result">{b.actual_result || <Muted>Not provided</Muted>}</Section>
                    </div>
                  </div>
                  <Section title="Environment">{b.environment || <Muted>Not provided</Muted>}</Section>
                </div>
              </>
            )}
          </Card>

          <Card>
            <CardHeader title={`Comments (${comments.data?.length ?? b.comment_count})`} />
            <div className="p-5">
              {comments.isPending ? (
                <PageLoader />
              ) : comments.isError ? (
                <ErrorState message={comments.error.message} />
              ) : (
                <ul className="space-y-5">
                  {comments.data.length === 0 && <li className="text-sm text-slate-500">No comments yet. Start the discussion below.</li>}
                  {comments.data.map((c) => (
                    <li key={c.id} className="flex gap-3">
                      <Avatar name={c.author.name} id={c.author.id} size="md" />
                      <div className="min-w-0 flex-1">
                        <p className="text-sm">
                          <span className="font-medium text-slate-900">{c.author.name}</span>{" "}
                          <time dateTime={c.created_at} title={formatDate(c.created_at)} className="text-slate-400">
                            {timeAgo(c.created_at)}
                          </time>
                        </p>
                        <p className="mt-1 text-sm whitespace-pre-line text-slate-700">{c.body}</p>
                      </div>
                    </li>
                  ))}
                </ul>
              )}
              <CommentForm bugId={id} />
            </div>
          </Card>

          <Card>
            <CardHeader title="History" />
            {activity.data && (
              <ol className="relative space-y-4 p-5 before:absolute before:top-7 before:bottom-7 before:left-[31px] before:w-px before:bg-slate-200">
                {activity.data.map((a) => (
                  <li key={a.id} className="relative flex items-start gap-3 text-sm">
                    <span className="relative z-10 rounded-full ring-4 ring-white">
                      <Avatar name={a.actor.name} id={a.actor.id} />
                    </span>
                    <p className="flex-1 pt-0.5 text-slate-600">
                      <span className="font-medium text-slate-900">{a.actor.name}</span> {describeActivity(a)}
                    </p>
                    <time dateTime={a.created_at} title={formatDate(a.created_at)} className="pt-0.5 text-xs whitespace-nowrap text-slate-400">
                      {timeAgo(a.created_at)}
                    </time>
                  </li>
                ))}
              </ol>
            )}
          </Card>
        </div>

        {/* Sidebar */}
        <div className="space-y-6">
          <Card className="p-5">
            <h2 className="text-sm font-semibold text-slate-900">Workflow</h2>
            <p className="mt-1 text-sm text-slate-500">
              Current status: <StatusBadge status={b.status} />
            </p>
            <div className="mt-4 flex flex-col gap-2">
              {b.allowed_transitions.map((to) => (
                <Button
                  key={to}
                  variant={to === "resolved" || to === "in_progress" ? "primary" : "secondary"}
                  loading={update.isPending && update.variables?.status === to}
                  disabled={update.isPending}
                  onClick={() => update.mutate({ status: to })}
                >
                  {TRANSITION_LABEL[to]}
                </Button>
              ))}
            </div>
            {update.isError && (
              <p role="alert" className="mt-3 text-sm text-red-600">
                {update.error instanceof ApiError && Object.values(update.error.fields)[0]
                  ? Object.values(update.error.fields)[0]
                  : update.error.message}
              </p>
            )}
          </Card>

          <Card className="space-y-4 p-5">
            <Field label="Assignee">
              {(p) => (
                <Select
                  {...p}
                  value={b.assignee?.id ?? ""}
                  disabled={update.isPending}
                  onChange={(e) => update.mutate({ assignee_id: e.target.value ? Number(e.target.value) : null })}
                >
                  <option value="">Unassigned</option>
                  {users.data?.map((u) => (
                    <option key={u.id} value={u.id}>
                      {u.name}
                    </option>
                  ))}
                </Select>
              )}
            </Field>
            {user && b.assignee?.id !== user.id && (
              <button className="-mt-2 text-sm font-medium text-brand-700 hover:underline" onClick={() => update.mutate({ assignee_id: user.id })}>
                Assign to me
              </button>
            )}
            <Field label="Severity">
              {(p) => (
                <Select {...p} value={b.severity} disabled={update.isPending} onChange={(e) => update.mutate({ severity: e.target.value as Severity })}>
                  {SEVERITIES.map((s) => (
                    <option key={s} value={s}>
                      {capitalize(s)}
                    </option>
                  ))}
                </Select>
              )}
            </Field>
            <Field label="Priority">
              {(p) => (
                <Select {...p} value={b.priority} disabled={update.isPending} onChange={(e) => update.mutate({ priority: e.target.value as Priority })}>
                  {PRIORITIES.map((s) => (
                    <option key={s} value={s}>
                      {capitalize(s)}
                    </option>
                  ))}
                </Select>
              )}
            </Field>
          </Card>

          <Card className="p-5">
            <dl className="space-y-3 text-sm">
              {[
                ["Project", <Link to={`/bugs?project_id=${b.project.id}`} className="font-medium hover:underline">{b.project.name}</Link>],
                [
                  "Reporter",
                  <span className="flex items-center gap-2">
                    <Avatar name={b.reporter.name} id={b.reporter.id} />
                    {b.reporter.name}
                  </span>,
                ],
                ["Created", formatDate(b.created_at)],
                ["Updated", formatDate(b.updated_at)],
                ...(b.resolved_at ? [["Resolved", formatDate(b.resolved_at)]] : []),
              ].map(([k, v]) => (
                <div key={k as string} className="flex items-center justify-between gap-4">
                  <dt className="text-slate-500">{k}</dt>
                  <dd className="text-right text-slate-800">{v}</dd>
                </div>
              ))}
            </dl>
          </Card>

          {canDelete && (
            <Button
              variant="danger"
              className="w-full"
              loading={remove.isPending}
              onClick={() => {
                if (window.confirm(`Delete ${b.key}? Its comments and history are deleted too. This cannot be undone.`)) remove.mutate();
              }}
            >
              Delete bug
            </Button>
          )}
        </div>
      </div>
    </>
  );
}

function EditForm({ bug, onDone }: { bug: Bug; onDone: () => void }) {
  const qc = useQueryClient();
  const [text, setText] = useState<BugText>({
    title: bug.title,
    description: bug.description,
    steps_to_reproduce: bug.steps_to_reproduce,
    expected_result: bug.expected_result,
    actual_result: bug.actual_result,
    environment: bug.environment,
  });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const save = useMutation({
    mutationFn: () => api.updateBug(bug.id, text),
    onSuccess: (b) => {
      qc.setQueryData(["bug", bug.id], b);
      qc.invalidateQueries({ queryKey: ["bug", bug.id, "activity"] });
      qc.invalidateQueries({ queryKey: ["bugs"] });
      onDone();
    },
    onError: (err) => {
      if (err instanceof ApiError) setErrors(err.fields);
    },
  });

  return (
    <form
      className="space-y-5"
      noValidate
      onSubmit={(e) => {
        e.preventDefault();
        if (text.title.trim().length < 5) return setErrors({ title: "Title must be at least 5 characters" });
        save.mutate();
      }}
    >
      <h2 className="text-lg font-semibold">Edit {bug.key}</h2>
      <BugTextFields value={text} onChange={setText} errors={errors} />
      {save.isError && !Object.keys(errors).length && <p role="alert" className="text-sm text-red-600">{save.error.message}</p>}
      <div className="flex gap-2">
        <Button type="submit" loading={save.isPending}>
          Save changes
        </Button>
        <Button type="button" variant="secondary" onClick={onDone}>
          Cancel
        </Button>
      </div>
    </form>
  );
}

function CommentForm({ bugId }: { bugId: number }) {
  const qc = useQueryClient();
  const [body, setBody] = useState("");
  const add = useMutation({
    mutationFn: () => api.addComment(bugId, body.trim()),
    onSuccess: () => {
      setBody("");
      qc.invalidateQueries({ queryKey: ["bug", bugId] });
      qc.invalidateQueries({ queryKey: ["bugs"] });
    },
  });

  function submit(e: FormEvent | React.KeyboardEvent) {
    e.preventDefault();
    if (body.trim() && !add.isPending) add.mutate();
  }

  return (
    <form onSubmit={submit} className="mt-6 border-t border-slate-100 pt-5">
      <label htmlFor="comment" className="sr-only">
        Add a comment
      </label>
      <Textarea
        id="comment"
        rows={3}
        placeholder="Add a comment, e.g. retest result or root cause…"
        value={body}
        onChange={(e) => setBody(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter" && (e.ctrlKey || e.metaKey)) submit(e);
        }}
      />
      {add.isError && <p role="alert" className="mt-2 text-sm text-red-600">{add.error.message}</p>}
      <div className={cx("mt-2 flex items-center justify-between")}>
        <span className="text-xs text-slate-400">Ctrl + Enter to send</span>
        <Button type="submit" disabled={!body.trim()} loading={add.isPending}>
          Comment
        </Button>
      </div>
    </form>
  );
}
