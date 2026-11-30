package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
)

func motionModel(t *testing.T, motion presentation.Motion, list []runs.Record) *Model {
	t.Helper()
	m := buildModel(t)
	m.mirrorMotion(motion)
	m.applyTestMsg(t, runsLoadedMsg{dir: t.TempDir(), list: list})
	selectRunsHeader(t, m)
	overviewText(m, 100, 40)
	return m
}

// scheduled reports whether a tick would be scheduled now, whatever an
// earlier load already scheduled.
func scheduled(m *Model) bool {
	m.workspace.overview.motion.ticking = false
	return m.overviewMotionCmd() != nil
}

func finished(list []runs.Record) []runs.Record {
	out := append([]runs.Record(nil), list...)
	for i := range out {
		if out[i].Status == runs.StatusRunning {
			out[i].Status = runs.StatusDone
			out[i].UpdatedAt = time.Now()
		}
	}
	return out
}

func TestMotionTickRunsOnlyWhileSomethingMoves(t *testing.T) {
	t.Parallel()
	idle := []runs.Record{cursorOverviewRuns()[0]}
	if m := motionModel(t, presentation.MotionFull, idle); scheduled(m) {
		t.Fatal("a tick was scheduled with nothing running")
	}
	m := motionModel(t, presentation.MotionFull, cursorOverviewRuns())
	if !scheduled(m) {
		t.Fatal("no tick was scheduled with a running row")
	}
	m.applyTestMsg(t, runsLoadedMsg{dir: t.TempDir(), list: idle})
	m.workspace.overview.motion.sweeps = nil
	if scheduled(m) {
		t.Fatal("the tick kept going after the row finished")
	}
	for _, motion := range []presentation.Motion{presentation.MotionOff, presentation.MotionSubtle} {
		if m := motionModel(t, motion, cursorOverviewRuns()); scheduled(m) {
			t.Fatalf("motion %s scheduled a tick for a running row alone", motion)
		}
	}
}

func TestMotionOffNeverSchedulesAndSweepsNothing(t *testing.T) {
	t.Parallel()
	m := motionModel(t, presentation.MotionOff, cursorOverviewRuns())
	m.applyTestMsg(t, runsLoadedMsg{dir: t.TempDir(), list: finished(cursorOverviewRuns())})
	if len(m.workspace.overview.motion.sweeps) != 0 || scheduled(m) {
		t.Fatal("motion off started a sweep or a tick")
	}
	m.foldTopics(true, "x")
	if len(m.workspace.overview.motion.easing) != 0 || scheduled(m) {
		t.Fatal("motion off eased a fold")
	}
}

func TestRunningGlyphTurnsOnlyWithFullMotion(t *testing.T) {
	t.Parallel()
	for motion, turns := range map[presentation.Motion]bool{presentation.MotionFull: true, presentation.MotionSubtle: false} {
		m := motionModel(t, motion, cursorOverviewRuns())
		before := overviewText(m, 100, 40)
		m.overviewMotionTick()
		if after := overviewText(m, 100, 40); (after != before) != turns {
			t.Fatalf("motion %s: frame changed = %v, want %v", motion, after != before, turns)
		}
	}
}

func TestChangedRowSweepsOnceAndARedrawDoesNotRestartIt(t *testing.T) {
	t.Parallel()
	m := motionModel(t, presentation.MotionSubtle, cursorOverviewRuns())
	if len(m.workspace.overview.motion.sweeps) != 0 {
		t.Fatal("the first load swept")
	}
	m.applyTestMsg(t, runsLoadedMsg{dir: t.TempDir(), list: finished(cursorOverviewRuns())})
	sweeps := m.workspace.overview.motion.sweeps
	if len(sweeps) != 1 || !scheduled(m) {
		t.Fatalf("sweeps = %v, want one and a tick", sweeps)
	}
	m.overviewMotionTick()
	step := sweeps[onlyKey(sweeps)]
	overviewText(m, 100, 40)
	m.applyTestMsg(t, runsLoadedMsg{dir: t.TempDir(), list: finished(cursorOverviewRuns())})
	if got := sweeps[onlyKey(sweeps)]; got != step || step == 0 {
		t.Fatalf("sweep step %d after a redraw, want %d held and past 0", got, step)
	}
	for range sweepFrames {
		m.overviewMotionTick()
	}
	if len(m.workspace.overview.motion.sweeps) != 0 || scheduled(m) {
		t.Fatal("the sweep did not end and stop the tick")
	}
}

func onlyKey(m map[string]int) string {
	for key := range m {
		return key
	}
	return ""
}

func TestSweepKeepsTheRowsText(t *testing.T) {
	t.Parallel()
	m := motionModel(t, presentation.MotionSubtle, cursorOverviewRuns())
	m.applyTestMsg(t, runsLoadedMsg{dir: t.TempDir(), list: finished(cursorOverviewRuns())})
	before := overviewText(m, 100, 40)
	m.overviewMotionTick()
	if after := overviewText(m, 100, 40); after != before {
		t.Fatalf("the sweep changed the text:\n%s\n---\n%s", before, after)
	}
}

func TestFoldTakesTwoFrames(t *testing.T) {
	t.Parallel()
	rows := func(m *Model) int { return strings.Count(overviewText(m, 100, 40), " work") }
	m := motionModel(t, presentation.MotionFull, cursorOverviewRuns())
	open := rows(m)
	if open < 2 || len(m.workspace.overview.topicKeys) == 0 {
		t.Fatalf("setup: %d rows, topics %v", open, m.workspace.overview.topicKeys)
	}
	m.foldTopics(true, m.workspace.overview.topicKeys...)
	if middle := rows(m); middle != 1 {
		t.Fatalf("the fold's middle frame draws %d rows, want 1", middle)
	}
	m.overviewMotionTick()
	if last := rows(m); last != 0 {
		t.Fatalf("the fold's last frame draws %d rows, want 0", last)
	}
	if scheduled(m) && !m.anyRunRunning() {
		t.Fatal("the fold left the tick running")
	}
}
