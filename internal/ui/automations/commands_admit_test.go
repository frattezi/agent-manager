package automations

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdmitRefusesAnEntryPointFractoryWouldRefuse(t *testing.T) {
	for name, tc := range map[string]struct {
		entry string
		want  string
	}{
		"slash command": {"/accountant-documents", "slash command"},
		"absolute":      {"/etc/scripts/run.sh", "absolute path"},
		"escapes":       {"../outside.sh", "escapes the repository"},
		"missing":       {"scripts/gone.sh", "is not a file"},
		"directory":     {"scripts", "is not a file"},
	} {
		t.Run(name, func(t *testing.T) {
			config := commandConfig(t)
			config.Entry = tc.entry
			err := config.Admit(nil)
			if fieldOf(err) != "entryPoint" || !strings.Contains(err.Error(), tc.want) ||
				!strings.Contains(err.Error(), "relative to the repository") {
				t.Fatalf("Admit(%q) = %v", tc.entry, err)
			}
		})
	}
	if err := commandConfig(t).Admit(nil); err != nil {
		t.Fatalf("a committed file was refused: %v", err)
	}
}

func writeFactoryConfig(t *testing.T, body string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("FRACTORY_HOME", home)
	if err := os.WriteFile(filepath.Join(home, "config.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAdmitRefusesARepositoryTheFactoryDoesNotList(t *testing.T) {
	config := commandConfig(t)
	writeFactoryConfig(t, `{"repos":["`+config.RepoPath+`"]}`)
	if err := config.Admit(nil); err != nil {
		t.Fatalf("a configured repository was refused: %v", err)
	}

	other := config
	other.RepoPath = strings.ToUpper(config.RepoPath)
	err := other.Admit(nil)
	if fieldOf(err) != "repoPath" || !strings.Contains(err.Error(), config.RepoPath) {
		t.Fatalf("Admit with another case = %v; want a repoPath refusal naming the configured repository", err)
	}
}

func TestAdmitFallsBackToTheRepositoryCheckWhenTheFactoryConfigIsUnreadable(t *testing.T) {
	config := commandConfig(t)
	for name, body := range map[string]string{"malformed": `{`, "no repos": `{}`} {
		t.Run(name, func(t *testing.T) {
			writeFactoryConfig(t, body)
			if err := config.Admit(nil); err != nil {
				t.Fatalf("Admit = %v", err)
			}
		})
	}
	t.Run("absent", func(t *testing.T) {
		t.Setenv("FRACTORY_HOME", t.TempDir())
		if err := config.Admit(nil); err != nil {
			t.Fatalf("Admit = %v", err)
		}
		config.RepoPath = t.TempDir()
		if fieldOf(config.Admit(nil)) != "repoPath" {
			t.Fatal("the .fractory.json check no longer decides")
		}
	})
}
