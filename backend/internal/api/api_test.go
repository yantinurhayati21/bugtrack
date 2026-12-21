package api_test

// Integration tests: they run the real router against a real PostgreSQL
// database. Set TEST_DATABASE_URL to a throwaway database whose name contains
// "test" (the schema is wiped first). Without it the tests are skipped.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yantinurhayati21/bugtrack/backend/internal/api"
	"github.com/yantinurhayati21/bugtrack/backend/internal/auth"
	"github.com/yantinurhayati21/bugtrack/backend/internal/db"
	"github.com/yantinurhayati21/bugtrack/backend/internal/store"
)

type client struct {
	t     *testing.T
	srv   *httptest.Server
	token string
}

func (c *client) do(method, path string, body any) (int, map[string]any) {
	c.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.srv.URL+path, r)
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := map[string]any{}
	if len(raw) > 0 && raw[0] == '{' {
		_ = json.Unmarshal(raw, &out)
	} else if len(raw) > 0 {
		var arr []any
		_ = json.Unmarshal(raw, &arr)
		out["items"] = arr
	}
	return res.StatusCode, out
}

func setup(t *testing.T) *client {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration tests")
	}
	if !strings.Contains(url, "test") {
		t.Fatal("refusing to wipe a database whose URL does not contain \"test\"")
	}
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	pool, err := db.Connect(ctx, url, log)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	resetSchema(t, pool)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	h := api.NewRouter(api.Deps{
		Store:       store.New(pool),
		Tokens:      auth.NewTokenManager("test-secret", time.Hour),
		Logger:      log,
		CORSOrigins: []string{"http://localhost:5173"},
	})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return &client{t: t, srv: srv}
}

