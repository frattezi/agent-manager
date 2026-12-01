package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/YoanWai/agent-manager/internal/rebuild"
)

const usageRebuild = "rebuild"

// The seams let tests stub the build and the install without a toolchain
// or a binary to replace.
var (
	rebuildExecutable = os.Executable
	rebuildSteps      = rebuild.Default
)

func rebuildSection(version string) section {
	return section{
		title: "Rebuild",
		commands: []command{
			{
				name:  "rebuild",
				usage: usageRebuild,
				about: "build the checkout named by the " + rebuild.CheckoutSetting + " setting and install it over this binary, and over every executable the " + rebuild.InstallPathsSetting + " setting names, archiving the outgoing build; runs no git command that changes the checkout; with --main it fetches origin/main and builds that commit from a temporary export instead",
				run: func(args []string, _ func() string, configDir string) error {
					return runRebuild(os.Stdout, os.Stderr, version, programName(), args, configDir)
				},
			},
			rollbackCommand(version),
		},
	}
}

// programName is the name this binary was invoked as, so the command a
// refusal prints is one the user's shell runs.
func programName() string {
	return strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe")
}

func runRebuild(out, errs io.Writer, version, program string, args []string, configDir string) error {
	set := newFlagSet(usageRebuild)
	main := set.Bool("main", false, "fetch origin/main in the checkout and build that commit from a temporary export")
	if _, err := parseCommand(out, set, args, 0, 0); err != nil {
		return err
	}
	checkout, err := rebuildCheckout(configDir)
	if err != nil {
		return err
	}
	setCommand := fmt.Sprintf("%s settings set %s /path/to/checkout", program, rebuild.CheckoutSetting)
	if checkout == "" {
		return fmt.Errorf("rebuild: no checkout is configured; set one with\n  %s", setCommand)
	}
	if !filepath.IsAbs(checkout) {
		return fmt.Errorf("rebuild: the checkout %q is not an absolute path; set one with\n  %s", checkout, setCommand)
	}
	target, err := rebuildExecutable()
	if err != nil {
		return err
	}
	installs, err := rebuildInstalls(configDir)
	if err != nil {
		return fmt.Errorf("rebuild: %w", err)
	}
	result, err := rebuild.Run(rebuildSteps(), rebuild.Request{
		Checkout: checkout, Main: *main, Target: target, Installs: installs, Outgoing: version,
		VersionsDir: rebuild.VersionsDir(configDir), Out: out, Errs: errs,
	})
	if err != nil {
		return fmt.Errorf("rebuild: %w", err)
	}
	if _, err := fmt.Fprintf(out, "installed %s at %s\n", result.Version, result.Target); err != nil {
		return err
	}
	if err := rebuild.CopyErr(result.Copies); err != nil {
		return fmt.Errorf("rebuild: the build is installed at %s, but %w", result.Target, err)
	}
	_, err = fmt.Fprint(out, "restart the manager to run it\n")
	return err
}

// rebuildInstalls reads the executables a rebuild installs to besides the
// one running, refusing a value that is not a list of absolute paths.
func rebuildInstalls(configDir string) ([]string, error) {
	st, err := openSettingsStore(configDir)
	if err != nil {
		return nil, err
	}
	defer st.Close()
	value, err := st.Setting(rebuild.InstallPathsSetting)
	if err != nil {
		return nil, err
	}
	return rebuild.InstallPaths(value)
}

func rebuildCheckout(configDir string) (string, error) {
	st, err := openSettingsStore(configDir)
	if err != nil {
		return "", err
	}
	defer st.Close()
	value, err := st.Setting(rebuild.CheckoutSetting)
	return strings.TrimSpace(value), err
}
