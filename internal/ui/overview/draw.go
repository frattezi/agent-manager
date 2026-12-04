package overview

import (
	"fmt"
	"hash/fnv"
	"strings"
	"time"

	"github.com/NimbleMarkets/ntcharts/barchart"
	"github.com/NimbleMarkets/ntcharts/sparkline"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
)

// Palette is the theme's colours the Overview draws in, as hex.
type Palette struct {
	Swatches                                  []string
	Working, Waiting, Finished, Errored, Idle string
	Bright, Text, Dim, Accent                 string
}

// Drawing is what an Overview draws to: its lines, and which one is the window
// label, so a click on it can step the window.
type Drawing struct {
	Lines     []string
	WindowRow int
	// Topics are every topic line drawn, folded or not.
	Topics []TopicLine
	// Rows are the work rows drawn, the places the cursor can stand.
	Rows []WorkRow
	// Lanes are the Worktrees lanes drawn and Worktrees their open rows.
	Lanes     []LaneLine
	Worktrees []WorktreeRow
}

// LaneLine is a Worktrees lane's line in a Drawing, so a click on it can open
// or fold the lane.
type LaneLine struct {
	Row int
	Key string
}

// WorktreeRow is an open worktree's row in a Drawing.
type WorktreeRow struct {
	Row                int
	Key, Lane          string
	Repo, Path, Branch string
	Ticket             string
	Ref, RunID         string
	Session            string
}

// WorkRow is a Ticket's work row in a Drawing. Key names it across redraws.
type WorkRow struct {
	Row   int
	Key   string
	Topic string
	Ref   string
	RunID string
	// Number and Stage are how the row writes the Ticket and its stage.
	Number string
	Stage  string
}

// ColorIndex is the swatch a Project name picks; stable across restarts and
// themes because it is a hash of the name alone.
func ColorIndex(name string, swatches int) int {
	if swatches <= 0 {
		return 0
	}
	h := fnv.New32a()
	h.Write([]byte(name))
	return int(h.Sum32() % uint32(swatches))
}

type painter struct {
	palette Palette
	basic   bool
	glyphs  presentation.GlyphSet
	turn    bool
	frame   int
	easing  map[string]bool
	// selected is the Key of the work row under the cursor and open the
	// Keys of the lanes drawn opened, the queued folds among them.
	selected string
	open     map[string]bool
}

func (p painter) fg(hex string) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(hex))
}

func (p painter) status(status string) string {
	switch status {
	case runs.StatusRunning:
		return p.palette.Working
	case runs.StatusNeedsHuman:
		return p.palette.Waiting
	case runs.StatusDone:
		return p.palette.Finished
	case runs.StatusFailed:
		return p.palette.Errored
	}
	return p.palette.Idle
}

// TopicLine is a topic's line in a Drawing, so a click on it can fold it.
type TopicLine struct {
	Row int
	Key string
}

// Draw renders the Runs Overview at width. windowKey is the key that steps the
// window, named on the pulse line. Every line is at most width cells wide.
func Draw(o Runs, width int, windowKey string, mode presentation.GlyphMode, palette Palette) Drawing {
	p := painter{palette: palette, basic: mode == presentation.GlyphModeBasic, glyphs: presentation.GlyphsFor(mode), turn: o.Turn, frame: o.Frame, easing: o.Easing, selected: o.Selected, open: o.OpenLanes}
	inner := max(width-2, 10)
	d := Drawing{Lines: []string{p.pulse(o, windowKey, inner), ""}}
	if len(o.Projects) == 0 {
		empty := "No Runs yet"
		if o.Window != WindowAll {
			empty = "No Runs in the last " + o.Window.Label()
		}
		d.Lines = append(d.Lines, p.fg(palette.Dim).Render(empty))
		return d
	}
	for _, project := range o.Projects {
		d.Lines = append(d.Lines, p.project(project, o.Folded, o.OpenLanes, o.ShowFinished, inner, &d)...)
		d.Lines = append(d.Lines, "")
	}
	return d
}

