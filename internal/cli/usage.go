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

type usageLoginRecord struct {
	Login   string              `json:"login"`
	Windows []usageWindowRecord `json:"windows"`
}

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
	logins := []usageLoginRecord{}
	for _, r := range readings {
		if len(logins) == 0 || logins[len(logins)-1].Login != r.Login {
			logins = append(logins, usageLoginRecord{Login: r.Login, Windows: []usageWindowRecord{}})
		}
		last := &logins[len(logins)-1]
		last.Windows = append(last.Windows, usageWindowRecord{Window: r.Window, Label: usage.WindowLabel(r.Window), UsedPercent: r.UsedPercent, ResetsAt: r.ResetsAt, ReadAt: r.ReadAt})
	}
	if *asJSON {
		return writeJSON(out, logins)
	}
	if len(logins) == 0 {
		_, err := fmt.Fprintln(out, "no usage readings yet: a Claude session reports its windows after its first response")
		return err
	}
	for _, login := range logins {
		var parts []string
		for _, w := range login.Windows {
			parts = append(parts, fmt.Sprintf("%s %.0f%% ↻%s", w.Label, w.UsedPercent, usage.ResetLabel(w.ResetsAt, now)))
		}
		fmt.Fprintf(out, "%s  %s  (read %s)\n", login.Login, strings.Join(parts, "  "), usage.AgeLabel(login.Windows[0].ReadAt, now))
	}
	return nil
}
