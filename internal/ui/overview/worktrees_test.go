package overview

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
	"github.com/YoanWai/agent-manager/internal/ui/worktrees"
)

func worktreeFixture() ([]runs.Record, worktrees.Readings) {
	list := []runs.Record{
		run("1", "o/api#1", "api", runs.StatusRunning, time.Minute, func(r *runs.Record) { r.WorktreePath, r.Branch = "/w/api-1", "fractory/1-pagination" }),
		run("2", "o/api#2", "api", runs.StatusDone, time.Hour, func(r *runs.Record) { r.WorktreePath, r.Branch = "/w/api-2", "fractory/2-cache" }),
		run("3", "o/api#3", "api", runs.StatusDone, time.Hour, func(r *runs.Record) { r.WorktreePath, r.CleanedAt = "/w/api-3", now }),
		run("4", "o/api#4", "api", runs.StatusDone, time.Hour, func(r *runs.Record) { r.WorktreePath = "/w/api-4" }),
	}
	readings := worktrees.Readings{"/src/api": {At: now, Entries: []worktrees.Entry{
		{Path: "/w/api-1", Branch: "fractory/1-pagination", Dirty: true},
		{Path: "/w/api-2", Branch: "fractory/2-cache"},
		{Path: "/w/api-3", Branch: "fractory/3-gone"},
	}}}
	return list, readings
}

func laneOf(list []runs.Record, readings worktrees.Readings, sessions map[string]string) Runs {
	return WithWorktrees(Compute(list, WindowAll, now, nil, nil), list, readings, sessions, now)
}

func TestAWorktreeIsListedOnlyWhileTheRunAndTheRepositoryBothAgreeItExists(t *testing.T) {
	list, readings := worktreeFixture()
	lane := laneOf(list, readings, nil).Projects[0].Worktrees
	var paths []string
	for _, row := range lane.Rows {
		paths = append(paths, row.Path)
	}
	if strings.Join(paths, ",") != "/w/api-1,/w/api-2" {
		t.Fatalf("worktrees = %v: a cleaned Run's and a path the repository lacks must not be listed", paths)
	}
	if lane.Dirty() != 1 || lane.Old {
		t.Fatalf("dirty = %d, old = %v", lane.Dirty(), lane.Old)
	}
}

func TestAWorktreeCarriesItsTicketAgeAndSession(t *testing.T) {
	list, readings := worktreeFixture()
	row := laneOf(list, readings, map[string]string{"/w/api-1": "pagination"}).Projects[0].Worktrees.Rows[0]
	if row.Ticket != "o/api#1" || row.Session != "pagination" || row.Age != time.Hour+time.Minute || row.Branch != "fractory/1-pagination" {
		t.Fatalf("row = %+v", row)
	}
}

func TestARepositoryThatCouldNotBeReadMakesItsLaneOld(t *testing.T) {
	list, readings := worktreeFixture()
	reading := readings["/src/api"]
	reading.Old, reading.At = true, now.Add(-4*time.Minute)
	readings["/src/api"] = reading
	lane := laneOf(list, readings, nil).Projects[0].Worktrees
	if !lane.Old || lane.ReadAge != 4*time.Minute || len(lane.Rows) != 2 {
		t.Fatalf("lane = %+v", lane)
	}
}

func drawLane(t *testing.T, open bool, width int, mode presentation.GlyphMode) (Drawing, string) {
	t.Helper()
	list, readings := worktreeFixture()
	o := laneOf(list, readings, map[string]string{"/w/api-2": "cache"})
	if open {
		o.OpenLanes = map[string]bool{o.Projects[0].Worktrees.Key: true}
	}
	d := Draw(o, width, "W", mode, testPalette)
	for _, line := range d.Lines {
		if w := ansi.StringWidth(line); w > width {
			t.Errorf("width %d: line is %d cells: %q", width, w, ansi.Strip(line))
		}
	}
	return d, strings.Join(lines(d), "\n")
}

func TestTheWorktreesLaneIsFoldedToItsCounts(t *testing.T) {
	d, text := drawLane(t, false, 100, presentation.GlyphModeAdvanced)
	if !strings.Contains(text, "Worktrees  2 open · 1 dirty") {
		t.Fatalf("lane line missing:\n%s", text)
	}
	if strings.Contains(text, "fractory/2-cache") || len(d.Worktrees) != 0 || len(d.Lanes) != 1 {
		t.Fatalf("a folded lane listed rows:\n%s", text)
	}
}

func TestAnOpenWorktreesLaneListsBranchTicketAgeSessionAndCleanliness(t *testing.T) {
	d, text := drawLane(t, true, 100, presentation.GlyphModeAdvanced)
	for _, want := range []string{"fractory/1-pagination", "no session", "#1", "1h 1m", "dirty", "fractory/2-cache", "in cache", "clean"} {
		if !strings.Contains(text, want) {
			t.Errorf("open lane lacks %q:\n%s", want, text)
		}
	}
	if len(d.Worktrees) != 2 || d.Worktrees[0].Path != "/w/api-1" || d.Worktrees[0].Row != d.Lanes[0].Row+1 {
		t.Fatalf("worktree rows = %+v, lane = %+v", d.Worktrees, d.Lanes)
	}
	if lines(d)[d.Worktrees[1].Row] == "" || !strings.Contains(lines(d)[d.Worktrees[1].Row], "fractory/2-cache") {
		t.Fatalf("row %d is not the second worktree", d.Worktrees[1].Row)
	}
}

func TestTheWorktreesLaneDrawsInPlainGlyphsAndAtANarrowWidth(t *testing.T) {
	_, plainText := drawLane(t, true, 100, presentation.GlyphModeBasic)
	if !strings.Contains(plainText, "2 open | 1 dirty") || strings.Contains(plainText, "·") {
		t.Fatalf("plain lane:\n%s", plainText)
	}
	_, narrow := drawLane(t, true, 40, presentation.GlyphModeAdvanced)
	for _, want := range []string{"dirty", "clean", "#1"} {
		if !strings.Contains(narrow, want) {
			t.Errorf("narrow lane lost %q:\n%s", want, narrow)
		}
	}
	if strings.Contains(narrow, "in cache") {
		t.Fatalf("the session should go before the state at a narrow width:\n%s", narrow)
	}
}

func TestALaneWithNothingOpenAndNothingOldIsNotDrawn(t *testing.T) {
	list, _ := worktreeFixture()
	d := Draw(laneOf(list, nil, nil), 100, "W", presentation.GlyphModeAdvanced, testPalette)
	if strings.Contains(strings.Join(lines(d), "\n"), "Worktrees") {
		t.Fatal("lane drawn with no reading")
	}
}
