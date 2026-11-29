package pullrequests

import (
	"testing"
	"time"
)

func TestMarkOfPicksTheMostUrgentState(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		pr   PullRequest
		want Mark
	}{
		{"failing beats conflict, review and running", PullRequest{Checks: "failing", Mergeable: "conflicting", ReviewRequested: true}, Failing},
		{"conflict beats needs you", PullRequest{Checks: "pending", Mergeable: "conflicting", ReviewRequested: true}, Conflict},
		{"review requested", PullRequest{Checks: "passing", Mergeable: "mergeable", ReviewRequested: true}, NeedsYou},
		{"changes requested on own", PullRequest{OwnerIsAuthor: true, Checks: "passing", ReviewDecision: "changes-requested"}, NeedsYou},
		{"changes requested on another's is not the owner's to fix", PullRequest{Checks: "passing", ReviewDecision: "changes-requested"}, Ready},
		{"pending draft review", PullRequest{Checks: "none", PendingDraftReview: true}, NeedsYou},
		{"needs you beats running", PullRequest{Checks: "pending", ReviewRequested: true}, NeedsYou},
		{"running", PullRequest{OwnerIsAuthor: true, Checks: "pending", Mergeable: "unknown"}, Running},
		{"ready", PullRequest{OwnerIsAuthor: true, Checks: "passing", Mergeable: "mergeable", ReviewDecision: "approved"}, Ready},
		{"draft with passing checks is quiet", PullRequest{OwnerIsAuthor: true, Checks: "passing", Draft: true}, Quiet},
		{"no checks is quiet", PullRequest{OwnerIsAuthor: true, Checks: "none"}, Quiet},
	}
	for _, tt := range tests {
		if got := MarkOf(tt.pr); got != tt.want {
			t.Errorf("%s: MarkOf = %s, want %s", tt.name, got.Label(), tt.want.Label())
		}
	}
}

func TestMarkOrderRunsMostUrgentFirst(t *testing.T) {
	t.Parallel()
	want := []string{"failing", "conflict", "needs you", "running", "ready", "quiet"}
	for i, mark := range Marks {
		if mark.Label() != want[i] {
			t.Fatalf("Marks[%d] = %q, want %q", i, mark.Label(), want[i])
		}
	}
	if Failing.Glyph(false) != "X" {
		t.Fatalf("basic failing glyph = %q, want X", Failing.Glyph(false))
	}
}

func TestStaleIsOlderThanThreeTicks(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		age   time.Duration
		stale bool
	}{
		{0, false},
		{3*time.Minute - time.Second, false},
		{3 * time.Minute, false},
		{3*time.Minute + time.Second, true},
		{time.Hour, true},
	}
	for _, tt := range tests {
		s := Snapshot{TakenAt: now.Add(-tt.age), TickIntervalSeconds: 60}
		if got := Stale(s, now); got != tt.stale {
			t.Errorf("age %s: Stale = %v, want %v", tt.age, got, tt.stale)
		}
	}
}

func TestAgeWordsTheLargestUnit(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	for age, want := range map[time.Duration]string{40 * time.Second: "40s", 12 * time.Minute: "12m", 3 * time.Hour: "3h", 50 * time.Hour: "2d"} {
		if got := Age(Snapshot{TakenAt: now.Add(-age)}, now); got != want {
			t.Errorf("Age(%s) = %q, want %q", age, got, want)
		}
	}
}
