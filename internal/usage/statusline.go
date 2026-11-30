// Package usage records the Usage Windows Claude reports on its statusline
// and gives them names and ages for display.
package usage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/YoanWai/agent-manager/internal/hooks"
	"github.com/YoanWai/agent-manager/internal/store"
)

// Window is one entry of the statusline input's rate_limits.
type Window struct {
	Name        string
	UsedPercent float64
	ResetsAt    time.Time
}

// ParseStatusline reads every window under rate_limits that carries a used
// share and a reset time. Input without rate_limits has no windows, which
// is the normal case outside a subscription and before the first response.
func ParseStatusline(input []byte) ([]Window, error) {
	var doc struct {
		RateLimits map[string]struct {
			UsedPercentage *float64 `json:"used_percentage"`
			ResetsAt       *int64   `json:"resets_at"`
		} `json:"rate_limits"`
	}
	if err := json.Unmarshal(input, &doc); err != nil {
		return nil, fmt.Errorf("statusline input: %w", err)
	}
	var windows []Window
	for name, w := range doc.RateLimits {
		if w.UsedPercentage == nil || w.ResetsAt == nil {
			continue
		}
		windows = append(windows, Window{Name: name, UsedPercent: *w.UsedPercentage, ResetsAt: time.Unix(*w.ResetsAt, 0)})
	}
	return windows, nil
}

// Login names a tool under an environment profile: claude@work, or claude
// under none.
func Login(tool, environment string) string {
	if environment == "" {
		return tool
	}
	return tool + "@" + environment
}

// OwnerCommand is the statusLine command of the owner's own settings, in
// Claude's precedence below the --settings file the manager passes: the
// project's local settings, then its shared settings, then the user's. A
// managed policy outranks the manager's file, so when it sets a statusLine
// the wrapper never runs. Empty when the owner has none.
func OwnerCommand(input []byte, getenv func(string) string, home string) string {
	var doc struct {
		Cwd       string `json:"cwd"`
		Workspace struct {
			ProjectDir string `json:"project_dir"`
		} `json:"workspace"`
	}
	_ = json.Unmarshal(input, &doc)
	project := doc.Workspace.ProjectDir
	if project == "" {
		project = doc.Cwd
	}
	user := getenv("CLAUDE_CONFIG_DIR")
	if user == "" {
		user = filepath.Join(home, ".claude")
	}
	var files []string
	if project != "" {
		files = append(files, filepath.Join(project, ".claude", "settings.local.json"), filepath.Join(project, ".claude", "settings.json"))
	}
	files = append(files, filepath.Join(user, "settings.json"))
	for _, file := range files {
		if command := statusLineOf(file); command != "" {
			return command
		}
	}
	return ""
}

func statusLineOf(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var doc struct {
		StatusLine struct {
			Type    string `json:"type"`
			Command string `json:"command"`
		} `json:"statusLine"`
	}
	if json.Unmarshal(raw, &doc) != nil || doc.StatusLine.Type != "command" {
		return ""
	}
	return doc.StatusLine.Command
}

// Statusline records the windows the input carries for the calling session's
// Login, then runs the owner's own statusLine command with the same input
// and prints its output. Recording is best effort: a store that cannot be
// written never changes what the owner's statusline shows.
func Statusline(configDir string, stdin io.Reader, stdout, stderr io.Writer, now time.Time) error {
	input, err := io.ReadAll(stdin)
	if err != nil {
		return err
	}
	_ = record(configDir, input, os.Getenv(hooks.EnvSessionID), now)
	home, _ := os.UserHomeDir()
	command := OwnerCommand(input, os.Getenv, home)
	if command == "" {
		return nil
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", command)
	} else {
		cmd = exec.Command("sh", "-c", command)
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(input), stdout, stderr
	var exit *exec.ExitError
	if err := cmd.Run(); err != nil && !errors.As(err, &exit) {
		return err
	}
	return nil
}

func record(configDir string, input []byte, sessionID string, now time.Time) error {
	windows, err := ParseStatusline(input)
	if err != nil || sessionID == "" {
		return err
	}
	var doc struct {
		TranscriptPath string `json:"transcript_path"`
		Cost           *struct {
			TotalCostUSD *float64 `json:"total_cost_usd"`
		} `json:"cost"`
	}
	_ = json.Unmarshal(input, &doc)
	if len(windows) == 0 && (doc.Cost == nil || doc.Cost.TotalCostUSD == nil) {
		return nil
	}
	st, err := store.Open(filepath.Join(configDir, "state.db"))
	if err != nil {
		return err
	}
	defer st.Close()
	sess, err := st.Get(sessionID)
	if err != nil {
		return err
	}
	login := Login(sess.Tool, sess.Environment)
	if doc.Cost != nil && doc.Cost.TotalCostUSD != nil {
		tokens := int64(-1)
		if n, ok := TranscriptTokens(doc.TranscriptPath); ok {
			tokens = n
		}
		if err := st.SetSessionUsage(store.SessionUsage{SessionID: sessionID, Login: login, Tokens: tokens, CostUSD: *doc.Cost.TotalCostUSD, ReadAt: now}); err != nil {
			return err
		}
	}
	readings := make([]store.UsageReading, len(windows))
	for i, w := range windows {
		readings[i] = store.UsageReading{Login: login, Window: w.Name, UsedPercent: w.UsedPercent, ResetsAt: w.ResetsAt, ReadAt: now}
	}
	return st.SetUsageReadings(readings)
}

// WindowLabel is the length of a window as its name gives it: 5h, 7d.
func WindowLabel(name string) string {
	switch name {
	case "five_hour":
		return "5h"
	case "seven_day":
		return "7d"
	}
	return strings.ReplaceAll(strings.TrimSuffix(name, "_limit"), "_", " ")
}

// ResetLabel is when a window frees up: the time of day within a day, the
// weekday beyond it.
func ResetLabel(resets, now time.Time) string {
	if resets.Sub(now) > 24*time.Hour {
		return resets.Format("Mon")
	}
	return resets.Format("15:04")
}

// AgeLabel is how long ago a Reading was taken: 40m ago.
func AgeLabel(read, now time.Time) string {
	d := now.Sub(read)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	}
	return fmt.Sprintf("%dd ago", int(d.Hours()/24))
}
