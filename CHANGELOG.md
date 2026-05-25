# Changelog

## [Unreleased]

## v0.2.0

### Added

- **Projekt bearbeiten: Edit-Button in der Detailansicht** ([internal/ui/project/view.go](internal/ui/project/view.go))
  Ein Stift-Icon-Button (`document-edit-symbolic`) im Projekt-Header öffnet den neuen Editor-Dialog. Der Button ist immer sichtbar, solange ein Projekt geladen ist.

- **Projekt bearbeiten: Editor-Dialog** ([internal/ui/project/edit_dialog.go](internal/ui/project/edit_dialog.go))
  Neuer modaler Dialog zum Bearbeiten eines Projekts. Enthält einen Datei-Picker für das Vorschaubild (mit Sofort-Vorschau) sowie pro Dateikategorie (STL plain, STL presupported, LYS plain, LYS presupported, Uncut) einen dynamischen Editor zum Hinzufügen und Entfernen von Ordnernamen-Mustern. Änderungen werden erst nach „Save" in die Datenbank geschrieben; „Cancel" verwirft alle Eingaben.

- **Projekt bearbeiten: Rescan nach dem Speichern** ([internal/ui/app.go](internal/ui/app.go))
  Nach dem Speichern des Dialogs wird `ScanProject` im Hintergrund ausgeführt, damit geänderte Ordnermuster sofort Wirkung zeigen. Anschließend werden Detailansicht und Dashboard-Grid automatisch neu geladen.

- **Druckfortschritt: Datei-Typ-Chips pro Part** ([internal/ui/project/view.go](internal/ui/project/view.go))
  Die Detailansicht lädt Parts nun über `GetByProjectWithFiles` statt `GetByProject`. Unterhalb jedes Part-Namens werden kleine Typ-Labels angezeigt (z. B. `STL`, `STL PS`, `LYS`, `Uncut`), die die tatsächlich vorhandenen Dateien widerspiegeln. Gleiche Typ-Varianten-Kombinationen werden dabei dedupliziert.

- **Druckfortschritt: Visuelle Hervorhebung gedruckter Parts** ([internal/ui/project/view.go](internal/ui/project/view.go))
  Gedruckte Part-Zeilen erhalten die CSS-Klasse `printed-part`, ungedruckte `unprinted-part`. Das ermöglicht Theme-seitige Unterscheidung und macht den Druckstatus auf einen Blick erkennbar. Die Klassen werden beim Checkbox-Toggle sofort aktualisiert, ohne die ganze Liste neu zu laden.

## v0.1.0

### Added

- **Settings: folder picker button** ([internal/ui/settings/dialog.go](internal/ui/settings/dialog.go))
  Added a "Browse…" button next to the base directory entry that opens a native folder-chooser dialog (`gtk.FileChooserNative`). The selected path is written back into the entry on confirm.

- **Dashboard cards: visual progress bar** ([internal/ui/dashboard/card.go](internal/ui/dashboard/card.go))
  Replaced the plain text percentage label with a `gtk.ProgressBar` showing fill level, plus a small caption label beneath it ("N / M parts" or "Complete"). Cards with no parts hide both widgets.

- **Rescan spinner** ([internal/ui/window.go](internal/ui/window.go), [internal/ui/app.go](internal/ui/app.go))
  A `gtk.Spinner` packed at the left of the header bar now animates while a rescan is running, giving clear visual feedback. The spinner is shown/hidden via `Window.SetScanInProgress(bool)`.

- **Ctrl+F keyboard shortcut** ([internal/ui/window.go](internal/ui/window.go))
  Pressing Ctrl+F now toggles the search bar, registered as a `win.toggle-search` action via `app.SetAccelsForAction`.

- **Project detail: progress header** ([internal/ui/project/view.go](internal/ui/project/view.go))
  The project detail header now shows "X / Y parts printed" as a caption label, updated automatically after each checkbox toggle or mark-all action.

- **Project detail: "Mark All Printed" button** ([internal/ui/project/view.go](internal/ui/project/view.go))
  A flat "Mark All Printed" button in the project header marks every unprinted part in one click and reloads the view. The button becomes insensitive once all parts are already printed.

- **Project detail: checkbox toggle refreshes dashboard** ([internal/ui/project/view.go](internal/ui/project/view.go), [internal/ui/app.go](internal/ui/app.go))
  Toggling a part checkbox now calls an `onProjectChanged` callback that triggers `dashView.Load`, so the project card's progress bar in the dashboard reflects the change immediately.

- **`.gitignore`** — excludes `bin/` build output, editor artefacts (`.idea/`, `.vscode/`, `*.swp`, `*.swo`), and OS files (`.DS_Store`, `Thumbs.db`).

### Changed

- **Scan errors now logged individually** ([internal/ui/app.go](internal/ui/app.go))
  The rescan handler now calls `log.Printf("scan error: %v", e)` for each error before showing the toast, making the root cause visible in the terminal.

### Fixed

- **Watcher callback used `GetByID` (no progress counts)** ([internal/ui/app.go](internal/ui/app.go))
  The fsnotify watcher callback called `database.Projects.GetByID` which does not join on the `parts` table, so `dashView.UpdateProject` received a project with `TotalParts=0` and `PrintedParts=0`. Replaced with a full `dashView.Load(ctx)` call so the dashboard always shows correct progress after a live-watch event.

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
