package frame

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func primaryTiers() []Section {
	return []Section{
		{Title: "Run", OneLine: true, Primary: [2]string{"space", "answers the question"}, Pairs: [][2]string{
			{"↵/A", "open log"}, {"R", "re-run"}, {".", "mark solved"}, {"H", "show finished"},
		}},
		{Title: "View", Quiet: true, Faint: true, OneLine: true, Pairs: [][2]string{
			{"↑ ↓", "navigate"}, {"n", "new"}, {"T", "terminal"}, {"/", "search"}, {"q", "quit"}, {"?", "more"},
		}},
	}
}

func TestThePrimaryPhraseLeadsTheRowTierWhole(t *testing.T) {
	for _, width := range []int{150, 100, 60} {
		legend := PaintLegend(primaryTiers(), width, plainCap(), plainTitle, plainTitle, " · ")
		lines := strings.Split(ansi.Strip(legend.Text), "\n")
		if len(lines) != 2 {
			t.Fatalf("width %d: %d lines, want the two tiers one line each:\n%s", width, len(lines), legend.Text)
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

func TestANarrowRowTierDropsSecondaryKeysBeforeThePrimary(t *testing.T) {
	legend := PaintLegend(primaryTiers(), 60, plainCap(), plainTitle, plainTitle, " · ")
	first := strings.Split(ansi.Strip(legend.Text), "\n")[0]
	if strings.Contains(first, "show finished") || !strings.Contains(first, "…") {
		t.Fatalf("the last secondary key should go first, marked: %q", first)
	}
}

func TestThePrimaryPhraseIsClickable(t *testing.T) {
	legend := PaintLegend(primaryTiers(), 150, plainCap(), plainTitle, plainTitle, " · ")
	hit, ok := legend.Hits.At(RailGutter+TitleColumn+3, 0)
	if !ok || hit.Key.String() != " " {
		t.Fatalf("hit = %+v, %v; want the space key", hit, ok)
	}
}
