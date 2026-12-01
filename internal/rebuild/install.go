package rebuild

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// InstallPathsSetting lists executables a rebuild installs the new build to
// besides the one this process runs as, so a copy on PATH under another name
// does not go stale behind the running one. It is a list of paths, so the
// shell alone sets it.
const InstallPathsSetting = "rebuild_install_paths"

// InstallPaths splits the setting into those executables. A leading ~/ is
// expanded; anything still not absolute is refused, because a relative path
// would resolve against whatever directory the manager happens to run in.
// The paths keep the order given and each appears once.
func InstallPaths(value string) ([]string, error) {
	var paths, refused []string
	seen := map[string]bool{}
	for _, field := range strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == '\n' }) {
		entry := strings.TrimSpace(field)
		if entry == "" {
			continue
		}
		path, err := expandHome(entry)
		if err != nil || !filepath.IsAbs(path) {
			refused = append(refused, entry)
			continue
		}
		path = filepath.Clean(path)
		if seen[path] {
			continue
		}
		seen[path] = true
		paths = append(paths, path)
	}
	if len(refused) > 0 {
		return paths, fmt.Errorf("%s: %s is not an absolute path", InstallPathsSetting, strings.Join(refused, ", "))
	}
	return paths, nil
}

// expandHome replaces a leading ~ with the user's home directory, the way a
// shell would, so a path typed into the setting reads the same there.
func expandHome(path string) (string, error) {
	rest, home := "", path == "~"
	if strings.HasPrefix(path, "~/") || strings.HasPrefix(path, `~\`) {
		rest, home = path[2:], true
	}
	if !home {
		return path, nil
	}
	dir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, filepath.FromSlash(rest)), nil
}

// Copy is one further executable a rebuild installed the new build to.
type Copy struct {
	Path string
	Err  error
}

// installCopies installs the staged build to each path. done is the binary
// already installed over, which is skipped however it is spelled. A path
// that cannot be written is reported and the rest still get the build, so
// one unwritable copy never undoes an install that succeeded.
func installCopies(steps Steps, staged string, paths []string, done string) []Copy {
	copies := make([]Copy, 0, len(paths))
	seen := map[string]bool{done: true}
	for _, path := range paths {
		target := path
		if resolved, err := filepath.EvalSymlinks(path); err == nil {
			target = resolved
		}
		if seen[target] {
			continue
		}
		seen[target] = true
		installed := Copy{Path: target}
		if err := steps.Install(staged, target); err != nil {
			installed.Err = fmt.Errorf("installing over %s: %w", target, err)
		}
		copies = append(copies, installed)
	}
	return copies
}

// CopyFact names the copies that were installed, for the phase's line on the
// card and in the log.
func CopyFact(copies []Copy) string {
	var names []string
	for _, installed := range copies {
		if installed.Err == nil {
			names = append(names, filepath.Base(installed.Path))
		}
	}
	return strings.Join(names, ", ")
}

// CopyErr joins the copies that failed; nil when every one was installed.
func CopyErr(copies []Copy) error {
	var errs []error
	for _, installed := range copies {
		if installed.Err != nil {
			errs = append(errs, installed.Err)
		}
	}
	return errors.Join(errs...)
}
