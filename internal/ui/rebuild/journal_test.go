package rebuild

import (
	"fmt"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/rebuild"
)

func TestJournalKeepsTheLastLinesOfOutputAndTheUnfinishedOne(t *testing.T) {
	var j Journal
	for i := 0; i < 10; i++ {
		fmt.Fprintf(&j, "line %d\r\n", i)
	}
	j.Write([]byte("partial"))
	tail := j.Snapshot().Tail
	if len(tail) != tailLines || tail[len(tail)-1] != "partial" || tail[len(tail)-2] != "line 9" {
		t.Fatalf("tail = %q", tail)
	}
}

func TestJournalListsEveryPhaseAndMarksTheOnesNotRunYet(t *testing.T) {
	var j Journal
	j.Report(rebuild.Event{Phase: rebuild.PhaseFetch, State: rebuild.Done, Fact: "abc"})
	j.Report(rebuild.Event{Phase: rebuild.PhaseExport, State: rebuild.Running})
	rows := j.Snapshot().Rows
	if len(rows) != 6 || rows[0].Fact != "abc" || rows[1].State != rebuild.Running || !rows[2].Pending {
		t.Fatalf("rows = %+v", rows)
	}
	if j.Installing() {
		t.Fatal("installing before the install began")
	}
	j.Report(rebuild.Event{Phase: rebuild.PhaseInstall, State: rebuild.Running})
	if !j.Installing() {
		t.Fatal("not installing once the install began")
	}
}

func TestAgoNamesAnAge(t *testing.T) {
	for d, want := range map[string]string{"30s": "moments", "5m": "5m", "3h": "3h", "72h": "3d"} {
		parsed, _ := time.ParseDuration(d)
		if got := Ago(parsed); got != want {
			t.Errorf("Ago(%s) = %q, want %q", d, got, want)
		}
	}
}
