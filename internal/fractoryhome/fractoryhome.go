// Package fractoryhome resolves the directory Fractory keeps its state in,
// so every reader and writer of that state agrees on where it is.
package fractoryhome

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Dir is $FRACTORY_HOME, else ~/.fractory; empty when neither resolves.
func Dir() string {
	if home := os.Getenv("FRACTORY_HOME"); home != "" {
		return home
	}
	user, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(user, ".fractory")
}

// Sub is name under Dir; empty when Dir is.
func Sub(name string) string {
	home := Dir()
	if home == "" {
		return ""
	}
	return filepath.Join(home, name)
}

// Repos are the repositories in config.json's `repos`, as written; empty when
// the file is absent or unreadable.
func Repos() []string {
	path := Sub("config.json")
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
