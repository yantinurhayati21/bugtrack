package store

import (
	"context"
	"time"
)

type Project struct {
	ID          int64     `json:"id"`
	Key         string    `json:"key"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	ActiveBugs  int       `json:"active_bugs"`
	TotalBugs   int       `json:"total_bugs"`
}

const projectSelect = `
SELECT p.id, p.key, p.name, p.description, p.created_at,
       count(b.id) FILTER (WHERE b.status IN ('open', 'in_progress', 'reopened')),
       count(b.id)
FROM projects p
LEFT JOIN bugs b ON b.project_id = p.id`

func scanProject(row interface{ Scan(...any) error }) (Project, error) {
	var p Project
	err := row.Scan(&p.ID, &p.Key, &p.Name, &p.Description, &p.CreatedAt, &p.ActiveBugs, &p.TotalBugs)
	return p, mapNoRows(err)
}

func (s *Store) CreateProject(ctx context.Context, key, name, description string, createdBy int64) (Project, error) {
	var id int64
	err := s.pool.QueryRow(ctx,
		`INSERT INTO projects (key, name, description, created_by) VALUES ($1, $2, $3, $4) RETURNING id`,
		key, name, description, createdBy).Scan(&id)
	if isUniqueViolation(err) {
		return Project{}, ErrConflict
	}
	if err != nil {
		return Project{}, err
	}
	return s.ProjectByID(ctx, id)
}

func (s *Store) ProjectByID(ctx context.Context, id int64) (Project, error) {
	return scanProject(s.pool.QueryRow(ctx, projectSelect+` WHERE p.id = $1 GROUP BY p.id`, id))
}

func (s *Store) ListProjects(ctx context.Context) ([]Project, error) {
	rows, err := s.pool.Query(ctx, projectSelect+` GROUP BY p.id ORDER BY p.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Project{}
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
