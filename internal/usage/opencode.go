package usage

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Totals is what `opencode stats --json` reports for the days it was asked.
type Totals struct {
	CostUSD float64
	Tokens  int64
}

// ParseOpencodeStats reads the top-level cost and tokens of `opencode stats
// --json`. Tokens is either one number or the object of its parts.
func ParseOpencodeStats(data []byte) (Totals, error) {
	var doc struct {
		Cost   *float64        `json:"cost"`
		Tokens json.RawMessage `json:"tokens"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return Totals{}, fmt.Errorf("opencode stats: %w", err)
	}
	if doc.Cost == nil {
		return Totals{}, errors.New("opencode stats: no cost in the output")
	}
	totals := Totals{CostUSD: *doc.Cost}
	var parts struct {
		Input     int64 `json:"input"`
		Output    int64 `json:"output"`
		Reasoning int64 `json:"reasoning"`
		Cache     struct {
			Read  int64 `json:"read"`
			Write int64 `json:"write"`
		} `json:"cache"`
	}
	if len(doc.Tokens) == 0 || json.Unmarshal(doc.Tokens, &totals.Tokens) == nil {
		return totals, nil
	}
	if err := json.Unmarshal(doc.Tokens, &parts); err != nil {
		return Totals{}, fmt.Errorf("opencode stats tokens: %w", err)
	}
	totals.Tokens = parts.Input + parts.Output + parts.Reasoning + parts.Cache.Read + parts.Cache.Write
	return totals, nil
}

func opencodeStatsArgs(days int) []string {
	if days < 0 {
		return []string{"stats", "--json", "--all"}
	}
	return []string{"stats", "--json", "--days", strconv.Itoa(days)}
}

const opencodeStatsTimeout = 30 * time.Second

// OpencodeStats asks opencode for today's totals under a profile's
// environment: `opencode stats --json --days 0`. The error names why it
// failed, ready for `unavailable (<reason>)`.
func OpencodeStats(vars map[string]string) (Totals, error) { return OpencodeStatsDays(vars, 0) }

// OpencodeStatsDays is the same for the last days days, or all of it when days
// is negative: `opencode stats --json --days N`, `--all`.
func OpencodeStatsDays(vars map[string]string, days int) (Totals, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opencodeStatsTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "opencode", opencodeStatsArgs(days)...)
	cmd.Env = os.Environ()
	for k, v := range vars {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		switch {
		case errors.Is(err, exec.ErrNotFound):
			return Totals{}, errors.New("opencode not found")
		case ctx.Err() != nil:
			return Totals{}, errors.New("timed out")
		}
		if reason, _, _ := strings.Cut(strings.TrimSpace(stderr.String()), "\n"); reason != "" {
			return Totals{}, errors.New(reason)
		}
		return Totals{}, err
	}
	return ParseOpencodeStats(stdout.Bytes())
}
