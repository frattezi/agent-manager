// Package read finds and reads Fractory's Pull Request Snapshots on disk.
package read

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/YoanWai/agent-manager/internal/fractoryhome"
	"github.com/YoanWai/agent-manager/internal/ui/pullrequests"
)

// Dir is `$FRACTORY_HOME/pull-requests`, empty when the home does not resolve.
func Dir() string { return fractoryhome.Sub("pull-requests") }

// Load reads every snapshot in dir. A file that does not parse is skipped: the
// Project reads as unknown, never as holding nothing.
func Load(dir string) []pullrequests.Snapshot {
	if dir == "" {
		return nil
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil
	}
	var out []pullrequests.Snapshot
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		if s, err := pullrequests.Parse(data); err == nil {
			out = append(out, s)
		}
	}
	return out
}

// Checkout is a repository the factory manages on this machine: where it is
// checked out, and the owner/name its own .fractory.json gives it. Repo is
// empty when the file does not name one.
type Checkout struct {
	Path string
	Repo string
}

// ConfiguredRepos are the checkouts in Fractory's config.json, the Projects
// the factory manages; empty when the file is absent or unreadable.
func ConfiguredRepos() []Checkout {
	path := fractoryhome.Sub("config.json")
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var config struct {
		Repos []string `json:"repos"`
	}
	if json.Unmarshal(data, &config) != nil {
		return nil
	}
	out := make([]Checkout, len(config.Repos))
	for i, repo := range config.Repos {
		out[i] = Checkout{Path: repo, Repo: RepoOf(repo)}
	}
	return out
}

// RepoOf is the `ticketSource.repo` of the checkout's `.fractory.json`, empty
// when the file is missing, malformed or names none.
func RepoOf(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, ".fractory.json"))
	if err != nil {
		return ""
	}
	var config struct {
		TicketSource struct {
			Repo string `json:"repo"`
		} `json:"ticketSource"`
	}
	if json.Unmarshal(data, &config) != nil {
		return ""
	}
	return config.TicketSource.Repo
}
