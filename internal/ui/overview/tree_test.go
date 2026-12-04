package overview

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
)

func blocked(by ...string) func(*runs.Record) {
	return func(r *runs.Record) { r.BlockedBy = by }
}

func shape(nodes []*Node) string {
	var b strings.Builder
	for i, n := range nodes {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(n.Ref)
		if n.Join {
			b.WriteString("~")
		}
		if n.Cycle {
			b.WriteString("@")
		}
		if len(n.Children) > 0 {
			b.WriteString("(" + shape(n.Children) + ")")
		}
	}
	return b.String()
}

func tree(t *testing.T, list []runs.Record, held []runs.HeldTicket, window Window) []*Node {
	t.Helper()
	o := Compute(list, window, now, held, nil)
	if len(o.Projects) == 0 {
		return nil
	}
	return o.Projects[0].Tree
}

func TestBlockerTreeShapes(t *testing.T) {
	run1 := func(ref string, status string, edit func(*runs.Record)) runs.Record {
		return run(ref, ref, "api", status, time.Hour, edit)
	}
	for _, tc := range []struct {
		name string
		list []runs.Record
		held []runs.HeldTicket
		want string
	}{
		{"a chain", []runs.Record{
			run1("o/api#1", runs.StatusDone, nil),
			run1("o/api#2", runs.StatusRunning, blocked("o/api#1")),
			run1("o/api#3", runs.StatusQueued, blocked("o/api#2")),
		}, nil, "o/api#1(o/api#2(o/api#3))"},
		{"two blockers, second copy a join", []runs.Record{
			run1("o/api#1", runs.StatusRunning, nil),
			run1("o/api#2", runs.StatusRunning, nil),
			run1("o/api#3", runs.StatusQueued, blocked("o/api#1", "o/api#2")),
		}, nil, "o/api#1(o/api#3),o/api#2(o/api#3~)"},
		{"a blocker with no Run", []runs.Record{
			run1("o/api#2", runs.StatusQueued, blocked("o/api#9")),
		}, nil, "o/api#9(o/api#2)"},
		{"a lone unfinished Ticket is its own root", []runs.Record{run1("o/api#1", runs.StatusRunning, nil)}, nil, "o/api#1"},
		{"a lone finished Ticket is not", []runs.Record{run1("o/api#1", runs.StatusDone, nil)}, nil, ""},
		{"held blockers win over the Run's", []runs.Record{
			run1("o/api#1", runs.StatusRunning, nil),
			run1("o/api#4", runs.StatusRunning, nil),
			run1("o/api#2", runs.StatusQueued, blocked("o/api#1")),
		}, []runs.HeldTicket{{RepoPath: "/src/api", TicketRef: "o/api#2", Blockers: []string{"o/api#4"}, Holds: []runs.Hold{{Blocker: "o/api#4", Reason: "not done"}}}},
			"o/api#1,o/api#4(o/api#2)"},
		{"a held Ticket of another Project is ignored", []runs.Record{
			run1("o/api#2", runs.StatusQueued, nil),
		}, []runs.HeldTicket{{RepoPath: "/src/web", TicketRef: "o/api#2", Blockers: []string{"o/api#4"}}}, "o/api#2"},
		{"a cycle is drawn once, as roots", []runs.Record{
			run1("o/api#1", runs.StatusQueued, blocked("o/api#2")),
			run1("o/api#2", runs.StatusQueued, blocked("o/api#1")),
			run1("o/api#3", runs.StatusQueued, blocked("o/api#2")),
		}, nil, "o/api#1@,o/api#2@(o/api#3)"},
		{"a finished tree outside the window is dropped", []runs.Record{
			run("1", "o/api#1", "api", runs.StatusDone, 40*24*time.Hour, nil),
			run("2", "o/api#2", "api", runs.StatusDone, 40*24*time.Hour, blocked("o/api#1")),
			run("3", "o/api#8", "api", runs.StatusRunning, time.Hour, nil),
		}, nil, "o/api#8"},
		{"an unfinished tree outside the window is kept", []runs.Record{
			run("1", "o/api#1", "api", runs.StatusDone, 40*24*time.Hour, nil),
			run("2", "o/api#2", "api", runs.StatusQueued, 40*24*time.Hour, blocked("o/api#1")),
			run("3", "o/api#8", "api", runs.StatusRunning, time.Hour, nil),
		}, nil, "o/api#1(o/api#2),o/api#8"},
	} {
		window := WindowAll
		if strings.Contains(tc.name, "window") {
			window = Window7d
		}
		if got := shape(tree(t, tc.list, tc.held, window)); got != tc.want {
			t.Errorf("%s: tree = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func treeSample() Runs {
	list := []runs.Record{
		run("1", "o/api#1", "api", runs.StatusDone, time.Hour, func(r *runs.Record) { r.Title = "Add the schema" }),
		run("2", "o/api#2", "api", runs.StatusFailed, time.Hour, func(r *runs.Record) { r.Title = "Add the endpoint" }),
		run("3", "o/api#3", "api", runs.StatusQueued, time.Hour, func(r *runs.Record) { r.Title = "Wire the client"; r.BlockedBy = []string{"o/api#1", "o/api#2"} }),
		run("5", "o/api#5", "api", runs.StatusRunning, time.Hour, func(r *runs.Record) { r.Title = "Seed the data"; r.BlockedBy = []string{"o/api#1"} }),
		run("4", "o/api#4", "api", runs.StatusQueued, time.Hour, func(r *runs.Record) { r.Title = "Document it"; r.BlockedBy = []string{"o/api#9"} }),
	}
	held := []runs.HeldTicket{{RepoPath: "/src/api", TicketRef: "o/api#3", Blockers: []string{"o/api#1", "o/api#2"},
		Holds: []runs.Hold{{Blocker: "o/api#2", Reason: "not done: its latest Run failed"}}}}
	return Compute(list, WindowAll, now, held, nil)
}

func TestDrawBlockerTreeAtNarrowAndWideWidths(t *testing.T) {
	for _, width := range []int{34, 100} {
		d := Draw(treeSample(), width, "W", presentation.GlyphModeAdvanced, testPalette)
		text := ansi.Strip(strings.Join(d.Lines, "\n"))
		if width == 100 {
			for _, want := range []string{"Add the schema", "Add the endpoint", "Wire the client", "(join)", "held by #1", "no Run yet"} {
				if !strings.Contains(text, want) {
					t.Errorf("width %d: lacks %q:\n%s", width, want, text)
				}
			}
		}
		if !strings.Contains(text, "├─") || !strings.Contains(text, "└─") {
			t.Errorf("width %d: no box-drawing edges:\n%s", width, text)
		}
		for _, line := range d.Lines {
			if w := ansi.StringWidth(line); w > width {
				t.Errorf("width %d: line is %d cells: %q", width, w, ansi.Strip(line))
			}
		}
	}
}

func TestDrawBlockerTreeUsesASCIIUnderTheCompatibleGlyphMode(t *testing.T) {
	d := Draw(treeSample(), 80, "W", presentation.GlyphModeBasic, testPalette)
	text := ansi.Strip(strings.Join(d.Lines, "\n"))
	if !strings.Contains(text, "`- ") || !strings.Contains(text, "|- ") {
		t.Errorf("no ASCII edges:\n%s", text)
	}
	for _, r := range "├└┬" {
		if strings.ContainsRune(text, r) {
			t.Errorf("box-drawing %q under Compatible mode:\n%s", r, text)
		}
	}
}

func progressSample() Runs {
	list := []runs.Record{
		run("1", "o/api#1", "api", runs.StatusDone, 3*time.Hour, func(r *runs.Record) {
			r.CreatedAt, r.FinishedAt = now.Add(-3*time.Hour), now.Add(-3*time.Hour+20*time.Minute)
		}),
		run("2", "o/api#2", "api", runs.StatusDone, 2*time.Hour, func(r *runs.Record) {
			r.CreatedAt, r.FinishedAt = now.Add(-2*time.Hour), now.Add(-2*time.Hour+24*time.Minute)
		}),
		run("3", "o/api#3", "api", runs.StatusRunning, time.Minute, func(r *runs.Record) {
			r.Title, r.CreatedAt, r.LogTail = "Seed the data", now.Add(-11*time.Minute), "writing seed.sql"
		}),
		run("4", "o/api#4", "api", runs.StatusNeedsHuman, time.Hour, func(r *runs.Record) {
			r.Title, r.Result = "Pick a store", &runs.Result{Question: "Postgres or SQLite?\nThe spec says both."}
		}),
	}
	return Compute(list, WindowAll, now, nil, nil)
}

func TestUsualRunTimeIsTheMedianOfFinishedRuns(t *testing.T) {
	if got := progressSample().Projects[0].Usual; got != 22*time.Minute {
		t.Errorf("Usual = %v, want 22m", got)
	}
}

func TestDrawRunningTicketShowsProgressAndLogLine(t *testing.T) {
	for _, mode := range []presentation.GlyphMode{presentation.GlyphModeAdvanced, presentation.GlyphModeBasic} {
		for _, width := range []int{34, 100} {
			text := ansi.Strip(strings.Join(Draw(progressSample(), width, "W", mode, testPalette).Lines, "\n"))
			flat := strings.Join(strings.Fields(strings.ReplaceAll(text, "│", " ")), " ")
			if width == 100 {
				for _, want := range []string{"11m", "Postgres or SQLite?"} {
					if !strings.Contains(flat, want) {
						t.Errorf("mode %v width %d: lacks %q:\n%s", mode, width, want, text)
					}
				}
				for _, not := range []string{"11m of", "over usual", "writing seed.sql"} {
					if strings.Contains(flat, not) {
						t.Errorf("mode %v width %d: has %q:\n%s", mode, width, not, text)
					}
				}
				if strings.Contains(flat, "The spec says both") {
					t.Errorf("question is more than its first line:\n%s", text)
				}
			}
			if mode == presentation.GlyphModeBasic && strings.ContainsAny(text, "█░├└▰▱▾") {
				t.Errorf("non-ASCII glyph under Compatible mode:\n%s", text)
			}
			for _, line := range strings.Split(text, "\n") {
				if w := ansi.StringWidth(line); w > width {
					t.Errorf("width %d: line is %d cells: %q", width, w, line)
				}
			}
		}
	}
}

func TestDrawRunningTicketWithNoFinishedRunsShowsOnlyItsTime(t *testing.T) {
	list := []runs.Record{run("3", "o/api#3", "api", runs.StatusRunning, time.Minute, func(r *runs.Record) { r.CreatedAt = now.Add(-13 * time.Minute) })}
	text := ansi.Strip(strings.Join(Draw(Compute(list, WindowAll, now, nil, nil), 100, "W", presentation.GlyphModeAdvanced, testPalette).Lines, "\n"))
	if !strings.Contains(text, "13m") || strings.Contains(text, " of ") {
		t.Errorf("want the elapsed time alone:\n%s", text)
	}
}

func find(nodes []*Node, ref string) *Node {
	for _, n := range nodes {
		if n.Ref == ref {
			return n
		}
		if got := find(n.Children, ref); got != nil {
			return got
		}
	}
	return nil
}

func critical(nodes []*Node) string {
	var refs []string
	var walk func(ns []*Node)
	walk = func(ns []*Node) {
		for _, n := range ns {
			if n.Critical {
				refs = append(refs, n.Ref)
			}
			walk(n.Children)
		}
	}
	walk(nodes)
	return strings.Join(refs, ",")
}

func TestCriticalPathAndBlocks(t *testing.T) {
	r := func(ref, status string, by ...string) runs.Record {
		return run(ref, ref, "api", status, time.Hour, blocked(by...))
	}
	for _, tc := range []struct {
		name   string
		list   []runs.Record
		path   string
		blocks map[string]int
	}{
		{"the longer chain", []runs.Record{
			r("o/api#1", runs.StatusRunning), r("o/api#2", runs.StatusQueued, "o/api#1"), r("o/api#3", runs.StatusQueued, "o/api#2"),
			r("o/api#4", runs.StatusRunning), r("o/api#5", runs.StatusQueued, "o/api#4"),
		}, "o/api#1,o/api#2,o/api#3", map[string]int{"o/api#1": 2, "o/api#2": 1, "o/api#3": 0, "o/api#4": 1}},
		{"two equal chains pick the lower number", []runs.Record{
			r("o/api#4", runs.StatusRunning), r("o/api#5", runs.StatusQueued, "o/api#4"),
			r("o/api#1", runs.StatusRunning), r("o/api#2", runs.StatusQueued, "o/api#1"),
		}, "o/api#1,o/api#2", nil},
		{"a join counts its dependent once", []runs.Record{
			r("o/api#1", runs.StatusRunning), r("o/api#2", runs.StatusRunning),
			r("o/api#3", runs.StatusQueued, "o/api#1", "o/api#2"), r("o/api#4", runs.StatusQueued, "o/api#3"),
		}, "o/api#1,o/api#3,o/api#4", map[string]int{"o/api#1": 2, "o/api#2": 2, "o/api#3": 1}},
		{"a finished dependent is not blocked", []runs.Record{
			r("o/api#1", runs.StatusRunning), r("o/api#2", runs.StatusDone, "o/api#1"), r("o/api#3", runs.StatusQueued, "o/api#2"),
		}, "o/api#1,o/api#2,o/api#3", map[string]int{"o/api#1": 1, "o/api#2": 1}},
		{"a cycle counts each Ticket but never itself", []runs.Record{
			r("o/api#1", runs.StatusQueued, "o/api#2"), r("o/api#2", runs.StatusQueued, "o/api#1"), r("o/api#3", runs.StatusQueued, "o/api#2"),
		}, "o/api#2,o/api#3", map[string]int{"o/api#1": 2, "o/api#2": 2}},
		{"a lone Ticket is no path", []runs.Record{r("o/api#1", runs.StatusRunning)}, "", nil},
	} {
		got := tree(t, tc.list, nil, WindowAll)
		if c := critical(got); c != tc.path {
			t.Errorf("%s: critical = %q, want %q", tc.name, c, tc.path)
		}
		for ref, want := range tc.blocks {
			if n := find(got, ref); n == nil || n.Blocks != want {
				t.Errorf("%s: %s blocks %v, want %d", tc.name, ref, n, want)
			}
		}
	}
}

func TestFinishedBranchFoldsAwayUntilShown(t *testing.T) {
	list := []runs.Record{
		run("1", "o/api#1", "api", runs.StatusRunning, time.Hour, nil),
		run("2", "o/api#2", "api", runs.StatusDone, time.Hour, blocked("o/api#1")),
		run("3", "o/api#3", "api", runs.StatusDone, time.Hour, blocked("o/api#2")),
		run("4", "o/api#4", "api", runs.StatusQueued, time.Hour, blocked("o/api#1")),
	}
	for _, tc := range []struct {
		show bool
		has  bool
	}{{false, false}, {true, true}} {
		o := Compute(list, WindowAll, now, nil, nil)
		o.ShowFinished = tc.show
		text := ansi.Strip(strings.Join(Draw(o, 100, "W", presentation.GlyphModeAdvanced, testPalette).Lines, "\n"))
		if has := strings.Contains(text, "#3"); has != tc.has {
			t.Errorf("show %v: #3 drawn = %v:\n%s", tc.show, has, text)
		}
		if !strings.Contains(text, "#4") || !strings.Contains(text, "blocks") {
			t.Errorf("show %v: lacks the open branch or blocks count:\n%s", tc.show, text)
		}
	}
}

func TestCriticalPathIsNamedAndMarkedInEveryGlyphSet(t *testing.T) {
	list := []runs.Record{
		run("1", "o/api#1", "api", runs.StatusRunning, time.Hour, nil),
		run("2", "o/api#2", "api", runs.StatusQueued, time.Hour, blocked("o/api#1")),
		run("3", "o/api#3", "api", runs.StatusQueued, time.Hour, blocked("o/api#1")),
		run("4", "o/api#4", "api", runs.StatusQueued, time.Hour, blocked("o/api#3")),
	}
	for mode, edge := range map[presentation.GlyphMode]string{presentation.GlyphModeAdvanced: "┣━", presentation.GlyphModeBasic: "|="} {
		text := ansi.Strip(strings.Join(Draw(Compute(list, WindowAll, now, nil, nil), 100, "W", mode, testPalette).Lines, "\n"))
		if !strings.Contains(text, "critical path") {
			t.Errorf("%v: topic line lacks the words:\n%s", mode, text)
		}
		if !strings.Contains(text, edge) && !strings.Contains(text, "┗━") && !strings.Contains(text, "`=") {
			t.Errorf("%v: no critical connector:\n%s", mode, text)
		}
	}
}

func TestRunningRowSaysOverOnlyPastTheUsualTimeAndLogsOnlyWhenSelected(t *testing.T) {
	o := progressSample()
	text := func(o Runs) string {
		return ansi.Strip(strings.Join(Draw(o, 100, "W", presentation.GlyphModeAdvanced, testPalette).Lines, "\n"))
	}
	o.Selected = "api\x00o/api#3"
	if got := text(o); !strings.Contains(got, "writing seed.sql") {
		t.Errorf("selected running row has no log line:\n%s", got)
	}
	o.Selected = "api\x00o/api#4"
	if got := text(o); strings.Contains(got, "writing seed.sql") {
		t.Errorf("unselected running row shows its log line:\n%s", got)
	}
	o.Projects[0].Usual = 5 * time.Minute
	if got := text(o); !strings.Contains(got, "11m over usual 5m") {
		t.Errorf("running row past the usual time does not say so:\n%s", got)
	}
}

func queuedSample() Runs {
	list := []runs.Record{
		run("1", "o/api#1", "api", runs.StatusRunning, time.Minute, func(r *runs.Record) { r.Title = "Add the schema" }),
		run("2", "o/api#2", "api", runs.StatusQueued, time.Hour, func(r *runs.Record) {
			r.Title, r.CreatedAt, r.BlockedBy = "Wire the client", now.Add(-time.Hour), []string{"o/api#1"}
		}),
		run("3", "o/api#3", "api", runs.StatusQueued, time.Hour, func(r *runs.Record) {
			r.Title, r.CreatedAt, r.BlockedBy = "Document it", now.Add(-2*time.Hour), []string{"o/api#1"}
		}),
	}
	return Compute(list, WindowAll, now, nil, nil)
}

func TestQueuedRowsFoldToOneLineNamingTheNextTicket(t *testing.T) {
	d := Draw(queuedSample(), 100, "W", presentation.GlyphModeAdvanced, testPalette)
	text := ansi.Strip(strings.Join(d.Lines, "\n"))
	if !strings.Contains(text, "2 queued · next #3 Document it") || strings.Contains(text, "Wire the client") {
		t.Errorf("queued rows are not folded to one line:\n%s", text)
	}
	if len(d.Lanes) != 1 || !strings.Contains(ansi.Strip(d.Lines[d.Lanes[0].Row]), "2 queued") {
		t.Fatalf("lanes = %+v, want the queued line", d.Lanes)
	}
	o := queuedSample()
	o.OpenLanes = map[string]bool{d.Lanes[0].Key: true}
	open := Draw(o, 100, "W", presentation.GlyphModeAdvanced, testPalette)
	if got := ansi.Strip(strings.Join(open.Lines, "\n")); !strings.Contains(got, "Wire the client") || !strings.Contains(got, "Document it") {
		t.Errorf("opened queued fold lacks its rows:\n%s", got)
	}
	for _, row := range open.Rows {
		if row.Ref == "o/api#2" && !strings.Contains(ansi.Strip(open.Lines[row.Row]), "Wire the client") {
			t.Errorf("row %d is %q, want the Wire the client row", row.Row, ansi.Strip(open.Lines[row.Row]))
		}
	}
}
