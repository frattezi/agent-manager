package worktrees

import (
	"errors"
	"testing"
	"time"
)

type fakeGit struct {
	listed  map[string][]Entry
	dirty   map[string]bool
	missing map[string]bool
	failing map[string]bool
}

func (f fakeGit) List(root string) ([]Entry, error) {
	if f.failing[root] {
		return nil, errors.New("cannot read")
	}
	return f.listed[root], nil
}

func (f fakeGit) Dirty(dir string) (bool, error) {
	if f.missing[dir] {
		return false, errors.New("no such directory")
	}
	return f.dirty[dir], nil
}

func (f fakeGit) Remove(root, path string) error { return nil }

func TestAReadingListsLinkedWorktreesAndTheirCleanliness(t *testing.T) {
	now := time.Now()
	git := fakeGit{
		listed: map[string][]Entry{"/r": {{Path: "/r", Branch: "main"}, {Path: "/w/a", Branch: "a"}, {Path: "/w/b", Branch: "b"}, {Path: "/w/gone", Branch: "g"}}},
		dirty:  map[string]bool{"/w/b": true}, missing: map[string]bool{"/w/gone": true},
	}
	got, _ := ReadRequest{Repos: []string{"/r"}, Now: now}.Run(Services{Git: git})
	reading := got.(Readings)["/r"]
	if reading.Old || !reading.At.Equal(now) || len(reading.Entries) != 2 {
		t.Fatalf("reading = %+v", reading)
	}
	if entry, ok := reading.Has("/w/b"); !ok || !entry.Dirty {
		t.Fatalf("b = %+v, %v", entry, ok)
	}
	if _, ok := reading.Has("/w/gone"); ok {
		t.Fatal("a worktree missing on disk was listed")
	}
}

func TestARepositoryThatCannotBeReadKeepsItsPreviousReadingAsOld(t *testing.T) {
	before := time.Now().Add(-time.Minute)
	previous := Readings{"/r": {Entries: []Entry{{Path: "/w/a", Branch: "a"}}, At: before}}
	got, _ := ReadRequest{Repos: []string{"/r"}, Previous: previous, Now: time.Now()}.Run(Services{Git: fakeGit{failing: map[string]bool{"/r": true}}})
	reading := got.(Readings)["/r"]
	if !reading.Old || !reading.At.Equal(before) || len(reading.Entries) != 1 {
		t.Fatalf("reading = %+v", reading)
	}
}
