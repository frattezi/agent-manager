package overview

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
	"github.com/YoanWai/agent-manager/internal/ui/tickets"
)

var testPalette = Palette{
	Swatches: []string{"#ff0000", "#00ff00", "#0000ff"},
	Working:  "#00ffff", Waiting: "#ffff00", Finished: "#00ff00", Errored: "#ff0000", Idle: "#888888",
	Bright: "#ffffff", Text: "#cccccc", Dim: "#999999",
}

func sample() Runs {
	list := []runs.Record{
		run("1", "o/api#1", "api", runs.StatusDone, time.Hour, func(r *runs.Record) {
			r.FinishedAt = now.Add(-time.Hour)
			r.Title = "Add pagination to the list endpoint"
			r.Result = &runs.Result{Summary: "Cursor pagination with a default page of fifty rows."}
			r.PRURL, r.PRState = "https://github.com/o/api/pull/9", "MERGED"
			r.Mode, r.Base = "work", "main"
		}),
		run("2", "o/api#2", "api", runs.StatusFailed, 5*24*time.Hour, finishedAgo(5*24*time.Hour)),
		run("3", "o/api#3", "api", runs.StatusRunning, time.Minute, nil),
		run("4", "o/web#1", "web", runs.StatusNeedsHuman, 2*time.Hour, func(r *runs.Record) { r.Mode = "personal" }),
	}
	return Compute(list, WindowAll, now, nil, nil)
}

func plain(d Drawing) string {
	return strings.NewReplacer("│", " ").Replace(ansi.Strip(strings.Join(d.Lines, "\n")))
}

func lines(d Drawing) []string {
	out := make([]string, len(d.Lines))
	for i, l := range d.Lines {
		out[i] = ansi.Strip(l)
	}
	return out
}

func TestDrawReadsAtNarrowAndWideWidths(t *testing.T) {
	for _, width := range []int{34, 100} {
		d := Draw(sample(), width, "W", presentation.GlyphModeAdvanced, testPalette)
		text := strings.Join(strings.Fields(plain(d)), " ")
		for _, want := range []string{"Window all", "W or click", "api", "WORK", "base main", "web", "PERSONAL", "Ungrouped", "#1", "#3"} {
			if !strings.Contains(text, want) {
				t.Errorf("width %d: Overview lacks %q:\n%s", width, want, plain(d))
			}
		}
		for _, line := range d.Lines {
			if w := ansi.StringWidth(line); w > width {
				t.Errorf("width %d: line is %d cells: %q", width, w, ansi.Strip(line))
			}
		}
		if d.WindowRow != 0 || strings.ContainsAny(plain(d), "╭╮╰╯") {
			t.Errorf("WindowRow = %d or a border is drawn:\n%s", d.WindowRow, plain(d))
		}
	}
}

func TestDrawPulseNamesWindowFlightAndFinished(t *testing.T) {
	first := lines(Draw(sample(), 120, "W", presentation.GlyphModeAdvanced, testPalette))[0]
	for _, want := range []string{"Window all", "1 running", "1 needs-human", "2 finished"} {
		if !strings.Contains(first, want) {
			t.Errorf("pulse lacks %q: %q", want, first)
		}
	}
}

func TestDrawRightColumnsAlignWithWideTitles(t *testing.T) {
	o := Compute([]runs.Record{
		run("1", "o/api#1", "api", runs.StatusRunning, time.Minute, func(r *runs.Record) { r.Title = "plain title" }),
		run("2", "o/api#22", "api", runs.StatusRunning, time.Minute, func(r *runs.Record) { r.Title = "日本語のタイトルです漢字漢字漢字漢字漢字漢字" }),
		run("3", "o/api#333", "api", runs.StatusRunning, time.Minute, func(r *runs.Record) {
			r.Title = "emoji 🚀🚀🚀 title 🎉🎉🎉🎉🎉🎉🎉🎉🎉🎉🎉🎉🎉🎉🎉"
		}),
	}, WindowAll, now, nil, nil)
	d := Draw(o, 100, "W", presentation.GlyphModeAdvanced, testPalette)
	var rows []string
	for _, l := range lines(d) {
		if strings.Contains(l, "▰") {
			rows = append(rows, l)
		}
	}
	if len(rows) != 3 {
		t.Fatalf("want 3 work rows:\n%s", plain(d))
	}
	at := func(row string) int { return ansi.StringWidth(row[:strings.Index(row, "▰")]) }
	for _, row := range rows {
		if at(row) != at(rows[0]) || ansi.StringWidth(row) != ansi.StringWidth(rows[0]) {
			t.Errorf("a column moved:\n%s", strings.Join(rows, "\n"))
		}
	}
}

func TestDrawNarrowDropsDetailThenStageNeverNumber(t *testing.T) {
	o := Compute([]runs.Record{run("1", "o/api#7", "api", runs.StatusRunning, time.Minute, func(r *runs.Record) { r.Title = "work" })}, WindowAll, now, nil, nil)
	for _, tc := range []struct {
		width         int
		stage, detail bool
	}{{100, true, true}, {50, true, false}, {20, false, false}} {
		row := ""
		for _, l := range lines(Draw(o, tc.width, "W", presentation.GlyphModeAdvanced, testPalette)) {
			if strings.Contains(l, "work") {
				row = l
			}
		}
		if strings.Contains(row, "▰") != tc.stage || strings.Contains(row, "1h 1m") != tc.detail || !strings.Contains(row, "#7") || !strings.Contains(row, "█") {
			t.Errorf("width %d: %q", tc.width, row)
		}
	}
}