// pulse is the Overview's first line: the window, what is in flight and what
// the window finished.
func (p painter) pulse(o Runs, windowKey string, width int) string {
	var queued, running, needs, failed, finished int
	for _, project := range o.Projects {
		queued += project.Stages[runs.StageQueued]
		running += project.Stages[runs.StageRunning]
		needs += project.Stages[runs.StageNeedsYou]
		failed += project.Stages[runs.StageFailed]
		for _, b := range project.Buckets {
			finished += b.Done + b.Failed
		}
	}
	sep := p.sep()
	hint := "click"
	if windowKey != "" {
		hint = windowKey + " or click"
	}
	flight := "nothing in flight"
	if queued+running+needs+failed > 0 {
		flight = fmt.Sprintf("%d needs you"+sep+"%d failed"+sep+"%d running"+sep+"%d queued", needs, failed, running, queued)
	}
	line := p.fg(p.palette.Dim).Render("Window ") + p.fg(p.palette.Bright).Bold(true).Render(o.Window.Label()) +
		p.fg(p.palette.Dim).Render("  "+hint+" for "+o.Window.Next().Label()+"  "+sep+"  "+flight+fmt.Sprintf(sep+"%d finished in window", finished))
	return fit(line, width)
}

func fit(s string, width int) string { return ansi.Truncate(s, width, "…") }

func gate(merge string) string {
	switch {
	case strings.HasPrefix(merge, "PR Gate"):
		return "PR Gate on · auto-merge off"
	case strings.HasPrefix(merge, "Auto-merge"):
		return "PR Gate off · auto-merge on"
	}
	return "PR Gate " + runs.Unknown + " · auto-merge " + runs.Unknown
}

func (p painter) badge(mode string) string {
	return p.fg(p.palette.Bright).Background(lipgloss.Color(p.palette.Dim)).Render(" " + strings.ToUpper(mode) + " ")
}

func wrap(s string, width int) []string {
	return strings.Split(ansi.Wrap(s, width, ""), "\n")
}

// sep is what separates the facts of a line; the plain set has no middle dot.
func (p painter) sep() string {
	if p.basic {
		return " | "
	}
	return " · "
}

func (p painter) label(s string) string { return p.fg(p.palette.Dim).Render(s) }

func (p painter) cell() string {
	if p.basic {
		return "#"
	}
	return "█"
}

var (
	turnFrames      = [...]string{"◐", "◓", "◑", "◒"}
	basicTurnFrames = [...]string{"|", "/", "-", "\\"}
)

// stateCell is a work row's state glyph; a running row's turns when p.turn.
func (p painter) stateCell(n *Node) string {
	if !p.turn || n.Run == nil || n.Run.Status != runs.StatusRunning {
		return p.cell()
	}
	if p.basic {
		return basicTurnFrames[p.frame%len(basicTurnFrames)]
	}
	return turnFrames[p.frame%len(turnFrames)]
}

// merge folds buckets into groups of factor, so a long window fits the width.
func merge(buckets []Bucket, hourly bool, fit int) ([]Bucket, int) {
	factor := 1
	for (len(buckets)+factor-1)/factor > fit {
		switch {
		case hourly:
			factor++
		case factor == 1:
			factor = 7
		default:
			factor += 7
		}
	}
	if factor == 1 {
		return buckets, 1
	}
	var out []Bucket
	for i := 0; i < len(buckets); i += factor {
		group := Bucket{Start: buckets[i].Start}
		for _, b := range buckets[i:min(i+factor, len(buckets))] {
			group.Done += b.Done
			group.Failed += b.Failed
			group.NeedsHuman += b.NeedsHuman
		}
		out = append(out, group)
	}
	return out, factor
}

func (p painter) throughput(project Project, width int) []string {
	var done, failed, needs int
	for _, b := range project.Buckets {
		done, failed, needs = done+b.Done, failed+b.Failed, needs+b.NeedsHuman
	}
	if done+failed+needs == 0 {
		return []string{p.label("History   ") + "no Run finished"}
	}
	bars, factor := merge(project.Buckets, project.Hourly, width)
	unit := "day"
	switch {
	case project.Hourly && factor == 1:
		unit = "hour"
	case project.Hourly:
		unit = fmt.Sprintf("%d hours", factor)
	case factor == 7:
		unit = "week"
	case factor > 1:
		unit = fmt.Sprintf("%d days", factor)
	}
	legend := fmt.Sprintf("%s %d done  %s %d failed  %s %d needs-human",
		p.fg(p.palette.Finished).Render(p.cell()), done, p.fg(p.palette.Errored).Render(p.cell()), failed, p.fg(p.palette.Waiting).Render(p.cell()), needs)
	rows := []string{p.label("Run history: finished per " + unit)}
	rows = append(rows, wrap(legend, width)...)
	chart := barchart.New(len(bars), 4, barchart.WithNoAxis(), barchart.WithNoAutoBarWidth(), barchart.WithBarWidth(1), barchart.WithBarGap(0))
	for _, b := range bars {
		chart.Push(barchart.BarData{Values: []barchart.BarValue{
			{Name: "done", Value: float64(b.Done), Style: p.fg(p.palette.Finished)},
			{Name: "failed", Value: float64(b.Failed), Style: p.fg(p.palette.Errored)},
			{Name: "needs-human", Value: float64(b.NeedsHuman), Style: p.fg(p.palette.Waiting)},
		}})
	}
	chart.Draw()
	return append(rows, strings.Split(chart.View(), "\n")...)
}

