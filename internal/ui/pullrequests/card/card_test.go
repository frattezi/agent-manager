package card

import (
	"slices"
	"testing"
)

func TestOfferedKeepsOnlyPromptsWithThePlaceholder(t *testing.T) {
	rows := []Prompt{{"a", "fix {pr}"}, {"b", "nothing"}, {"c", "{pr} and {pr}"}}
	if got := Offered(rows); !slices.Equal(got, []Prompt{rows[0], rows[2]}) {
		t.Fatalf("offered %v", got)
	}
}

func TestExpandReplacesEveryPlaceholderWithTheURL(t *testing.T) {
	if got := Expand("{pr} then {pr}", "u"); got != "u then u" {
		t.Fatalf("expanded %q", got)
	}
}

func TestSessionNameIsOneSegmentOfNumberAndPromptName(t *testing.T) {
	if got := (Target{Number: 7}).SessionName(Prompt{Name: " fix  the/build "}); got != "pr-7-fix-the-build" {
		t.Fatalf("name %q", got)
	}
}
