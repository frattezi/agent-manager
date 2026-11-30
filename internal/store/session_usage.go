package store

import "time"

// SessionUsage is what one session has cost so far, as its statusline last
// reported it. Tokens is -1 when its transcript could not be read.
type SessionUsage struct {
	SessionID string
	Login     string
	Tokens    int64
	CostUSD   float64
	ReadAt    time.Time
}

// SetSessionUsage keeps u as the latest usage of its session.
func (s *Store) SetSessionUsage(u SessionUsage) error {
	var tokens any
	if u.Tokens >= 0 {
		tokens = u.Tokens
	}
	_, err := s.db.Exec(`INSERT OR REPLACE INTO session_usage (session_id, login, tokens, cost_usd, read_at) VALUES (?, ?, ?, ?, ?)`,
		u.SessionID, u.Login, tokens, u.CostUSD, encodeTime(u.ReadAt))
	return err
}

// SessionUsage lists every session's latest usage, by Login then session.
func (s *Store) SessionUsage() ([]SessionUsage, error) {
	rows, err := s.db.Query(`SELECT session_id, login, COALESCE(tokens, -1), cost_usd, read_at FROM session_usage ORDER BY login, session_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SessionUsage
	for rows.Next() {
		var u SessionUsage
		var read int64
		if err := rows.Scan(&u.SessionID, &u.Login, &u.Tokens, &u.CostUSD, &read); err != nil {
			return nil, err
		}
		u.ReadAt = decodeTime(read)
		out = append(out, u)
	}
	return out, rows.Err()
}
