package rebuild

import (
	"context"
	"time"

	"github.com/YoanWai/agent-manager/internal/rebuild"
)

// Services is what a Rebuild runs against on the effect lane.
type Services struct {
	Steps rebuild.Steps
	// Target is the executable to replace and Outgoing its version.
	Target, Outgoing string
	// Installs are the further executables the new build is installed to.
	Installs    []string
	VersionsDir string
	// LogsDir keeps the build logs.
	LogsDir string
}

// Preview is the origin/main a Rebuild is about to build.
type Preview = rebuild.Checkout

// PrepareRequest fetches origin/main in the checkout and reads what it holds.
// Gen is the card that asked.
type PrepareRequest struct {
	Gen      uint64
	Checkout string
	// Outgoing is the version running now.
	Outgoing string
}

func (PrepareRequest) EffectName() string { return "Rebuild fetch" }

func (r PrepareRequest) Run(s Services) (any, error) {
	return rebuild.Prepare(context.Background(), s.Steps, r.Checkout, r.Outgoing)
}

// Source is what a Rebuild builds.
type Source uint8

const (
	// Fetched is a fresh fetch of origin/main.
	Fetched Source = iota
	// LastFetched is the origin/main already in the checkout.
	LastFetched
	// WorkingTree is the checkout as it stands.
	WorkingTree
)

// RunRequest builds the fetched origin/main and installs it. The journal is
// the card's: the build reports its phases and writes its output there, and
// Context is how the card cancels it before it installs.
type RunRequest struct {
	Gen      uint64
	Checkout string
	Source   Source
	Context  context.Context
	Journal  *Journal
}

func (RunRequest) EffectName() string { return "Rebuild" }

func (r RunRequest) Run(s Services) (any, error) {
	// A log that cannot be written does not stop the build; the card then
	// has no file to name.
	if f, err := rebuild.CreateLog(s.LogsDir, time.Now()); err == nil {
		r.Journal.attachLog(f)
		defer r.Journal.closeLog()
	}
	return rebuild.Run(s.Steps, rebuild.Request{
		Checkout: r.Checkout, Main: r.Source != WorkingTree, Cached: r.Source == LastFetched, Context: r.Context, Target: s.Target, Installs: s.Installs,
		Outgoing: s.Outgoing, VersionsDir: s.VersionsDir,
		Out: r.Journal, Errs: r.Journal, Progress: r.Journal.Report,
	})
}

// String is how the source reads in the hand-over toast.
func (s Source) String() string {
	switch s {
	case LastFetched:
		return "the last fetched origin/main"
	case WorkingTree:
		return "the working tree"
	}
	return "origin/main"
}
