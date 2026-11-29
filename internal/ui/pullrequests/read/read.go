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

// ConfiguredRepos are the repository paths in Fractory's config.json, the
// Projects the factory manages; empty when the file is absent or unreadable.
func ConfiguredRepos() []string {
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
	return config.Repos
}
