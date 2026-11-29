package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/store"
)

func seededUsage(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	read := time.Unix(1738420000, 0)
	reset := time.Unix(1738425600, 0)
	if err := st.SetUsageReadings([]store.UsageReading{
		{Login: "claude@work", Window: "five_hour", UsedPercent: 64, ResetsAt: reset, ReadAt: read},
		{Login: "claude@work", Window: "seven_day", UsedPercent: 92, ResetsAt: reset.Add(48 * time.Hour), ReadAt: read},
		{Login: "claude", Window: "five_hour", UsedPercent: 20, ResetsAt: reset, ReadAt: read},
	}); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestUsageJSONPrintsEachLoginsWindows(t *testing.T) {
	var out bytes.Buffer
	if err := runUsage(&out, []string{"--json"}, seededUsage(t), time.Unix(1738421000, 0)); err != nil {
		t.Fatal(err)
	}
	var logins []usageLoginRecord
	if err := json.Unmarshal(out.Bytes(), &logins); err != nil {
		t.Fatalf("%v: %s", err, out.String())
	}
	if len(logins) != 2 || logins[0].Login != "claude" || logins[1].Login != "claude@work" || len(logins[1].Windows) != 2 {
		t.Fatalf("logins = %+v", logins)
	}
	w := logins[1].Windows[0]
	if w.Window != "five_hour" || w.Label != "5h" || w.UsedPercent != 64 || w.ResetsAt.Unix() != 1738425600 || w.ReadAt.Unix() != 1738420000 {
		t.Fatalf("window = %+v", w)
	}
}

func TestUsagePrintsALinePerLoginAndSaysWhenThereAreNone(t *testing.T) {
	var out bytes.Buffer
	if err := runUsage(&out, nil, seededUsage(t), time.Unix(1738421000, 0)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "claude@work  5h 64% ↻") || !strings.Contains(out.String(), "7d 92%") || strings.Count(out.String(), "\n") != 2 {
		t.Fatalf("output:\n%s", out.String())
	}
	out.Reset()
	if err := runUsage(&out, []string{"--json"}, t.TempDir(), time.Now()); err != nil || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("empty store: %q, %v", out.String(), err)
	}
}
