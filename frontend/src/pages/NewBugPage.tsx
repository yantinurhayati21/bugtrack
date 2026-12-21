import { useEffect, useRef, useState, type FormEvent } from "react";
import { Link, useNavigate, useSearchParams } from "react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, ApiError } from "../lib/api";
import { capitalize } from "../lib/format";
import { PRIORITIES, SEVERITIES, type BugInput, type Priority, type Severity } from "../lib/types";
import { BugTextFields, type BugText } from "../components/BugFields";
import { Button, Card, EmptyState, Field, PageLoader, Select } from "../components/ui";
import { PageHeader } from "../components/Layout";

export function NewBugPage() {
  const [params] = useSearchParams();
  const navigate = useNavigate();
  const qc = useQueryClient();
  const projects = useQuery({ queryKey: ["projects"], queryFn: api.projects });
  const users = useQuery({ queryKey: ["users"], queryFn: api.users });

  const [projectId, setProjectId] = useState(params.get("project") ?? "");
  const [severity, setSeverity] = useState<Severity | "">("");
  const [priority, setPriority] = useState<Priority>("medium");
  const [assignee, setAssignee] = useState("");
  const [text, setText] = useState<BugText>({ title: "", description: "", steps_to_reproduce: "", expected_result: "", actual_result: "", environment: "" });
  const [errors, setErrors] = useState<Record<string, string>>({});

  // Move keyboard focus to the first invalid field, after React has rendered the errors.
  const focusFirstError = useRef(false);
  useEffect(() => {
    if (!focusFirstError.current) return;
    focusFirstError.current = false;
    document.querySelector<HTMLElement>("[aria-invalid=true]")?.focus();
  }, [errors]);
  const showErrors = (e: Record<string, string>) => {
    focusFirstError.current = Object.keys(e).length > 0;
    setErrors(e);
  };

  const create = useMutation({
    mutationFn: (input: BugInput) => api.createBug(input),
    onSuccess: (bug) => {
      qc.invalidateQueries({ queryKey: ["bugs"] });
      qc.invalidateQueries({ queryKey: ["stats"] });
      qc.invalidateQueries({ queryKey: ["projects"] });
      navigate(`/bugs/${bug.id}`);
    },
    onError: (err) => {
      if (err instanceof ApiError && Object.keys(err.fields).length) showErrors(err.fields);
    },
  });

  function submit(e: FormEvent) {
    e.preventDefault();
    const local: Record<string, string> = {};
    if (!projectId) local.project_id = "Choose a project";
    if (text.title.trim().length < 5) local.title = "Title must be at least 5 characters";
    if (!severity) local.severity = "Choose how bad the bug is";
    showErrors(local);
    if (Object.keys(local).length) return;
    create.mutate({ ...text, project_id: Number(projectId), severity, priority, assignee_id: assignee ? Number(assignee) : null });
  }

  if (projects.isPending) return <PageLoader />;
  if (projects.data?.length === 0) {
    return (
      <Card>
        <EmptyState
          title="Create a project first"
          text="Every bug belongs to a project."
          action={
            <Link to="/projects" className="text-sm font-medium text-brand-700 hover:underline">
              Go to projects
            </Link>
          }
        />
      </Card>
    );
  }

  return (
    <>
      <PageHeader title="Report a bug" subtitle="Clear steps and the expected vs actual result help developers fix it faster." />
      <form onSubmit={submit} noValidate className="grid gap-6 lg:grid-cols-3">
        <Card className="space-y-5 p-5 lg:col-span-2">
          <BugTextFields value={text} onChange={setText} errors={errors} />
        </Card>

        <div className="space-y-6">
          <Card className="space-y-5 p-5">
            <Field label="Project" error={errors.project_id}>
              {(p) => (
                <Select {...p} value={projectId} onChange={(e) => setProjectId(e.target.value)}>
                  <option value="">Choose a project…</option>
                  {projects.data?.map((pr) => (
                    <option key={pr.id} value={pr.id}>
                      {pr.key} · {pr.name}
                    </option>
                  ))}
                </Select>
              )}
            </Field>
            <Field label="Severity" error={errors.severity} hint="How much it hurts users">
              {(p) => (
                <Select {...p} value={severity} onChange={(e) => setSeverity(e.target.value as Severity)}>
                  <option value="">Choose…</option>
                  {SEVERITIES.map((s) => (
                    <option key={s} value={s}>
                      {capitalize(s)}
                    </option>
                  ))}
                </Select>
              )}
            </Field>
            <Field label="Priority" error={errors.priority} hint="How soon it should be fixed">
              {(p) => (
                <Select {...p} value={priority} onChange={(e) => setPriority(e.target.value as Priority)}>
                  {PRIORITIES.map((s) => (
                    <option key={s} value={s}>
                      {capitalize(s)}
                    </option>
                  ))}
                </Select>
              )}
            </Field>
            <Field label="Assignee" error={errors.assignee_id} optional>
              {(p) => (
                <Select {...p} value={assignee} onChange={(e) => setAssignee(e.target.value)}>
                  <option value="">Unassigned</option>
                  {users.data?.map((u) => (
                    <option key={u.id} value={u.id}>
                      {u.name}
                    </option>
                  ))}
                </Select>
              )}
            </Field>
          </Card>

          {create.isError && !(create.error instanceof ApiError && Object.keys(create.error.fields).length) && (
            <p role="alert" className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700 ring-1 ring-red-200">
              {create.error.message}
            </p>
          )}
          <div className="flex gap-2">
            <Button type="submit" loading={create.isPending} className="flex-1">
              Submit bug
            </Button>
            <Button type="button" variant="secondary" onClick={() => navigate(-1)}>
              Cancel
            </Button>
          </div>
        </div>
      </form>
    </>
  );
}
