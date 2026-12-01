package rebuild

import (
	"context"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/surface"
	tea "github.com/charmbracelet/bubbletea"
)

type stage uint8

const (
	// fetching: the confirm card is waiting for origin/main.
	fetching stage = iota
	ready
	fetchFailed
	running
	cancelling
	failed
)

// tickEvery is how often a running card repaints from its journal.
const tickEvery = 200 * time.Millisecond

// TickMsg repaints the card of generation Gen while it builds.
type TickMsg struct{ Gen uint64 }

// Tick schedules the next repaint.
func Tick(gen uint64) tea.Cmd {
	return tea.Tick(tickEvery, func(time.Time) tea.Msg { return TickMsg{Gen: gen} })
}

// Root is what the card reaches on the root beyond surface.Host.
type Root interface {
	GlyphMode() presentation.GlyphMode
	// Start queues the Rebuild on its own lane.
	Start(request RunRequest) tea.Cmd
	// OpenLog shows the file holding a whole build.
	OpenLog(path string) tea.Cmd
	// Notify leaves a dismissed failure where it can still be read.
	Notify(text string)
}

// Surface is the Rebuild card: the confirmation, then the phases of the
// build, then the failure if one ends it. Installing and restarting is the
// root's, which sets the restart path when the Rebuild reports it installed.
type Surface struct {
	root     Root
	gen      uint64
	checkout string
	// outgoing is the version running now, which the build archives.
	outgoing string
	// copies is how many further executables the build is installed to,
	// which decides whether the card has a copies phase.
	copies  int
	stage   stage
	source  Source
	preview Preview
	err     error
	journal *Journal
	cancel  context.CancelFunc
	// installed is set once the Rebuild installed, when the root restarts.
	installed bool
}

// New opens the card on the checkout and the version running now. copies is
// how many executables the build is installed to besides the one running.
// The root queues the fetch that fills it.
func New(root Root, gen uint64, checkout, outgoing string, copies int) *Surface {
	return &Surface{root: root, gen: gen, checkout: checkout, outgoing: outgoing, copies: copies}
}

func (s *Surface) Gen() uint64 { return s.gen }

// Running reports whether the card is drawing a build in progress, which is
// when it wants its repaint tick.
func (s *Surface) Running() bool { return s.stage == running || s.stage == cancelling }

// Prepared takes the answer to the fetch.
func (s *Surface) Prepared(preview Preview, err error) {
	if err != nil {
		s.stage, s.err = fetchFailed, err
		return
	}
	s.stage, s.preview = ready, preview
}

// Installed marks the Rebuild done: the root restarts into the new binary.
func (s *Surface) Installed() {
	s.release()
	s.installed = true
}

func (s *Surface) release() {
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
}

// Finished takes the end of a Rebuild that did not install: a cancel closes
// the card, anything else leaves the failure on it. It reports whether the
// card should close.
func (s *Surface) Finished(err error) (closes bool) {
	s.release()
	if s.stage == cancelling {
		return true
	}
	s.stage, s.err = failed, err
	return false
}

func (s *Surface) Key(h surface.Host, msg tea.KeyMsg) (bool, tea.Cmd) {
	switch msg.String() {
	case "esc":
		switch s.stage {
		case running:
			if s.journal.Installing() {
				return true, nil
			}
			s.stage = cancelling
			s.cancel()
		case cancelling:
		case failed:
			s.root.Notify(s.failure())
			h.Pop()
		default:
			h.Pop()
		}
	case "enter":
		if s.stage == ready {
			s.source = Fetched
			if s.preview.FetchErr != nil {
				s.source = LastFetched
			}
			return true, s.start()
		}
	case "w":
		// The working tree needs no origin/main, so a card with none to
		// offer still builds it.
		if s.stage == ready || s.stage == fetchFailed {
			s.source = WorkingTree
			return true, s.start()
		}
	case "r":
		if s.stage == failed {
			return true, s.start()
		}
	case "o":
		if s.stage == failed && s.journal.LogPath() != "" {
			return true, s.root.OpenLog(s.journal.LogPath())
		}
	}
	return true, nil
}

// start runs the Rebuild with a journal of its own, so a retry begins clean.
func (s *Surface) start() tea.Cmd {
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel, s.journal, s.stage, s.err = cancel, &Journal{Source: s.source, Copies: s.copies > 0}, running, nil
	cmd := s.root.Start(RunRequest{Gen: s.gen, Checkout: s.checkout, Source: s.source, Context: ctx, Journal: s.journal})
	return tea.Batch(cmd, Tick(s.gen))
}

// failure is the notice a dismissed failure leaves.
func (s *Surface) failure() string {
	text := "rebuild failed"
	if phase, ok := s.journal.Failed(); ok {
		text += " at " + string(phase)
	}
	text += ": " + s.err.Error()
	if path := s.journal.LogPath(); path != "" {
		text += " (log: " + path + ")"
	}
	return text
}

func (s *Surface) Click(surface.Host, int) tea.Cmd { return nil }

// Wheel: the card fits the screen, there is nothing to scroll.
func (s *Surface) Wheel(surface.Host, tea.KeyMsg) tea.Cmd { return nil }

func (s *Surface) Footer() [][2]string { return nil }

func (s *Surface) Owner() surface.Owner { return surface.Manager }

// Dismissible: a stray click must not close a card whose build is running.
func (s *Surface) Dismissible() bool { return !s.Running() }

// Leave cancels a build still waiting on its way in, so a closed card leaves
// nothing running that it could not stop.
func (s *Surface) Leave(surface.Host) { s.release() }
