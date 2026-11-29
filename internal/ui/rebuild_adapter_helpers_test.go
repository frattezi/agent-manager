package ui

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/rebuild"
)

// rebuildStubs records what the Rebuild asked of its steps.
type rebuildStubs struct {
	calls    []string
	buildErr error
	// fetchErr fails the fetch; noRemote leaves no origin/main to read;
	// foreign says the running binary was not built from the checkout.
	fetchErr error
	noRemote bool
	foreign  bool
	// behind is what the local read of origin/main answers.
	behind int
	// building, when set, is entered by the build, which then waits for
	// release or for its context to end.
	building chan struct{}
	release  chan struct{}
}

func (s *rebuildStubs) steps() rebuild.Steps {
	return rebuild.Steps{
		Fetch:    func(context.Context, string) error { s.calls = append(s.calls, "fetch"); return s.fetchErr },
		Produced: func(string, string) bool { return !s.foreign },
		Behind:   func(string, string) (int, bool) { return s.behind, true },
		Inspect: func(dir string) (rebuild.Checkout, error) {
			s.calls = append(s.calls, "inspect")
			return rebuild.Checkout{Repo: dir, Branch: "feature", Commit: "abc1234", Dirty: true, Stamp: "0.40.0-2-gabc1234-dirty"}, nil
		},
		Remote: func(dir string) (rebuild.Checkout, error) {
			if s.noRemote {
				return rebuild.Checkout{}, errors.New("unknown revision origin/main")
			}
			return rebuild.Checkout{
				Repo: dir, Branch: "origin/main", Origin: "git@example.com:owner/fork.git", Commit: "def5678",
				Subject: "fix the thing", Stamp: "0.40.0-3-gdef5678", Fetched: time.Now().Add(-5 * time.Minute),
			}, nil
		},
		Export: func(_, _, dest string) error {
			s.calls = append(s.calls, "export")
			return os.WriteFile(filepath.Join(dest, "main.go"), nil, 0o644)
		},
		Build: func(ctx context.Context, _, stamp, output string, stdout, _ io.Writer) error {
			s.calls = append(s.calls, "build")
			io.WriteString(stdout, "go build -o x .\ncompiling the world\n")
			if s.building != nil {
				close(s.building)
				select {
				case <-s.release:
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			if s.buildErr != nil {
				return s.buildErr
			}
			return os.WriteFile(output, []byte("new build "+stamp), 0o755)
		},
		Version: func(string) (string, error) { s.calls = append(s.calls, "version"); return "0.40.0-3-gdef5678", nil },
		Install: func(staged, target string) error {
			s.calls = append(s.calls, "install")
			data, err := os.ReadFile(staged)
			if err != nil {
				return err
			}
			return os.WriteFile(target, data, 0o755)
		},
	}
}

// rebuildModel is a model whose Rebuild runs against the stubs and replaces a
// binary in a temporary directory.
func rebuildModel(t *testing.T, checkout string) (*Model, *rebuildStubs, string) {
	t.Helper()
	m := buildModel(t)
	m.layout.width, m.layout.height = 120, 40
	target := filepath.Join(t.TempDir(), "agent-manager")
	if err := os.WriteFile(target, []byte("old build"), 0o755); err != nil {
		t.Fatal(err)
	}
	stubs := &rebuildStubs{}
	m.services.rebuildSteps = stubs.steps
	m.services.rebuildTarget = func() (string, error) { return target, nil }
	m.services.configDir = t.TempDir()
	m.release.Version = "0.39.0"
	m.workspace.rebuildCheckout = checkout
	if checkout == "" {
		m.workspace.rebuildCheckout = ""
	}
	return m, stubs, target
}

var errBuild = errors.New("exit status 1")
