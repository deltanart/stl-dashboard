# Architecture · STL Dashboard

## Stack
- Language:    Go >= 1.22
- UI-Toolkit:  gotk4 (GTK4-Bindings) + Libadwaita 1.x
- Datenbank:   SQLite via modernc.org/sqlite (pure Go, kein CGo)
- File-Watch:  github.com/fsnotify/fsnotify
- Thumbnails:  github.com/disintegration/imaging
- Entry point: cmd/app/main.go → `go run ./cmd/app` oder `./bin/stl-dashboard`
- Ziel-OS:     Linux, Ubuntu 26.04, GNOME 50, Wayland (WebKitGTK nicht verwendet)

## System-Abhängigkeiten (apt)
```
libgtk-4-dev
libadwaita-1-dev
pkg-config
```

## Verzeichnisstruktur
```
stl-dashboard/
├── cmd/app/main.go                    Einstiegspunkt
├── internal/
│   ├── config/config.go               XDG-konforme Pfade + Persistenz
│   ├── db/
│   │   ├── db.go                      Open(), Database-Struct
│   │   ├── models.go                  Alle Go-Typen (Artist, Project, Part, …)
│   │   ├── schema.go                  CREATE TABLE Statements
│   │   └── repository/
│   │       ├── artist.go
│   │       ├── project.go
│   │       ├── part.go
│   │       ├── file_entry.go
│   │       └── config.go
│   ├── scanner/
│   │   ├── scanner.go                 Haupt-Scan-Logik
│   │   ├── classifier.go              Datei-Typ + Varianten-Erkennung
│   │   ├── grouper.go                 Part-Gruppen-Bildung per Dateiname
│   │   └── watcher.go                 fsnotify-Loop
│   ├── thumbs/
│   │   ├── service.go                 Async Worker-Pool
│   │   └── cache.go                   Disk-Cache-Logik
│   └── ui/
│       ├── app.go                     AdwApplication
│       ├── window.go                  Hauptfenster + Navigation
│       ├── state.go                   AppState (DI-Container)
│       ├── sidebar.go                 Artist-Liste
│       ├── settings.go                Einstellungs-Dialog
│       ├── scan_dialog.go             Fortschritts-Dialog
│       ├── dashboard/
│       │   ├── model.go               GObject-Wrapper für ListModel
│       │   ├── card.go                Projekt-Karte Widget
│       │   └── view.go                GridView + Filter + Sort
│       └── project/
│           ├── detail.go              Detailansicht
│           ├── part_row.go            Part-Zeile Widget
│           ├── file_chip.go           Datei-Typ-Badge Widget
│           └── editor.go              Projekt-Editor Dialog
├── assets/
│   ├── icons/com.example.stldashboard.svg
│   └── com.example.stldashboard.desktop
├── go.mod
├── go.sum
└── Makefile
```

## Datenbankschema

### artists
| Feld      | Typ     | Beschreibung               |
|-----------|---------|----------------------------|
| id        | INTEGER | Primary Key, Autoincrement  |
| name      | TEXT    | Unique, Ordnername          |
| base_path | TEXT    | Absoluter Pfad              |

### projects
| Feld            | Typ      | Beschreibung                         |
|-----------------|----------|--------------------------------------|
| id              | INTEGER  | Primary Key                          |
| artist_id       | INTEGER  | FK → artists.id                      |
| name            | TEXT     | Projektname (Ordnername)              |
| base_path       | TEXT     | Unique, absoluter Pfad               |
| thumbnail_path  | TEXT     | Pfad zum Vorschaubild (nullable)      |
| folder_patterns | TEXT     | JSON (FolderPatterns-Struct)         |
| created_at      | DATETIME |                                      |
| updated_at      | DATETIME |                                      |

### parts
| Feld       | Typ     | Beschreibung              |
|------------|---------|---------------------------|
| id         | INTEGER | Primary Key                |
| project_id | INTEGER | FK → projects.id           |
| name       | TEXT    | Normalisierter Dateiname   |
| is_printed | INTEGER | Boolean (0/1)              |
| sort_order | INTEGER | Reihenfolge in der Liste   |

### file_entries
| Feld          | Typ      | Beschreibung                              |
|---------------|----------|-------------------------------------------|
| id            | INTEGER  | Primary Key                               |
| part_id       | INTEGER  | FK → parts.id                             |
| file_type     | TEXT     | 'stl' \| 'lys' \| 'image' \| 'video' \| 'unknown' |
| variant       | TEXT     | 'plain' \| 'presupported' \| 'uncut'      |
| absolute_path | TEXT     | Unique                                    |
| file_size     | INTEGER  | Bytes                                     |
| last_seen     | DATETIME |                                           |

