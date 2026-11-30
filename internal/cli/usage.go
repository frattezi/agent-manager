package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/YoanWai/agent-manager/internal/store"
	"github.com/YoanWai/agent-manager/internal/usage"
)

const usageUsage = "usage [--json]"

func usageSection() section {
	return section{
		title: "Usage and limits",
		commands: []command{
			{
				name:  "usage",
				usage: usageUsage,
				about: "print each Claude Login's latest Usage Windows: share used and when each resets",
				run: func(args []string, _ func() string, configDir string) error {
					return runUsage(os.Stdout, args, configDir, time.Now())
				},
			},
		},
	}
}

type usageWindowRecord struct {
	Window      string    `json:"window"`
	Label       string    `json:"label"`
	UsedPercent float64   `json:"used_percent"`
	ResetsAt    time.Time `json:"resets_at"`
	ReadAt      time.Time `json:"read_at"`
}

type usageSessionRecord struct {
	Session string    `json:"session"`
	CostUSD float64   `json:"cost_usd"`
	Tokens  *int64    `json:"tokens"`
	ReadAt  time.Time `json:"read_at"`
}

type usageLoginRecord struct {
	Login    string               `json:"login"`
	Windows  []usageWindowRecord  `json:"windows"`
	Sessions []usageSessionRecord `json:"sessions"`
	TodayUSD float64              `json:"today_usd"`
	// Limits and TodayTokens are OpenCode's: it has no documented limits
	// interface, and stats gives the day's tokens beside its cost.
	Limits      string `json:"limits,omitempty"`
	TodayTokens *int64 `json:"today_tokens,omitempty"`
	Unavailable string `json:"unavailable,omitempty"`
}

// opencodeStats asks OpenCode for a Login's day total; a seam for tests.
var opencodeStats = usage.OpencodeStats

func runUsage(out io.Writer, args []string, configDir string, now time.Time) error {
	set := newFlagSet(usageUsage)
	asJSON := jsonFlag(set)
	if _, err := parseCommand(out, set, args, 0, 0); err != nil {
		return err
	}
	st, err := store.Open(filepath.Join(configDir, "state.db"))
	if err != nil {
		return err
	}
	defer st.Close()
	readings, err := st.UsageReadings()
	if err != nil {
		return err
	}
	sessions, err := st.SessionUsage()
	if err != nil {
		return err
	}
	logins := []usageLoginRecord{}
	byLogin := map[string]int{}
	loginOf := func(name string) *usageLoginRecord {
		i, ok := byLogin[name]
		if !ok {
			i = len(logins)
			byLogin[name] = i
			logins = append(logins, usageLoginRecord{Login: name, Windows: []usageWindowRecord{}, Sessions: []usageSessionRecord{}})
		}
		return &logins[i]
	}
	y, mo, d := now.Date()
	dayStart := time.Date(y, mo, d, 0, 0, 0, 0, now.Location())
	for _, u := range sessions {
		login := loginOf(u.Login)
		rec := usageSessionRecord{Session: u.SessionID, CostUSD: u.CostUSD, ReadAt: u.ReadAt}
		if u.Tokens >= 0 {
			rec.Tokens = &u.Tokens
		}
		login.Sessions = append(login.Sessions, rec)
		if !u.ReadAt.Before(dayStart) {
			login.TodayUSD += u.CostUSD
		}
	}
	for _, r := range readings {
		last := loginOf(r.Login)
		last.Windows = append(last.Windows, usageWindowRecord{Window: r.Window, Label: usage.WindowLabel(r.Window), UsedPercent: r.UsedPercent, ResetsAt: r.ResetsAt, ReadAt: r.ReadAt})
	}
	sessionList, err := st.ListSessions(true)
	if err != nil {
		return err
	}
	asked := map[string]bool{}
	for _, sess := range sessionList {
		name := usage.Login(sess.Tool, sess.Environment)
		if sess.Tool != "opencode" || asked[name] {
			continue
		}
		asked[name] = true
		login := loginOf(name)
		login.Limits = "limits not supported"
		vars, err := st.LaunchEnv(sess.Environment)
		var totals usage.Totals
		if err == nil {
			totals, err = opencodeStats(vars)
		}
		if err != nil {
			login.Unavailable = err.Error()
			continue
		}
		login.TodayUSD, login.TodayTokens = totals.CostUSD, &totals.Tokens
	}
	if *asJSON {
		return writeJSON(out, logins)
	}
	if len(logins) == 0 {
		_, err := fmt.Fprintln(out, "no usage readings yet: a Claude session reports its windows after its first response")
		return err
	}
	for _, login := range logins {
		if login.Limits != "" {
			if login.Unavailable != "" {
				fmt.Fprintf(out, "%s  %s  unavailable (%s)\n", login.Login, login.Limits, login.Unavailable)
			} else {
				fmt.Fprintf(out, "%s  %s  today %s\n", login.Login, login.Limits, usage.CostLabel(login.TodayUSD))
			}
			continue
		}
		if len(login.Windows) == 0 {
			fmt.Fprintf(out, "%s  today %s\n", login.Login, usage.CostLabel(login.TodayUSD))
			continue
		}
		var parts []string
		for _, w := range login.Windows {
			parts = append(parts, fmt.Sprintf("%s %.0f%% ↻%s", w.Label, w.UsedPercent, usage.ResetLabel(w.ResetsAt, now)))
		}
		fmt.Fprintf(out, "%s  %s  today %s  (read %s)\n", login.Login, strings.Join(parts, "  "), usage.CostLabel(login.TodayUSD), usage.AgeLabel(login.Windows[0].ReadAt, now))
	}
	return nil
}
