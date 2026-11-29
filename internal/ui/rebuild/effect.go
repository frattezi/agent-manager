package rebuild

import (
	"context"

	"github.com/YoanWai/agent-manager/internal/rebuild"
)

// Services is what a Rebuild runs against on the effect lane.
type Services struct {
	Steps rebuild.Steps
	// Target is the executable to replace and Outgoing its version.
	Target, Outgoing string
	VersionsDir      string
}

// Preview is the origin/main a Rebuild is about to build.
type Preview = rebuild.Checkout

// PrepareRequest fetches origin/main in the checkout and reads what it holds.
// Gen is the card that asked.
type PrepareRequest struct {
	Gen      uint64
	Checkout string
}

func (PrepareRequest) EffectName() string { return "Rebuild fetch" }

func (r PrepareRequest) Run(s Services) (any, error) {
	return rebuild.FetchMain(context.Background(), s.Steps, r.Checkout)
}

// RunRequest builds the fetched origin/main and installs it. The journal is
// the card's: the build reports its phases and writes its output there, and
// Context is how the card cancels it before it installs.
type RunRequest struct {
	Gen      uint64
	Checkout string
	Context  context.Context
	Journal  *Journal
}

func (RunRequest) EffectName() string { return "Rebuild" }

func (r RunRequest) Run(s Services) (any, error) {
	return rebuild.Run(s.Steps, rebuild.Request{
		Checkout: r.Checkout, Main: true, Context: r.Context, Target: s.Target,
		Outgoing: s.Outgoing, VersionsDir: s.VersionsDir,
		Out: r.Journal, Errs: r.Journal, Progress: r.Journal.Report,
	})
}
