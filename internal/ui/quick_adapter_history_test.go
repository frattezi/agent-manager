package ui

import (
	"testing"

	"github.com/YoanWai/agent-manager/internal/store"
	"github.com/YoanWai/agent-manager/internal/tmux"
	uieffects "github.com/YoanWai/agent-manager/internal/ui/effects"
	uiquicksend "github.com/YoanWai/agent-manager/internal/ui/quick/send"
	tea "github.com/charmbracelet/bubbletea"
)

func drainMainLane(t *testing.T, m *Model) {
	t.Helper()
	for m.effects.Main.Active != nil {
		m.applyTestMsg(t, m.effects.Main.Active.Command())
	}
}

// pendingWork is the queued jobs other than Prompt History writes.
func pendingWork(m *Model) []*uieffects.Job {
	var jobs []*uieffects.Job
	for _, job := range m.effects.Main.Pending {
		if _, record := job.Request.(uiquicksend.RecordRequest); !record {
			jobs = append(jobs, job)
		}
	}
	return jobs
}

func quickHistory(t *testing.T, m *Model) []store.PromptHistoryEntry {
	t.Helper()
	drainMainLane(t, m)
	entries, err := m.services.store.PromptHistory()
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

func TestQuickPromptHistoryRecordsSendAndClose(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	createSession(t, m, "target", t.TempDir(), "")
	m.selectSessionRow(t, "target")
	m.services.quickSessionExists = func(*tmux.Driver, string) (bool, error) { return true, nil }
	m.services.quickSendText = func(*tmux.Driver, string, string) (tmux.SendResult, error) {
		return tmux.SendResult{Phase: tmux.SendPhaseSubmitted}, nil
	}

	m.openQuickMode()
	m.quick().Input.SetValue("run the tests")
	m.handleQuickKey(tea.KeyMsg{Type: tea.KeyEnter})
	entries := quickHistory(t, m)
	if len(entries) != 1 || entries[0].Text != "run the tests" || !entries[0].Sent {
		t.Fatalf("after a send the history is %+v", entries)
	}

	m.quick().Input.SetValue("run the tests")
	m.handleQuickKey(tea.KeyMsg{Type: tea.KeyEnter})
	if got := len(quickHistory(t, m)); got != 1 {
		t.Fatalf("the same prompt twice left %d entries", got)
	}

	m.quick().Input.SetValue("never sent")
	m.handleQuickKey(tea.KeyMsg{Type: tea.KeyEsc})
	entries = quickHistory(t, m)
	if len(entries) != 2 || entries[0].Text != "never sent" || entries[0].Sent {
		t.Fatalf("after a close the history is %+v", entries)
	}
}

func TestQuickPromptHistoryIgnoresAnEmptyClose(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	createSession(t, m, "target", t.TempDir(), "")
	m.selectSessionRow(t, "target")
	m.openQuickMode()
	m.handleQuickKey(tea.KeyMsg{Type: tea.KeyEsc})
	if got := len(quickHistory(t, m)); got != 0 {
		t.Fatalf("an empty close recorded %d entries", got)
	}
}

func TestQuickPromptHistoryWalkByKeys(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	createSession(t, m, "target", t.TempDir(), "")
	m.selectSessionRow(t, "target")
	for _, text := range []string{"first", "second", "third"} {
		if err := m.services.store.RecordPrompt(text, true); err != nil {
			t.Fatal(err)
		}
	}
	m.openQuickMode()
	m.quick().Input.SetValue("my draft")
	press := func(key tea.KeyType) {
		t.Helper()
		_, cmd := m.handleQuickKey(tea.KeyMsg{Type: key})
		if cmd != nil {
			m.applyTestMsg(t, cmd())
		}
	}
	want := func(text string) {
		t.Helper()
		if got := m.quick().Input.Value(); got != text {
			t.Fatalf("prompt is %q, want %q", got, text)
		}
	}
	press(tea.KeyShiftDown)
	want("my draft")
	press(tea.KeyShiftUp)
	want("third")
	press(tea.KeyShiftUp)
	want("second")
	// Typing in a recalled entry keeps the walk position.
	m.handleQuickKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("!")})
	want("second!")
	press(tea.KeyShiftUp)
	want("first")
	press(tea.KeyShiftUp)
	want("first")
	press(tea.KeyShiftDown)
	press(tea.KeyShiftDown)
	press(tea.KeyShiftDown)
	want("my draft")
	if m.errBar.text != "" {
		t.Fatalf("the walk reported %q", m.errBar.text)
	}
}

func TestQuickPromptHistoryEmptyDoesNothing(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	createSession(t, m, "target", t.TempDir(), "")
	m.selectSessionRow(t, "target")
	m.openQuickMode()
	m.quick().Input.SetValue("draft")
	for _, key := range []tea.KeyType{tea.KeyShiftUp, tea.KeyShiftDown} {
		_, cmd := m.handleQuickKey(tea.KeyMsg{Type: key})
		if cmd != nil {
			m.applyTestMsg(t, cmd())
		}
	}
	if got := m.quick().Input.Value(); got != "draft" {
		t.Fatalf("prompt is %q", got)
	}
}

func TestQuickPromptHistoryPickMovesTheWalk(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	createSession(t, m, "target", t.TempDir(), "")
	m.selectSessionRow(t, "target")
	for _, text := range []string{"first", "second", "third"} {
		if err := m.services.store.RecordPrompt(text, true); err != nil {
			t.Fatal(err)
		}
	}
	m.openQuickMode()
	m.quick().Input.SetValue("my draft")
	press := func(msg tea.KeyMsg) {
		t.Helper()
		_, cmd := m.handleQuickKey(msg)
		if cmd != nil {
			m.applyTestMsg(t, cmd())
		}
	}
	want := func(text string) {
		t.Helper()
		if got := m.quick().Input.Value(); got != text {
			t.Fatalf("prompt is %q, want %q", got, text)
		}
	}
	pick := func(downs int) {
		t.Helper()
		press(tea.KeyMsg{Type: tea.KeyCtrlP})
		for range downs {
			press(tea.KeyMsg{Type: tea.KeyDown})
		}
		press(tea.KeyMsg{Type: tea.KeyEnter})
	}
	pick(2)
	want("first")
	press(tea.KeyMsg{Type: tea.KeyShiftUp})
	want("first")
	press(tea.KeyMsg{Type: tea.KeyShiftDown})
	want("second")
	pick(0)
	want("third")
	press(tea.KeyMsg{Type: tea.KeyShiftUp})
	want("second")
	press(tea.KeyMsg{Type: tea.KeyShiftDown})
	press(tea.KeyMsg{Type: tea.KeyShiftDown})
	want("my draft")
}
