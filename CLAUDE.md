# AGENTS.md · STL Dashboard

Schnellreferenz für Coding-Agents. Bei Widersprüchen gilt der Code, dann diese
Datei, dann `.plan/`.

## Was ist das

Linux-native Desktop-App (GTK4 + Libadwaita, Go) zur Verwaltung einer lokalen
3D-Druck-Sammlung (STL/LYS + Medien). Einzel-Nutzer, kein Netzwerk, keine Cloud.
Projekte sind nach Künstler organisiert; pro Part wird der Druckfortschritt
nachverfolgt. Ziele siehe `.plan/PRODUCT_BRIEF.md`, Stand siehe
`.plan/USER_STORIES.md`.

## Build / Run / Test

```bash
make build      # GOTOOLCHAIN=auto go build -o bin/stl-dashboard ./cmd/app
make run        # build + ./bin/stl-dashboard
make clean      # rm -rf bin/
make deps       # apt install libgtk-4-dev libadwaita-1-dev pkg-config
go build ./...  # schneller Compile-Check ohne Binary
go vet ./...    # Linting
```

Es gibt aktuell **keine** Tests im Repo (`.plan/TEST_PLAN.md` beschreibt nur den
Soll-Zustand). `go test ./...` läuft, findet aber nichts.

## System-Abhängigkeiten

`libgtk-4-dev`, `libadwaita-1-dev`, `pkg-config` (CGo nur für GTK; SQLite ist
pure Go via modernc).

## Stack

- Go 1.25 · Modul `github.com/user/stl-dashboard`
- UI: gotk4 `v0.3.2`-pre + gotk4-adwaita
- DB: `modernc.org/sqlite` (pure Go, kein CGo, WAL-Modus)
- Watcher: `fsnotify` · Thumbnails: `disintegration/imaging`

## Verzeichnisstruktur (Ist-Zustand)

```
cmd/app/main.go                  Einstiegspunkt
internal/
  config/config.go               XDG-Pfade + Persistenz (lädt/speichert via SQLite)
  db/
    db.go                        Open(), Database-Struct, WAL-Setup
    models.go                    Alle Go-Typen (Artist, Project, Part, FileEntry, …)
    schema.go                    CREATE TABLE Statements
    repository/
      artist.go                  Artist-CRUD
      project.go                  Project-CRUD, folder_patterns JSON
      part.go                     Part-CRUD, is_printed Toggle
      file_entry.go              FileEntry-CRUD
      config.go                  app_config Key/Value
  scanner/
    scanner.go                   Haupt-Scan-Logik (Artist→Project→Part→File)
    classifier.go                Datei-Typ + Varianten-Erkennung
    grouper.go                   Part-Gruppierung per normalisiertem Dateinamen
    watcher.go                   fsnotify-Loop, Debounce 2s
  thumbs/
    service.go                   Async Worker-Pool (4 Goroutinen)
    cache.go                     Disk-Cache-Logik
  ui/
    app.go                       AdwApplication, Wiring
    window.go                    Hauptfenster + Navigation
    state.go                     AppState (DI-Container: DB, Repos, Services)
    sidebar.go                   Artist-Liste
    dashboard/
      model.go                   GObject-Wrapper (ProjectItem) für GListModel
      card.go                    Projekt-Karten-Widget
      view.go                    GridView + Filter (Suche/Artist) + Sort
    project/
      view.go                    Detailansicht (Parts-Liste, Checkboxen, Progress)
      edit_dialog.go             Projekt-Editor (Thumbnail + folder_patterns)
    settings/
      dialog.go                  Einstellungs-Dialog (Basispfad, Scan-on-startup)
assets/
  icons/com.example.stldashboard.svg
  com.example.stldashboard.desktop
.plan/                           Produkt-/Architektur-Doku (nicht-Code)
```

> Hinweis: `.plan/ARCHITECTURE.md` listet teils geplante, nicht existierende
> Dateien (`scan_dialog.go`, `detail.go`, `part_row.go`, `file_chip.go`,
> `editor.go`). Maßgeblich ist die obige Ist-Struktur.

## Datenmodell (SQLite)

```
artists          id, name(unique), base_path, folder_patterns(JSON)
projects         id, artist_id→artists, name, base_path(unique),
                 thumbnail_path?, folder_patterns(JSON), created_at, updated_at
parts            id, project_id→projects, name, is_printed(0/1), sort_order
file_entries     id, part_id→parts, file_type(stl|lys|image|video|unknown),
                 variant(plain|presupported|uncut), absolute_path(unique),
                 file_size, last_seen
thumbnail_cache  id, source_path, cache_path, generated_at
app_config       key, value
```

## Eingabe-Verzeichnislayout (gescannte Bibliothek)

```
{BasePath}/{ArtistName}/{ProjectName}/
  preview.jpg            ← Thumbnail-Kandidat direkt im Projekt-Ordner
  {Ordner}/              ← per FolderPatterns klassifiziert (STL, Lys, renders, …)
    part.stl / part.lys
```

FolderPatterns-Auflösung beim Scan (`scanner.scanProjectDir`): projekteigene
Patterns haben Priorität; sind sie leer (`FolderPatterns.IsEmpty()`), greifen die
Default-Patterns des Artists (`artists.folder_patterns`, bearbeitbar im
Einstellungs-Dialog). Override-Semantik, kein Merge.

Part-Gruppierung: gleicher normalisierter Name = selber Part. Normalisierung:
lowercase → Suffixe entfernen (`_supported`, `_presupported`, `_supp`, `_s`,
`_uncut`) → Extension entfernen → Spaces zu Underscore.

## Laufzeit-Pfade

```
~/.local/share/stl-dashboard/data.db          SQLite-Datenbank
~/.cache/stl-dashboard/thumbs/{sha[:2]}/{sha}.jpg   Thumbnails (320×240, JPEG Q85, AspectFit)
```

## Threading-Regeln (wichtig!)

- **UI-Thread:** ausschließlich GTK-Aufrufe, nie blockieren.
- Alle UI-Updates aus Goroutinen (Scanner, Thumbs, Watcher) **müssen** über
  `glib.IdleAdd(func())` marshallt werden.
- Watcher debounced 2s, damit Massen-Kopien nicht pro Datei scannen.

## gotk4-Fallstricke (siehe auch Memory)

- Subtypen einbetten Parent per Value: erwartet eine Funktion `*gtk.Filter`,
  übergib `&customFilter.Filter`. Gleiches Muster für `CustomSorter→Sorter`,
  `SignalListItemFactory→ListItemFactory`.
- Sortierung läuft über `ORDER BY name` im SQL, **nicht** über GTK-Sorter.
  Pipeline: `StringList → FilterListModel → NoSelection → GridView`.
- GListModel braucht registrierte GObject-Typen (`ProjectItem` in
  `dashboard/model.go`) inkl. `glib.RegisterGValueMarshalers`-Boilerplate.
- Thumbnail-Generierung mit `recover()` absichern (imaging paniked bei korrupten
  Bildern).

## Aktueller Stand (Stand `.plan/USER_STORIES.md`)

Weitgehend fertig. **Offen:**
- Scan-Fortschritts-Dialog (nur Spinner im Header vorhanden).
- Cache-Größe-Anzeige + „Cache leeren"-Button in den Einstellungen.

## Konventionen

- Code-Kommentare/Doku gemischt DE/EN — neue Doku in der Sprache der
  umgebenden Datei halten.
- Commits committen/pushen nur auf explizite Anweisung. Default-Branch `main`.
- Änderungen am Schema in `db/schema.go`; Repos in `db/repository/` halten die
  SQL-Queries gekapselt.
```
