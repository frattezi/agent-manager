package usage

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/hooks"
	"github.com/YoanWai/agent-manager/internal/store"
)

func TestTranscriptTokensCountsEachMessageIDOnce(t *testing.T) {
	// msg_01 appears twice (1115), msg_02 once (1165); the line with no id and
	// the unparsable line add nothing.
	got, ok := TranscriptTokens(filepath.Join("testdata", "transcript.jsonl"))
	if !ok || got != 2280 {
		t.Fatalf("tokens = %d, ok = %v, want 2280", got, ok)
	}
}

func TestTranscriptTokensUnreadableIsNotZero(t *testing.T) {
	if got, ok := TranscriptTokens(filepath.Join(t.TempDir(), "missing.jsonl")); ok {
		t.Fatalf("an unreadable transcript read as %d", got)
	}
	if _, ok := TranscriptTokens(""); ok {
		t.Fatal("no path read as readable")
	}
}

func TestTokenAndCostLabels(t *testing.T) {
	for n, want := range map[int64]string{912: "912", 4200: "4.2k", 182345: "182k", 1_250_000: "1.2M"} {
		if got := TokenLabel(n); got != want {
			t.Errorf("TokenLabel(%d) = %q, want %q", n, got, want)
		}
	}
	if got := CostLabel(1.236); got != "≈$1.24" {
		t.Fatalf("CostLabel = %q", got)
	}
}

func TestStatuslineRecordsCostAndTokensEvenWithoutLimits(t *testing.T) {
	dir := seeded(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv(hooks.EnvSessionID, "w1")
	transcript, _ := filepath.Abs(filepath.Join("testdata", "transcript.jsonl"))
	now := time.Unix(1738420000, 0)
	for _, path := range []string{transcript, filepath.Join(t.TempDir(), "gone.jsonl")} {
		input := `{"transcript_path": "` + path + `", "cost": {"total_cost_usd": 1.236}}`
		if err := Statusline(dir, strings.NewReader(input), &bytes.Buffer{}, &bytes.Buffer{}, now); err != nil {
			t.Fatal(err)
		}
		st, _ := store.Open(filepath.Join(dir, "state.db"))
		got, err := st.SessionUsage()
		st.Close()
		if err != nil || len(got) != 1 || got[0].Login != "claude@work" || got[0].CostUSD != 1.236 {
			t.Fatalf("usage = %+v, %v", got, err)
		}
		want := int64(2280)
		if path != transcript {
			want = -1
		}
		if got[0].Tokens != want {
			t.Fatalf("tokens = %d, want %d", got[0].Tokens, want)
		}
	}
}