func (p painter) funnel(f Funnel, width int) []string {
	rows := []string{p.label("Pull requests, counted in Tickets (history)")}
	stages := []struct {
		name  string
		n     int
		color string
	}{{"Tickets", f.Tickets, p.palette.Text}, {"opened", f.Opened, p.palette.Working}, {"merged", f.Merged, p.palette.Finished}, {"closed", f.Closed, p.palette.Errored}}
	room := max(width-14, 1)
	for _, s := range stages {
		length := 0
		if f.Tickets > 0 {
			length = (s.n*room + f.Tickets - 1) / f.Tickets
		}
		rows = append(rows, fmt.Sprintf("%-8s %3d ", s.name, s.n)+p.fg(s.color).Render(strings.Repeat(p.cell(), length)))
	}
	return rows
}

func (p painter) durations(list []time.Duration, width int) string {
	if len(list) == 0 {
		return p.label("Run history: time  ") + "no finished Run with a recorded end"
	}
	const prefix = "Run history: time  "
	suffix := fmt.Sprintf("  latest %s · longest %s", span(list[len(list)-1]), span(maxOf(list)))
	room := max(width-len(prefix)-ansi.StringWidth(suffix), 4)
	if len(list) > room {
		list = list[len(list)-room:]
	}
	chart := sparkline.New(len(list), 1, sparkline.WithStyle(p.fg(p.palette.Working)))
	for _, d := range list {
		chart.Push(d.Seconds())
	}
	if p.basic {
		chart.Draw()
	} else {
		chart.DrawBraille()
	}
	return p.label(prefix) + chart.View() + p.label(suffix)
}

func maxOf(list []time.Duration) time.Duration {
	out := list[0]
	for _, d := range list {
		out = max(out, d)
	}
	return out
}

// span is a duration to one or two units: 45s, 12m, 1h 5m, 3d 4h.
func span(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d/time.Second))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d/time.Minute))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh %dm", int(d/time.Hour), int(d%time.Hour/time.Minute))
	}
	return fmt.Sprintf("%dd %dh", int(d/(24*time.Hour)), int(d%(24*time.Hour)/time.Hour))
}

func (p painter) windowLabel(window Window, windowKey string, width int) string {
	label := p.fg(p.palette.Dim).Render("Window ") + p.fg(p.palette.Bright).Bold(true).Render(window.Label())
	hint := "click"
	if windowKey != "" {
		hint = windowKey + " or click"
	}
	label += p.fg(p.palette.Dim).Render("  " + hint + " for " + window.Next().Label())
	return fit(label, width)
}

// excerptLines caps a summary so one long Run cannot fill the Overview; the
// whole text stays in the Run's own detail.
const excerptLines = 3

// excerpt is a summary's first paragraph, indented and wrapped to at most
// excerptLines, the last one ending in … when anything was cut.
func (p painter) excerpt(summary string, width int) []string {
	summary = strings.TrimSpace(summary)
	if summary == "" {
		summary = "no summary recorded"
	}
	paragraph, rest, _ := strings.Cut(strings.ReplaceAll(summary, "\r\n", "\n"), "\n\n")
	lines := wrap(strings.Join(strings.Fields(paragraph), " "), width-2)
	if len(lines) > excerptLines || strings.TrimSpace(rest) != "" {
		cut := min(len(lines), excerptLines)
		lines = lines[:cut]
		lines[cut-1] = ansi.Truncate(lines[cut-1]+" …", width-2, "…")
	}
	rows := make([]string, len(lines))
	for i, line := range lines {
		rows[i] = "  " + p.fg(p.palette.Dim).Render(line)
	}
	return rows
}
