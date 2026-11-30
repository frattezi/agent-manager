// Package tickets reads Fractory's Ticket Snapshots: one JSON document per
// managed Project, written by Fractory and only read here. The shape is the
// zod schema in frattezi/fractory, src/contracts/.
package tickets

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"
)

// SnapshotVersion is the only snapshot version this reader understands.
const SnapshotVersion = 1

// Fractory's Ticket statuses, in the order a Ticket moves through them.
var Statuses = []string{"backlog", "ready", "in_progress", "in_review", "done"}

// Snapshot is what the ticket source said about a Project's Tickets at one
// moment.
type Snapshot struct {
	Version int `json:"version"`
	// RepoPath is the absolute checkout the Project is named from.
	RepoPath string `json:"repoPath"`
	// UpdatedAt is when Tickets was last read from the source successfully.
	UpdatedAt time.Time `json:"updatedAt"`
	// ReadFailure is set only while a failed read is newer than UpdatedAt;
	// Tickets then still holds the previous list.
	ReadFailure *ReadFailure `json:"readFailure"`
	Tickets     []Ticket     `json:"tickets"`
}

// ReadFailure is the most recent read that failed.
type ReadFailure struct {
	At      time.Time `json:"at"`
	Message string    `json:"message"`
}

// Ticket is one Ticket as the ticket source held it.
type Ticket struct {
	Ref       string    `json:"ref"`
	Title     string    `json:"title"`
	URL       string    `json:"url"`
	Status    string    `json:"status"`
	UpdatedAt time.Time `json:"updatedAt"`
	BlockedBy []string  `json:"blockedBy"`
	// Parent is empty for a Ticket with none; it may name a Ticket the
	// snapshot does not carry.
	Parent string `json:"parent"`
}

// Name is the Project's name: its checkout's directory, the way a Run's is.
func (s Snapshot) Name() string { return filepath.Base(s.RepoPath) }

// Counts is how many Tickets stand at each of Statuses, in that order.
func (s Snapshot) Counts() [5]int {
	var counts [5]int
	for _, t := range s.Tickets {
		for i, status := range Statuses {
			if t.Status == status {
				counts[i]++
			}
		}
	}
	return counts
}

// Parse decodes one snapshot, refusing another version and a document that
// lacks what the views key on.
func Parse(data []byte) (Snapshot, error) {
	var s Snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return Snapshot{}, err
	}
	if s.Version != SnapshotVersion {
		return Snapshot{}, fmt.Errorf("ticket snapshot version %d is not %d", s.Version, SnapshotVersion)
	}
	if s.RepoPath == "" {
		return Snapshot{}, fmt.Errorf("ticket snapshot names no repoPath")
	}
	if s.UpdatedAt.IsZero() {
		return Snapshot{}, fmt.Errorf("ticket snapshot names no updatedAt")
	}
	for i, t := range s.Tickets {
		if t.Ref == "" {
			return Snapshot{}, fmt.Errorf("ticket %d has no ref", i)
		}
		if !knownStatus(t.Status) {
			return Snapshot{}, fmt.Errorf("ticket %s has status %q, not one of %v", t.Ref, t.Status, Statuses)
		}
	}
	return s, nil
}

func knownStatus(status string) bool {
	for _, s := range Statuses {
		if s == status {
			return true
		}
	}
	return false
}

// StaleAfter is how old a reading may be before acting on it would mislead.
// The snapshot carries no tick interval, so this is a fixed ceiling; a
// contract field for the interval would replace it.
const StaleAfter = 15 * time.Minute

// Stale reports whether s is old enough to mislead, or its latest read failed.
func Stale(s Snapshot, now time.Time) bool {
	return s.ReadFailure != nil || now.Sub(s.UpdatedAt) > StaleAfter
}

// Age words how long ago the snapshot was taken: 40s, 12m, 3h, 2d.
func Age(s Snapshot, now time.Time) string {
	d := max(now.Sub(s.UpdatedAt), 0)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}
