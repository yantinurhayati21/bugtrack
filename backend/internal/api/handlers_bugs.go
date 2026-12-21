package api

import (
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/yantinurhayati21/bugtrack/backend/internal/domain"
	"github.com/yantinurhayati21/bugtrack/backend/internal/store"
)

// ---------- projects ----------

var projectKeyRe = regexp.MustCompile(`^[A-Z][A-Z0-9]{1,9}$`)

func (s *Server) listProjects(w http.ResponseWriter, r *http.Request) {
	ps, err := s.store.ListProjects(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, ps)
}

func (s *Server) getProject(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err == nil {
		var p store.Project
		if p, err = s.store.ProjectByID(r.Context(), id); err == nil {
			writeJSON(w, http.StatusOK, p)
			return
		}
	}
	s.fail(w, r, err)
}

func (s *Server) createProject(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Key         string `json:"key"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := decode(w, r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Key = strings.ToUpper(strings.TrimSpace(in.Key))
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)

	errs := domain.FieldErrors{}
	if !projectKeyRe.MatchString(in.Key) {
		errs["key"] = "2 to 10 letters or digits, starting with a letter (e.g. WEB)"
	}
	if n := utf8.RuneCountInString(in.Name); n < 2 || n > 80 {
		errs["name"] = "Name must be 2 to 80 characters"
	}
	if utf8.RuneCountInString(in.Description) > 500 {
		errs["description"] = "Must be at most 500 characters"
	}
	if len(errs) > 0 {
		s.fail(w, r, errs)
		return
	}

	p, err := s.store.CreateProject(r.Context(), in.Key, in.Name, in.Description, claimsFrom(r).UserID)
	if errors.Is(err, store.ErrConflict) {
		s.fail(w, r, domain.FieldErrors{"key": "This key is already used by another project"})
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

// ---------- bugs ----------

type bugPage struct {
	Items    []store.Bug `json:"items"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

// parseBugFilter reads the query string, e.g.
// /api/bugs?project_id=1&status=active&severity=high&assignee=me&q=login&sort=severity&page=2
func parseBugFilter(r *http.Request, me int64) (store.BugFilter, error) {
	q := r.URL.Query()
	f := store.BugFilter{
		Status:   q.Get("status"),
		Severity: q.Get("severity"),
		Priority: q.Get("priority"),
		Query:    q.Get("q"),
		Sort:     q.Get("sort"),
		Page:     1,
		PageSize: 20,
	}

	parseID := func(name, v string, special map[string]int64) (*int64, error) {
		if v == "" {
			return nil, nil
		}
		if id, ok := special[v]; ok {
			return &id, nil
		}
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil || id <= 0 {
			return nil, errBadRequest("Invalid " + name)
		}
		return &id, nil
	}
	var err error
	if f.ProjectID, err = parseID("project_id", q.Get("project_id"), nil); err != nil {
		return f, err
	}
	if f.AssigneeID, err = parseID("assignee", q.Get("assignee"), map[string]int64{"me": me, "none": 0}); err != nil {
		return f, err
	}
	if f.ReporterID, err = parseID("reporter", q.Get("reporter"), map[string]int64{"me": me}); err != nil {
		return f, err
	}

	if f.Status != "" && f.Status != "active" && !slices.Contains(domain.Statuses, f.Status) {
		return f, errBadRequest("Invalid status")
	}
	if f.Severity != "" && !slices.Contains(domain.Severities, f.Severity) {
		return f, errBadRequest("Invalid severity")
	}
	if f.Priority != "" && !slices.Contains(domain.Priorities, f.Priority) {
		return f, errBadRequest("Invalid priority")
	}
	if f.Sort != "" && !slices.Contains([]string{"updated", "created", "severity"}, f.Sort) {
		return f, errBadRequest("Invalid sort")
	}
	if v := q.Get("page"); v != "" {
		if f.Page, err = strconv.Atoi(v); err != nil || f.Page < 1 {
			return f, errBadRequest("Invalid page")
		}
	}
	if v := q.Get("page_size"); v != "" {
		if f.PageSize, err = strconv.Atoi(v); err != nil || f.PageSize < 1 || f.PageSize > 100 {
			return f, errBadRequest("page_size must be between 1 and 100")
		}
	}
	return f, nil
}

func (s *Server) listBugs(w http.ResponseWriter, r *http.Request) {
	f, err := parseBugFilter(r, claimsFrom(r).UserID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	bugs, total, err := s.store.ListBugs(r.Context(), f)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, bugPage{Items: bugs, Total: total, Page: f.Page, PageSize: f.PageSize})
}

func (s *Server) getBug(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err == nil {
		var b store.Bug
		if b, err = s.store.GetBug(r.Context(), id); err == nil {
			writeJSON(w, http.StatusOK, b)
			return
		}
	}
	s.fail(w, r, err)
}

func (s *Server) createBug(w http.ResponseWriter, r *http.Request) {
	var in domain.BugInput
	if err := decode(w, r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		s.fail(w, r, err)
		return
	}
	b, err := s.store.CreateBug(r.Context(), in, claimsFrom(r).UserID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func (s *Server) updateBug(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var p domain.BugPatch
	if err := decode(w, r, &p); err != nil {
		s.fail(w, r, err)
		return
	}
	p.Normalize()
	if err := p.Validate(); err != nil {
		s.fail(w, r, err)
		return
	}
	b, err := s.store.UpdateBug(r.Context(), id, claimsFrom(r).UserID, p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

// deleteBug is allowed for the bug's reporter and for admins.
func (s *Server) deleteBug(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	b, err := s.store.GetBug(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	c := claimsFrom(r)
	if b.Reporter.ID != c.UserID && !c.IsAdmin() {
		s.fail(w, r, errForbidden("Only the reporter or an admin can delete this bug"))
		return
	}
	if err := s.store.DeleteBug(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------- comments, activity, stats ----------

func (s *Server) listComments(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err == nil {
		var cs []store.Comment
		if cs, err = s.store.ListComments(r.Context(), id); err == nil {
			writeJSON(w, http.StatusOK, cs)
			return
		}
	}
	s.fail(w, r, err)
}

func (s *Server) createComment(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	if err := decode(w, r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Body = strings.TrimSpace(in.Body)
	if in.Body == "" || utf8.RuneCountInString(in.Body) > 5000 {
		s.fail(w, r, domain.FieldErrors{"body": "Comment must be 1 to 5000 characters"})
		return
	}
	c, err := s.store.CreateComment(r.Context(), id, claimsFrom(r).UserID, in.Body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (s *Server) listActivity(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err == nil {
		var as []store.Activity
		if as, err = s.store.ListActivity(r.Context(), id); err == nil {
			writeJSON(w, http.StatusOK, as)
			return
		}
	}
	s.fail(w, r, err)
}

func (s *Server) stats(w http.ResponseWriter, r *http.Request) {
	var projectID *int64
	if v := r.URL.Query().Get("project_id"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil || id <= 0 {
			s.fail(w, r, errBadRequest("Invalid project_id"))
			return
		}
		projectID = &id
	}
	st, err := s.store.Stats(r.Context(), claimsFrom(r).UserID, projectID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}