### thumbnail_cache
| Feld         | Typ      |
|--------------|----------|
| id           | INTEGER  |
| source_path  | TEXT     |
| cache_path   | TEXT     |
| generated_at | DATETIME |

### app_config
| Feld  | Typ  |
|-------|------|
| key   | TEXT |
| value | TEXT |

## Verzeichnisstruktur der Quelldateien (Eingabe)
```
{BasePath}/
└── {ArtistName}/          ← Tiefe 1 → Artist
    └── {ProjectName}/     ← Tiefe 2 → Project
        ├── preview.jpg    ← Direkt im Projekt-Ordner = Thumbnail-Kandidat
        └── {Ordner}/      ← Tiefe 3, Name per FolderPatterns klassifiziert
            ├── part.stl
            └── part.lys
```

## FolderPatterns (Default)
```json
{
  "stl_plain":        ["STL", "stl", "models", "Models"],
  "stl_presupported": ["STL Presupported", "Presupported", "presupported", "supported"],
  "lys_plain":        ["Lys", "LYS", "lychee", "Lychee"],
  "lys_presupported": ["Lys Presupported", "lychee supported"],
  "uncut":            ["uncut model", "Uncut", "uncut", "base"],
  "images":           ["renders", "Renders", "preview", "Preview"],
  "videos":           ["video", "Video", "videos"]
}
```

## Part-Gruppierungs-Logik
Dateien mit gleichem normalisierten Namen gehören zum selben Part.
Normalisierung: Lowercase → Suffixe entfernen (_supported, _presupported,
_supp, _s, _uncut) → Erweiterung entfernen → Leerzeichen zu Unterstrich.
Beispiel: "Knight_Supported_v2.stl" und "Knight.lys" → Part "knight_v2" bzw. "knight".

## State
- **Persistiert (SQLite):** Alle Metadaten, Druckstatus, Konfiguration,
  Thumbnail-Cache-Einträge, Ordnermuster pro Projekt.
- **Session (Speicher):** GTK-Widgets, ListStore-Inhalte, laufende
  Goroutinen, Thumbnail-Worker-Queue.

## Thumbnail-Cache-Pfad
```
~/.cache/stl-dashboard/thumbs/{sha256[:2]}/{sha256}.jpg
Größe: 320×240px, JPEG Q85, AspectFit (Letterbox, kein Stretch)
```

## Datenbankpfad
```
~/.local/share/stl-dashboard/data.db
```

## Threading-Modell
- **UI-Thread:** Ausschließlich GTK-Aufrufe. Niemals blockieren.
- **Scanner-Goroutine:** Läuft im Hintergrund. UI-Updates nur via glib.IdleAdd().
- **Thumbnail-Worker-Pool:** 4 Goroutinen. Callbacks via glib.IdleAdd().
- **Watcher-Goroutine:** fsnotify-Loop. Debounce 2s. Updates via glib.IdleAdd().

## Bekannte Risiken
1. **gotk4 GObject-Wrapper:** Für GtkGridView mit GListModel müssen
   eigene GObject-Typen (ProjectItem) registriert werden. Dies erfordert
   gotk4-spezifische Boilerplate (glib.RegisterGValueMarshalers).
2. **Dateipfad-Normalisierung:** Konfigurierbaren Pfade müssen mit
   filepath.Clean() bereinigt und gegen Path-Traversal geprüft werden.
3. **Thumbnail-Generierung:** image-rs/imaging kann bei korrupten Bilddateien
   paniken — alle Thumbnail-Aufrufe müssen recover() verwenden.
4. **Watcher-Debounce:** Bei großen Kopieroperationen (viele Dateien auf einmal)
   muss der Debounce verhindern, dass der Scanner für jede Datei einzeln ausgelöst wird.
5. **SQLite-Concurrency:** modernc/sqlite im WAL-Modus konfigurieren, da
   Scanner-Goroutine und UI-Thread gleichzeitig schreiben/lesen.

## Constraints
- Kein Netzwerkzugriff.
- Kein CGo (modernc/sqlite ist pure Go).
- Keine externen Runtime-Abhängigkeiten außer GTK4/Libadwaita (auf Ubuntu 26.04 vorinstalliert).
- Einzel-Nutzer, kein Locking zwischen Prozessen nötig.
- Wayland-only: Kein X11-Fallback, kein XWayland.
