package usage

import (
	"testing"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
)

func TestStepWrapsBothWays(t *testing.T) {
	if Step(3, 1) != 0 || Step(0, -1) != 3 || Step(1, 1) != 2 {
		t.Fatal("the stepper does not wrap")
	}
}

func TestStepperHitFindsArrowsAndStops(t *testing.T) {
	s := DrawStepper(0, presentation.GlyphModeAdvanced)
	if _, d := s.Hit(s.Prev[0]); d != -1 {
		t.Fatalf("prev arrow delta = %d", d)
	}
	if _, d := s.Hit(s.Next[0]); d != 1 {
		t.Fatalf("next arrow delta = %d", d)
	}
	for i, r := range s.Stops {
		if stop, _ := s.Hit(r[0] + 1); stop != i {
			t.Fatalf("stop %d hit as %d", i, stop)
		}
	}
	if stop, d := s.Hit(500); stop != -1 || d != 0 {
		t.Fatal("blank answered")
	}
}
