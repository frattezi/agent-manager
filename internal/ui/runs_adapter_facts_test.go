package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestTildePathAndMiddleEllipsis(t *testing.T) {
	t.Parallel()
	if got := tildePath("/Users/me/Work/x", "/Users/me"); got != "~/Work/x" {
		t.Fatalf("tildePath = %q", got)
	}
	if got := tildePath("/Users/mex/Work", "/Users/me"); got != "/Users/mex/Work" {
		t.Fatalf("tildePath crossed a name boundary: %q", got)
	}
	for _, width := range []int{5, 12, 20, 33} {
		got := middleEllipsis("~/Work/プロジェクト/fractory-423-keep-the-export-state", width)
		if w := ansi.StringWidth(got); w > width || !strings.Contains(got, "…") {
			t.Fatalf("width %d: %q is %d cells", width, got, w)
		}
	}
}

func TestRunFactsAreAlignedOneLinersAtEveryWidth(t *testing.T) {
	t.Parallel()
	for _, width := range []int{100, 60} {
		m := buildModel(t)
		list := testRuns()
		list[0].WorktreePath = "/Users/someone/Work/プロジェクト/.sandcastle/worktrees/fractory-423-keep-the-export-state-on-the-server-mark"
		list[0].LogPath = "/tmp/ログ/720a9746-ea21-4909-a4de-662936ff84fa.log"
		loadRuns(t, m, list)
		selectRun(t, m, "r1")
		text := runDetailText(t, m, width)
		joined := strings.Join(text, "\n")
		if strings.Contains(joined, "Status ") {
			t.Fatalf("width %d: Status fact still drawn:\n%s", width, joined)
		}
		if strings.Contains(joined, "Title ") {
			t.Fatalf("width %d: Title fact drawn for a Run that leads with its title:\n%s", width, joined)
		}
		worktree := lineIndex(t, text, "Worktree")
		branch := lineIndex(t, text, "Branch")
		if strings.Index(text[worktree], "…") < 0 || strings.Index(text[worktree], "Worktree ") != strings.Index(text[branch], "Branch   ") {
			t.Fatalf("width %d: worktree not shortened on one aligned line:\n%s", width, joined)
		}
		if lineIndex(t, text, "Log") != worktree+1 {
			t.Fatalf("width %d: log fact wrapped:\n%s", width, joined)
		}
	}
}
