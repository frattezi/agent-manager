// Package rebuild builds agent-manager from a checkout on this machine and
// installs it over the binary that was invoked, archiving the outgoing build
// first so a rollback has something to restore. It runs no git command that
// changes the checkout beyond a fetch: what is checked out, dirty or not, is
// what gets built, unless the request asks for an export of origin/main.
package rebuild

import (
	"archive/tar"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// CheckoutSetting is the stored setting naming the checkout to build from.
const CheckoutSetting = "rebuild_checkout"

// Checkout is what a build is about to take in.
type Checkout struct {
	Repo   string
	Branch string
	Commit string
	// Subject and Origin describe a fetched origin/main: the commit's
	// subject line and the URL of the remote it came from.
	Subject string
	Origin  string
	Dirty   bool
	// Stamp is the version the build is stamped with. It carries the
	// commit, so two builds of one release stay apart.
	Stamp string
	// Fetched is when origin/main was last fetched; zero when unknown.
	Fetched time.Time
	// FetchErr is why the fetch failed when the checkout holds only an
	// earlier origin/main; nil when this one was just fetched.
	FetchErr error
	// Foreign is set when the running binary was not built from the
	// checkout, as a package manager's install is not.
	Foreign bool
}

// Steps are the boundaries a rebuild crosses: git and the Go toolchain on
// the way in, the binary on disk on the way out. Tests replace them.
type Steps struct {
	Inspect func(dir string) (Checkout, error)
	// Fetch is the only step that writes into the configured checkout.
	Fetch func(ctx context.Context, dir string) error
	// Remote reads the last fetched origin/main of the checkout.
	Remote func(dir string) (Checkout, error)
	// Export writes the tree of a commit into the empty directory dest.
	Export  func(repo, commit, dest string) error
	Build   func(ctx context.Context, repo, stamp, output string, stdout, stderr io.Writer) error
	Version func(binary string) (string, error)
	Install func(staged, target string) error
	// Produced reports whether the version stamp names a commit of the
	// checkout, which a binary built there does and a download does not.
	Produced func(dir, version string) bool
	// Behind counts the commits of the checkout's origin/main that the
	// version stamp's commit lacks, from refs already there; false when
	// it cannot tell.
	Behind func(dir, version string) (int, bool)
}

// Default crosses the real boundaries.
func Default() Steps {
	return Steps{Inspect: inspect, Fetch: fetch, Remote: remote, Export: export, Build: build, Version: builtVersion, Install: install, Produced: produced, Behind: behind}
}

// Request names one rebuild.
type Request struct {
	// Checkout is the configured directory to build from.
	Checkout string
	// Main builds a fetched export of origin/main instead of the checkout
	// as it stands.
	Main bool
	// Cached, with Main, builds the last fetched origin/main without
	// fetching, for when the network is not there.
	Cached bool
	// Context cancels the rebuild before it installs; nil never cancels.
	Context context.Context
	// Target is the executable to replace.
	Target string
	// Installs are further executables the new build is installed to once
	// Target has it, from the InstallPathsSetting setting. Target is skipped
	// however it appears among them.
	Installs []string
	// Outgoing is the version stamp of the binary at Target.
	Outgoing    string
	VersionsDir string
	Out, Errs   io.Writer
	// Progress receives one event as each phase starts and one as it ends;
	// nil reports nothing. Phases a request does not need are never reported.
	Progress func(Event)
}

// Phase is one step of a rebuild, in the order they run.
type Phase string

const (
	PhaseFetch   Phase = "fetch"
	PhaseExport  Phase = "export"
	PhaseBuild   Phase = "build"
	PhaseCheck   Phase = "check"
	PhaseArchive Phase = "archive"
	PhaseInstall Phase = "install"
	PhaseCopy    Phase = "copies"
)

// State is where a phase stands in an Event.
type State string

const (
	Running State = "running"
	Done    State = "done"
	Failed  State = "failed"
)

// Event reports a phase. Elapsed and Fact are set once the phase has ended:
// Fact is what it produced, Err why a failed phase failed.
type Event struct {
	Phase   Phase
	State   State
	Elapsed time.Duration
	Fact    string
	Err     error
}

// phase runs work as the named phase and reports its start and its end.
func (r Request) phase(p Phase, work func() (string, error)) error {
	if r.Progress != nil {
		r.Progress(Event{Phase: p, State: Running})
	}
	start := time.Now()
	fact, err := work()
	if r.Progress != nil {
		event := Event{Phase: p, State: Done, Elapsed: time.Since(start), Fact: fact}
		if err != nil {
			event.State, event.Err = Failed, err
		}
		r.Progress(event)
	}
	return err
}

// Result is what a rebuild installed and what it archived.
type Result struct {
	Version  string
	Target   string
	Archived Entry
	// Copies are the further executables the build was installed to, each
	// carrying why it was not when it was not.
	Copies []Copy
}

// Run builds the checkout, archives the binary at the target and installs
// the new build in its place. A step that fails leaves every later one
// undone, so a failed build touches neither the target nor the archive.
func Run(steps Steps, req Request) (Result, error) {
	target, err := filepath.EvalSymlinks(req.Target)
	if err != nil {
		return Result{}, fmt.Errorf("finding the installed binary: %w", err)
	}
	ctx := req.Context
	if ctx == nil {
		ctx = context.Background()
	}
	var checkout Checkout
	if req.Main && req.Cached {
		checkout, err = steps.Remote(req.Checkout)
		if err != nil {
			err = fmt.Errorf("reading the last fetched origin/main: %w", err)
		}
	} else if req.Main {
		err = req.phase(PhaseFetch, func() (string, error) {
			var ferr error
			checkout, ferr = FetchMain(ctx, steps, req.Checkout)
			return checkout.Commit, ferr
		})
	} else {
		checkout, err = steps.Inspect(req.Checkout)
		if err != nil {
			err = fmt.Errorf("reading the checkout %s: %w", req.Checkout, err)
		}
	}
	if err != nil {
		return Result{}, err
	}
	if req.Main {
		fmt.Fprintf(req.Out, "building %s\n  repo    %s\n  branch  origin/main\n  commit  %s (export of the fetched commit)\n", checkout.Stamp, checkout.Repo, checkout.Commit)
	} else {
		tree := "clean"
		if checkout.Dirty {
			tree = "dirty"
		}
		fmt.Fprintf(req.Out, "building %s\n  repo    %s\n  branch  %s\n  commit  %s (%s tree)\n", checkout.Stamp, checkout.Repo, checkout.Branch, checkout.Commit, tree)
	}

	staging, err := os.MkdirTemp("", "agent-manager-rebuild-")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(staging)
	staged := filepath.Join(staging, filepath.Base(target))
	buildDir := checkout.Repo
	if req.Main {
		buildDir = filepath.Join(staging, "export")
		err := req.phase(PhaseExport, func() (string, error) {
			if err := os.Mkdir(buildDir, 0o755); err != nil {
				return "", err
			}
			if err := ctx.Err(); err != nil {
				return "", err
			}
			if err := steps.Export(checkout.Repo, checkout.Commit, buildDir); err != nil {
				return "", fmt.Errorf("exporting %s: %w", checkout.Commit, err)
			}
			return buildDir, nil
		})
		if err != nil {
			return Result{}, err
		}
		fmt.Fprintf(req.Out, "exported %s\n", buildDir)
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	err = req.phase(PhaseBuild, func() (string, error) {
		if err := steps.Build(ctx, buildDir, checkout.Stamp, staged, req.Out, req.Errs); err != nil {
			return "", fmt.Errorf("the build failed: %w", err)
		}
		return checkout.Stamp, nil
	})
	if err != nil {
		return Result{}, err
	}
	var version string
	err = req.phase(PhaseCheck, func() (string, error) {
		var verr error
		version, verr = steps.Version(staged)
		if verr != nil {
			return "", fmt.Errorf("the new build does not run: %w", verr)
		}
		return version, nil
	})
	if err != nil {
		return Result{}, err
	}

	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	var entry Entry
	err = req.phase(PhaseArchive, func() (string, error) {
		var aerr error
		entry, aerr = Archive(req.VersionsDir, target, req.Outgoing)
		if aerr != nil {
			return "", fmt.Errorf("archiving the installed build: %w", aerr)
		}
		fmt.Fprintf(req.Out, "archived %s in %s\n", entry.Version, entry.Dir)
		if perr := Prune(req.VersionsDir, Kept); perr != nil {
			return "", fmt.Errorf("pruning old builds: %w", perr)
		}
		return entry.Version, nil
	})
	if err != nil {
		return Result{}, err
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	err = req.phase(PhaseInstall, func() (string, error) {
		if err := steps.Install(staged, target); err != nil {
			return "", fmt.Errorf("installing over %s: %w", target, err)
		}
		return version, nil
	})
	if err != nil {
		return Result{}, err
	}
	var copies []Copy
	if len(req.Installs) > 0 {
		// The phase reports a failed copy and the rebuild still stands: the
		// target is installed, and returning an error here would discard
		// the install the caller has to restart into.
		_ = req.phase(PhaseCopy, func() (string, error) {
			copies = installCopies(steps, staged, req.Installs, target)
			for _, installed := range copies {
				if installed.Err != nil {
					fmt.Fprintf(req.Errs, "%v\n", installed.Err)
					continue
				}
				fmt.Fprintf(req.Out, "installed %s at %s\n", version, installed.Path)
			}
			return CopyFact(copies), CopyErr(copies)
		})
	}
	return Result{Version: version, Target: target, Archived: entry, Copies: copies}, nil
}

// FetchMain fetches origin/main and reads it. A failed fetch reports the last
// fetched origin/main, so the failure never hides what was already local.
func FetchMain(ctx context.Context, steps Steps, dir string) (Checkout, error) {
	if err := steps.Fetch(ctx, dir); err != nil {
		last, rerr := steps.Remote(dir)
		if rerr != nil {
			return Checkout{}, fmt.Errorf("fetching origin/main failed: %w; no origin/main has been fetched", err)
		}
		age := "at an unknown time"
		if !last.Fetched.IsZero() {
			age = time.Since(last.Fetched).Round(time.Minute).String() + " ago"
		}
		return Checkout{}, fmt.Errorf("fetching origin/main failed: %w; the last fetched origin/main is %s, fetched %s", err, last.Commit, age)
	}
	checkout, err := steps.Remote(dir)
	if err != nil {
		return Checkout{}, fmt.Errorf("reading origin/main: %w", err)
	}
	return checkout, nil
}

// Prepare is FetchMain for a card that has to describe a failure: a failed
// fetch still returns the last fetched origin/main, with the reason in
// FetchErr. It fails only when there is no origin/main to build at all.
// outgoing is the version running now, checked for having come from dir.
func Prepare(ctx context.Context, steps Steps, dir, outgoing string) (Checkout, error) {
	fetchErr := steps.Fetch(ctx, dir)
	checkout, err := steps.Remote(dir)
	if err != nil {
		if fetchErr != nil {
			return Checkout{}, fmt.Errorf("fetching origin/main failed: %w; no origin/main has been fetched", fetchErr)
		}
		return Checkout{}, fmt.Errorf("reading origin/main: %w", err)
	}
	checkout.FetchErr = fetchErr
	checkout.Foreign = steps.Produced != nil && !steps.Produced(checkout.Repo, outgoing)
	return checkout, nil
}

var stampCommit = regexp.MustCompile(`-g([0-9a-f]+)(-dirty)?$|^([0-9a-f]{7,40})(-dirty)?$`)

// produced reads the commit out of a `git describe` stamp, the form a build
// from a checkout carries, and asks the checkout whether it has it.
func produced(dir, version string) bool {
	m := stampCommit.FindStringSubmatch(version)
	if m == nil {
		return false
	}
	commit := m[1] + m[3]
	_, err := git(dir, "cat-file", "-e", commit+"^{commit}")
	return err == nil
}

// behind is a local read: it never fetches, so it counts what the last
// fetch left in origin/main.
func behind(dir, version string) (int, bool) {
	m := stampCommit.FindStringSubmatch(version)
	if m == nil {
		return 0, false
	}
	out, err := git(dir, "rev-list", "--count", m[1]+m[3]+"..origin/main")
	if err != nil {
		return 0, false
	}
	n, err := strconv.Atoi(out)
	return n, err == nil
}

func fetch(ctx context.Context, dir string) error {
	_, err := gitContext(ctx, dir, "fetch", "origin", "main")
	return err
}

func remote(dir string) (Checkout, error) {
	repo, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return Checkout{}, err
	}
	commit, err := git(repo, "rev-parse", "--short", "origin/main^{commit}")
	if err != nil {
		return Checkout{}, err
	}
	// No --dirty: an export has no working tree to be dirty.
	stamp, err := git(repo, "describe", "--tags", "--always", "--long", commit)
	if err != nil {
		return Checkout{}, err
	}
	subject, err := git(repo, "log", "-1", "--format=%s", commit)
	if err != nil {
		return Checkout{}, err
	}
	// A remote with no URL to read still has a commit to build.
	origin, _ := git(repo, "remote", "get-url", "origin")
	var fetched time.Time
	if path, err := git(repo, "rev-parse", "--path-format=absolute", "--git-path", "FETCH_HEAD"); err == nil {
		if info, err := os.Stat(path); err == nil {
			fetched = info.ModTime()
		}
	}
	return Checkout{Repo: filepath.FromSlash(repo), Branch: "origin/main", Commit: commit, Subject: subject, Origin: origin, Stamp: stamp, Fetched: fetched}, nil
}

// export reads git archive with the tar reader of the standard library, so
// no external tar or unzip is involved on any platform.
func export(repo, commit, dest string) error {
	cmd := exec.Command("git", "--no-optional-locks", "-C", repo, "archive", "--format=tar", commit)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	err = extract(pipe, dest)
	io.Copy(io.Discard, pipe)
	if werr := cmd.Wait(); err == nil && werr != nil {
		err = fmt.Errorf("git archive: %s", strings.TrimSpace(stderr.String()))
	}
	return err
}

func extract(r io.Reader, dest string) error {
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if h.Typeflag == tar.TypeXGlobalHeader {
			continue
		}
		if !filepath.IsLocal(filepath.FromSlash(h.Name)) {
			return fmt.Errorf("unsafe path %q in the archive", h.Name)
		}
		path := filepath.Join(dest, filepath.FromSlash(h.Name))
		switch h.Typeflag {
		case tar.TypeDir:
			err = os.MkdirAll(path, 0o755)
		case tar.TypeReg:
			if err = os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			perm := os.FileMode(0o644)
			if h.Mode&0o111 != 0 {
				perm = 0o755
			}
			var f *os.File
			if f, err = os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, perm); err == nil {
				_, err = io.Copy(f, tr)
				if cerr := f.Close(); err == nil {
					err = cerr
				}
			}
		case tar.TypeSymlink:
			if err = os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			err = os.Symlink(h.Linkname, path)
		}
		if err != nil {
			return err
		}
	}
}

