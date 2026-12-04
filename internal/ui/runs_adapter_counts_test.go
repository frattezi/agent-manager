package ui

import (
	"fmt"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/runs"
)

func TestHeaderOverviewAndMetricsCountTicketsAlike(t *testing.T) {
	t.Parallel()
	now := time.Now()
	rec := func(id, ticket, status string, age time.Duration) runs.Record {
		return runs.Record{
			Version: 1, ID: id, TicketRef: ticket, Status: status, RepoPath: "/src/web", Branch: "fractory/" + id,
			LogPath: "/tmp/o.log", CreatedAt: now.Add(-age), UpdatedAt: now.Add(-age), FinishedAt: now.Add(-age), Mode: runs.ModeWork,
		}
	}
	// Ticket #1 failed twice and then runs: one Ticket, running.
	list := []runs.Record{
		rec("a1", "o/web#1", runs.StatusFailed, 5*time.Hour),
		rec("a2", "o/web#1", runs.StatusFailed, 4*time.Hour),
		rec("a3", "o/web#1", runs.StatusRunning, time.Hour),
		rec("b1", "o/web#2", runs.StatusRunning, time.Hour),
		rec("c1", "o/web#3", runs.StatusNeedsHuman, time.Hour),
		rec("d1", "o/web#4", runs.StatusFailed, time.Hour),
		rec("e1", "o/web#5", runs.StatusQueued, time.Hour),
		rec("f1", "o/web#6", runs.StatusDone, time.Hour),
	}
	m := buildModel(t)
	loadRuns(t, m, list)
	want := map[runs.Stage]int{runs.StageNeedsYou: 1, runs.StageFailed: 1, runs.StageRunning: 2, runs.StageQueued: 1, runs.StageFinished: 1}

	rows, hidden := m.railRuns()
	header := map[runs.Stage]int{}
	for _, row := range rows {
		header[row.Stage]++
	}
	header[runs.StageFinished] += hidden
	if !maps.Equal(header, want) {
		t.Errorf("header = %v, want %v", header, want)
	}

	metrics := (&metricsSurface{m: m}).projects()
	if len(metrics) != 1 || !maps.Equal(metrics[0].Stages, want) {
		t.Errorf("metrics card = %+v, want %v", metrics, want)
	}

	selectRunsHeader(t, m)
	pulse := fmt.Sprintf("%d needs you", want[runs.StageNeedsYou])
	text := overviewText(m, 200, 40)
	for _, part := range []string{pulse, "1 failed", "2 running", "1 queued"} {
		if !strings.Contains(text, part) {
			t.Errorf("Overview lacks %q:\n%s", part, text)
		}
	}
}
