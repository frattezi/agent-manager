package git

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirtyAndRemoveWorktreeRefuseToLoseUncommittedWork(t *testing.T) {
	driver, dir := testRepo(t)
	write(t, dir, "a.go", "package a\n")
	commit(t, dir, "init")
	linked := filepath.Join(t.TempDir(), "linked")
	gitIn(t, dir, "worktree", "add", "-q", "-b", "feature", linked)

	if dirty, err := driver.Dirty(linked); err != nil || dirty {
		t.Fatalf("clean worktree: dirty = %v, err = %v", dirty, err)
	}
	write(t, linked, "scratch.txt", "work\n")
	if dirty, err := driver.Dirty(linked); err != nil || !dirty {
		t.Fatalf("worktree with an untracked file: dirty = %v, err = %v", dirty, err)
	}
	if err := driver.RemoveWorktree(dir, linked); err == nil {
		t.Fatal("a dirty worktree was removed")
	}
	if err := os.Remove(filepath.Join(linked, "scratch.txt")); err != nil {
		t.Fatal(err)
	}
	if err := driver.RemoveWorktree(dir, linked); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(linked); !os.IsNotExist(err) {
		t.Fatalf("worktree still on disk: %v", err)
	}
}
