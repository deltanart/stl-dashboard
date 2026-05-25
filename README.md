# STL Dashboard

A Linux desktop application for managing local 3D print file libraries. Browse projects organized by artist, track which parts you have printed, and let the app discover new files automatically via filesystem watching.

![GTK4 + libadwaita](https://img.shields.io/badge/GTK4-libadwaita-blue)
![Go](https://img.shields.io/badge/Go-1.25-blue)

## Features

- **Project grid** — thumbnail card grid showing all projects with a per-project print-progress bar
- **Artist sidebar** — filter the grid by artist with a single click
- **Search** — live filter by project name
- **Project detail** — parts list with checkboxes to mark individual parts as printed
- **File scanner** — recursively scans a base directory and organises files into artists → projects → parts based on folder naming conventions
- **Live watching** — `fsnotify`-based watcher picks up new files without a manual rescan
- **Thumbnail generation** — async generation and persistent cache; uses existing preview images when present
- **Settings dialog** — configure the base directory and scan-on-startup toggle

## Requirements

| Dependency | Version |
|---|---|
| Go | ≥ 1.21 |
| GTK4 | ≥ 4.10 |
| libadwaita | ≥ 1.4 |
| pkg-config | any |

On Debian/Ubuntu:

```bash
sudo apt install libgtk-4-dev libadwaita-1-dev pkg-config
```

Or via the Makefile target:

```bash
make deps
```

## Build

```bash
# Download Go module dependencies
go mod download

# Build binary to bin/stl-dashboard
make build
# equivalent: GOTOOLCHAIN=auto go build -o bin/stl-dashboard ./cmd/app
```

## Run

```bash
make run
# equivalent: make build && ./bin/stl-dashboard
```

Or after building manually:

```bash
./bin/stl-dashboard
```

## First-time setup

1. Launch the app — a window opens with an empty dashboard.
2. Open **Settings** (toolbar button) and set the **Base Directory** to the root folder of your STL library.
3. Enable **Scan on startup** if you want automatic discovery every time the app starts.
4. Click **Rescan** (or restart with scan-on-startup enabled) to populate the database.

The expected library layout is:

```
<BaseDirectory>/
  <ArtistName>/
    <ProjectName>/
      STL/                  ← plain STL files
      STL Presupported/     ← presupported STL files
      Lys/                  ← Lychee scene files
      renders/              ← preview images (used for thumbnails)
      ...
```

Folder name matching is configurable via `DefaultPatterns` in the SQLite config table.

## Data storage

| Path | Contents |
|---|---|
| `~/.local/share/stl-dashboard/data.db` | SQLite database (artists, projects, parts, file entries, config) |
| `~/.cache/stl-dashboard/thumbs/` | Generated thumbnail images |

## Project structure

```
cmd/app/           entry point (main.go)
internal/
  config/          app config — loads/saves to SQLite
  db/              SQLite schema, db.Open(), repository interfaces
  db/repository/   typed repositories: Artists, Projects, Parts, Files, Config
  scanner/         filesystem scanner + fsnotify watcher
  thumbs/          async thumbnail generation and cache service
  ui/              GTK4 window, sidebar, app wiring (app.go)
  ui/dashboard/    project card grid (View, Card, ProjectModel)
  ui/project/      project detail parts list
  ui/settings/     settings dialog
```

## Database schema

```
artists        id, name, base_path
projects       id, artist_id, name, base_path, thumbnail_path, folder_patterns
parts          id, project_id, name, is_printed, sort_order
file_entries   id, part_id, file_type, variant, absolute_path, file_size, last_seen
thumbnail_cache  id, source_path, cache_path, generated_at
app_config     key, value
```

## Tech stack

- [gotk4](https://github.com/diamondburned/gotk4) v0.3.2 — Go bindings for GTK4
- [gotk4-adwaita](https://github.com/diamondburned/gotk4-adwaita) — Go bindings for libadwaita
- [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) — pure-Go SQLite driver (no CGo)
- [fsnotify](https://github.com/fsnotify/fsnotify) — cross-platform filesystem events
- [disintegration/imaging](https://github.com/disintegration/imaging) — thumbnail resizing

## Development notes

**gotk4 type embedding:** Subtype structs embed their parent by value. When a function expects `*gtk.Filter`, pass `&customFilter.Filter`. Same pattern applies to `CustomSorter→Sorter` and `SignalListItemFactory→ListItemFactory`.

**GTK main thread:** All UI mutations must happen on the GTK main thread. Use `glib.IdleAdd(func())` to marshal results from goroutines back to the UI.

**Sorting:** The dashboard grid relies on `ORDER BY name` in the SQL query rather than a GTK sorter, keeping the pipeline simple: `StringList → FilterListModel → NoSelection → GridView`.