func inspect(dir string) (Checkout, error) {
	repo, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return Checkout{}, err
	}
	branch, err := git(repo, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return Checkout{}, err
	}
	if branch == "HEAD" {
		branch = "detached HEAD"
	}
	commit, err := git(repo, "rev-parse", "--short", "HEAD")
	if err != nil {
		return Checkout{}, err
	}
	status, err := git(repo, "status", "--porcelain")
	if err != nil {
		return Checkout{}, err
	}
	// The same stamp make build writes, so a rebuilt binary reads the way
	// one built by hand does.
	stamp, err := git(repo, "describe", "--tags", "--always", "--dirty", "--long")
	if err != nil {
		return Checkout{}, err
	}
	return Checkout{Repo: filepath.FromSlash(repo), Branch: branch, Commit: commit, Dirty: status != "", Stamp: stamp}, nil
}

// git reads the checkout. --no-optional-locks keeps status and describe
// from refreshing the index, so the read writes nothing to the repository.
func git(dir string, args ...string) (string, error) {
	return gitContext(context.Background(), dir, args...)
}

func gitContext(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"--no-optional-locks", "-C", dir}, args...)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if message := strings.TrimSpace(stderr.String()); message != "" {
			return "", fmt.Errorf("git %s: %s", args[0], message)
		}
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}

