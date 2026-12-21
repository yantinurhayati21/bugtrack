// Package domain holds BugTrack's business rules: the allowed values for a bug,
// the status workflow, and input validation. It has no database or HTTP code,
// so it is easy to unit test.
package domain

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	StatusOpen       = "open"
	StatusInProgress = "in_progress"
	StatusResolved   = "resolved"
	StatusClosed     = "closed"
	StatusReopened   = "reopened"
)

var (
	Statuses       = []string{StatusOpen, StatusInProgress, StatusResolved, StatusClosed, StatusReopened}
	ActiveStatuses = []string{StatusOpen, StatusInProgress, StatusReopened}
	Severities     = []string{"low", "medium", "high", "critical"}
	Priorities     = []string{"low", "medium", "high"}
)

// transitions is the bug workflow. A bug can only move along these edges,
// e.g. it must be resolved before it can be closed as fixed, and a closed
// bug can only come back by being reopened.
var transitions = map[string][]string{
	StatusOpen:       {StatusInProgress, StatusClosed},
	StatusInProgress: {StatusResolved, StatusOpen},
	StatusResolved:   {StatusClosed, StatusReopened},
	StatusReopened:   {StatusInProgress, StatusClosed},
	StatusClosed:     {StatusReopened},
}

func CanTransition(from, to string) bool {
	return slices.Contains(transitions[from], to)
}

func AllowedTransitions(from string) []string {
	out := slices.Clone(transitions[from])
	if out == nil {
		out = []string{}
	}
	return out
}

func IsActive(status string) bool { return slices.Contains(ActiveStatuses, status) }

// FieldErrors maps a field name to a readable message. It is returned as an
// error and rendered by the API as HTTP 422 so the frontend can show each
// message next to its input.
type FieldErrors map[string]string

func (f FieldErrors) Error() string {
	keys := make([]string, 0, len(f))
	for k := range f {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+": "+f[k])
	}
	return "validation failed: " + strings.Join(parts, "; ")
}

func (f FieldErrors) OrNil() error {
	if len(f) == 0 {
		return nil
	}
	return f
}

type BugInput struct {
	ProjectID        int64  `json:"project_id"`
	Title            string `json:"title"`
	Description      string `json:"description"`
	StepsToReproduce string `json:"steps_to_reproduce"`
	ExpectedResult   string `json:"expected_result"`
	ActualResult     string `json:"actual_result"`
	Environment      string `json:"environment"`
	Severity         string `json:"severity"`
	Priority         string `json:"priority"`
	AssigneeID       *int64 `json:"assignee_id"`
}

// Normalize trims whitespace and fills defaults before validation.
func (in *BugInput) Normalize() {
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	in.StepsToReproduce = strings.TrimSpace(in.StepsToReproduce)
	in.ExpectedResult = strings.TrimSpace(in.ExpectedResult)
	in.ActualResult = strings.TrimSpace(in.ActualResult)
	in.Environment = strings.TrimSpace(in.Environment)
	in.Severity = strings.ToLower(strings.TrimSpace(in.Severity))
	in.Priority = strings.ToLower(strings.TrimSpace(in.Priority))
	if in.Priority == "" {
		in.Priority = "medium"
	}
}

func (in BugInput) Validate() error {
	errs := FieldErrors{}
	if in.ProjectID <= 0 {
		errs["project_id"] = "Choose a project"
	}
	checkTitle(errs, in.Title)
	checkLen(errs, "description", in.Description, 5000)
	checkLen(errs, "steps_to_reproduce", in.StepsToReproduce, 5000)
	checkLen(errs, "expected_result", in.ExpectedResult, 2000)
	checkLen(errs, "actual_result", in.ActualResult, 2000)
	checkLen(errs, "environment", in.Environment, 200)
	checkEnum(errs, "severity", in.Severity, Severities)
	checkEnum(errs, "priority", in.Priority, Priorities)
	if in.AssigneeID != nil && *in.AssigneeID <= 0 {
		errs["assignee_id"] = "Unknown user"
	}
	return errs.OrNil()
}

// OptionalID tells "field missing" apart from "field set to null" in a PATCH body:
// {"assignee_id": null} unassigns, while leaving the field out changes nothing.
type OptionalID struct {
	Set   bool
	Value *int64
}

func (o *OptionalID) UnmarshalJSON(b []byte) error {
	o.Set = true
	if string(b) == "null" {
		o.Value = nil
		return nil
	}
	var v int64
	if err := json.Unmarshal(b, &v); err != nil {
		return fmt.Errorf("assignee_id must be a number or null")
	}
	o.Value = &v
	return nil
}

// BugPatch is a partial update: nil fields are left unchanged.
type BugPatch struct {
	Title            *string    `json:"title"`
	Description      *string    `json:"description"`
	StepsToReproduce *string    `json:"steps_to_reproduce"`
	ExpectedResult   *string    `json:"expected_result"`
	ActualResult     *string    `json:"actual_result"`
	Environment      *string    `json:"environment"`
	Severity         *string    `json:"severity"`
	Priority         *string    `json:"priority"`
	Status           *string    `json:"status"`
	AssigneeID       OptionalID `json:"assignee_id"`
}

func (p *BugPatch) Normalize() {
	for _, s := range []*string{p.Title, p.Description, p.StepsToReproduce, p.ExpectedResult, p.ActualResult, p.Environment} {
		if s != nil {
			*s = strings.TrimSpace(*s)
		}
	}
	for _, s := range []*string{p.Severity, p.Priority, p.Status} {
		if s != nil {
			*s = strings.ToLower(strings.TrimSpace(*s))
		}
	}
}

func (p BugPatch) Validate() error {
	errs := FieldErrors{}
	if p.Title != nil {
		checkTitle(errs, *p.Title)
	}
	optLen := func(field string, v *string, max int) {
		if v != nil {
			checkLen(errs, field, *v, max)
		}
	}
	optLen("description", p.Description, 5000)
	optLen("steps_to_reproduce", p.StepsToReproduce, 5000)
	optLen("expected_result", p.ExpectedResult, 2000)
	optLen("actual_result", p.ActualResult, 2000)
	optLen("environment", p.Environment, 200)
	if p.Severity != nil {
		checkEnum(errs, "severity", *p.Severity, Severities)
	}
	if p.Priority != nil {
		checkEnum(errs, "priority", *p.Priority, Priorities)
	}
	if p.Status != nil {
		checkEnum(errs, "status", *p.Status, Statuses)
	}
	if p.AssigneeID.Set && p.AssigneeID.Value != nil && *p.AssigneeID.Value <= 0 {
		errs["assignee_id"] = "Unknown user"
	}
	return errs.OrNil()
}

func checkTitle(errs FieldErrors, title string) {
	n := utf8.RuneCountInString(title)
	switch {
	case n == 0:
		errs["title"] = "Title is required"
	case n < 5:
		errs["title"] = "Title must be at least 5 characters"
	case n > 150:
		errs["title"] = "Title must be at most 150 characters"
	}
}

func checkLen(errs FieldErrors, field, v string, max int) {
	if utf8.RuneCountInString(v) > max {
		errs[field] = fmt.Sprintf("Must be at most %d characters", max)
	}
}

func checkEnum(errs FieldErrors, field, v string, allowed []string) {
	if v == "" {
		errs[field] = "Required"
		return
	}
	if !slices.Contains(allowed, v) {
		errs[field] = "Must be one of: " + strings.Join(allowed, ", ")
	}
}
