// Package worktrees is what the manager knows of the worktrees a repository
// has open: one `git worktree list` per repository per poll, each worktree's
// cleanliness, and the removal of one the owner confirmed.
package worktrees

import (
	"path/filepath"
	"time"
)

// Entry is one worktree as the repository lists it.
type Entry struct {
	Path   string
	Branch string
	Dirty  bool
}

// Reading is a repository's worktrees at one instant. Old says the last
// attempt to read it failed, so Entries and At are from an earlier one.
type Reading struct {
	Entries []Entry
	At      time.Time
	Old     bool
}

// Readings are the repositories' readings, by repository path.
type Readings map[string]Reading

// Has reports whether the repository lists a worktree at path.
func (r Reading) Has(path string) (Entry, bool) {
	path = filepath.Clean(path)
	for _, entry := range r.Entries {
		if filepath.Clean(entry.Path) == path {
			return entry, true
		}
	}
	return Entry{}, false
}

// Git is what a reading and a removal ask of the repository.
type Git interface {
	List(root string) ([]Entry, error)
	Dirty(dir string) (bool, error)
	Remove(root, path string) error
}

// Services is what the requests run against.
type Services struct{ Git Git }

// ReadRequest reads each repository once. Previous keeps what a repository
// that cannot be read last said; the request only reads it.
type ReadRequest struct {
	Repos    []string
	Previous Readings
	Now      time.Time
}

func (ReadRequest) EffectName() string { return "worktrees read" }

// Run returns the Readings of Repos. A worktree whose directory cannot be
// read is not listed: it is gone from disk, whatever the repository still
// remembers of it.
func (r ReadRequest) Run(services Services) (any, error) {
	out := Readings{}
	for _, repo := range r.Repos {
		listed, err := services.Git.List(repo)
		if err != nil {
			previous := r.Previous[repo]
			previous.Old = true
			out[repo] = previous
			continue
		}
		reading := Reading{At: r.Now}
		for _, entry := range listed {
			if filepath.Clean(entry.Path) == filepath.Clean(repo) {
				continue
			}
			dirty, err := services.Git.Dirty(entry.Path)
			if err != nil {
				continue
			}
			entry.Dirty = dirty
			reading.Entries = append(reading.Entries, entry)
		}
		out[repo] = reading
	}
	return out, nil
}

// RemoveRequest removes one worktree the owner confirmed.
type RemoveRequest struct {
	Repo string
	Path string
}

func (RemoveRequest) EffectName() string { return "worktree remove" }

func (r RemoveRequest) Run(services Services) (any, error) {
	return nil, services.Git.Remove(r.Repo, r.Path)
}