func build(ctx context.Context, repo, stamp, output string, stdout, stderr io.Writer) error {
	args := []string{"build", "-o", output, "-ldflags=-X=main.version=" + stamp, "."}
	fmt.Fprintf(stdout, "go %s\n", strings.Join(args, " "))
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = repo
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	return cmd.Run()
}

// builtVersion runs the new binary, which proves it starts on this machine
// before it replaces one that does.
func builtVersion(binary string) (string, error) {
	out, err := exec.Command(binary, "--version").Output()
	if err != nil {
		return "", err
	}
	fields := strings.Fields(string(out))
	if len(fields) == 0 {
		return "", errors.New("it printed no version")
	}
	return fields[len(fields)-1], nil
}

// install copies the build beside the target, so the swap is a rename on
// one filesystem, and keeps the target's permissions. A target that is not
// there yet is a configured install path the owner has not populated, and
// gets an executable's own mode.
func install(staged, target string) error {
	perm := os.FileMode(0o755)
	info, err := os.Stat(target)
	switch {
	case err == nil:
		perm = info.Mode().Perm()
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	sibling, err := copyFile(staged, filepath.Dir(target), "."+filepath.Base(target)+".rebuild-*", perm)
	if err != nil {
		return err
	}
	return swapBinary(sibling, target)
}

// copyFile copies src to a new file in dir named by pattern and returns its
// path; a failed copy leaves nothing behind.
func copyFile(src, dir, pattern string, perm os.FileMode) (string, error) {
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(out, in)
	if err == nil {
		err = out.Sync()
	}
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Chmod(out.Name(), perm)
	}
	if err != nil {
		os.Remove(out.Name())
		return "", err
	}
	return out.Name(), nil
}
