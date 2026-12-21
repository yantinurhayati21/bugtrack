package store

import "context"

type Stats struct {
	Total          int            `json:"total"`
	Active         int            `json:"active"`
	CriticalActive int            `json:"critical_active"`
	ResolvedLast7d int            `json:"resolved_last_7d"`
	AssignedToMe   int            `json:"assigned_to_me"`
	ByStatus       map[string]int `json:"by_status"`
	ActiveBySev    map[string]int `json:"active_by_severity"`
	Recent         []Activity     `json:"recent_activity"`
}

// Stats powers the dashboard. projectID nil means all projects.
func (s *Store) Stats(ctx context.Context, userID int64, projectID *int64) (Stats, error) {
	st := Stats{
		ByStatus:    map[string]int{"open": 0, "in_progress": 0, "resolved": 0, "closed": 0, "reopened": 0},
		ActiveBySev: map[string]int{"low": 0, "medium": 0, "high": 0, "critical": 0},
	}
	const active = `status IN ('open', 'in_progress', 'reopened')`

	err := s.pool.QueryRow(ctx, `
		SELECT count(*),
		       count(*) FILTER (WHERE `+active+`),
		       count(*) FILTER (WHERE `+active+` AND severity = 'critical'),
		       count(*) FILTER (WHERE resolved_at > now() - interval '7 days'),
		       count(*) FILTER (WHERE `+active+` AND assignee_id = $1)
		FROM bugs WHERE ($2::bigint IS NULL OR project_id = $2)`, userID, projectID).
		Scan(&st.Total, &st.Active, &st.CriticalActive, &st.ResolvedLast7d, &st.AssignedToMe)
	if err != nil {
		return st, err
	}

	groups := []struct {
		sql string
		dst map[string]int
	}{
		{`SELECT status, count(*) FROM bugs WHERE ($1::bigint IS NULL OR project_id = $1) GROUP BY status`, st.ByStatus},
		{`SELECT severity, count(*) FROM bugs WHERE ($1::bigint IS NULL OR project_id = $1) AND ` + active + ` GROUP BY severity`, st.ActiveBySev},
	}
	for _, g := range groups {
		rows, err := s.pool.Query(ctx, g.sql, projectID)
		if err != nil {
			return st, err
		}
		for rows.Next() {
			var k string
			var n int
			if err := rows.Scan(&k, &n); err != nil {
				rows.Close()
				return st, err
			}
			g.dst[k] = n
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return st, err
		}
	}

	rows, err := s.pool.Query(ctx, activitySelect+`
		WHERE ($1::bigint IS NULL OR b.project_id = $1)
		ORDER BY a.created_at DESC, a.id DESC LIMIT 8`, projectID)
	if err != nil {
		return st, err
	}
	st.Recent, err = scanActivities(rows)
	return st, err
}
