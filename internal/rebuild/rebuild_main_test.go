package rebuild

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// mainSteps stubs the remote source and records the export directory.
func mainSteps(buildErr error) (Steps, *[]string, *string) {
	steps, calls := stubSteps(buildErr)
	var exported string
	steps.Inspect = func(string) (Checkout, error) {
		t := Checkout{}
		*calls = append(*calls, "inspect")
		return t, errors.New("inspected the tree")
	}
	steps.Fetch = func(context.Context, string) error { *calls = append(*calls, "fetch"); return nil }
	steps.Remote = func(dir string) (Checkout, error) {
		return Checkout{Repo: dir, Branch: "origin/main", Commit: "def5678", Stamp: "0.40.0-3-gdef5678"}, nil
	}
	steps.Export = func(_, commit, dest string) error {
		*calls = append(*calls, "export "+commit)
		exported = dest
		return os.WriteFile(filepath.Join(dest, "main.go"), nil, 0o644)
	}
	inner := steps.Build
	steps.Build = func(ctx context.Context, repo, stamp, output string, stdout, stderr io.Writer) error {
		if repo != exported {
			return errors.New("built " + repo + ", not the export")
		}
		return inner(ctx, repo, stamp, output, stdout, stderr)
	}
	return steps, calls, &exported
}

func TestMainBuildsTheExportedCommitAndRemovesIt(t *testing.T) {
	var out bytes.Buffer
	steps, calls, exported := mainSteps(nil)
	req := request(t, &out)
	req.Main = true
	if _, err := Run(steps, req); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(*calls, ","); got != "fetch,export def5678,build,version,install" {
		t.Fatalf("steps ran as %s", got)
	}
	installed, _ := os.ReadFile(req.Target)
	if string(installed) != "new build 0.40.0-3-gdef5678" {
		t.Fatalf("target holds %q", installed)
	}
	if _, err := os.Stat(*exported); !os.IsNotExist(err) {
		t.Fatalf("export left behind: %v", err)
	}
}

func TestMainRemovesTheExportOnFailureAndCancel(t *testing.T) {
	t.Run("build", func(t *testing.T) {
		var out bytes.Buffer
		steps, _, exported := mainSteps(errors.New("exit status 1"))
		req := request(t, &out)
		req.Main = true
		if _, err := Run(steps, req); err == nil {
			t.Fatal("a failed build reported success")
		}
		if _, err := os.Stat(*exported); !os.IsNotExist(err) {
			t.Fatalf("export left behind: %v", err)
		}
		if data, _ := os.ReadFile(req.Target); string(data) != "old build" {
			t.Fatalf("target holds %q", data)
		}
		if _, err := os.Stat(req.VersionsDir); !os.IsNotExist(err) {
			t.Fatal("a failed build touched the archive")
		}
	})
	t.Run("export", func(t *testing.T) {
		var out bytes.Buffer
		steps, _, exported := mainSteps(nil)
		steps.Export = func(_, _, dest string) error { *exported = dest; return errors.New("archive broke") }
		req := request(t, &out)
		req.Main = true
		if _, err := Run(steps, req); err == nil {
			t.Fatal("a failed export reported success")
		}
		if _, err := os.Stat(*exported); !os.IsNotExist(err) {
			t.Fatalf("export left behind: %v", err)
		}
	})
	t.Run("cancel", func(t *testing.T) {
		var out bytes.Buffer
		steps, _, exported := mainSteps(nil)
		ctx, cancel := context.WithCancel(context.Background())
		inner := steps.Export
		steps.Export = func(r, c, d string) error { err := inner(r, c, d); cancel(); return err }
		req := request(t, &out)
		req.Main, req.Context = true, ctx
		if _, err := Run(steps, req); !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v", err)
		}
		if _, err := os.Stat(*exported); !os.IsNotExist(err) {
			t.Fatalf("export left behind: %v", err)
		}
		if data, _ := os.ReadFile(req.Target); string(data) != "old build" {
			t.Fatalf("target holds %q", data)
		}
	})
}

func TestMainNamesTheLastFetchedCommitWhenTheFetchFails(t *testing.T) {
	var out bytes.Buffer
	steps, calls, _ := mainSteps(nil)
	steps.Fetch = func(context.Context, string) error { return errors.New("could not resolve host") }
	remote := steps.Remote
	steps.Remote = func(dir string) (Checkout, error) {
		c, _ := remote(dir)
		c.Fetched = time.Now().Add(-3 * time.Hour)
		return c, nil
	}
	req := request(t, &out)
	req.Main = true
	_, err := Run(steps, req)
	if err == nil {
		t.Fatal("a failed fetch reported success")
	}
	for _, want := range []string{"could not resolve host", "def5678", "3h0m0s ago"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q does not name %q", err, want)
		}
	}
	if len(*calls) != 0 {
		t.Fatalf("work continued after the failed fetch: %v", *calls)
	}
}

