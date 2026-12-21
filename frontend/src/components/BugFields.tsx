import { Field, Input, Textarea } from "./ui";

export interface BugText {
  title: string;
  description: string;
  steps_to_reproduce: string;
  expected_result: string;
  actual_result: string;
  environment: string;
}

/** The descriptive fields of a bug, shared by the "Report a bug" form and the edit form. */
export function BugTextFields({
  value,
  onChange,
  errors,
}: {
  value: BugText;
  onChange: (v: BugText) => void;
  errors: Record<string, string>;
}) {
  const set = (k: keyof BugText) => (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => onChange({ ...value, [k]: e.target.value });
  return (
    <>
      <Field label="Title" error={errors.title} hint="A short summary, e.g. “Checkout button does nothing on Safari”">
        {(p) => <Input {...p} value={value.title} onChange={set("title")} maxLength={150} />}
      </Field>
      <Field label="Description" error={errors.description} optional>
        {(p) => <Textarea {...p} rows={3} value={value.description} onChange={set("description")} />}
      </Field>
      <Field label="Steps to reproduce" error={errors.steps_to_reproduce} optional>
        {(p) => <Textarea {...p} rows={4} placeholder={"1. Go to …\n2. Click …\n3. See error"} value={value.steps_to_reproduce} onChange={set("steps_to_reproduce")} />}
      </Field>
      <div className="grid gap-4 sm:grid-cols-2">
        <Field label="Expected result" error={errors.expected_result} optional>
          {(p) => <Textarea {...p} rows={3} value={value.expected_result} onChange={set("expected_result")} />}
        </Field>
        <Field label="Actual result" error={errors.actual_result} optional>
          {(p) => <Textarea {...p} rows={3} value={value.actual_result} onChange={set("actual_result")} />}
        </Field>
      </div>
      <Field label="Environment" error={errors.environment} optional hint="Browser, OS, device, app version, server">
        {(p) => <Input {...p} placeholder="Chrome 131, Windows 11, staging" value={value.environment} onChange={set("environment")} maxLength={200} />}
      </Field>
    </>
  );
}
