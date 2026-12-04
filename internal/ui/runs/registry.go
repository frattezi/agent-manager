// Package runs reads Fractory's Run registry: a directory of `<id>.json`
// files, one per Run, written by Fractory and only read here. The format is a
// public contract shared with Fractory; see RecordVersion.
package runs

import (
	"cmp"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/YoanWai/agent-manager/internal/fractoryhome"
)

// RecordVersion is the only RunRecord version this reader understands.
const RecordVersion = 1

// Statuses a Run can be in.
const (
	StatusQueued     = "queued"
	StatusRunning    = "running"
	StatusDone       = "done"
	StatusFailed     = "failed"
	StatusNeedsHuman = "needs-human"
)

// Record is the subset of a RunRecord the manager shows. Fields it does not
// name are ignored, so Fractory can add to the contract without breaking it.
type Record struct {
	Version      int       `json:"version"`
	ID           string    `json:"id"`
	Key          string    `json:"key"`
	Trigger      Trigger   `json:"trigger"`
	CreatedAt    time.Time `json:"createdAt"`
	TicketRef    string    `json:"ticketRef"`
	Status       string    `json:"status"`
	RepoPath     string    `json:"repoPath"`
	Branch       string    `json:"branch"`
	WorktreePath string    `json:"worktreePath"`
	PRURL        string    `json:"prUrl"`
	LogPath      string    `json:"logPath"`
	Result       *Result   `json:"result"`
	UpdatedAt    time.Time `json:"updatedAt"`
	// Mode, Flow and Agents are optional: older records do not carry them.
	Mode   string   `json:"mode"`
	Flow   string   `json:"flow"`
	Agents []string `json:"agents"`
	// PRState and FinishedAt are optional: a record written before the pull
	// request was looked at, or before the Run ended, does not carry them.
	PRState    string    `json:"prState"`
	FinishedAt time.Time `json:"finishedAt"`
	// Activity is what a running Run is doing now and Failure what a failed Run
	// failed on; both are optional, and an older Fractory writes neither.
	Activity *Activity `json:"activity"`
	Failure  *Failure  `json:"failure"`
	// Title is the Run Title Fractory recorded; empty on older records.
	Title string `json:"ticketTitle"`
	// BlockedBy is the Ticket Refs of the Ticket's blockers, read from its
	// Relations when the Run was queued; empty on older records.
	BlockedBy []string `json:"blockedBy"`
	// CleanedAt is when Fractory's cleanup removed the Run's worktree after
	// its PR merged; zero while it has not.
	CleanedAt time.Time `json:"cleanedAt"`
	// LogTail is the last non-empty line of the Run's log while it runs; Load
	// reads it, empty otherwise.
	LogTail string `json:"-"`
	// Config is the repo's `.fractory.json`; Load reads it, nil when unreadable.
	Config *RepoConfig `json:"-"`
	// Base is the branch the Run is reviewed against; Load reads it from the
	// repo, the record does not carry it.
	Base string `json:"-"`
}

// Trigger is what started the Run: manual, ci-failed, review-comment, ...
type Trigger struct {
	Kind string `json:"kind"`
	// Attempt is which recovery a `recovery` Trigger is.
	Attempt int `json:"attempt"`
}

// TriggerRecovery is the Trigger kind of a Recovery Run.
const TriggerRecovery = "recovery"

// Activity is what a running Run is doing: its name, and when the flow
// declares its steps, all of them and the index of the current one.
type Activity struct {
	Name  string   `json:"name"`
	Step  *int     `json:"step"`
	Steps []string `json:"steps"`
}

// Failure is what a failed Run failed on: infra, publish, restack, timeout,
// flow or agent. Recovery is set on a failed Recovery Run, and on the
// original once its recoveries are spent.
type Failure struct {
	Kind     string `json:"kind"`
	Recovery *struct {
		Attempt int  `json:"attempt"`
		Of      int  `json:"of"`
		Spent   bool `json:"spent"`
	} `json:"recovery"`
}

