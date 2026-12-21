package domain

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestCanTransition(t *testing.T) {
	cases := []struct {
		from, to string
		want     bool
	}{
		{StatusOpen, StatusInProgress, true},
		{StatusOpen, StatusClosed, true}, // won't fix / duplicate
		{StatusOpen, StatusResolved, false},
		{StatusInProgress, StatusResolved, true},
		{StatusInProgress, StatusOpen, true},
		{StatusResolved, StatusClosed, true},
		{StatusResolved, StatusReopened, true},
		{StatusResolved, StatusInProgress, false},
		{StatusClosed, StatusReopened, true},
		{StatusClosed, StatusOpen, false},
		{StatusReopened, StatusInProgress, true},
		{"unknown", StatusOpen, false},
	}
	for _, c := range cases {
		if got := CanTransition(c.from, c.to); got != c.want {
			t.Errorf("CanTransition(%q, %q) = %v, want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestAllowedTransitionsReturnsCopy(t *testing.T) {
	got := AllowedTransitions(StatusOpen)
	got[0] = "tampered"
	if AllowedTransitions(StatusOpen)[0] == "tampered" {
		t.Fatal("AllowedTransitions must not expose the internal slice")
	}
	if len(AllowedTransitions("unknown")) != 0 {
		t.Fatal("unknown status should have no transitions")
	}
}

func validInput() BugInput {
	return BugInput{ProjectID: 1, Title: "Checkout button does nothing", Severity: "high"}
}

func TestBugInputValidate(t *testing.T) {
	cases := []struct {
		name      string
		mutate    func(*BugInput)
		wantField string // empty means valid
	}{
		{"valid", func(*BugInput) {}, ""},
		{"missing project", func(in *BugInput) { in.ProjectID = 0 }, "project_id"},
		{"empty title", func(in *BugInput) { in.Title = "   " }, "title"},
		{"short title", func(in *BugInput) { in.Title = "Bug" }, "title"},
		{"long title", func(in *BugInput) { in.Title = strings.Repeat("a", 151) }, "title"},
		{"bad severity", func(in *BugInput) { in.Severity = "urgent" }, "severity"},
		{"missing severity", func(in *BugInput) { in.Severity = "" }, "severity"},
		{"bad priority", func(in *BugInput) { in.Priority = "p1" }, "priority"},
		{"long environment", func(in *BugInput) { in.Environment = strings.Repeat("x", 201) }, "environment"},
		{"bad assignee", func(in *BugInput) { id := int64(0); in.AssigneeID = &id }, "assignee_id"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := validInput()
			c.mutate(&in)
			in.Normalize()
			err := in.Validate()
			if c.wantField == "" {
				if err != nil {
					t.Fatalf("expected valid, got %v", err)
				}
				return
			}
			var fe FieldErrors
			if !errors.As(err, &fe) {
				t.Fatalf("expected FieldErrors, got %v", err)
			}
			if _, ok := fe[c.wantField]; !ok {
				t.Fatalf("expected error on %q, got %v", c.wantField, fe)
			}
		})
	}
}

func TestNormalizeDefaultsPriorityAndLowercases(t *testing.T) {
	in := BugInput{ProjectID: 1, Title: "  Login fails  ", Severity: " HIGH "}
	in.Normalize()
	if in.Priority != "medium" || in.Severity != "high" || in.Title != "Login fails" {
		t.Fatalf("unexpected normalize result: %+v", in)
	}
}

func TestBugPatchAssigneeNullVsMissing(t *testing.T) {
	var missing, null, set BugPatch
	if err := json.Unmarshal([]byte(`{"title":"New title here"}`), &missing); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`{"assignee_id":null}`), &null); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`{"assignee_id":7}`), &set); err != nil {
		t.Fatal(err)
	}
	if missing.AssigneeID.Set {
		t.Error("missing field should not be Set")
	}
	if !null.AssigneeID.Set || null.AssigneeID.Value != nil {
		t.Error("null should be Set with nil value")
	}
	if !set.AssigneeID.Set || set.AssigneeID.Value == nil || *set.AssigneeID.Value != 7 {
		t.Error("number should be Set with value 7")
	}
}

func TestBugPatchValidate(t *testing.T) {
	bad := "done"
	p := BugPatch{Status: &bad}
	p.Normalize()
	if err := p.Validate(); err == nil {
		t.Fatal("expected invalid status to fail")
	}
	ok := StatusResolved
	p = BugPatch{Status: &ok}
	if err := p.Validate(); err != nil {
		t.Fatalf("expected valid patch, got %v", err)
	}
}
