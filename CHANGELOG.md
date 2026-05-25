# Changelog

## [Unreleased]

### Fixed

- **Scanner: datetime format mismatch in `DeleteMissing`** ([internal/db/repository/file_entry.go](internal/db/repository/file_entry.go))
  SQLite's `datetime('now')` produces `"2026-05-25 08:30:00"` (space separator). Go was formatting the cutoff time with a `T` separator (`2006-01-02T15:04:05Z`), which is lexicographically larger than the space, causing every file entry to be deleted on every scan.

- **Scanner: `DeleteMissing` called per-project instead of once after full scan** ([internal/scanner/scanner.go](internal/scanner/scanner.go))
  File entries were being pruned mid-scan before all projects had been processed, causing files from not-yet-scanned projects to be incorrectly removed. Moved the single `DeleteMissing` call to the end of `Scan()`.

- **Scanner: no cleanup of stale artists/projects after folder restructure** ([internal/scanner/scanner.go](internal/scanner/scanner.go))
  When folders were renamed or removed, the old artist and project rows remained in the database. Added `cleanupStale()` which removes any artist or project whose `base_path` no longer exists on disk, called at the end of `Scan()`.

- **Part upsert creating duplicate rows on rescan** ([internal/db/repository/part.go](internal/db/repository/part.go))
  `UpsertByName` used `INSERT OR IGNORE`, which requires a UNIQUE constraint to suppress duplicates. No such constraint existed on `(project_id, name)` yet, so every scan appended new part rows. Changed to a SELECT-first pattern: return the existing row if found, otherwise insert.

- **Schema migration: NULL trap in `NOT IN` deduplication query** ([internal/db/schema.go](internal/db/schema.go))
  The initial dedup migration used a subquery that returned NULL for groups with no printed row. `NOT IN (subquery_with_NULL)` evaluates to false for every row in SQL, so nothing was deleted, leaving duplicates that caused `CREATE UNIQUE INDEX` to fail with a constraint error on startup. Replaced with two safe steps: first promote `is_printed=1` to the canonical (oldest) row, then `DELETE … NOT IN (SELECT MIN(id) …)` where `MIN(id)` over real rows is never NULL.

- **Schema: no UNIQUE constraint on `parts(project_id, name)`** ([internal/db/schema.go](internal/db/schema.go))
  Added `CREATE UNIQUE INDEX IF NOT EXISTS idx_parts_project_name ON parts(project_id, name)` so the upsert logic is backed by a database-level guarantee.

### Changed

- **Scan errors now logged individually** ([internal/ui/app.go](internal/ui/app.go))
  The rescan handler now calls `log.Printf("scan error: %v", e)` for each error before showing the toast, making the root cause visible in the terminal.

### Added

- **`.gitignore`** — excludes `bin/` build output, editor artefacts (`.idea/`, `.vscode/`, `*.swp`, `*.swo`), and OS files (`.DS_Store`, `Thumbs.db`).
