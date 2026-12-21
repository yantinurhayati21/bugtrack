import { useState, type FormEvent } from "react";
import { Link } from "react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, ApiError } from "../lib/api";
import { Button, Card, EmptyState, ErrorState, Field, Input, PageLoader, Textarea } from "../components/ui";
import { PageHeader } from "../components/Layout";

export function ProjectsPage() {
  const projects = useQuery({ queryKey: ["projects"], queryFn: api.projects });
  const [creating, setCreating] = useState(false);

  return (
    <>
      <PageHeader
        title="Projects"
        subtitle="Each project has its own key, used in bug IDs like WEB-12."
        actions={!creating && <Button onClick={() => setCreating(true)}>New project</Button>}
      />

      {creating && <NewProjectForm onClose={() => setCreating(false)} />}

      {projects.isPending ? (
        <PageLoader />
      ) : projects.isError ? (
        <ErrorState message={projects.error.message} onRetry={() => projects.refetch()} />
      ) : projects.data.length === 0 ? (
        <Card>
          <EmptyState title="No projects yet" text="Create a project to start reporting bugs." action={<Button onClick={() => setCreating(true)}>New project</Button>} />
        </Card>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {projects.data.map((p) => (
            <Card key={p.id} className="flex flex-col p-5">
              <div className="flex items-center gap-3">
                <span className="grid h-10 min-w-10 place-items-center rounded-lg bg-slate-900 px-2 font-mono text-xs font-semibold text-brand-100">{p.key}</span>
                <h2 className="font-semibold text-slate-900">{p.name}</h2>
              </div>
              <p className="mt-3 flex-1 text-sm text-slate-500">{p.description || "No description."}</p>
              <div className="mt-5 flex items-center justify-between border-t border-slate-100 pt-4 text-sm">
                <span className="text-slate-500">
                  <span className="font-semibold text-slate-900 tabular-nums">{p.active_bugs}</span> active ·{" "}
                  <span className="tabular-nums">{p.total_bugs}</span> total
                </span>
                <span className="flex gap-3">
                  <Link to={`/bugs/new?project=${p.id}`} className="font-medium text-slate-600 hover:text-slate-900">
                    Report
                  </Link>
                  <Link to={`/bugs?project_id=${p.id}`} className="font-medium text-brand-700 hover:underline">
                    View bugs
                  </Link>
                </span>
              </div>
            </Card>
          ))}
        </div>
      )}
    </>
  );
}

function NewProjectForm({ onClose }: { onClose: () => void }) {
  const qc = useQueryClient();
  const [form, setForm] = useState({ key: "", name: "", description: "" });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const create = useMutation({
    mutationFn: () => api.createProject(form),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["projects"] });
      onClose();
    },
    onError: (err) => {
      if (err instanceof ApiError) setErrors(err.fields);
    },
  });

  function submit(e: FormEvent) {
    e.preventDefault();
    const local: Record<string, string> = {};
    if (!/^[A-Z][A-Z0-9]{1,9}$/.test(form.key)) local.key = "2 to 10 letters or digits, starting with a letter";
    if (form.name.trim().length < 2) local.name = "Name must be at least 2 characters";
    setErrors(local);
    if (!Object.keys(local).length) create.mutate();
  }

  return (
    <Card className="mb-6 p-5">
      <form onSubmit={submit} noValidate className="space-y-4">
        <h2 className="font-semibold">New project</h2>
        <div className="grid gap-4 sm:grid-cols-3">
          <Field label="Key" error={errors.key} hint="Used in bug IDs, e.g. WEB">
            {(p) => <Input {...p} value={form.key} maxLength={10} onChange={(e) => setForm({ ...form, key: e.target.value.toUpperCase().replace(/[^A-Z0-9]/g, "") })} />}
          </Field>
          <div className="sm:col-span-2">
            <Field label="Name" error={errors.name}>
              {(p) => <Input {...p} value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />}
            </Field>
          </div>
        </div>
        <Field label="Description" error={errors.description} optional>
          {(p) => <Textarea {...p} rows={2} value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />}
        </Field>
        {create.isError && !Object.keys(errors).length && <p role="alert" className="text-sm text-red-600">{create.error.message}</p>}
        <div className="flex gap-2">
          <Button type="submit" loading={create.isPending}>
            Create project
          </Button>
          <Button type="button" variant="secondary" onClick={onClose}>
            Cancel
          </Button>
        </div>
      </form>
    </Card>
  );
}
