package usage

import (
	"os"
	"strings"
	"testing"
)

func TestParseOpencodeStatsReadsTopLevelCostAndTokens(t *testing.T) {
	data, err := os.ReadFile("testdata/opencode_stats.json")
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseOpencodeStats(data)
	if err != nil {
		t.Fatal(err)
	}
	if got.CostUSD != 1.2345 || got.Tokens != 1002000 {
		t.Fatalf("totals = %+v", got)
	}
}

func TestParseOpencodeStatsTakesTokensAsOneNumber(t *testing.T) {
	got, err := ParseOpencodeStats([]byte(`{"cost":0,"tokens":42}`))
	if err != nil || got.Tokens != 42 {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestParseOpencodeStatsRefusesOutputWithoutCost(t *testing.T) {
	for _, in := range []string{`{"tokens":1}`, `nope`} {
		if _, err := ParseOpencodeStats([]byte(in)); err == nil {
			t.Fatalf("%q parsed", in)
		}
	}
}

func TestOpencodeStatsArgsAskForDaysOrAll(t *testing.T) {
	for days, want := range map[int]string{0: "stats --json --days 0", 7: "stats --json --days 7", -1: "stats --json --all"} {
		if got := strings.Join(opencodeStatsArgs(days), " "); got != want {
			t.Errorf("days %d: %q, want %q", days, got, want)
		}
	}
}
