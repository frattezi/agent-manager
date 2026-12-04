package frame

import (
	"strings"
	"testing"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/charmbracelet/x/ansi"
)

func primaryTiers() []Section {
	return []Section{
		{Title: "Run", OneLine: true, More: ",", Pin: [2]string{"?", "keys"}, Primary: [2]string{"space", "answers the question"}, Pairs: [][2]string{
			{"↵/A", "open log"}, {"R", "re-run"}, {".", "mark solved"}, {"H", "show finished"},
		}},
	}
}

func TestThePrimaryPhraseLeadsTheRowTierWhole(t *testing.T) {
	for _, width := range []int{150, 100, 60} {
		legend := PaintLegend(primaryTiers(), width, plainCap(), plainTitle, plainTitle, " · ")
		lines := strings.Split(ansi.Strip(legend.Text), "\n")
		if len(lines) != 1 {
			t.Fatalf("width %d: %d lines, want the row tier alone on one line:\n%s", width, len(lines), legend.Text)
		}
		if !strings.Contains(lines[0], "space answers the question") {
			t.Fatalf("width %d: primary phrase cut or missing: %q", width, lines[0])
		}
		if strings.Index(lines[0], "space") > strings.Index(lines[0], "open log") && strings.Contains(lines[0], "open log") {
			t.Fatalf("width %d: primary is not first: %q", width, lines[0])
		}
		for _, line := range lines {
			if w := ansi.StringWidth(line); w > width {
				t.Fatalf("width %d: row is %d wide: %q", width, w, line)
			}
		}
	}
}

func TestANarrowRowTierCollapsesCutKeysIntoAClickableMore(t *testing.T) {
	for _, width := range []int{60, 70} {
		legend := PaintLegend(primaryTiers(), width, plainCap(), plainTitle, plainTitle, " · ")
		first := strings.Split(ansi.Strip(legend.Text), "\n")[0]
		if strings.Contains(first, "show finished") || !strings.HasSuffix(strings.Join(strings.Fields(first), " "), "… more ? keys") {
			t.Fatalf("width %d: cut keys should end in a more before the pin: %q", width, first)
		}
		if !strings.Contains(first, "space answers the question") {
			t.Fatalf("width %d: primary cut: %q", width, first)
		}
		x := strings.Index(first, "… more")
		hit, ok := legend.Hits.At(x+2, 0)
		if !ok || hit.Key.String() != "," {
			t.Fatalf("width %d: hit on more = %+v, %v; want the row menu key", width, hit, ok)
		}
	}
}

func TestARowTierThatFitsPaintsNoMore(t *testing.T) {
	legend := PaintLegend(primaryTiers(), 150, plainCap(), plainTitle, plainTitle, " · ")
	if strings.Contains(ansi.Strip(strings.Split(legend.Text, "\n")[0]), "more") {
		t.Fatalf("every key fits, so no more: %q", legend.Text)
	}
}

func TestMoreSurvivesTheUntitledLayouts(t *testing.T) {
	tiers := primaryTiers()
	tiers[0].Pin = [2]string{}
	tiers[0].Pairs = append(tiers[0].Pairs, [][2]string{{"a", "alpha"}, {"b", "bravo"}, {"c", "charlie"}, {"d", "delta"}, {"e", "echo"}}...)
	for _, mode := range []LegendMode{Worded, Bare} {
		legend := PaintUntitledLegend(tiers, 30, plainCap(), mode, 1)
		line := ansi.Strip(legend.Text)
		if ansi.StringWidth(line) > 30 || !strings.Contains(line, "…") {
			t.Fatalf("mode %d: %q", mode, line)
		}
		hit, ok := legend.Hits.At(ansi.StringWidth(line)-1, 0)
		if !ok || hit.Key.String() != "," {
			t.Fatalf("mode %d: more hit = %+v, %v in %q", mode, hit, ok, line)
		}
	}
}

func TestThePrimaryPhraseIsClickable(t *testing.T) {
	legend := PaintLegend(primaryTiers(), 150, plainCap(), plainTitle, plainTitle, " · ")
	hit, ok := legend.Hits.At(RailGutter+TitleColumn+3, 0)
	if !ok || hit.Key.String() != " " {
		t.Fatalf("hit = %+v, %v; want the space key", hit, ok)
	}
}

