package read

import (
	"os"
	"path/filepath"
	"testing"
)

const fixture = `{"version":1,"repo":"frattezi/agent-manager","takenAt":"2026-11-29T12:00:00.000Z","tickIntervalSeconds":60,"pullRequests":[]}`

func TestLoadReadsSnapshotsAndSkipsWhatDoesNotParse(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("frattezi__agent-manager.json", fixture)
	write("broken.json", "{")
	write("future.json", `{"version":2,"repo":"a/b","takenAt":"2026-11-29T12:00:00Z","tickIntervalSeconds":60,"pullRequests":[]}`)
	got := Load(dir)
	if len(got) != 1 || got[0].Repo != "frattezi/agent-manager" {
		t.Fatalf("Load = %+v", got)
	}
}

func TestConfiguredReposReadsFractoryConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("FRACTORY_HOME", home)
	if err := os.WriteFile(filepath.Join(home, "config.json"), []byte(`{"repos":["/work/a","/work/b"],"maxConcurrentRuns":3}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := ConfiguredRepos(); len(got) != 2 || got[1].Path != "/work/b" {
		t.Fatalf("ConfiguredRepos = %v", got)
	}
}
