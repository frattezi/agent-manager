package store

import (
	"database/sql"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestHiddenPullRequestsSurviveAReopenAndTheMigrationRunsTwice(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	legacy, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := legacy.Exec(`CREATE TABLE sessions (
		id TEXT PRIMARY KEY, name TEXT NOT NULL, tool TEXT NOT NULL, cwd TEXT NOT NULL,
		group_name TEXT NOT NULL, status TEXT NOT NULL, archived INTEGER NOT NULL DEFAULT 0,
		created_at INTEGER NOT NULL, last_status_at INTEGER NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	legacy.Close()

	upgraded, err := Open(path)
	if err != nil {
		t.Fatalf("upgrade: %v", err)
	}
	const a, b = "https://github.com/o/r/pull/1", "https://github.com/o/r/pull/2"
	for _, url := range []string{b, a, a} {
		if err := upgraded.HidePullRequest(url, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	upgraded.Close()

	again, err := Open(path)
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	defer again.Close()
	got, err := again.HiddenPullRequests()
	if err != nil || !reflect.DeepEqual(got, []string{a, b}) {
		t.Fatalf("hidden = %v, %v", got, err)
	}
	if err := again.ShowPullRequest(a); err != nil {
		t.Fatal(err)
	}
	if got, _ := again.HiddenPullRequests(); !reflect.DeepEqual(got, []string{b}) {
		t.Fatalf("after show = %v", got)
	}
}
