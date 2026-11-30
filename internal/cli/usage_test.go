package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/store"
	"github.com/YoanWai/agent-manager/internal/usage"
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

func TestUsageJSONCarriesSessionFiguresAndTodaysTotalPerLogin(t *testing.T) {
	dir := seededUsage(t)
	st, err := store.Open(filepath.Join(dir, "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.Local)
	for _, u := range []store.SessionUsage{
		{SessionID: "a", Login: "claude@work", Tokens: 182000, CostUSD: 1.24, ReadAt: now.Add(-time.Hour)},
		{SessionID: "b", Login: "claude@work", Tokens: -1, CostUSD: 2, ReadAt: now.Add(-2 * time.Hour)},
		{SessionID: "old", Login: "claude@work", Tokens: 5, CostUSD: 50, ReadAt: now.Add(-48 * time.Hour)},
		{SessionID: "c", Login: "claude", Tokens: 10, CostUSD: 0.5, ReadAt: now},
	} {
		if err := st.SetSessionUsage(u); err != nil {
			t.Fatal(err)
		}
	}
	st.Close()
	var out bytes.Buffer
	if err := runUsage(&out, []string{"--json"}, dir, now); err != nil {
		t.Fatal(err)
	}
	var logins []usageLoginRecord
	if err := json.Unmarshal(out.Bytes(), &logins); err != nil {
		t.Fatal(err)
	}
	work := logins[1]
	if logins[0].TodayUSD != 0.5 || work.TodayUSD != 3.24 || len(work.Sessions) != 3 {
		t.Fatalf("logins = %+v", logins)
	}
	if work.Sessions[0].Tokens == nil || *work.Sessions[0].Tokens != 182000 || work.Sessions[1].Tokens != nil {
		t.Fatalf("sessions = %+v", work.Sessions)
	}
}

func TestUsageJSONCarriesOpencodeTotalsPerProfileAndWhyOneFailed(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetEnvVars("work", map[string]string{"XDG_DATA_HOME": "/w"}); err != nil {
		t.Fatal(err)
	}
	for _, sess := range []store.Session{
		{ID: "a", Name: "a", Tool: "opencode"},
		{ID: "b", Name: "b", Tool: "opencode", Environment: "work"},
		{ID: "c", Name: "c", Tool: "opencode", Environment: "work"},
	} {
		if err := st.CreateSession(sess); err != nil {
			t.Fatal(err)
		}
	}
	st.Close()
	defer func(old func(map[string]string) (usage.Totals, error)) { opencodeStats = old }(opencodeStats)
	asked := 0
	opencodeStats = func(vars map[string]string) (usage.Totals, error) {
		asked++
		if vars["XDG_DATA_HOME"] == "/w" {
			return usage.Totals{CostUSD: 2.5, Tokens: 900}, nil
		}
		return usage.Totals{}, errors.New("opencode not found")
	}
	var out bytes.Buffer
	if err := runUsage(&out, []string{"--json"}, dir, time.Now()); err != nil {
		t.Fatal(err)
	}
	var logins []usageLoginRecord
	if err := json.Unmarshal(out.Bytes(), &logins); err != nil {
		t.Fatal(err)
	}
	if asked != 2 || len(logins) != 2 || logins[0].Login != "opencode" || logins[0].Unavailable != "opencode not found" || logins[0].Limits != "limits not supported" {
		t.Fatalf("asked %d: %+v", asked, logins)
	}
	if w := logins[1]; w.Login != "opencode@work" || w.TodayUSD != 2.5 || w.TodayTokens == nil || *w.TodayTokens != 900 {
		t.Fatalf("work = %+v", w)
	}
}
