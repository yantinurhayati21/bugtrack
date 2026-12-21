import { Link } from "react-router";
import { Card, EmptyState } from "../components/ui";

export function NotFoundPage() {
  return (
    <Card>
      <EmptyState
        title="Page not found"
        text="The bug or page you are looking for does not exist, or it was deleted."
        action={
          <Link to="/" className="text-sm font-medium text-brand-700 hover:underline">
            Back to dashboard
          </Link>
        }
      />
    </Card>
  );
}