func TestBareRunNeverFetchesOrExports(t *testing.T) {
	var out bytes.Buffer
	steps, _ := stubSteps(nil)
	steps.Fetch = func(context.Context, string) error { t.Fatal("fetched"); return nil }
	steps.Export = func(_, _, _ string) error { t.Fatal("exported"); return nil }
	if _, err := Run(steps, request(t, &out)); err != nil {
		t.Fatal(err)
	}
}

func TestExtractRefusesAPathOutsideTheDestination(t *testing.T) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	tw.WriteHeader(&tar.Header{Name: "../evil", Typeflag: tar.TypeReg, Mode: 0o644})
	tw.Close()
	if err := extract(&buf, t.TempDir()); err == nil {
		t.Fatal("extracted outside the destination")
	}
}

func TestMainExportsOriginMainWithoutTouchingTheCheckout(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	run := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	upstream := t.TempDir()
	run(upstream, "init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(upstream, "a.txt"), []byte("merged"), 0o644)
	os.WriteFile(filepath.Join(upstream, "run.sh"), []byte("#!/bin/sh"), 0o755)
	run(upstream, "add", ".")
	run(upstream, "commit", "-q", "-m", "first")
	clone := filepath.Join(t.TempDir(), "clone")
	run(upstream, "clone", "-q", upstream, clone)
	os.WriteFile(filepath.Join(upstream, "a.txt"), []byte("newer"), 0o644)
	run(upstream, "commit", "-qam", "second")
	os.WriteFile(filepath.Join(clone, "a.txt"), []byte("local work"), 0o644)
	before := run(clone, "status", "--porcelain")

	if err := fetch(context.Background(), clone); err != nil {
		t.Fatal(err)
	}
	got, err := remote(clone)
	if err != nil {
		t.Fatal(err)
	}
	if got.Commit != run(upstream, "rev-parse", "--short", "HEAD") || strings.HasSuffix(got.Stamp, "-dirty") || got.Fetched.IsZero() {
		t.Fatalf("remote reads %+v", got)
	}
	dest := t.TempDir()
	if err := export(clone, got.Commit, dest); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(dest, "a.txt")); string(data) != "newer" {
		t.Fatalf("export holds %q", data)
	}
	if info, _ := os.Stat(filepath.Join(dest, "run.sh")); info == nil || info.Mode()&0o100 == 0 {
		t.Fatal("export lost the executable bit")
	}
	if run(clone, "status", "--porcelain") != before || run(clone, "rev-parse", "--abbrev-ref", "HEAD") != "main" {
		t.Fatal("the checkout changed")
	}
}

func TestPrepareKeepsTheLastFetchedCommitWhenTheFetchFails(t *testing.T) {
	steps, _, _ := mainSteps(nil)
	fetched := time.Now().Add(-2 * time.Hour)
	steps.Remote = func(dir string) (Checkout, error) {
		return Checkout{Repo: dir, Commit: "def5678", Fetched: fetched}, nil
	}
	steps.Fetch = func(context.Context, string) error { return errors.New("no route to host") }
	steps.Produced = func(string, string) bool { return false }
	got, err := Prepare(context.Background(), steps, t.TempDir(), "0.30.0")
	if err != nil {
		t.Fatal(err)
	}
	if got.Commit != "def5678" || got.Fetched != fetched || got.FetchErr == nil || !got.Foreign {
		t.Fatalf("prepared %+v", got)
	}
	steps.Remote = func(string) (Checkout, error) { return Checkout{}, errors.New("unknown revision") }
	if _, err := Prepare(context.Background(), steps, t.TempDir(), "0.30.0"); err == nil || !strings.Contains(err.Error(), "no origin/main has been fetched") {
		t.Fatalf("err = %v", err)
	}
}

func TestCachedBuildsTheLastFetchedCommitWithoutFetching(t *testing.T) {
	var out bytes.Buffer
	steps, calls, _ := mainSteps(nil)
	req := request(t, &out)
	req.Main, req.Cached = true, true
	if _, err := Run(steps, req); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(*calls, ","); got != "export def5678,build,version,install" {
		t.Fatalf("steps ran as %s", got)
	}
}

func TestProducedReadsTheCommitOutOfTheStamp(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "x"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	sha, err := git(dir, "rev-parse", "--short", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	for stamp, want := range map[string]bool{"0.40.0-3-g" + sha: true, "0.40.0-3-g" + sha + "-dirty": true, sha: true, "0.40.0-3-gdeadbee": false, "0.30.0": false, "dev": false} {
		if got := produced(dir, stamp); got != want {
			t.Errorf("produced(%q) = %v", stamp, got)
		}
	}
}
