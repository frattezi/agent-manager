package ui

import (
	"encoding/json"

	"github.com/YoanWai/agent-manager/internal/rebuild"
	uirebuild "github.com/YoanWai/agent-manager/internal/ui/rebuild"
)

const rebuildHandoverSetting = "rebuild_handover"

// rebuildHandover is the record a Rebuild leaves for the launch that follows
// its restart.
type rebuildHandover struct {
	Installed string `json:"installed"`
	Source    string `json:"source"`
	Archived  string `json:"archived"`
}

// recordRebuildHandover stores what the restart is about to hand over. A
// store that cannot be written costs only the toast.
func (m *Model) recordRebuildHandover(source uirebuild.Source, result rebuild.Result) {
	if m.services.store == nil {
		return
	}
	raw, err := json.Marshal(rebuildHandover{Installed: result.Version, Source: source.String(), Archived: result.Archived.Version})
	if err == nil {
		err = m.services.store.SetSetting(rebuildHandoverSetting, string(raw))
	}
	if err != nil {
		m.reportErr("recording the rebuild: " + err.Error())
	}
}

// announceRebuildHandover shows the toast once and clears the record. A
// record naming a version other than the one running means the exec did not
// happen, so it is cleared without a toast.
func (m *Model) announceRebuildHandover() {
	if m.services.store == nil {
		return
	}
	raw, err := m.services.store.Setting(rebuildHandoverSetting)
	if err != nil || raw == "" {
		return
	}
	if err := m.services.store.SetSetting(rebuildHandoverSetting, ""); err != nil {
		return
	}
	var h rebuildHandover
	if json.Unmarshal([]byte(raw), &h) != nil || h.Installed != m.release.Version {
		return
	}
	text := "rebuilt: now running " + h.Installed + " from " + h.Source
	if h.Archived != "" {
		text += "; archived " + h.Archived + ", roll back with: agent-manager rollback " + h.Archived
	}
	m.reportDone(text)
}
