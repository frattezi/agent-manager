package pullrequests

import "testing"

// The fixture copies the field names of the zod schema in frattezi/fractory,
// src/contracts/pull-request-snapshot.ts.
const fixture = `{
  "version": 1,
  "repo": "frattezi/agent-manager",
  "takenAt": "2026-11-29T12:00:00.000Z",
  "tickIntervalSeconds": 60,
  "pullRequests": [{
    "url": "https://github.com/frattezi/agent-manager/pull/7",
    "number": 7, "title": "Fix the rail", "authorLogin": "octo", "ownerIsAuthor": false,
    "reviewRequested": true, "headBranch": "octo/fix", "baseBranch": "main", "draft": false,
    "mergeable": "mergeable", "checks": "failing", "failingChecks": ["lint", "test"],
    "unresolvedThreads": 2, "outdatedThreads": 1, "pendingDraftReview": false
  }]
}`

func TestParseReadsTheSchemaFieldsAndRefusesAnotherVersion(t *testing.T) {
	t.Parallel()
	s, err := Parse([]byte(fixture))
	if err != nil {
		t.Fatal(err)
	}
	pr := s.PullRequests[0]
	if s.Name() != "agent-manager" || pr.Number != 7 || pr.ReviewDecision != "" || len(pr.FailingChecks) != 2 || MarkOf(pr) != Failing {
		t.Fatalf("snapshot = %+v", s)
	}
	if _, err := Parse([]byte(`{"version":2,"repo":"a/b","takenAt":"2026-11-29T12:00:00Z","tickIntervalSeconds":60,"pullRequests":[]}`)); err == nil {
		t.Fatal("parsed another version")
	}
}
