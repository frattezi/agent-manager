package rebuild

import (
	"path/filepath"
	"testing"
	"time"
)

func TestCreateLogKeepsTheNewestFive(t *testing.T) {
	dir := t.TempDir()
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var names []string
	for i := 0; i < 6; i++ {
		f, err := CreateLog(dir, start.Add(time.Duration(i)*time.Second))
		if err != nil {
			t.Fatal(err)
		}
		f.Close()
		names = append(names, f.Name())
	}
	logs, _ := filepath.Glob(filepath.Join(dir, "rebuild-*.log"))
	if len(logs) != KeptLogs || logs[0] != names[1] {
		t.Fatalf("kept %v, want %v", logs, names[1:])
	}
}
