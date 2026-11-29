package read

import (
	"os"
	"path/filepath"
	"testing"
)

const fixture = `{"version":1,"repoPath":"/code/agent-manager","source":"github","takenAt":"2026-11-29T12:00:00.000Z","tickets":[{"ref":"o/r#1","title":"t","url":"u","status":"ready","updatedAt":"2026-11-29T12:00:00Z","blockedBy":[]}]}`

func TestLoadReadsEveryJSONDocumentAndNamesWhatItSkips(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("any-name.json", fixture)
	write("broken.json", "{")
	write("future.json", `{"version":2,"repoPath":"/a","takenAt":"2026-11-29T12:00:00Z","tickets":[]}`)
	write("notes.txt", "ignored")
	got, skipped := Load(dir)
	if len(got) != 1 || got[0].Name() != "agent-manager" || len(skipped) != 2 {
		t.Fatalf("Load = %+v, skipped %v", got, skipped)
	}
}

func TestLoadReportsAnUnreadableDirectoryAndToleratesAMissingOne(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got, skipped := Load(file); got != nil || len(skipped) != 1 {
		t.Fatalf("a file as the directory: %+v, %v", got, skipped)
	}
	if got, skipped := Load(filepath.Join(t.TempDir(), "absent")); got != nil || skipped != nil {
		t.Fatalf("a missing directory: %+v, %v", got, skipped)
	}
}
