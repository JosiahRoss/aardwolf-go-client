package store

import (
	"database/sql"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Store struct {
	db *sql.DB
}

type PruneConfig struct {
	KeepLines  int
	KeepGMCP   int
	KeepTags   int
	KeepEvents int
	KeepQuests int
	KeepGroup  int
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	st := &Store{db: db}
	if err := st.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return st, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
PRAGMA journal_mode=WAL;
PRAGMA synchronous=NORMAL;

CREATE TABLE IF NOT EXISTS lines (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ts INTEGER NOT NULL,
  dir TEXT NOT NULL,        -- in|out
  line TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_lines_ts ON lines(ts);

CREATE TABLE IF NOT EXISTS gmcp (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ts INTEGER NOT NULL,
  module TEXT NOT NULL,
  raw TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_gmcp_ts ON gmcp(ts);
CREATE INDEX IF NOT EXISTS idx_gmcp_module_ts ON gmcp(module, ts);

CREATE TABLE IF NOT EXISTS tags (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ts INTEGER NOT NULL,
  tag TEXT NOT NULL,
  payload TEXT NOT NULL,
  raw TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tags_ts ON tags(ts);
CREATE INDEX IF NOT EXISTS idx_tags_tag_ts ON tags(tag, ts);

CREATE TABLE IF NOT EXISTS events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ts INTEGER NOT NULL,
  kind TEXT NOT NULL,       -- e.g. "error", "notice", "combat", "system"
  message TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_events_ts ON events(ts);
CREATE INDEX IF NOT EXISTS idx_events_kind_ts ON events(kind, ts);

CREATE TABLE IF NOT EXISTS quests (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ts INTEGER NOT NULL,
  source TEXT NOT NULL,     -- "gmcp" | "tag" | "text"
  kind TEXT NOT NULL,       -- "comm.quest", "quest", etc
  raw TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_quests_ts ON quests(ts);
CREATE INDEX IF NOT EXISTS idx_quests_kind_ts ON quests(kind, ts);

CREATE TABLE IF NOT EXISTS group_members (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ts INTEGER NOT NULL,
  name TEXT NOT NULL,
  raw TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_group_members_ts ON group_members(ts);
CREATE INDEX IF NOT EXISTS idx_group_members_name_ts ON group_members(name, ts);

-- Latest-known state keyed by scope+key (upserted).
-- This is intentionally generic: store GMCP-derived fields, user settings, etc.
CREATE TABLE IF NOT EXISTS state (
  scope TEXT NOT NULL,
  key TEXT NOT NULL,
  ts INTEGER NOT NULL,
  value TEXT NOT NULL,
  PRIMARY KEY(scope, key)
);

CREATE INDEX IF NOT EXISTS idx_state_scope_ts ON state(scope, ts);
`)
	return err
}

func (s *Store) LogLine(dir, line string) {
	if s == nil || s.db == nil {
		return
	}
	_, _ = s.db.Exec(`INSERT INTO lines(ts, dir, line) VALUES(?, ?, ?)`, time.Now().UnixMilli(), dir, line)
}

func (s *Store) LogGMCP(module, raw string) {
	if s == nil || s.db == nil {
		return
	}
	_, _ = s.db.Exec(`INSERT INTO gmcp(ts, module, raw) VALUES(?, ?, ?)`, time.Now().UnixMilli(), module, raw)
}

func (s *Store) SetState(scope, key, value string) {
	if s == nil || s.db == nil {
		return
	}
	_, _ = s.db.Exec(
		`INSERT INTO state(scope, key, ts, value) VALUES(?, ?, ?, ?)
		 ON CONFLICT(scope, key) DO UPDATE SET ts=excluded.ts, value=excluded.value`,
		scope, key, time.Now().UnixMilli(), value,
	)
}

func (s *Store) LogTag(tag, payload, raw string) {
	if s == nil || s.db == nil {
		return
	}
	_, _ = s.db.Exec(`INSERT INTO tags(ts, tag, payload, raw) VALUES(?, ?, ?, ?)`, time.Now().UnixMilli(), tag, payload, raw)
}

func (s *Store) LogEvent(kind, message string) {
	if s == nil || s.db == nil {
		return
	}
	_, _ = s.db.Exec(`INSERT INTO events(ts, kind, message) VALUES(?, ?, ?)`, time.Now().UnixMilli(), kind, message)
}

func (s *Store) LogQuest(source, kind, raw string) {
	if s == nil || s.db == nil {
		return
	}
	_, _ = s.db.Exec(`INSERT INTO quests(ts, source, kind, raw) VALUES(?, ?, ?, ?)`, time.Now().UnixMilli(), source, kind, raw)
}

func (s *Store) LogGroupMember(name, raw string) {
	if s == nil || s.db == nil {
		return
	}
	_, _ = s.db.Exec(`INSERT INTO group_members(ts, name, raw) VALUES(?, ?, ?)`, time.Now().UnixMilli(), name, raw)
}

func (s *Store) Prune(cfg PruneConfig) {
	if s == nil || s.db == nil {
		return
	}
	// Best-effort pruning. Ignore errors.
	pruneTable := func(table string, keep int) {
		if keep <= 0 {
			return
		}
		_, _ = s.db.Exec(
			`DELETE FROM `+table+` WHERE id NOT IN (SELECT id FROM `+table+` ORDER BY id DESC LIMIT ?)`,
			keep,
		)
	}

	pruneTable("lines", cfg.KeepLines)
	pruneTable("gmcp", cfg.KeepGMCP)
	pruneTable("tags", cfg.KeepTags)
	pruneTable("events", cfg.KeepEvents)
	pruneTable("quests", cfg.KeepQuests)
	pruneTable("group_members", cfg.KeepGroup)
}

// GetState returns the latest value for (scope,key). ok=false if not present.
func (s *Store) GetState(scope, key string) (value string, ok bool, err error) {
	if s == nil || s.db == nil {
		return "", false, nil
	}
	var v string
	row := s.db.QueryRow(`SELECT value FROM state WHERE scope=? AND key=?`, scope, key)
	if e := row.Scan(&v); e != nil {
		if e == sql.ErrNoRows {
			return "", false, nil
		}
		return "", false, e
	}
	return v, true, nil
}

// GetStateScope returns all key/value pairs for a given scope.
func (s *Store) GetStateScope(scope string) (map[string]string, error) {
	if s == nil || s.db == nil {
		return map[string]string{}, nil
	}
	rows, err := s.db.Query(`SELECT key, value FROM state WHERE scope=?`, scope)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[string]string, 64)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

// RecentLines returns the last N logged lines (direction + line), oldest->newest.
func (s *Store) RecentLines(limit int) ([][2]string, error) {
	if s == nil || s.db == nil || limit <= 0 {
		return nil, nil
	}
	rows, err := s.db.Query(
		`SELECT dir, line FROM lines ORDER BY id DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tmp [][2]string
	for rows.Next() {
		var dir, line string
		if err := rows.Scan(&dir, &line); err != nil {
			return nil, err
		}
		tmp = append(tmp, [2]string{dir, line})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Reverse so caller gets chronological order.
	out := make([][2]string, 0, len(tmp))
	for i := len(tmp) - 1; i >= 0; i-- {
		out = append(out, tmp[i])
	}
	return out, nil
}