func TestThePinKeepsTheRightEdgeAndIsClickable(t *testing.T) {
	for _, width := range []int{150, 100, 60} {
		legend := PaintLegend(primaryTiers(), width, plainCap(), plainTitle, plainTitle, " · ")
		line := ansi.Strip(legend.Text)
		if !strings.HasSuffix(strings.TrimRight(line, " "), "? keys") {
			t.Fatalf("width %d: the pin is not last on the row: %q", width, line)
		}
		at := ansi.StringWidth(line[:strings.LastIndex(line, "? keys")])
		hit, ok := legend.Hits.At(at, 0)
		if !ok || hit.Key.String() != "?" {
			t.Fatalf("width %d: hit = %+v, %v; want the ? key", width, hit, ok)
		}
		if end := at + len("? keys"); end > width-RailGutter {
			t.Fatalf("width %d: the pin ends at %d, past the right gutter", width, end)
		}
	}
}

func TestANarrowFooterKeepsThePinBesideThePrimary(t *testing.T) {
	for _, mode := range []LegendMode{Worded, Bare} {
		legend := PaintUntitledLegend(primaryTiers(), 30, plainCap(), mode, 2)
		text := ansi.Strip(legend.Text)
		if !strings.Contains(text, "?") {
			t.Fatalf("mode %d: the pin was cut away:\n%s", mode, text)
		}
		pinned := false
		for y, line := range strings.Split(text, "\n") {
			if x := strings.Index(line, "?"); x >= 0 {
				_, pinned = legend.Hits.At(x, y)
			}
		}
		if !pinned {
			t.Fatalf("mode %d: the pin is not clickable:\n%s", mode, text)
		}
	}
}

func scopeFooter(width int, scopes ...[3]string) Footer {
	list := []Section{primaryTiers()[0], {Title: "View", Quiet: true, Faint: true, OneLine: true, Scopes: scopes}}
	return Footer{Width: width, List: list, Measurement: Measurement{Mode: Titled, Rows: 1}}
}

func TestTheFooterIsOneLineAtRestAndGainsOneForAScope(t *testing.T) {
	for _, width := range []int{150, 100} {
		rest := scopeFooter(width).ListLegend()
		if got := strings.Count(rest.Text, "\n") + 1; got != 1 {
			t.Fatalf("width %d: %d lines at rest:\n%s", width, got, rest.Text)
		}
		on := scopeFooter(width, [3]string{"ATTENTION", "w", "show all"}).ListLegend()
		lines := strings.Split(ansi.Strip(on.Text), "\n")
		if len(lines) != 2 || !strings.Contains(lines[1], "ATTENTION") || !strings.Contains(lines[1], "w show all") {
			t.Fatalf("width %d: the scope line is missing:\n%s", width, on.Text)
		}
		if lines[0] != ansi.Strip(rest.Text) {
			t.Fatalf("width %d: the first line moved when the scope appeared:\n%q\n%q", width, lines[0], ansi.Strip(rest.Text))
		}
		hit, ok := on.Hits.At(strings.Index(lines[1], "w show all"), 1)
		if !ok || hit.Key.String() != "w" {
			t.Fatalf("width %d: the scope's key is not clickable: %+v %v", width, hit, ok)
		}
	}
}

func TestBasicGlyphsKeepTheScopeNamedAndClickable(t *testing.T) {
	footer := scopeFooter(100, [3]string{"ARCHIVED", "t", "back to active"}, [3]string{"ATTENTION", "w", "show all"})
	footer.Mode = presentation.GlyphModeBasic
	lines := strings.Split(ansi.Strip(footer.ListLegend().Text), "\n")
	scope := strings.Join(strings.Fields(lines[len(lines)-1]), " ")
	if len(lines) != 2 || !strings.Contains(scope, "ARCHIVED t back to active") || !strings.Contains(scope, "ATTENTION w show all") {
		t.Fatalf("scope line = %q", lines)
	}
}
