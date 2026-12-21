// Package seed fills an empty database with demo data so the live demo has
// something to show. It does nothing if the demo account already exists.
package seed

import (
	"context"
	"errors"
	"fmt"

	"github.com/yantinurhayati21/bugtrack/backend/internal/auth"
	"github.com/yantinurhayati21/bugtrack/backend/internal/domain"
	"github.com/yantinurhayati21/bugtrack/backend/internal/store"
)

// Demo login shown on the sign-in page. These are public demo credentials.
const (
	DemoEmail    = "demo@bugtrack.dev"
	DemoPassword = "demo12345"
)

type bugSpec struct {
	project, title, severity, priority string
	reporter, assignee                 int // index into users, -1 = unassigned
	env, desc, steps, expected, actual string
	path                               []string // status changes applied in order
	comments                           []comment
	ageHours, updatedHoursAgo          int
}

type comment struct {
	author int
	body   string
}

func Run(ctx context.Context, st *store.Store) (bool, error) {
	if _, err := st.UserByEmail(ctx, DemoEmail); err == nil {
		return false, nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return false, err
	}

	hash, err := auth.HashPassword(DemoPassword)
	if err != nil {
		return false, err
	}
	people := []struct{ name, email, role string }{
		{"Demo QA", DemoEmail, "admin"},
		{"Rina Pratama", "rina@bugtrack.dev", "member"},
		{"Budi Santoso", "budi@bugtrack.dev", "member"},
		{"Sari Wulandari", "sari@bugtrack.dev", "member"},
	}
	users := make([]store.User, len(people))
	for i, p := range people {
		if users[i], err = st.CreateUser(ctx, p.name, p.email, hash, p.role); err != nil {
			return false, fmt.Errorf("seed user %s: %w", p.email, err)
		}
	}

	projectIDs := map[string]int64{}
	for _, p := range []struct{ key, name, desc string }{
		{"WEB", "Web Store", "Customer-facing e-commerce website (React + Go API)."},
		{"MOB", "Mobile App", "Android and iOS shopping app."},
		{"PAY", "Payment Service", "Internal service that talks to payment gateways."},
	} {
		pr, err := st.CreateProject(ctx, p.key, p.name, p.desc, users[0].ID)
		if err != nil {
			return false, fmt.Errorf("seed project %s: %w", p.key, err)
		}
		projectIDs[p.key] = pr.ID
	}

	ip, rs, cl, ro := domain.StatusInProgress, domain.StatusResolved, domain.StatusClosed, domain.StatusReopened
	specs := []bugSpec{
		{project: "WEB", title: "Checkout button does nothing when cart has a discounted item", severity: "critical", priority: "high",
			reporter: 0, assignee: 1, env: "Chrome 131, Windows 11, staging",
			desc:     "Customers cannot finish checkout if any item in the cart has a promo price.",
			steps:    "1. Add a discounted product to the cart\n2. Open the cart\n3. Click \"Checkout\"",
			expected: "The shipping address page opens.", actual: "Nothing happens. Console shows TypeError: price.toFixed is not a function.",
			path: []string{ip}, ageHours: 30, updatedHoursAgo: 2,
			comments: []comment{{1, "Reproduced. The promo price comes back from the API as a string. Fixing the type in the cart store."}, {0, "Thanks! This blocks the weekend campaign, please prioritise."}}},
		{project: "WEB", title: "Search results show products that are out of stock", severity: "medium", priority: "medium",
			reporter: 3, assignee: 2, env: "Production, all browsers",
			steps: "1. Search for \"batik\"\n2. Look at the first page of results", expected: "Out of stock products are hidden or marked.", actual: "They are shown with an active \"Add to cart\" button.",
			ageHours: 52, updatedHoursAgo: 40},
		{project: "WEB", title: "Password reset email link expires immediately", severity: "high", priority: "high",
			reporter: 0, assignee: 1, env: "Staging",
			steps: "1. Request a password reset\n2. Open the email within 1 minute\n3. Click the link", expected: "Reset form opens.", actual: "\"Link expired\" error.",
			path: []string{ip, rs}, ageHours: 120, updatedHoursAgo: 20,
			comments: []comment{{1, "Token TTL was set in seconds instead of minutes. Fixed in v2.4.1, please retest."}}},
		{project: "WEB", title: "Footer links overlap on 320px wide screens", severity: "low", priority: "low",
			reporter: 3, assignee: 0, env: "iPhone SE, Safari", ageHours: 200, updatedHoursAgo: 200,
			expected: "Links wrap onto two lines.", actual: "Links overlap and the last one is cut off."},
		{project: "WEB", title: "Order history shows prices without thousand separators", severity: "low", priority: "medium",
			reporter: 0, assignee: 2, env: "Production", path: []string{ip, rs, cl}, ageHours: 300, updatedHoursAgo: 100,
			expected: "Rp 1.250.000", actual: "Rp 1250000"},
		{project: "MOB", title: "App crashes when opening a product with no images", severity: "critical", priority: "high",
			reporter: 3, assignee: 2, env: "Android 14, app v3.2.0",
			steps: "1. Open category \"New arrivals\"\n2. Tap the product \"Sample item\"", expected: "Product page opens with a placeholder image.", actual: "App closes. Crashlytics: IndexOutOfBoundsException in ImageCarousel.",
			ageHours: 6, updatedHoursAgo: 6},
		{project: "MOB", title: "Push notification opens the home screen instead of the order", severity: "medium", priority: "medium",
			reporter: 0, assignee: 1, env: "iOS 18, app v3.2.0", path: []string{ip, rs, ro}, ageHours: 160, updatedHoursAgo: 12,
			comments: []comment{{0, "Still happens on iOS when the app was fully closed. Reopening."}}},
		{project: "MOB", title: "Dark mode: text on promo banner is unreadable", severity: "low", priority: "low",
			reporter: 3, assignee: -1, env: "Android 13, dark mode", ageHours: 90, updatedHoursAgo: 90},
		{project: "MOB", title: "Login with Google fails on first attempt", severity: "high", priority: "medium",
			reporter: 0, assignee: 2, env: "Android 12-14", path: []string{ip}, ageHours: 72, updatedHoursAgo: 8,
			steps: "1. Fresh install\n2. Tap \"Continue with Google\"\n3. Pick an account", expected: "User is signed in.", actual: "Error \"Something went wrong\". Second attempt works."},
		{project: "PAY", title: "Duplicate charge when the user double-clicks Pay", severity: "critical", priority: "high",
			reporter: 0, assignee: 1, env: "Staging, Midtrans sandbox", path: []string{ip, rs}, ageHours: 140, updatedHoursAgo: 30,
			steps: "1. Go to payment page\n2. Double-click \"Pay now\" quickly", expected: "One charge.", actual: "Two charges with different order IDs.",
			comments: []comment{{1, "Added an idempotency key per order. Retested 50 times with a script, no duplicates."}, {0, "Verified on staging. Will close after the production release."}}},
		{project: "PAY", title: "Webhook retries are not logged", severity: "medium", priority: "low",
			reporter: 2, assignee: 0, env: "All environments", ageHours: 110, updatedHoursAgo: 110,
			desc: "When the gateway retries a webhook we have no log line, so failed payments are hard to trace."},
		{project: "PAY", title: "Refund amount rounds down by Rp 1", severity: "high", priority: "medium",
			reporter: 3, assignee: 1, env: "Production", path: []string{ip}, ageHours: 48, updatedHoursAgo: 4,
			expected: "Refund Rp 149.999 for an order of Rp 149.999.", actual: "Refund Rp 149.998."},
		{project: "PAY", title: "Timeout message shows a raw error code", severity: "low", priority: "low",
			reporter: 0, assignee: -1, env: "Staging", path: []string{cl}, ageHours: 400, updatedHoursAgo: 380,
			comments: []comment{{2, "Duplicate of PAY-2, closing."}}},
	}

	for i, sp := range specs {
		in := domain.BugInput{
			ProjectID: projectIDs[sp.project], Title: sp.title, Description: sp.desc,
			StepsToReproduce: sp.steps, ExpectedResult: sp.expected, ActualResult: sp.actual,
			Environment: sp.env, Severity: sp.severity, Priority: sp.priority,
		}
		if sp.assignee >= 0 {
			id := users[sp.assignee].ID
			in.AssigneeID = &id
		}
		in.Normalize()
		if err := in.Validate(); err != nil {
			return false, fmt.Errorf("seed bug %d: %w", i, err)
		}
		b, err := st.CreateBug(ctx, in, users[sp.reporter].ID)
		if err != nil {
			return false, fmt.Errorf("seed bug %d: %w", i, err)
		}
		actor := users[0].ID
		if sp.assignee >= 0 {
			actor = users[sp.assignee].ID
		}
		for _, status := range sp.path {
			s := status
			if _, err := st.UpdateBug(ctx, b.ID, actor, domain.BugPatch{Status: &s}); err != nil {
				return false, fmt.Errorf("seed bug %d status %s: %w", i, s, err)
			}
		}
		for _, c := range sp.comments {
			if _, err := st.CreateComment(ctx, b.ID, users[c.author].ID, c.body); err != nil {
				return false, err
			}
		}
		if err := backdate(ctx, st, b.ID, sp.ageHours, sp.updatedHoursAgo); err != nil {
			return false, err
		}
	}
	return true, nil
}