func resetSchema(t *testing.T, pool *pgxpool.Pool) {
	if _, err := pool.Exec(context.Background(), `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatal(err)
	}
}

func (c *client) register(name, email string) float64 {
	c.t.Helper()
	code, body := c.do("POST", "/api/auth/register", map[string]string{"name": name, "email": email, "password": "password123"})
	if code != http.StatusCreated {
		c.t.Fatalf("register: %d %v", code, body)
	}
	c.token = body["token"].(string)
	return body["user"].(map[string]any)["id"].(float64)
}

func TestAuthFlow(t *testing.T) {
	c := setup(t)

	code, _ := c.do("GET", "/api/bugs", nil)
	if code != http.StatusUnauthorized {
		t.Fatalf("no token: want 401, got %d", code)
	}

	c.register("Rina Tester", "rina@example.com")

	code, body := c.do("POST", "/api/auth/register", map[string]string{"name": "Rina 2", "email": "RINA@example.com", "password": "password123"})
	if code != http.StatusUnprocessableEntity || !strings.Contains(fmt.Sprint(body), "already exists") {
		t.Fatalf("duplicate email (case-insensitive): want 422, got %d %v", code, body)
	}

	code, body = c.do("POST", "/api/auth/register", map[string]string{"name": "X", "email": "nope", "password": "short"})
	fields, _ := body["error"].(map[string]any)["fields"].(map[string]any)
	if code != http.StatusUnprocessableEntity || len(fields) != 3 {
		t.Fatalf("invalid register: want 422 with 3 field errors, got %d %v", code, body)
	}

	code, _ = c.do("POST", "/api/auth/login", map[string]string{"email": "rina@example.com", "password": "wrong-password"})
	if code != http.StatusUnauthorized {
		t.Fatalf("wrong password: want 401, got %d", code)
	}
	code, body = c.do("POST", "/api/auth/login", map[string]string{"email": "rina@example.com", "password": "password123"})
	if code != http.StatusOK || body["token"] == "" {
		t.Fatalf("login: want 200, got %d %v", code, body)
	}

	c.token = body["token"].(string)
	code, body = c.do("GET", "/api/auth/me", nil)
	if code != http.StatusOK || body["email"] != "rina@example.com" {
		t.Fatalf("me: got %d %v", code, body)
	}
	if _, leaked := body["password_hash"]; leaked {
		t.Fatal("password hash must never be returned")
	}
}

func TestBugLifecycle(t *testing.T) {
	c := setup(t)
	devID := c.register("Budi Dev", "budi@example.com")
	c.register("Sari QA", "sari@example.com")

	code, body := c.do("POST", "/api/projects", map[string]string{"key": "web", "name": "Web Store"})
	if code != http.StatusCreated || body["key"] != "WEB" {
		t.Fatalf("create project: %d %v", code, body)
	}
	projectID := body["id"].(float64)

	code, _ = c.do("POST", "/api/projects", map[string]string{"key": "WEB", "name": "Duplicate"})
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("duplicate project key: want 422, got %d", code)
	}

	// Validation errors are returned per field.
	code, body = c.do("POST", "/api/bugs", map[string]any{"project_id": projectID, "title": "Bug", "severity": "urgent"})
	fields, _ := body["error"].(map[string]any)["fields"].(map[string]any)
	if code != http.StatusUnprocessableEntity || fields["title"] == nil || fields["severity"] == nil {
		t.Fatalf("invalid bug: want 422 with title+severity errors, got %d %v", code, body)
	}

	code, body = c.do("POST", "/api/bugs", map[string]any{
		"project_id": projectID, "title": "Checkout button does nothing", "severity": "critical",
		"steps_to_reproduce": "1. Add item\n2. Click checkout", "assignee_id": devID,
	})
	if code != http.StatusCreated {
		t.Fatalf("create bug: %d %v", code, body)
	}
	if body["key"] != "WEB-1" || body["status"] != "open" || body["priority"] != "medium" {
		t.Fatalf("unexpected new bug: %v", body)
	}
	bugPath := fmt.Sprintf("/api/bugs/%v", body["id"])

	code, body = c.do("POST", "/api/bugs", map[string]any{"project_id": projectID, "title": "Second bug in project", "severity": "low"})
	if code != http.StatusCreated || body["key"] != "WEB-2" {
		t.Fatalf("second bug should be WEB-2: %d %v", code, body)
	}

	// The workflow forbids skipping straight from open to resolved.
	code, body = c.do("PATCH", bugPath, map[string]any{"status": "resolved"})
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("open -> resolved: want 422, got %d %v", code, body)
	}

	for _, s := range []string{"in_progress", "resolved"} {
		code, body = c.do("PATCH", bugPath, map[string]any{"status": s})
		if code != http.StatusOK || body["status"] != s {
			t.Fatalf("move to %s: %d %v", s, code, body)
		}
	}
	if body["resolved_at"] == nil {
		t.Fatal("resolved bug should have resolved_at")
	}

	code, body = c.do("PATCH", bugPath, map[string]any{"assignee_id": nil, "severity": "high"})
	if code != http.StatusOK || body["assignee"] != nil || body["severity"] != "high" {
		t.Fatalf("unassign + severity: %d %v", code, body)
	}

	code, _ = c.do("POST", bugPath+"/comments", map[string]string{"body": "   "})
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("blank comment: want 422, got %d", code)
	}
	code, _ = c.do("POST", bugPath+"/comments", map[string]string{"body": "Retested on staging, fixed."})
	if code != http.StatusCreated {
		t.Fatalf("comment: %d", code)
	}

	_, body = c.do("GET", bugPath+"/activity", nil)
	var actions []string
	for _, a := range body["items"].([]any) {
		actions = append(actions, a.(map[string]any)["action"].(string))
	}
	want := "created,status_changed,status_changed,severity_changed,assigned,commented"
	if strings.Join(actions, ",") != want {
		t.Fatalf("activity = %v, want %s", actions, want)
	}

	// Filters
	_, body = c.do("GET", "/api/bugs?severity=high", nil)
	if body["total"].(float64) != 1 {
		t.Fatalf("severity filter: %v", body)
	}
	_, body = c.do("GET", "/api/bugs?q=web-2", nil)
	if body["total"].(float64) != 1 {
		t.Fatalf("search by key: %v", body)
	}
	_, body = c.do("GET", "/api/bugs?status=active", nil)
	if body["total"].(float64) != 1 {
		t.Fatalf("active filter: %v", body)
	}
	code, _ = c.do("GET", "/api/bugs?status=done", nil)
	if code != http.StatusBadRequest {
		t.Fatalf("invalid status filter: want 400, got %d", code)
	}

	_, body = c.do("GET", "/api/stats", nil)
	if body["total"].(float64) != 2 || body["resolved_last_7d"].(float64) != 1 {
		t.Fatalf("stats: %v", body)
	}

	// Only the reporter or an admin may delete. Sari reported it, so Budi cannot.
	sariToken := c.token
	code, body = c.do("POST", "/api/auth/login", map[string]string{"email": "budi@example.com", "password": "password123"})
	if code != http.StatusOK {
		t.Fatal("login budi")
	}
	c.token = body["token"].(string)
	code, _ = c.do("DELETE", bugPath, nil)
	if code != http.StatusForbidden {
		t.Fatalf("delete by non-reporter: want 403, got %d", code)
	}
	c.token = sariToken
	code, _ = c.do("DELETE", bugPath, nil)
	if code != http.StatusNoContent {
		t.Fatalf("delete by reporter: want 204, got %d", code)
	}
	code, _ = c.do("GET", bugPath, nil)
	if code != http.StatusNotFound {
		t.Fatalf("deleted bug: want 404, got %d", code)
	}
}

func TestCORSPreflight(t *testing.T) {
	c := setup(t)
	req, _ := http.NewRequest("OPTIONS", c.srv.URL+"/api/bugs", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent || res.Header.Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Fatalf("preflight: %d %v", res.StatusCode, res.Header)
	}
	req.Header.Set("Origin", "https://evil.example")
	res, _ = http.DefaultClient.Do(req)
	res.Body.Close()
	if res.Header.Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("unknown origin must not be allowed")
	}
}
