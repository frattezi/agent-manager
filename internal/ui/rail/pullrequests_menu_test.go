package rail

import (
	"slices"
	"testing"
)

func TestPullRequestRowMenuOffersOpenAndCopy(t *testing.T) {
	model := New(nil)
	model.Reconcile(Snapshot{PullRequests: []PRProject{{Name: "o/r", PullRequests: []PullRequest{{URL: "u", Number: 1}}}}})
	if got := menuLabels(model, Selection{Kind: PullRequestRow, Project: "o/r", PullRequest: "u"}); !slices.Equal(got, []string{"Open in browser", "Copy URL"}) {
		t.Fatalf("pull request menu = %v", got)
	}
}
