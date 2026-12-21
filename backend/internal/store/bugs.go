package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/yantinurhayati21/bugtrack/backend/internal/domain"
)

type ProjectRef struct {
	ID   int64  `json:"id"`
	Key  string `json:"key"`
	Name string `json:"name"`
}

type Bug struct {
	ID                 int64      `json:"id"`
	Key                string     `json:"key"` // e.g. "WEB-12"
	Number             int        `json:"number"`
	Project            ProjectRef `json:"project"`
	Title              string     `json:"title"`
	Description        string     `json:"description"`
	StepsToReproduce   string     `json:"steps_to_reproduce"`
	ExpectedResult     string     `json:"expected_result"`
	ActualResult       string     `json:"actual_result"`
	Environment        string     `json:"environment"`
	Severity           string     `json:"severity"`
	Priority           string     `json:"priority"`
	Status             string     `json:"status"`
	AllowedTransitions []string   `json:"allowed_transitions"`
	Reporter           UserRef    `json:"reporter"`
	Assignee           *UserRef   `json:"assignee"`
	CommentCount       int        `json:"comment_count"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	ResolvedAt         *time.Time `json:"resolved_at"`
}

const bugSelect = `
SELECT b.id, b.number, p.id, p.key, p.name, b.title, b.description, b.steps_to_reproduce,
       b.expected_result, b.actual_result, b.environment, b.severity, b.priority, b.status,
       r.id, r.name, a.id, a.name,
       (SELECT count(*) FROM comments c WHERE c.bug_id = b.id),
       b.created_at, b.updated_at, b.resolved_at
FROM bugs b
JOIN projects p ON p.id = b.project_id
JOIN users r ON r.id = b.reporter_id
LEFT JOIN users a ON a.id = b.assignee_id`

func scanBug(row interface{ Scan(...any) error }) (Bug, error) {
	var b Bug
	var assigneeID *int64
	var assigneeName *string
	err := row.Scan(&b.ID, &b.Number, &b.Project.ID, &b.Project.Key, &b.Project.Name,
		&b.Title, &b.Description, &b.StepsToReproduce, &b.ExpectedResult, &b.ActualResult,
		&b.Environment, &b.Severity, &b.Priority, &b.Status,
		&b.Reporter.ID, &b.Reporter.Name, &assigneeID, &assigneeName,
		&b.CommentCount, &b.CreatedAt, &b.UpdatedAt, &b.ResolvedAt)
	if err != nil {
		return Bug{}, mapNoRows(err)
	}
	if assigneeID != nil {
		b.Assignee = &UserRef{ID: *assigneeID, Name: *assigneeName}
	}
	b.Key = fmt.Sprintf("%s-%d", b.Project.Key, b.Number)
	b.AllowedTransitions = domain.AllowedTransitions(b.Status)
	return b, nil
}

func (s *Store) GetBug(ctx context.Context, id int64) (Bug, error) {
	return scanBug(s.pool.QueryRow(ctx, bugSelect+` WHERE b.id = $1`, id))
}

type BugFilter struct {
	ProjectID  *int64
	Status     string // a status, or "active" for open + in progress + reopened
	Severity   string
	Priority   string
	AssigneeID *int64 // 0 means "unassigned"
	ReporterID *int64
	Query      string // matches title or key (e.g. "WEB-3")
	Sort       string // "updated" (default), "created", "severity"
	Page       int
	PageSize   int
}

func (s *Store) ListBugs(ctx context.Context, f BugFilter) ([]Bug, int, error) {
	var where []string
	var args []any
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}

	if f.ProjectID != nil {
		where = append(where, "b.project_id = "+arg(*f.ProjectID))
	}
	switch f.Status {
	case "":
	case "active":
		where = append(where, "b.status IN ('open', 'in_progress', 'reopened')")
	default:
		where = append(where, "b.status = "+arg(f.Status))
	}
	if f.Severity != "" {
		where = append(where, "b.severity = "+arg(f.Severity))
	}
	if f.Priority != "" {
		where = append(where, "b.priority = "+arg(f.Priority))
	}
	if f.AssigneeID != nil {
		if *f.AssigneeID == 0 {
			where = append(where, "b.assignee_id IS NULL")
		} else {
			where = append(where, "b.assignee_id = "+arg(*f.AssigneeID))
		}
	}
	if f.ReporterID != nil {
		where = append(where, "b.reporter_id = "+arg(*f.ReporterID))
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		// Escape LIKE wildcards so a search for "50%" means the literal text.
		esc := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q)
		p := arg("%" + esc + "%")
		where = append(where, "(b.title ILIKE "+p+" OR (p.key || '-' || b.number) ILIKE "+p+")")
	}

	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM bugs b JOIN projects p ON p.id = b.project_id`+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	order := " ORDER BY b.updated_at DESC, b.id DESC"
	switch f.Sort {
	case "created":
		order = " ORDER BY b.created_at DESC, b.id DESC"
	case "severity":
		order = ` ORDER BY CASE b.severity WHEN 'critical' THEN 4 WHEN 'high' THEN 3 WHEN 'medium' THEN 2 ELSE 1 END DESC,
		          b.updated_at DESC, b.id DESC`
	}
	limit := arg(f.PageSize)
	offset := arg((f.Page - 1) * f.PageSize)

	rows, err := s.pool.Query(ctx, bugSelect+whereSQL+order+" LIMIT "+limit+" OFFSET "+offset, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	bugs := []Bug{}
	for rows.Next() {
		b, err := scanBug(rows)
		if err != nil {
			return nil, 0, err
		}
		bugs = append(bugs, b)
	}
	return bugs, total, rows.Err()
}

func (s *Store) CreateBug(ctx context.Context, in domain.BugInput, reporterID int64) (Bug, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Bug{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit

	// Taking the next number with UPDATE ... RETURNING locks the project row,
	// so two bugs created at the same moment never get the same key.
	var number int
	err = tx.QueryRow(ctx, `UPDATE projects SET bug_seq = bug_seq + 1 WHERE id = $1 RETURNING bug_seq`, in.ProjectID).Scan(&number)
	if err == pgx.ErrNoRows {
		return Bug{}, domain.FieldErrors{"project_id": "Project not found"}
	}
	if err != nil {
		return Bug{}, err
	}
	if in.AssigneeID != nil {
		if _, err := userName(ctx, tx, *in.AssigneeID); err != nil {
			return Bug{}, err
		}
	}

	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO bugs (project_id, number, title, description, steps_to_reproduce, expected_result,
		                  actual_result, environment, severity, priority, reporter_id, assignee_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id`,
		in.ProjectID, number, in.Title, in.Description, in.StepsToReproduce, in.ExpectedResult,
		in.ActualResult, in.Environment, in.Severity, in.Priority, reporterID, in.AssigneeID).Scan(&id)
	if err != nil {
		return Bug{}, err
	}
	if err := addActivity(ctx, tx, id, reporterID, "created", nil, ptr(domain.StatusOpen)); err != nil {
		return Bug{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Bug{}, err
	}
	return s.GetBug(ctx, id)
}

// UpdateBug applies a partial update and writes one activity row per
// meaningful change (status, assignee, severity, priority, details).
func (s *Store) UpdateBug(ctx context.Context, id, actorID int64, p domain.BugPatch) (Bug, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Bug{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var cur struct {
		status, severity, priority                               string
		title, description, steps, expected, actual, environment string
		assigneeID                                               *int64
	}
	err = tx.QueryRow(ctx, `
		SELECT status, severity, priority, title, description, steps_to_reproduce,
		       expected_result, actual_result, environment, assignee_id
		FROM bugs WHERE id = $1 FOR UPDATE`, id).
		Scan(&cur.status, &cur.severity, &cur.priority, &cur.title, &cur.description, &cur.steps,
			&cur.expected, &cur.actual, &cur.environment, &cur.assigneeID)
	if err != nil {
		return Bug{}, mapNoRows(err)
	}

	var sets []string
	var args []any
	set := func(col string, v any) {
		args = append(args, v)
		sets = append(sets, fmt.Sprintf("%s = $%d", col, len(args)))
	}
	type change struct {
		action   string
		from, to *string
	}
	var changes []change

	detailsChanged := false
	text := func(col string, newVal *string, oldVal string) {
		if newVal != nil && *newVal != oldVal {
			set(col, *newVal)
			detailsChanged = true
		}
	}
	text("title", p.Title, cur.title)
	text("description", p.Description, cur.description)
	text("steps_to_reproduce", p.StepsToReproduce, cur.steps)
	text("expected_result", p.ExpectedResult, cur.expected)
	text("actual_result", p.ActualResult, cur.actual)
	text("environment", p.Environment, cur.environment)
	if detailsChanged {
		changes = append(changes, change{action: "updated"})
	}

	if p.Status != nil && *p.Status != cur.status {
		if !domain.CanTransition(cur.status, *p.Status) {
			return Bug{}, domain.FieldErrors{"status": fmt.Sprintf(
				"Cannot move a bug from %s to %s", label(cur.status), label(*p.Status))}
		}
		set("status", *p.Status)
		switch *p.Status {
		case domain.StatusResolved:
			set("resolved_at", time.Now())
		case domain.StatusReopened, domain.StatusOpen, domain.StatusInProgress:
			set("resolved_at", nil)
		}
		changes = append(changes, change{"status_changed", ptr(cur.status), ptr(*p.Status)})
	}
	if p.Severity != nil && *p.Severity != cur.severity {
		set("severity", *p.Severity)
		changes = append(changes, change{"severity_changed", ptr(cur.severity), ptr(*p.Severity)})
	}
	if p.Priority != nil && *p.Priority != cur.priority {
		set("priority", *p.Priority)
		changes = append(changes, change{"priority_changed", ptr(cur.priority), ptr(*p.Priority)})
	}
	if p.AssigneeID.Set && !sameID(cur.assigneeID, p.AssigneeID.Value) {
		var fromName, toName *string
		if cur.assigneeID != nil {
			if n, err := userName(ctx, tx, *cur.assigneeID); err == nil {
				fromName = &n
			}
		}
		if p.AssigneeID.Value != nil {
			n, err := userName(ctx, tx, *p.AssigneeID.Value)
			if err != nil {
				return Bug{}, err
			}
			toName = &n
		}
		set("assignee_id", p.AssigneeID.Value)
		changes = append(changes, change{"assigned", fromName, toName})
	}

	if len(sets) == 0 {
		return s.GetBug(ctx, id)
	}
	set("updated_at", time.Now())
	args = append(args, id)
	if _, err := tx.Exec(ctx, fmt.Sprintf("UPDATE bugs SET %s WHERE id = $%d", strings.Join(sets, ", "), len(args)), args...); err != nil {
		return Bug{}, err
	}
	for _, c := range changes {
		if err := addActivity(ctx, tx, id, actorID, c.action, c.from, c.to); err != nil {
			return Bug{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return Bug{}, err
	}
	return s.GetBug(ctx, id)
}

func (s *Store) DeleteBug(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM bugs WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func userName(ctx context.Context, tx pgx.Tx, id int64) (string, error) {
	var name string
	err := tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, id).Scan(&name)
	if err == pgx.ErrNoRows {
		return "", domain.FieldErrors{"assignee_id": "Unknown user"}
	}
	return name, err
}

func addActivity(ctx context.Context, tx pgx.Tx, bugID, actorID int64, action string, from, to *string) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO activities (bug_id, actor_id, action, from_value, to_value) VALUES ($1, $2, $3, $4, $5)`,
		bugID, actorID, action, from, to)
	return err
}

func sameID(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func ptr[T any](v T) *T { return &v }

func label(status string) string { return strings.ReplaceAll(status, "_", " ") }