// backdate spreads a seeded bug's history over the past days so the demo
// looks like a real team used it, instead of everything happening "just now".
func backdate(ctx context.Context, st *store.Store, bugID int64, ageHours, updatedHoursAgo int) error {
	pool := st.Pool()
	if _, err := pool.Exec(ctx, `
		UPDATE bugs SET created_at = now() - make_interval(hours => $2),
		                updated_at = now() - make_interval(hours => $3),
		                resolved_at = CASE WHEN resolved_at IS NULL THEN NULL ELSE now() - make_interval(hours => $3) END
		WHERE id = $1`, bugID, ageHours, updatedHoursAgo); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `
		WITH b AS (SELECT created_at, updated_at FROM bugs WHERE id = $1),
		     r AS (SELECT id, row_number() OVER (ORDER BY id) - 1 AS n, count(*) OVER () AS c
		           FROM activities WHERE bug_id = $1)
		UPDATE activities a
		SET created_at = b.created_at + (b.updated_at - b.created_at) * (r.n::float8 / GREATEST(r.c - 1, 1))
		FROM b, r WHERE a.id = r.id`, bugID); err != nil {
		return err
	}
	_, err := pool.Exec(ctx, `
		WITH b AS (SELECT created_at, updated_at FROM bugs WHERE id = $1),
		     r AS (SELECT id, row_number() OVER (ORDER BY id) AS n, count(*) OVER () AS c
		           FROM comments WHERE bug_id = $1)
		UPDATE comments cm
		SET created_at = b.created_at + (b.updated_at - b.created_at) * (r.n::float8 / (r.c + 1))
		FROM b, r WHERE cm.id = r.id`, bugID)
	return err
}
