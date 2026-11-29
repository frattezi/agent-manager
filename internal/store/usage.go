package store

import "time"

// UsageReading is the latest share a Login reported of one Usage Window.
// Window is the CLI's own name for it, such as five_hour.
type UsageReading struct {
	Login       string
	Window      string
	UsedPercent float64
	ResetsAt    time.Time
	ReadAt      time.Time
}

// SetUsageReadings keeps each reading as the latest of its Login and window.
func (s *Store) SetUsageReadings(readings []UsageReading) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, r := range readings {
		if _, err := tx.Exec(`INSERT OR REPLACE INTO usage_readings (login, window, used_percent, resets_at, read_at) VALUES (?, ?, ?, ?, ?)`,
			r.Login, r.Window, r.UsedPercent, encodeTime(r.ResetsAt), encodeTime(r.ReadAt)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// UsageReadings lists every stored reading, by Login then window.
func (s *Store) UsageReadings() ([]UsageReading, error) {
	rows, err := s.db.Query(`SELECT login, window, used_percent, resets_at, read_at FROM usage_readings ORDER BY login, window`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var readings []UsageReading
	for rows.Next() {
		var r UsageReading
		var resets, read int64
		if err := rows.Scan(&r.Login, &r.Window, &r.UsedPercent, &resets, &read); err != nil {
			return nil, err
		}
		r.ResetsAt, r.ReadAt = decodeTime(resets), decodeTime(read)
		readings = append(readings, r)
	}
	return readings, rows.Err()
}