func TestDrawPlainGlyphsInTheWholeBody(t *testing.T) {
	text := plain(Draw(sample(), 100, "W", presentation.GlyphModeBasic, testPalette))
	for _, r := range text {
		if r > 0x7f && r != '…' {
			t.Fatalf("non-plain glyph %q in:\n%s", r, text)
		}
	}
}

func TestDrawTopicsFromTheSnapshotAndFolds(t *testing.T) {
	list := []runs.Record{
		run("1", "o/api#1", "api", runs.StatusRunning, time.Minute, func(r *runs.Record) { r.Title = "Alpha work" }),
		run("2", "o/api#2", "api", runs.StatusNeedsHuman, time.Hour, func(r *runs.Record) {
			r.Title = "Beta work"
			r.Result = &runs.Result{Question: "Which schema?"}
		}),
		run("3", "o/api#3", "api", runs.StatusQueued, 2*time.Hour, func(r *runs.Record) { r.Title = "Loose work" }),
	}
	snap := tickets.Snapshot{Version: 1, RepoPath: "/src/api", UpdatedAt: now, Tickets: []tickets.Ticket{
		{Ref: "o/api#10", Title: "The epic", Status: "in_progress"},
		{Ref: "o/api#1", Status: "in_progress", Parent: "o/api#10"},
		{Ref: "o/api#2", Status: "ready", Parent: "o/api#10"},
		{Ref: "o/api#3", Status: "backlog"},
	}}
	o := WithBoards(Compute(list, WindowAll, now, nil, nil), []tickets.Snapshot{snap}, now)
	d := Draw(o, 100, "W", presentation.GlyphModeAdvanced, testPalette)
	text := plain(d)
	for _, want := range []string{"#10 The epic", "Ungrouped", "topic not recorded", "Alpha work", "Which schema?", "1 in progress", "1 ready"} {
		if !strings.Contains(text, want) {
			t.Errorf("lacks %q:\n%s", want, text)
		}
	}
	if len(d.Topics) != 2 {
		t.Fatalf("topics %+v", d.Topics)
	}
	o.Folded = map[string]bool{d.Topics[0].Key: true}
	folded := plain(Draw(o, 100, "W", presentation.GlyphModeAdvanced, testPalette))
	if strings.Contains(folded, "Alpha work") || strings.Contains(folded, "Beta work") || !strings.Contains(folded, "▸") || !strings.Contains(folded, "Loose work") {
		t.Errorf("fold:\n%s", folded)
	}
}

func TestDrawMetricsHasNoBrailleUnderCompatibleGlyphs(t *testing.T) {
	braille := func(s string) bool {
		for _, r := range s {
			if r >= 0x2800 && r <= 0x28FF {
				return true
			}
		}
		return false
	}
	o := sample()
	for range 3 {
		o.Projects[0].Durations = append(o.Projects[0].Durations, 40*time.Minute, 5*time.Minute)
	}
	if !braille(ansi.Strip(strings.Join(DrawMetrics(o.Projects[0], 80, presentation.GlyphModeAdvanced, testPalette), "\n"))) {
		t.Fatal("Advanced draws no braille, so the Compatible check proves nothing")
	}
	if text := strings.Join(DrawMetrics(o.Projects[0], 80, presentation.GlyphModeBasic, testPalette), "\n"); braille(text) {
		t.Errorf("Compatible mode drew braille:\n%s", text)
	}
}

func TestDrawEmptyStates(t *testing.T) {
	if text := plain(Draw(Runs{Window: WindowAll}, 60, "W", presentation.GlyphModeAdvanced, testPalette)); !strings.Contains(text, "No Runs yet") {
		t.Errorf("empty all window: %q", text)
	}
	if text := plain(Draw(Runs{Window: Window7d}, 60, "", presentation.GlyphModeAdvanced, testPalette)); !strings.Contains(text, "No Runs in the last 7d") || !strings.Contains(text, "click for 30d") {
		t.Errorf("empty 7d window: %q", text)
	}
}

func TestMergeFoldsLongWindowsIntoWeeks(t *testing.T) {
	bars := make([]Bucket, 100)
	for i := range bars {
		bars[i].Done = 1
	}
	got, factor := merge(bars, false, 30)
	if factor != 7 || len(got) != 15 || got[0].Done != 7 || got[14].Done != 2 {
		t.Errorf("factor %d, %d buckets, first %+v", factor, len(got), got[0])
	}
	if got, factor := merge(bars[:24], true, 10); factor != 3 || len(got) != 8 {
		t.Errorf("hours: factor %d, %d buckets", factor, len(got))
	}
}

func TestDrawShowsTheStepTrackAndWhatAFailureSaid(t *testing.T) {
	list := []runs.Record{
		run("1", "o/api#1", "api", runs.StatusRunning, time.Minute, func(r *runs.Record) {
			step := 1
			r.Activity = &runs.Activity{Name: "review", Step: &step, Steps: []string{"a", "b", "c"}}
		}),
		run("2", "o/api#2", "api", runs.StatusFailed, time.Hour, func(r *runs.Record) {
			r.Failure = &runs.Failure{Kind: "infra"}
			r.Result = &runs.Result{Outcome: "failed", Summary: "docker daemon unreachable\nmore"}
		}),
	}
	text := plain(Draw(Compute(list, WindowAll, now, nil, nil), 120, "W", presentation.GlyphModeBasic, testPalette))
	for _, want := range []string{"##-", "infra", "failed: docker daemon unreachable"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
}
