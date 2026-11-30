package quick

import "testing"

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
