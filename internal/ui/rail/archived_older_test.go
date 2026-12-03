package rail

import (
	"testing"
	"time"
)

func TestArchivedViewFoldsSessionsOlderThanThirtyDays(t *testing.T) {
	now := time.Now()
	m := New(nil)
	m.Reconcile(Snapshot{Sessions: []Session{
		{ID: "new", Name: "new", Archived: true, LastStatusAt: now.Add(-24 * time.Hour)},
		{ID: "old", Name: "old", Archived: true, LastStatusAt: now.Add(-ArchivedFoldAfter - time.Hour)},
	}})
	m.SetArchived(true)
	ids := func() (sessions []string, older int) {
		for _, row := range m.rows {
			switch row.kind {
			case SessionRow:
				sessions = append(sessions, row.sess.ID)
			case OlderArchivedRow:
				older = row.older
			}
		}
		return
	}
	if sessions, older := ids(); len(sessions) != 1 || sessions[0] != "new" || older != 1 {
		t.Fatalf("folded: sessions %v, older %d; want [new] and one folded", sessions, older)
	}
	m.setRowFolded(treeRow{kind: OlderArchivedRow}, false)
	m.rebuildRows()
	if sessions, older := ids(); len(sessions) != 2 || older != 1 {
		t.Fatalf("unfolded: sessions %v, older %d; want both listed under the line", sessions, older)
	}
}
