package tickets

import (
	"os"
	"strings"
	"testing"
	"time"
)

// The fixture copies the field names of the Ticket Snapshot in
// frattezi/fractory, src/contracts/, including a field this reader does not
// know.
const fixture = `{
  "version": 1,
  "repoPath": "/home/me/code/agent-manager",
  "updatedAt": "2026-11-29T12:00:00.000Z",
  "futureField": {"x": 1},
  "tickets": [
    {"ref": "o/r#1", "title": "Topic", "url": "https://github.com/o/r/issues/1", "status": "in_progress", "updatedAt": "2026-11-29T11:00:00.000Z", "blockedBy": []},
    {"ref": "o/r#2", "title": "Child", "url": "https://github.com/o/r/issues/2", "status": "ready", "updatedAt": "2026-11-29T11:00:00.000Z", "blockedBy": ["o/r#3"], "parent": "o/r#1", "extra": true},
    {"ref": "o/r#4", "title": "Orphan", "url": "https://github.com/o/r/issues/4", "status": "done", "updatedAt": "2026-11-29T11:00:00.000Z", "blockedBy": [], "parent": "o/r#99"}
  ]
}`

func TestParseReadsTheSchemaFields(t *testing.T) {
	t.Parallel()
	s, err := Parse([]byte(fixture))
	if err != nil {
		t.Fatal(err)
	}
	if s.Name() != "agent-manager" || len(s.Tickets) != 3 {
		t.Fatalf("snapshot = %+v", s)
	}
	child := s.Tickets[1]
	if child.Parent != "o/r#1" || len(child.BlockedBy) != 1 || child.BlockedBy[0] != "o/r#3" {
		t.Fatalf("child = %+v", child)
	}
	if s.Tickets[0].Parent != "" {
		t.Fatalf("a Ticket with no parent has %q", s.Tickets[0].Parent)
	}
	if s.Tickets[2].Parent != "o/r#99" {
		t.Fatalf("a parent outside the snapshot was dropped: %+v", s.Tickets[2])
	}
	if got := s.Counts(); got != [5]int{0, 1, 1, 0, 1} {
		t.Fatalf("Counts = %v", got)
	}
}

func TestParseSkipsWithAReason(t *testing.T) {
	t.Parallel()
	cases := map[string]struct{ doc, reason string }{
		"unknown version":      {`{"version":2,"repoPath":"/a","updatedAt":"2026-11-29T12:00:00Z","tickets":[]}`, "version 2"},
		"missing checkout":     {`{"version":1,"updatedAt":"2026-11-29T12:00:00Z","tickets":[]}`, "repoPath"},
		"missing instant":      {`{"version":1,"repoPath":"/a","tickets":[]}`, "updatedAt"},
		"ticket without ref":   {`{"version":1,"repoPath":"/a","updatedAt":"2026-11-29T12:00:00Z","tickets":[{"status":"done"}]}`, "no ref"},
		"ticket without state": {`{"version":1,"repoPath":"/a","updatedAt":"2026-11-29T12:00:00Z","tickets":[{"ref":"o/r#1"}]}`, "status"},
		"not json":             {`{`, ""},
	}
	for name, tc := range cases {
		_, err := Parse([]byte(tc.doc))
		if err == nil || !strings.Contains(err.Error(), tc.reason) {
			t.Errorf("%s: err = %v, want one naming %q", name, err, tc.reason)
		}
	}
}

func TestStaleAndAge(t *testing.T) {
	t.Parallel()
	s := Snapshot{UpdatedAt: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)}
	if Stale(s, s.UpdatedAt.Add(StaleAfter)) || !Stale(s, s.UpdatedAt.Add(StaleAfter+time.Second)) {
		t.Fatal("staleness does not turn at StaleAfter")
	}
	if got := Age(s, s.UpdatedAt.Add(3*time.Hour)); got != "3h" {
		t.Fatalf("Age = %q", got)
	}
}

func TestReadFailureKeepsTicketsAndMarksTheReadingOld(t *testing.T) {
	t.Parallel()
	s, err := Parse([]byte(`{"version":1,"repoPath":"/a","updatedAt":"2026-11-29T12:00:00Z","readFailure":{"at":"2026-11-29T12:01:00Z","message":"rate limited"},"tickets":[{"ref":"o/r#1","title":"t","url":"u","status":"ready","updatedAt":"2026-11-29T11:00:00Z","blockedBy":[]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Tickets) != 1 || s.ReadFailure == nil || s.ReadFailure.Message != "rate limited" {
		t.Fatalf("snapshot = %+v", s)
	}
	if !Stale(s, s.UpdatedAt.Add(time.Second)) {
		t.Fatal("a snapshot with a read failure is not marked old")
	}
}

func TestParseDecodesAFileFractoryWrote(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("testdata/documentario-de-rua.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if s.Name() != "documentario-de-rua" || len(s.Tickets) != 10 || s.ReadFailure != nil {
		t.Fatalf("snapshot = %+v", s)
	}
	if got := s.Counts(); got[3] != 1 || got[4] != 9 {
		t.Fatalf("Counts = %v", got)
	}
}
