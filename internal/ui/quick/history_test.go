package quick

import (
	"testing"
	"time"
)

func TestHistoryWalk(t *testing.T) {
	h := History{}
	h.Load([]HistoryRow{{Text: "newest"}, {Text: "middle"}, {Text: "oldest"}})
	type step struct {
		older bool
		want  string
		moved bool
	}
	for i, s := range []step{
		{false, "", false},
		{true, "newest", true},
		{true, "middle", true},
		{true, "oldest", true},
		{true, "", false},
		{false, "middle", true},
		{false, "newest", true},
		{false, "my draft", true},
		{false, "", false},
		{true, "newest", true},
	} {
		got, moved := h.Step(s.older, "my draft")
		if got != s.want || moved != s.moved {
			t.Fatalf("step %d: got %q,%v want %q,%v", i, got, moved, s.want, s.moved)
		}
	}
}

func TestHistoryWithNoRowsNeverMoves(t *testing.T) {
	h := History{}
	h.Load(nil)
	for _, older := range []bool{true, false} {
		if _, moved := h.Step(older, "x"); moved {
			t.Fatal("moved with no rows")
		}
	}
}

func TestHistoryAskOnce(t *testing.T) {
	h := History{}
	if !h.Ask() || h.Ask() {
		t.Fatal("the read is asked for once")
	}
	if !h.Load(nil) || h.Load(nil) {
		t.Fatal("only the first answer finds a step waiting")
	}
}

func TestHistoryChip(t *testing.T) {
	h := History{}
	if h.chip("⟲", -1, false) != "" {
		t.Fatal("a chip before the read")
	}
	h.Load(nil)
	if h.chip("⟲", -1, false) != "" {
		t.Fatal("a chip with nothing recorded")
	}
	h.Load([]HistoryRow{{Text: "a", Sent: true, At: time.Now().Add(-3 * time.Minute)}, {Text: "b", At: time.Now().Add(-14 * time.Minute)}})
	for _, tc := range []struct {
		step    string
		matched int
		compact bool
		want    string
	}{
		{"", -1, false, "⟲ history 2"},
		{"", 1, false, "⟲ history 1 of 2 match"},
		{"old", -1, false, "⟲ history 1/2 · sent 3m ago"},
		{"", -1, true, "⟲ 1/2 · sent"},
		{"old", -1, false, "⟲ history 2/2 · closed 14m ago, never sent"},
		{"new", -1, false, "⟲ history 1/2 · sent 3m ago"},
		{"new", -1, false, "⟲ history 2 · your draft"},
	} {
		switch tc.step {
		case "old":
			h.Step(true, "d")
		case "new":
			h.Step(false, "d")
		}
		if got := h.chip("⟲", tc.matched, tc.compact); got != tc.want {
			t.Fatalf("after %q: %q, want %q", tc.step, got, tc.want)
		}
	}
}