// Recovering reports whether Fractory is recovering the Run: a Recovery Run
// that has not ended, or a failed Run with recoveries left.
func (r Record) Recovering() bool {
	switch r.Status {
	case StatusQueued, StatusRunning:
		return r.Trigger.Kind == TriggerRecovery
	case StatusFailed:
		return r.Failure != nil && r.Failure.Recovery != nil && !r.Failure.Recovery.Spent
	}
	return false
}

// Result is the agent's final answer; the manager reads its question and the
// summary of what it did.
type Result struct {
	Outcome  string `json:"outcome"`
	Question string `json:"question"`
	Summary  string `json:"summary"`
}

// Active reports whether the Run is still going.
func (r Record) Active() bool { return r.Status == StatusQueued || r.Status == StatusRunning }

// Question is what a needs-human Run asks, empty for any other status.
func (r Record) Question() string {
	if r.Status != StatusNeedsHuman || r.Result == nil {
		return ""
	}
	return r.Result.Question
}

// Dir is the registry directory: $FRACTORY_HOME/runs, else ~/.fractory/runs.
func Dir() string { return fractoryhome.Sub("runs") }

// Repositories is every checkout the Runs in list were made in, once each and
// sorted, so a lookup across them does not depend on which Run moved last.
func Repositories(list []Record) []string {
	var repos []string
	for _, record := range list {
		if record.RepoPath != "" && !slices.Contains(repos, record.RepoPath) {
			repos = append(repos, record.RepoPath)
		}
	}
	slices.Sort(repos)
	return repos
}

// Parse decodes one record. It refuses another version, and a record missing
// what a row needs, so a half-understood file never reaches the list.
func Parse(data []byte) (Record, error) {
	var record Record
	if err := json.Unmarshal(data, &record); err != nil {
		return Record{}, err
	}
	switch {
	case record.Version != RecordVersion:
		return Record{}, errors.New("unsupported run record version")
	case record.ID == "" || record.TicketRef == "" || record.LogPath == "" || record.UpdatedAt.IsZero():
		return Record{}, errors.New("run record is missing a required field")
	case !slices.Contains([]string{StatusQueued, StatusRunning, StatusDone, StatusFailed, StatusNeedsHuman}, record.Status):
		return Record{}, errors.New("unknown run status")
	}
	return record, nil
}

// Load reads every valid record in dir, active Runs first and then the most
// recently updated. A missing dir is no Runs; an invalid file is skipped.
func Load(dir string) ([]Record, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var records []Record
	bases := map[string]string{}
	configs := map[string]*RepoConfig{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".json") || strings.HasSuffix(name, commentsSuffix) || strings.HasSuffix(name, rerunSuffix) || strings.HasSuffix(name, solvedSuffix) || strings.HasSuffix(name, answerSuffix) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		if record, err := Parse(data); err == nil {
			if _, seen := bases[record.RepoPath]; !seen {
				bases[record.RepoPath] = BaseBranch(record.RepoPath)
				configs[record.RepoPath] = ReadRepoConfig(record.RepoPath)
			}
			record.Config = configs[record.RepoPath]
			record.Base = bases[record.RepoPath]
			if record.Status == StatusRunning {
				record.LogTail = LogTail(record.LogPath)
			}
			records = append(records, record)
		}
	}
	slices.SortStableFunc(records, func(a, b Record) int {
		if a.Active() != b.Active() {
			if a.Active() {
				return -1
			}
			return 1
		}
		return cmp.Compare(b.UpdatedAt.UnixNano(), a.UpdatedAt.UnixNano())
	})
	return records, nil
}

// DefaultBase is the base branch of a repo that names none.
const DefaultBase = "main"

// BaseBranch is the `baseBranch` a repo sets in `.fractory.json`, else
// DefaultBase. An unreadable or malformed file is no setting.
func BaseBranch(repoPath string) string {
	if repoPath == "" {
		return DefaultBase
	}
	data, err := os.ReadFile(filepath.Join(repoPath, ".fractory.json"))
	if err != nil {
		return DefaultBase
	}
	var config struct {
		BaseBranch string `json:"baseBranch"`
	}
	if json.Unmarshal(data, &config) != nil || config.BaseBranch == "" {
		return DefaultBase
	}
	return config.BaseBranch
}
