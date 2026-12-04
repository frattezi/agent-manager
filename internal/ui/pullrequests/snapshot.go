// Package pullrequests reads Fractory's Pull Request Snapshots: one JSON file
// per GitHub Project, written by Fractory and only read here. The shape is the
// zod schema in frattezi/fractory, src/contracts/pull-request-snapshot.ts.
package pullrequests

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// SnapshotVersion is the only snapshot version this reader understands.
const SnapshotVersion = 1

// Snapshot is what the forge said about a Project's Followed Pull Requests at
// one moment.
type Snapshot struct {
	Version int `json:"version"`
	// Repo is the Project, owner/name.
	Repo                string        `json:"repo"`
	TakenAt             time.Time     `json:"takenAt"`
	TickIntervalSeconds int           `json:"tickIntervalSeconds"`
	PullRequests        []PullRequest `json:"pullRequests"`
}

// PullRequest is one Followed Pull Request.
type PullRequest struct {
	URL             string   `json:"url"`
	Number          int      `json:"number"`
	Title           string   `json:"title"`
	AuthorLogin     string   `json:"authorLogin"`
	OwnerIsAuthor   bool     `json:"ownerIsAuthor"`
	ReviewRequested bool     `json:"reviewRequested"`
	HeadBranch      string   `json:"headBranch"`
	BaseBranch      string   `json:"baseBranch"`
	Draft           bool     `json:"draft"`
	Mergeable       string   `json:"mergeable"`
	Checks          string   `json:"checks"`
	FailingChecks   []string `json:"failingChecks"`
	// ReviewDecision is empty when the schema omits it.
	ReviewDecision     string `json:"reviewDecision"`
	UnresolvedThreads  int    `json:"unresolvedThreads"`
	OutdatedThreads    int    `json:"outdatedThreads"`
	PendingDraftReview bool   `json:"pendingDraftReview"`
	// UpdatedAt is when the forge last changed the pull request; zero when
	// the snapshot omits it.
	UpdatedAt time.Time `json:"updatedAt"`
}

// Name is the Project's name without its owner: the part a local checkout's
// directory carries.
func (s Snapshot) Name() string { return NameOf(s.Repo) }

// NameOf is the part of an owner/name after the slash.
func NameOf(repo string) string { return repo[strings.LastIndex(repo, "/")+1:] }

// Parse decodes one snapshot, refusing another version.
func Parse(data []byte) (Snapshot, error) {
	var s Snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return Snapshot{}, err
	}
	if s.Version != SnapshotVersion {
		return Snapshot{}, fmt.Errorf("pull request snapshot version %d is not %d", s.Version, SnapshotVersion)
	}
	if s.Repo == "" || s.TakenAt.IsZero() {
		return Snapshot{}, fmt.Errorf("pull request snapshot names no repo or no instant")
	}
	return s, nil
}
