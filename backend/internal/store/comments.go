package store

import (
	"context"
	"time"
)

type Comment struct {
	ID        int64     `json:"id"`
	BugID     int64     `json:"bug_id"`
	Author    UserRef   `json:"author"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type Activity struct {
	ID        int64     `json:"id"`
	BugID     int64     `json:"bug_id"`
	BugKey    string    `json:"bug_key,omitempty"`
	BugTitle  string    `json:"bug_title,omitempty"`
	Actor     UserRef   `json:"actor"`
	Action    string    `json:"action"`
	FromValue *string   `json:"from_value"`
	ToValue   *string   `json:"to_value"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Store) bugExists(ctx context.Context, id int64) error {
	var ok bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM bugs WHERE id = $1)`, id).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ListComments(ctx context.Context, bugID int64) ([]Comment, error) {
	if err := s.bugExists(ctx, bugID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT c.id, c.bug_id, u.id, u.name, c.body, c.created_at
		FROM comments c JOIN users u ON u.id = c.author_id
		WHERE c.bug_id = $1 ORDER BY c.created_at, c.id`, bugID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Comment{}
	for rows.Next() {
		var c Comment
		if err := rows.Scan(&c.ID, &c.BugID, &c.Author.ID, &c.Author.Name, &c.Body, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) CreateComment(ctx context.Context, bugID, authorID int64, body string) (Comment, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Comment{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	tag, err := tx.Exec(ctx, `UPDATE bugs SET updated_at = now() WHERE id = $1`, bugID)
	if err != nil {
		return Comment{}, err
	}
	if tag.RowsAffected() == 0 {
		return Comment{}, ErrNotFound
	}
	var c Comment
	err = tx.QueryRow(ctx, `
		WITH ins AS (
			INSERT INTO comments (bug_id, author_id, body) VALUES ($1, $2, $3)
			RETURNING id, bug_id, author_id, body, created_at
		)
		SELECT ins.id, ins.bug_id, u.id, u.name, ins.body, ins.created_at
		FROM ins JOIN users u ON u.id = ins.author_id`, bugID, authorID, body).
		Scan(&c.ID, &c.BugID, &c.Author.ID, &c.Author.Name, &c.Body, &c.CreatedAt)
	if err != nil {
		return Comment{}, err
	}
	if err := addActivity(ctx, tx, bugID, authorID, "commented", nil, nil); err != nil {
		return Comment{}, err
	}
	return c, tx.Commit(ctx)
}

const activitySelect = `
SELECT a.id, a.bug_id, p.key || '-' || b.number, b.title, u.id, u.name,
       a.action, a.from_value, a.to_value, a.created_at
FROM activities a
JOIN bugs b ON b.id = a.bug_id
JOIN projects p ON p.id = b.project_id
JOIN users u ON u.id = a.actor_id`

func scanActivities(rows interface {
	Next() bool
	Scan(...any) error
	Err() error
	Close()
}) ([]Activity, error) {
	defer rows.Close()
	out := []Activity{}
	for rows.Next() {
		var a Activity
		if err := rows.Scan(&a.ID, &a.BugID, &a.BugKey, &a.BugTitle, &a.Actor.ID, &a.Actor.Name,
			&a.Action, &a.FromValue, &a.ToValue, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) ListActivity(ctx context.Context, bugID int64) ([]Activity, error) {
	if err := s.bugExists(ctx, bugID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, activitySelect+` WHERE a.bug_id = $1 ORDER BY a.created_at, a.id`, bugID)
	if err != nil {
		return nil, err
	}
	return scanActivities(rows)
}
