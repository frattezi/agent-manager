package store

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
)

func openHistoryStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestPromptHistoryReadsNewestFirstWithOrigin(t *testing.T) {
	s := openHistoryStore(t)
	for _, c := range []struct {
		text string
		sent bool
	}{{"a", true}, {"b", false}, {"c", true}} {
		if err := s.RecordPrompt(c.text, c.sent); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.PromptHistory()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].Text != "c" || got[1].Text != "b" || got[2].Text != "a" {
		t.Fatalf("history = %+v", got)
	}
	if !got[0].Sent || got[1].Sent || got[0].RecordedAt.IsZero() {
		t.Fatalf("origin or time wrong: %+v", got)
	}
}

func TestPromptHistoryCollapsesConsecutiveDuplicatesAndEmpty(t *testing.T) {
	s := openHistoryStore(t)
	for _, text := range []string{"a", "b", "b", "", "a"} {
		if err := s.RecordPrompt(text, true); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := s.PromptHistory()
	if len(got) != 3 || got[0].Text != "a" || got[1].Text != "b" || got[2].Text != "a" {
		t.Fatalf("history = %+v", got)
	}
}

func TestPromptHistoryKeepsTheNewestFifty(t *testing.T) {
	s := openHistoryStore(t)
	for i := 1; i <= PromptHistoryLimit+1; i++ {
		if err := s.RecordPrompt(fmt.Sprint("p", i), true); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := s.PromptHistory()
	if len(got) != PromptHistoryLimit || got[0].Text != "p51" || got[49].Text != "p2" {
		t.Fatalf("len %d first %q last %q", len(got), got[0].Text, got[len(got)-1].Text)
	}
}

func TestPromptHistoryMigratesAnExistingDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	legacy, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := legacy.Exec(`CREATE TABLE sessions (
		id TEXT PRIMARY KEY, name TEXT NOT NULL, tool TEXT NOT NULL, cwd TEXT NOT NULL,
		group_name TEXT NOT NULL, status TEXT NOT NULL, archived INTEGER NOT NULL DEFAULT 0,
		created_at INTEGER NOT NULL, last_status_at INTEGER NOT NULL);
	INSERT INTO sessions (id, name, tool, cwd, group_name, status, created_at, last_status_at)
	VALUES ('old', 'n', 'claude', '/tmp', '', 'idle', 0, 0)`); err != nil {
		t.Fatal(err)
	}
	legacy.Close()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.Get("old"); err != nil {
		t.Fatalf("session lost: %v", err)
	}
	if err := s.RecordPrompt("hi", false); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.PromptHistory(); len(got) != 1 {
		t.Fatalf("history = %+v", got)
	}
}
