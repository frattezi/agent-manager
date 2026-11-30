package usage

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

// TranscriptTokens sums a Claude transcript's message.usage (input, output,
// cache creation and cache read) once per message id, as ADR 0010 records.
// A message id seen again replaces its earlier figure, since a streamed
// message repeats its usage as it grows. ok is false when the file cannot
// be read, so the caller shows tokens unavailable rather than zero.
func TranscriptTokens(path string) (total int64, ok bool) {
	f, err := os.Open(path)
	if err != nil {
		return 0, false
	}
	defer f.Close()
	byID := map[string]int64{}
	reader := bufio.NewReader(f)
	for {
		line, err := reader.ReadBytes('\n')
		var entry struct {
			Message struct {
				ID    string `json:"id"`
				Usage *struct {
					Input         int64 `json:"input_tokens"`
					Output        int64 `json:"output_tokens"`
					CacheCreation int64 `json:"cache_creation_input_tokens"`
					CacheRead     int64 `json:"cache_read_input_tokens"`
				} `json:"usage"`
			} `json:"message"`
		}
		if json.Unmarshal(line, &entry) == nil && entry.Message.ID != "" && entry.Message.Usage != nil {
			u := entry.Message.Usage
			byID[entry.Message.ID] = u.Input + u.Output + u.CacheCreation + u.CacheRead
		}
		if err != nil {
			break
		}
	}
	for _, n := range byID {
		total += n
	}
	return total, true
}

// TokenLabel is a token count as the row shows it: 912, 4.2k, 182k, 1.2M.
func TokenLabel(n int64) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	case n >= 100_000:
		return fmt.Sprintf("%dk", n/1000)
	case n >= 1000:
		return fmt.Sprintf("%.1fk", float64(n)/1000)
	}
	return fmt.Sprint(n)
}

// CostLabel is a cost as the CLI estimated it: ≈$1.24.
func CostLabel(usd float64) string { return fmt.Sprintf("≈$%.2f", usd) }
