package persist

import (
	"github.com/YoanWai/agent-manager/internal/store"
	tea "github.com/charmbracelet/bubbletea"
)

// PromptHistory is the store's Prompt History as a read sees it.
type PromptHistory interface {
	PromptHistory() ([]store.PromptHistoryEntry, error)
}

// HistoryMsg is the Prompt History as one read found it, newest first. Gen
// is the quick bar's generation, so the answer lands on the bar that asked.
type HistoryMsg struct {
	Gen  uint64
	Rows []store.PromptHistoryEntry
	Err  error
}

// HistoryCmd reads the history off the update path.
func HistoryCmd(history PromptHistory, gen uint64) tea.Cmd {
	return func() tea.Msg {
		rows, err := history.PromptHistory()
		return HistoryMsg{Gen: gen, Rows: rows, Err: err}
	}
}
