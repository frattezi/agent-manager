package store

import "time"

// HiddenPullRequests lists the URLs of the pull requests the owner hid.
func (s *Store) HiddenPullRequests() ([]string, error) {
	rows, err := s.db.Query(`SELECT url FROM hidden_pull_requests ORDER BY url`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var urls []string
	for rows.Next() {
		var url string
		if err := rows.Scan(&url); err != nil {
			return nil, err
		}
		urls = append(urls, url)
	}
	return urls, rows.Err()
}

// HidePullRequest hides a pull request; hiding one already hidden changes nothing.
func (s *Store) HidePullRequest(url string, now time.Time) error {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO hidden_pull_requests (url, hidden_at) VALUES (?, ?)`, url, now.Unix())
	return err
}

// ShowPullRequest shows a hidden pull request again.
func (s *Store) ShowPullRequest(url string) error {
	_, err := s.db.Exec(`DELETE FROM hidden_pull_requests WHERE url = ?`, url)
	return err
}
