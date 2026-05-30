package db

var schema = []string{
	`CREATE TABLE IF NOT EXISTS artists (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		name            TEXT NOT NULL UNIQUE,
		base_path       TEXT NOT NULL,
		folder_patterns TEXT NOT NULL DEFAULT '{}'
	)`,
	`CREATE TABLE IF NOT EXISTS projects (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		artist_id       INTEGER NOT NULL REFERENCES artists(id) ON DELETE CASCADE,
		name            TEXT NOT NULL,
		base_path       TEXT NOT NULL UNIQUE,
		thumbnail_path  TEXT,
		folder_patterns TEXT NOT NULL DEFAULT '{}',
		created_at      DATETIME NOT NULL DEFAULT (datetime('now')),
		updated_at      DATETIME NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE TABLE IF NOT EXISTS parts (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
		name       TEXT NOT NULL,
		is_printed INTEGER NOT NULL DEFAULT 0,
		sort_order INTEGER NOT NULL DEFAULT 0
	)`,
	`CREATE TABLE IF NOT EXISTS file_entries (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		part_id       INTEGER NOT NULL REFERENCES parts(id) ON DELETE CASCADE,
		file_type     TEXT NOT NULL,
		variant       TEXT NOT NULL DEFAULT 'plain',
		absolute_path TEXT NOT NULL UNIQUE,
		file_size     INTEGER NOT NULL DEFAULT 0,
		last_seen     DATETIME NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE TABLE IF NOT EXISTS thumbnail_cache (
		id           INTEGER PRIMARY KEY AUTOINCREMENT,
		source_path  TEXT NOT NULL UNIQUE,
		cache_path   TEXT NOT NULL,
		generated_at DATETIME NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE TABLE IF NOT EXISTS app_config (
		key   TEXT PRIMARY KEY,
		value TEXT NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_projects_artist ON projects(artist_id)`,
	`CREATE INDEX IF NOT EXISTS idx_parts_project ON parts(project_id)`,
	`CREATE INDEX IF NOT EXISTS idx_file_entries_part ON file_entries(part_id)`,
	`CREATE INDEX IF NOT EXISTS idx_file_entries_last_seen ON file_entries(last_seen)`,
	`CREATE INDEX IF NOT EXISTS idx_projects_base_path ON projects(base_path)`,
	// Before deduplication: promote is_printed=1 to the canonical (oldest) row if any duplicate has it.
	`UPDATE parts SET is_printed=1 WHERE is_printed=0 AND id IN (
		SELECT MIN(id) FROM parts GROUP BY project_id, name HAVING MAX(is_printed)=1
	)`,
	// Remove duplicate part rows, keeping the oldest (MIN id) per project+name.
	// MIN(id) is never NULL here so NOT IN is safe.
	`DELETE FROM parts WHERE id NOT IN (
		SELECT MIN(id) FROM parts GROUP BY project_id, name
	)`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_parts_project_name ON parts(project_id, name)`,
}

// migrations are run after schema on every Open. They may legitimately fail on
// databases where the change already exists (e.g. ADD COLUMN on an existing
// column); Open ignores "duplicate column" errors for these statements.
var migrations = []string{
	// Artist-level default folder patterns (fallback for projects without their own).
	`ALTER TABLE artists ADD COLUMN folder_patterns TEXT NOT NULL DEFAULT '{}'`,
}
