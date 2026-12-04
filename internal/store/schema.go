package store

import "strings"

func (s *Store) init() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS sessions (
	id             TEXT PRIMARY KEY,
	name           TEXT NOT NULL,
	tool           TEXT NOT NULL,
	cwd            TEXT NOT NULL,
	group_name     TEXT NOT NULL,
	status         TEXT NOT NULL,
	archived       INTEGER NOT NULL DEFAULT 0,
	created_at     INTEGER NOT NULL,
	last_status_at INTEGER NOT NULL,
	agent_session_id TEXT NOT NULL DEFAULT '',
	pending_inputs TEXT NOT NULL DEFAULT '[]',
	pending_claimed INTEGER NOT NULL DEFAULT 0,
	launch_prompt  TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS groups (
	name       TEXT PRIMARY KEY,
	sort_order INTEGER NOT NULL DEFAULT 0,
	path       TEXT NOT NULL DEFAULT '',
	archived   INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS settings (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);`)
	if err != nil {
		return err
	}
	// Migrate older databases that predate the group default-path column
	// and the session sort-order column.
	migrations := []string{
		`ALTER TABLE groups ADD COLUMN path TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sessions ADD COLUMN sort_order INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE sessions ADD COLUMN acked INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE sessions ADD COLUMN agent_session_id TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE groups ADD COLUMN archived INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE sessions ADD COLUMN snapshot TEXT NOT NULL DEFAULT ''`,
		`CREATE TABLE IF NOT EXISTS review_targets (
			session_id TEXT PRIMARY KEY,
			repo_root  TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS review_bases (
			session_id TEXT NOT NULL,
			repo_root  TEXT NOT NULL,
			base_ref   TEXT NOT NULL,
			PRIMARY KEY (session_id, repo_root)
		)`,
		`CREATE TABLE IF NOT EXISTS review_scopes (
			session_id TEXT PRIMARY KEY,
			scope      TEXT NOT NULL
		)`,
		`ALTER TABLE sessions ADD COLUMN worktree_repo TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sessions ADD COLUMN worktree_branch TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE groups ADD COLUMN worktree TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sessions ADD COLUMN agent_launched_at INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE sessions ADD COLUMN retired_agent_session_id TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sessions ADD COLUMN pending_inputs TEXT NOT NULL DEFAULT '[]'`,
		`ALTER TABLE sessions ADD COLUMN pending_claimed INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE sessions ADD COLUMN parent_id TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sessions ADD COLUMN launch_prompt TEXT NOT NULL DEFAULT ''`,
		`CREATE TABLE IF NOT EXISTS session_inbox (
			id           INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id   TEXT    NOT NULL,
			sender_id    TEXT    NOT NULL,
			sender_name  TEXT    NOT NULL,
			body         TEXT    NOT NULL,
			fingerprint  TEXT    NOT NULL,
			sent_at      INTEGER NOT NULL,
			claimed_at   INTEGER NOT NULL DEFAULT 0,
			delivered_at INTEGER NOT NULL DEFAULT 0,
			read_at      INTEGER NOT NULL DEFAULT 0
		)`,
		`ALTER TABLE session_inbox ADD COLUMN dropped_at INTEGER NOT NULL DEFAULT 0`,
		`CREATE INDEX IF NOT EXISTS session_inbox_queue ON session_inbox (session_id, delivered_at, id)`,
		`CREATE INDEX IF NOT EXISTS session_inbox_sender ON session_inbox (session_id, sender_id, sent_at)`,
		`CREATE TABLE IF NOT EXISTS tasks (
			id               TEXT PRIMARY KEY,
			title            TEXT NOT NULL,
			body             TEXT NOT NULL DEFAULT '',
			owner_session_id TEXT NOT NULL DEFAULT '',
			state            TEXT NOT NULL DEFAULT 'pending',
			created_at       INTEGER NOT NULL DEFAULT 0,
			updated_at       INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE INDEX IF NOT EXISTS tasks_claimable ON tasks (state, created_at)`,
		`CREATE TABLE IF NOT EXISTS task_deps (
			task_id       TEXT NOT NULL,
			depends_on_id TEXT NOT NULL,
			PRIMARY KEY (task_id, depends_on_id)
		)`,
		`CREATE INDEX IF NOT EXISTS task_deps_reverse ON task_deps (depends_on_id)`,
		`CREATE TABLE IF NOT EXISTS file_reservations (
			id          TEXT    PRIMARY KEY,
			session_id  TEXT    NOT NULL,
			pattern     TEXT    NOT NULL,
			mode        TEXT    NOT NULL DEFAULT 'exclusive',
			note        TEXT    NOT NULL DEFAULT '',
			acquired_at INTEGER NOT NULL DEFAULT 0,
			expires_at  INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS file_reservations_holder ON file_reservations (session_id, pattern)`,
		`CREATE INDEX IF NOT EXISTS file_reservations_live ON file_reservations (expires_at)`,
		`CREATE TABLE IF NOT EXISTS review_states (
			session_id TEXT NOT NULL,
			repo_root  TEXT NOT NULL,
			state      TEXT NOT NULL,
			PRIMARY KEY (session_id, repo_root)
		)`,
		`ALTER TABLE sessions ADD COLUMN tmux_socket TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sessions ADD COLUMN last_prompt TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sessions ADD COLUMN relaunch_snapshot TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sessions ADD COLUMN model_provider TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sessions ADD COLUMN model TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sessions ADD COLUMN effort TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sessions ADD COLUMN profile TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE groups ADD COLUMN base TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sessions ADD COLUMN after_turn TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sessions ADD COLUMN after_turn_at INTEGER NOT NULL DEFAULT 0`,
		`CREATE TABLE IF NOT EXISTS session_presets (
			name TEXT PRIMARY KEY,
			instructions TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS connections (
			name        TEXT PRIMARY KEY,
			destination TEXT NOT NULL,
			position    INTEGER NOT NULL,
			created_at  INTEGER NOT NULL
		)`,
		`ALTER TABLE sessions ADD COLUMN opened_without_session INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE connections ADD COLUMN binary TEXT NOT NULL DEFAULT ''`,
		`CREATE TABLE IF NOT EXISTS remote_terminals (
			host        TEXT NOT NULL,
			terminal_id TEXT NOT NULL,
			session_id  TEXT NOT NULL,
			PRIMARY KEY (host, terminal_id)
		)`,
		`CREATE TABLE IF NOT EXISTS env_profiles (
			name TEXT PRIMARY KEY,
			vars TEXT NOT NULL DEFAULT '{}'
		)`,
		`ALTER TABLE sessions ADD COLUMN environment TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE groups ADD COLUMN environment TEXT NOT NULL DEFAULT ''`,
		// Every conversation a session's agent has reported, not only the
		// current one: a process keeps the conversation id it started with
		// while the agent moves on (an MCP server across /clear, /branch
		// and /resume).
		`CREATE TABLE IF NOT EXISTS conversation_owners (
			conversation_id TEXT NOT NULL,
			session_id      TEXT NOT NULL,
			PRIMARY KEY (conversation_id, session_id)
		)`,
		`CREATE INDEX IF NOT EXISTS conversation_owners_session ON conversation_owners (session_id)`,
		`ALTER TABLE sessions ADD COLUMN released_agent_session_id TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sessions ADD COLUMN released_launch INTEGER NOT NULL DEFAULT 0`,
		`CREATE INDEX IF NOT EXISTS sessions_conversation ON sessions (tool, agent_session_id) WHERE agent_session_id != ''`,
		// One statement so a database that already has the column skips it
		// through the duplicate-column swallow below.
		`ALTER TABLE sessions ADD COLUMN spawned_by TEXT NOT NULL DEFAULT ''`,
		// The configuration is the owner's document, kept as the bytes a
		// request hands Fractory; enabled and the watermark are state the
		// manager changes, so they sit beside it.
		`CREATE TABLE IF NOT EXISTS automations (
			id             TEXT PRIMARY KEY,
			name           TEXT NOT NULL,
			config         TEXT NOT NULL,
			enabled        INTEGER NOT NULL DEFAULT 1,
			last_fired_for INTEGER NOT NULL DEFAULT 0,
			created_at     INTEGER NOT NULL,
			updated_at     INTEGER NOT NULL
		)`,
		// A Bot Profile is what a Bot starts from. The colour is an index
		// into the theme's swatches, so it stays legible in every theme.
		`CREATE TABLE IF NOT EXISTS bot_profiles (
			id             TEXT PRIMARY KEY,
			name           TEXT NOT NULL,
			emoji          TEXT NOT NULL DEFAULT '',
			color          INTEGER NOT NULL DEFAULT 0,
			tool           TEXT NOT NULL,
			model          TEXT NOT NULL DEFAULT '',
			dir            TEXT NOT NULL DEFAULT '',
			flags          TEXT NOT NULL DEFAULT '',
			specialization TEXT NOT NULL DEFAULT '',
			memory_project TEXT NOT NULL DEFAULT '',
			created_at     INTEGER NOT NULL,
			updated_at     INTEGER NOT NULL
		)`,
		// An Agent Surface a session published, kept as the bytes it wrote:
		// the format is the contract, so a later renderer reads the same row.
		`CREATE TABLE IF NOT EXISTS agent_surfaces (
			id           TEXT PRIMARY KEY,
			session_id   TEXT NOT NULL,
			published_at INTEGER NOT NULL,
			document     TEXT NOT NULL,
			answered_at  INTEGER NOT NULL DEFAULT 0,
			answer       TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS agent_surfaces_by_session ON agent_surfaces (session_id, published_at)`,
		// A Bot is an ordinary session that remembers the Profile it was
		// started from, which is how the rail lists it under that Profile.
		`ALTER TABLE sessions ADD COLUMN bot_profile TEXT NOT NULL DEFAULT ''`,
		// A Bot keeps its Profile's launch flags on every later launch.
		`ALTER TABLE sessions ADD COLUMN launch_flags TEXT NOT NULL DEFAULT ''`,
		// A message that answers a published surface names it, so delivery
		// fences it as the owner's answer to that round rather than as
		// another agent's text.
		`ALTER TABLE session_inbox ADD COLUMN surface_id TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE session_inbox ADD COLUMN surface_name TEXT NOT NULL DEFAULT ''`,
		// A Session Mark lives while the process that set it does; the pid
		// is how a reader drops one whose wrapper died without clearing it.
		`CREATE TABLE IF NOT EXISTS session_marks (
			session_id TEXT NOT NULL,
			name       TEXT NOT NULL,
			pid        INTEGER NOT NULL,
			set_at     INTEGER NOT NULL,
			PRIMARY KEY (session_id, name, pid)
		)`,
		// A Reading is the latest share of one Usage Window a Login reported.
		`CREATE TABLE IF NOT EXISTS usage_readings (
			login        TEXT NOT NULL,
			window       TEXT NOT NULL,
			used_percent REAL NOT NULL,
			resets_at    INTEGER NOT NULL,
			read_at      INTEGER NOT NULL,
			PRIMARY KEY (login, window)
		)`,
		// A session's usage is the latest cost and tokens its statusline reported.
		// Tokens is NULL when its transcript could not be read.
		`CREATE TABLE IF NOT EXISTS session_usage (
			session_id TEXT PRIMARY KEY,
			login      TEXT NOT NULL,
			tokens     INTEGER,
			cost_usd   REAL NOT NULL,
			read_at    INTEGER NOT NULL
		)`,
		// A pull request the owner hid, by URL. Local only: nothing here
		// reaches the forge.
		`CREATE TABLE IF NOT EXISTS hidden_pull_requests (
			url       TEXT PRIMARY KEY,
			hidden_at INTEGER NOT NULL
		)`,
		// The quick bar's Prompt History, newest row last by id.
		`CREATE TABLE IF NOT EXISTS prompt_history (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			text        TEXT NOT NULL,
			sent        INTEGER NOT NULL,
			recorded_at INTEGER NOT NULL
		)`,
		// An author whose pull requests the owner hid in one Project, by
		// login. Local only, like hidden_pull_requests.
		`CREATE TABLE IF NOT EXISTS hidden_pull_request_authors (
			repo      TEXT NOT NULL,
			login     TEXT NOT NULL,
			hidden_at INTEGER NOT NULL,
			PRIMARY KEY (repo, login)
		)`,
	}
	for _, migration := range migrations {
		if _, err := s.db.Exec(migration); err != nil {
			if !strings.Contains(err.Error(), "duplicate column") {
				return err
			}
		}
	}
	return nil
}
