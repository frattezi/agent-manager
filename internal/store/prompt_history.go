package store

import (
	"database/sql"
	"errors"
	"time"
)

// PromptHistoryLimit is how many entries the history keeps.
const PromptHistoryLimit = 50

// PromptHistoryEntry is one quick prompt the owner finished with.
type PromptHistoryEntry struct {
	Text       string
	Sent       bool
	RecordedAt time.Time
}

// RecordPrompt appends a prompt to the history. Empty text and text identical
// to the newest entry record nothing. The compare, insert and trim run in one
// transaction so concurrent writers cannot leave a duplicate or an extra row.
func (s *Store) RecordPrompt(text string, sent bool) error {
	if text == "" {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var newest string
	err = tx.QueryRow(`SELECT text FROM prompt_history ORDER BY id DESC LIMIT 1`).Scan(&newest)
	if err == nil && newest == text {
		return nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	sentInt := 0
	if sent {
		sentInt = 1
	}
	if _, err := tx.Exec(`INSERT INTO prompt_history (text, sent, recorded_at) VALUES (?, ?, ?)`,
		text, sentInt, encodeTime(time.Now())); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM prompt_history WHERE id NOT IN
		(SELECT id FROM prompt_history ORDER BY id DESC LIMIT ?)`, PromptHistoryLimit); err != nil {
		return err
	}
	return tx.Commit()
}

// PromptHistory returns the entries newest first.
func (s *Store) PromptHistory() ([]PromptHistoryEntry, error) {
	rows, err := s.db.Query(`SELECT text, sent, recorded_at FROM prompt_history ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PromptHistoryEntry
	for rows.Next() {
		var e PromptHistoryEntry
		var sent int
		var at int64
		if err := rows.Scan(&e.Text, &sent, &at); err != nil {
			return nil, err
		}
		e.Sent = sent != 0
		e.RecordedAt = decodeTime(at)
		out = append(out, e)
	}
	return out, rows.Err()
}
