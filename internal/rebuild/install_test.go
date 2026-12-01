package rebuild

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestInstallPathsKeepsTheOrderAndRefusesARelativeEntry(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory")
	}
	absolute := filepath.Join(t.TempDir(), "fractory-manager")
	paths, err := InstallPaths(" " + absolute + " ,~/bin/agent-manager,\n" + absolute + ",")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{absolute, filepath.Join(home, "bin", "agent-manager")}
	if len(paths) != len(want) {
		t.Fatalf("paths %v, want %v", paths, want)
	}
	for i := range want {
		if paths[i] != want[i] {
			t.Fatalf("paths %v, want %v", paths, want)
		}
	}

	paths, err = InstallPaths("bin/agent-manager," + absolute)
	if err == nil || !strings.Contains(err.Error(), "bin/agent-manager") {
		t.Fatalf("a relative entry gave %v", err)
	}
	if len(paths) != 1 || paths[0] != absolute {
		t.Fatalf("the absolute entry was dropped with the relative one: %v", paths)
	}
}

func TestRunInstallsTheSameBuildToEveryInstallPath(t *testing.T) {
	var out bytes.Buffer
	steps, calls := stubSteps(nil)
	req := request(t, &out)
	dir := t.TempDir()
	existing := filepath.Join(dir, "fractory-manager")
	writeBinary(t, existing, "old copy", time.Now().Add(-time.Hour))
	fresh := filepath.Join(dir, "agent-manager")
	// The target among the paths is installed once, not twice.
	req.Installs = []string{existing, fresh, req.Target}

	result, err := Run(steps, req)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Copies) != 2 {
		t.Fatalf("copies %+v", result.Copies)
	}
	for _, path := range []string{existing, fresh} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != "new build "+result.Version {
			t.Fatalf("%s holds %q", path, data)
		}
		if info, _ := os.Stat(path); info.Mode().Perm() != 0o755 {
			t.Fatalf("%s mode %v", path, info.Mode())
		}
		if !strings.Contains(out.String(), path) {
			t.Fatalf("the output does not name %s:\n%s", path, out.String())
		}
	}
	if installs := strings.Count(strings.Join(*calls, " "), "install"); installs != 3 {
		t.Fatalf("installs %v", *calls)
	}
}

func TestRunStandsWhenAnInstallPathCannotBeWritten(t *testing.T) {
	var out bytes.Buffer
	steps, _ := stubSteps(nil)
	req := request(t, &out)
	// A path inside a file is not a directory, so the copy cannot land.
	blocked := filepath.Join(req.Target, "agent-manager")
	good := filepath.Join(t.TempDir(), "fractory-manager")
	req.Installs = []string{blocked, good}
	var failed []Event
	req.Progress = func(e Event) {
		if e.Phase == PhaseCopy && e.State != Running {
			failed = append(failed, e)
		}
	}

	result, err := Run(steps, req)
	if err != nil {
		t.Fatalf("a failed copy failed the rebuild: %v", err)
	}
	if installed, _ := os.ReadFile(req.Target); string(installed) != "new build "+result.Version {
		t.Fatalf("the target holds %q", installed)
	}
	if data, _ := os.ReadFile(good); string(data) != "new build "+result.Version {
		t.Fatalf("the writable path holds %q", data)
	}
	copyErr := CopyErr(result.Copies)
	if copyErr == nil || !strings.Contains(copyErr.Error(), blocked) {
		t.Fatalf("the blocked path is not reported: %v", copyErr)
	}
	if CopyFact(result.Copies) != filepath.Base(good) {
		t.Fatalf("the fact names %q", CopyFact(result.Copies))
	}
	if len(failed) != 1 || failed[0].State != Failed || failed[0].Err == nil {
		t.Fatalf("the copies phase reported %+v", failed)
	}
}

func TestRunReportsNoCopiesPhaseWithoutInstallPaths(t *testing.T) {
	var out bytes.Buffer
	steps, _ := stubSteps(nil)
	req := request(t, &out)
	var phases []Phase
	req.Progress = func(e Event) {
		if e.State == Running {
			phases = append(phases, e.Phase)
		}
	}

	if _, err := Run(steps, req); err != nil {
		t.Fatal(err)
	}
	for _, phase := range phases {
		if phase == PhaseCopy {
			t.Fatalf("phases %v", phases)
		}
	}
}

func TestInstallCreatesAPathThatIsNotThereYet(t *testing.T) {
	staged := filepath.Join(t.TempDir(), "staged")
	writeBinary(t, staged, "new build", time.Now())
	target := filepath.Join(t.TempDir(), "fractory-manager")

	if err := install(staged, target); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(target); string(data) != "new build" {
		t.Fatalf("target holds %q", data)
	}
	if info, _ := os.Stat(target); info.Mode().Perm() != 0o755 {
		t.Fatalf("target mode %v", info.Mode())
	}
	if err := install(staged, filepath.Join(target, "nested")); err == nil || errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a path under a file gave %v", err)
	}
}
