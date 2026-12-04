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

// HiddenPullRequestAuthor is an author hidden in one Project.
type HiddenPullRequestAuthor struct{ Repo, Login string }

// HiddenPullRequestAuthors lists the authors the owner hid, per Project.
func (s *Store) HiddenPullRequestAuthors() ([]HiddenPullRequestAuthor, error) {
	rows, err := s.db.Query(`SELECT repo, login FROM hidden_pull_request_authors ORDER BY repo, login`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HiddenPullRequestAuthor
	for rows.Next() {
		var a HiddenPullRequestAuthor
		if err := rows.Scan(&a.Repo, &a.Login); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// HidePullRequestAuthor hides every pull request a login authored in a
// Project; hiding one already hidden changes nothing.
func (s *Store) HidePullRequestAuthor(repo, login string, now time.Time) error {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO hidden_pull_request_authors (repo, login, hidden_at) VALUES (?, ?, ?)`, repo, login, now.Unix())
	return err
}

// ShowPullRequestAuthor shows a hidden author's pull requests again.
func (s *Store) ShowPullRequestAuthor(repo, login string) error {
	_, err := s.db.Exec(`DELETE FROM hidden_pull_request_authors WHERE repo = ? AND login = ?`, repo, login)
	return err
}
