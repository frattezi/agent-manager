// Package rebuild is the card that rebuilds the manager from origin/main: the
// confirmation that states what will be built, and the phases of the build as
// internal/rebuild reports them.
package rebuild

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/YoanWai/agent-manager/internal/rebuild"
)

// tailLines is how many lines of the build's own output the card keeps.
const tailLines = 6

// Journal is what a running Rebuild reports and writes. The effect lane's
// worker feeds it while the card reads it on its tick, so every method holds
// the lock; it is also the writer the build's output goes to.
type Journal struct {
	// Source is what the Rebuild builds, which decides the phases it has.
	Source Source
	// Copies is set when the Rebuild installs to further executables, which
	// gives it a copies phase.
	Copies  bool
	mu      sync.Mutex
	events  map[rebuild.Phase]rebuild.Event
	started map[rebuild.Phase]time.Time
	tail    []string
	partial string
	log     *os.File
}

func (j *Journal) attachLog(f *os.File) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.log = f
}

func (j *Journal) closeLog() {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.log != nil {
		j.log.Close()
	}
}

// LogPath is the file holding the whole build; empty when none could be made.
func (j *Journal) LogPath() string {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.log == nil {
		return ""
	}
	return j.log.Name()
}

// Failed is the phase that failed, if one did.
func (j *Journal) Failed() (rebuild.Phase, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	for phase, event := range j.events {
		if event.State == rebuild.Failed {
			return phase, true
		}
	}
	return "", false
}

// Report records a phase's event.
func (j *Journal) Report(event rebuild.Event) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.events == nil {
		j.events, j.started = map[rebuild.Phase]rebuild.Event{}, map[rebuild.Phase]time.Time{}
	}
	if event.State == rebuild.Running {
		j.started[event.Phase] = time.Now()
	}
	j.events[event.Phase] = event
	if j.log != nil && event.State != rebuild.Running {
		fmt.Fprintf(j.log, "== %s %s %s %v\n", event.Phase, event.State, event.Fact, event.Err)
	}
}

// Write keeps the last lines of the build's output.
func (j *Journal) Write(p []byte) (int, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.log != nil {
		j.log.Write(p)
	}
	text := j.partial + string(p)
	lines := strings.Split(text, "\n")
	j.partial = lines[len(lines)-1]
	for _, line := range lines[:len(lines)-1] {
		if line = strings.TrimRight(line, "\r"); line != "" {
			j.tail = append(j.tail, line)
		}
	}
	if extra := len(j.tail) - tailLines; extra > 0 {
		j.tail = append([]string(nil), j.tail[extra:]...)
	}
	return len(p), nil
}

// Row is one phase as the card draws it.
type Row struct {
	Phase   rebuild.Phase
	State   rebuild.State
	Pending bool
	Elapsed time.Duration
	Fact    string
	Err     error
}

// Snapshot is the journal at one moment.
type Snapshot struct {
	Rows []Row
	Tail []string
}

// Installing reports whether the install has begun, from which a cancel is
// refused.
func (j *Journal) Installing() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	_, begun := j.events[rebuild.PhaseInstall]
	return begun
}

// Snapshot is the phases in the order they run, each as far as it got. The
// fetch and the export are part of every Rebuild the card starts.
func (j *Journal) Snapshot() Snapshot {
	j.mu.Lock()
	defer j.mu.Unlock()
	snap := Snapshot{Tail: append([]string(nil), j.tail...)}
	if j.partial != "" {
		snap.Tail = append(snap.Tail, j.partial)
		if len(snap.Tail) > tailLines {
			snap.Tail = snap.Tail[1:]
		}
	}
	for _, phase := range []rebuild.Phase{rebuild.PhaseFetch, rebuild.PhaseExport, rebuild.PhaseBuild, rebuild.PhaseCheck, rebuild.PhaseArchive, rebuild.PhaseInstall, rebuild.PhaseCopy} {
		if j.Source == WorkingTree && (phase == rebuild.PhaseFetch || phase == rebuild.PhaseExport) ||
			j.Source == LastFetched && phase == rebuild.PhaseFetch ||
			!j.Copies && phase == rebuild.PhaseCopy {
			continue
		}
		event, ok := j.events[phase]
		row := Row{Phase: phase, State: event.State, Pending: !ok, Elapsed: event.Elapsed, Fact: event.Fact, Err: event.Err}
		if ok && event.State == rebuild.Running {
			row.Elapsed = time.Since(j.started[phase])
		}
		snap.Rows = append(snap.Rows, row)
	}
	return snap
}
