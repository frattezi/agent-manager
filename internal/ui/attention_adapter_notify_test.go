package ui

import (
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/notify"
	"github.com/YoanWai/agent-manager/internal/store"
	"github.com/YoanWai/agent-manager/internal/ui/pullrequests"
	uirail "github.com/YoanWai/agent-manager/internal/ui/rail"
	uisurfaces "github.com/YoanWai/agent-manager/internal/ui/surfaces"
)

func TestAttentionAlertsFireOnTransitionsOnly(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	const (
		passing  = ""
		failing  = `,"checks":"failing","failingChecks":["unit"]`
		conflict = `,"mergeable":"conflicting"`
	)
	step := func(prExtra, automation string, asking bool) []notify.Event {
		loadPullRequests(t, m, nil, prSnapshot(t, "frattezi/agent-manager", prNow.Add(-time.Minute), prJSON(12, "Build", "red", prExtra)))
		m.workspace.automations.shown = []uirail.Automation{{ID: "a1", Name: "weekly", LastStatus: automation, Last: "failed"}}
		m.workspace.sessions = []store.Session{{ID: "s1", Name: "fix"}}
		var stored []uisurfaces.Stored
		if asking {
			stored = []uisurfaces.Stored{{ID: "x", SessionID: "s1", PublishedAt: time.Now()}}
		}
		m.workspace.surfaces.inbox = uisurfaces.NewInbox(stored)
		return m.attentionAlertEvents()
	}
	// The first look is the baseline, even with everything already red.
	if got := step(failing, "failed", true); len(got) != 0 {
		t.Fatalf("first look raised %v", got)
	}
	if got := step(failing, "failed", true); len(got) != 0 {
		t.Fatalf("unchanged look raised %v", got)
	}
	// Clear, then each kind newly goes wrong: one banner apiece.
	if got := step(passing, "succeeded", false); len(got) != 0 {
		t.Fatalf("recovery raised %v", got)
	}
	got := step(failing, "failed", true)
	if len(got) != 3 || got[0].Kind != notify.Errored || got[1].ID != "a1" || got[2].Kind != notify.Waiting || got[2].ID != "s1" {
		t.Fatalf("transitions = %v", got)
	}
	// Failing to conflicting is a new transition; staying conflicting is not.
	if got := step(conflict, "failed", true); len(got) != 1 {
		t.Fatalf("conflict raised %v", got)
	}
	if got := step(conflict, "failed", true); len(got) != 0 {
		t.Fatalf("repeat raised %v", got)
	}
}

func TestAttentionAlertsSkipAHiddenPullRequest(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	load := func(extra string) []notify.Event {
		snapshot := prSnapshot(t, "frattezi/agent-manager", prNow.Add(-time.Minute), prJSON(12, "Build", "red", extra))
		m.applyTestMsg(t, pullRequestsLoadedMsg{pullRequestsState{snapshots: []pullrequests.Snapshot{snapshot}, hidden: map[string]bool{redURL: true}, now: prNow}})
		return m.attentionAlertEvents()
	}
	load("")
	got := load(`,"checks":"failing","failingChecks":["unit"]`)
	if len(got) != 0 {
		t.Fatalf("hidden pull request raised %v", got)
	}
}
