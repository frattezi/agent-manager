package usage

import (
	"os"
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
