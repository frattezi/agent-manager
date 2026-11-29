package usage

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/hooks"
	"github.com/YoanWai/agent-manager/internal/store"
)

// The payloads are copied from Claude Code's statusline documentation.
const docsInput = `{
  "cwd": "/current/working/directory",
  "session_id": "abc123...",
  "workspace": {
    "current_dir": "/current/working/directory",
    "project_dir": "/original/project/directory"
  },
  "cost": {"total_cost_usd": 0.01234},
  "rate_limits": {
    "five_hour": {"used_percentage": 23.5, "resets_at": 1738425600},
    "seven_day": {"used_percentage": 41.2, "resets_at": 1738857600},
    "spend_limit": {"used_percentage": 62.8, "resets_at": 1740787200, "used_usd": 314.12, "limit_usd": 500, "period": "monthly"}
  }
}`

const noLimitsInput = `{"cwd": "/current/working/directory", "session_id": "abc123...", "cost": {"total_cost_usd": 0.01234}}`

func TestParseStatuslineReadsEveryWindowPresent(t *testing.T) {
	windows, err := ParseStatusline([]byte(docsInput))
	if err != nil || len(windows) != 3 {
		t.Fatalf("windows = %+v, err = %v", windows, err)
	}
	got := map[string]Window{}
	for _, w := range windows {
		got[w.Name] = w
	}
	if got["five_hour"].UsedPercent != 23.5 || got["five_hour"].ResetsAt.Unix() != 1738425600 || got["spend_limit"].UsedPercent != 62.8 {
		t.Fatalf("windows = %+v", got)
	}
}

func TestParseStatuslineWithoutRateLimitsHasNoWindows(t *testing.T) {
	windows, err := ParseStatusline([]byte(noLimitsInput))
	if err != nil || len(windows) != 0 {
		t.Fatalf("windows = %+v, err = %v", windows, err)
	}
	windows, _ = ParseStatusline([]byte(`{"rate_limits": {"five_hour": {"resets_at": 1}}}`))
	if len(windows) != 0 {
		t.Fatalf("a window with no used share was read: %+v", windows)
	}
}

func writeSettings(t *testing.T, path, command string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	body := `{"statusLine": {"type": "command", "command": "` + command + `"}}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestOwnerCommandFollowsClaudesPrecedence(t *testing.T) {
	home, project := t.TempDir(), t.TempDir()
	input := []byte(`{"workspace": {"project_dir": "` + project + `"}}`)
	env := func(string) string { return "" }
	writeSettings(t, filepath.Join(home, ".claude", "settings.json"), "user")
	if got := OwnerCommand(input, env, home); got != "user" {
		t.Fatalf("got %q", got)
	}
	writeSettings(t, filepath.Join(project, ".claude", "settings.json"), "project")
	if got := OwnerCommand(input, env, home); got != "project" {
		t.Fatalf("got %q", got)
	}
	writeSettings(t, filepath.Join(project, ".claude", "settings.local.json"), "local")
	if got := OwnerCommand(input, env, home); got != "local" {
		t.Fatalf("got %q", got)
	}
}

func TestOwnerCommandReadsTheProfilesConfigDir(t *testing.T) {
	home, profile := t.TempDir(), t.TempDir()
	writeSettings(t, filepath.Join(home, ".claude", "settings.json"), "default")
	writeSettings(t, filepath.Join(profile, "settings.json"), "profile")
	env := func(k string) string {
		if k == "CLAUDE_CONFIG_DIR" {
			return profile
		}
		return ""
	}
	if got := OwnerCommand([]byte(`{}`), env, home); got != "profile" {
		t.Fatalf("got %q", got)
	}
}

func seeded(t *testing.T) (dir string) {
	t.Helper()
	dir = t.TempDir()
	st, err := store.Open(filepath.Join(dir, "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	for id, env := range map[string]string{"w1": "work", "p1": ""} {
		if err := st.CreateSession(store.Session{ID: id, Name: id, Tool: "claude", Cwd: "/tmp", Group: "g", Status: "idle", Environment: env}); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestStatuslineRecordsPerLoginAndPrintsTheOwnersOutputUnchanged(t *testing.T) {
	dir := seeded(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	writeSettings(t, filepath.Join(home, ".claude", "settings.json"), "cat | wc -c | tr -d ' '")
	now := time.Unix(1738420000, 0)

	for id, input := range map[string]string{"w1": docsInput, "p1": `{"rate_limits": {"five_hour": {"used_percentage": 5, "resets_at": 1738425600}}}`} {
		t.Setenv(hooks.EnvSessionID, id)
		var out bytes.Buffer
		if err := Statusline(dir, strings.NewReader(input), &out, &bytes.Buffer{}, now); err != nil {
			t.Fatal(err)
		}
		if want := len(input); strings.TrimSpace(out.String()) != strconv.Itoa(want) {
			t.Fatalf("%s: owner's command saw %q, want the input's %d bytes", id, out.String(), want)
		}
	}
	st, err := store.Open(filepath.Join(dir, "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	readings, err := st.UsageReadings()
	if err != nil {
		t.Fatal(err)
	}
	logins := map[string]int{}
	for _, r := range readings {
		logins[r.Login]++
	}
	if logins["claude@work"] != 3 || logins["claude"] != 1 || len(logins) != 2 {
		t.Fatalf("readings per Login = %v", logins)
	}
}

func TestStatuslineWithNoOwnerCommandPrintsNothingAndRecordsNothingWithoutLimits(t *testing.T) {
	dir := seeded(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv(hooks.EnvSessionID, "w1")
	var out bytes.Buffer
	if err := Statusline(dir, strings.NewReader(noLimitsInput), &out, &bytes.Buffer{}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Fatalf("printed %q with no owner statusline", out.String())
	}
	st, _ := store.Open(filepath.Join(dir, "state.db"))
	defer st.Close()
	if readings, _ := st.UsageReadings(); len(readings) != 0 {
		t.Fatalf("recorded %+v from input without rate_limits", readings)
	}
}

func TestLabels(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.Local)
	if WindowLabel("five_hour") != "5h" || WindowLabel("seven_day") != "7d" || WindowLabel("spend_limit") != "spend" {
		t.Fatal("window labels")
	}
	if got := ResetLabel(now.Add(2*time.Hour+20*time.Minute), now); got != "14:20" {
		t.Fatalf("got %q", got)
	}
	if got := ResetLabel(now.Add(3*24*time.Hour), now); got != "Wed" {
		t.Fatalf("got %q", got)
	}
	if got := AgeLabel(now.Add(-40*time.Minute), now); got != "40m ago" {
		t.Fatalf("got %q", got)
	}
	if Login("claude", "") != "claude" || Login("claude", "work") != "claude@work" {
		t.Fatal("login")
	}
}
