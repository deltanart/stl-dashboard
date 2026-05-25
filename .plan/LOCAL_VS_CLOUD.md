# Local vs. Cloud · STL Dashboard

## Recommended Execution Model
Claude Sonnet (cloud) für alle Tasks empfohlen.
Für einfache Tasks (01–03, 10–11) kann ein lokales Modell mit starken Go-Kenntnissen
(z.B. Qwen2.5-Coder 32B) verwendet werden.

## Task Routing

| Task | Titel                          | Komplexität | Empfehlung   | Grund                                                    |
|------|--------------------------------|-------------|--------------|----------------------------------------------------------|
| 01   | Go-Modul & Abhängigkeiten      | Niedrig     | Lokal        | Reine Konfiguration, kein Logik-Code                     |
| 02   | Leeres AdwApplicationWindow    | Niedrig     | Lokal        | Boilerplate GTK4-Fenster, gut dokumentiert               |
| 03   | Datenbank-Typen                | Niedrig     | Lokal        | Struct-Definitionen, kein komplexes Verhalten            |
| 04   | SQLite-Schema & db.Open()      | Mittel      | Lokal/Cloud  | Schema ist klar, WAL-Konfiguration braucht Präzision     |
| 05   | ArtistRepository               | Niedrig     | Lokal        | Standard CRUD, SQL ist einfach                           |
| 06   | ProjectRepository              | Mittel      | Cloud        | Aggregierter JOIN mit COUNT/SUM erfordert Präzision      |
| 07   | PartRepository                 | Niedrig     | Lokal        | Standard CRUD + UpsertByName                             |
| 08   | FileEntryRepository            | Niedrig     | Lokal        | Standard CRUD + DeleteMissing-Logik                      |
| 09   | ConfigRepository & Config      | Niedrig     | Lokal        | Key-Value CRUD + XDG-Pfade                               |
| 10   | Datei-Klassifikator            | Niedrig     | Lokal        | Einfache string-Matches                                  |
| 11   | Part-Grouper                   | Mittel      | Cloud        | Normalisierungs-Logik ist fehleranfällig                 |
| 12   | Scanner (Scan)                 | Hoch        | Cloud        | Komplexer Walk + Upsert-Logik + Fehlerbehandlung         |
| 13   | ScanProject                   | Mittel      | Cloud        | Baut auf Task 12 auf, muss konsistent sein               |
| 14   | Thumbnail-Cache                | Mittel      | Cloud        | imaging-API + sha256-Pfadlogik + recover()               |
| 15   | Thumbnail-Service              | Hoch        | Cloud        | Worker-Pool + glib.IdleAdd + Race-Condition-Risiko       |
| 16   | AppState & GTK verdrahten      | Mittel      | Cloud        | Initialisierungsreihenfolge + Fehler-Dialog              |
| 17   | Sidebar                        | Niedrig     | Lokal        | Einfaches GTK4-ListBox-Widget                            |
| 18   | Hauptfenster NavigationSplitView| Mittel     | Cloud        | Adwaita-Layout + SearchBar-Integration                   |
| 19   | Dashboard GObject-Modell       | Hoch        | Cloud        | gotk4 GObject-Registrierung ist komplex/fehleranfällig   |
| 20   | Card-Widget                    | Mittel      | Cloud        | gtk.Overlay + async Thumbnail + CSS                      |
| 21   | Dashboard GridView             | Hoch        | Cloud        | FilterListModel + SortListModel + Factory-Pattern        |
| 22   | Dashboard einbinden            | Mittel      | Cloud        | Verdrahtung mehrerer Callbacks                           |
| 23   | FileChip-Widget                | Niedrig     | Lokal        | Einfaches Label + CSS                                    |
| 24   | PartRow-Widget                 | Niedrig     | Lokal        | adw.ActionRow + CSS                                      |
| 25   | Projekt-Detailansicht          | Hoch        | Cloud        | Komplexes Layout + Toggle-Logik + Callback-Kette         |
| 26   | Detailansicht einbinden        | Mittel      | Cloud        | Navigation + Stack-Wechsel + Callback-Verdrahtung        |
| 27   | Projekt-Editor Dialog          | Hoch        | Cloud        | adw.Dialog + FileDialog + EditableChipList + Validierung |
| 28   | Einstellungs-Dialog            | Mittel      | Cloud        | adw.PreferencesWindow + Cache-Größe-Berechnung           |
| 29   | Scan-Fortschritts-Dialog       | Mittel      | Cloud        | adw.Dialog + Context-Cancel + Fehler-Dialog              |
| 30   | Datei-Watcher                  | Hoch        | Cloud        | fsnotify + Debounce + glib.IdleAdd-Kette                 |
| 31   | Vollständige Verdrahtung       | Hoch        | Cloud        | Komplexe Start-Sequenz + Context-Propagation             |
| 32   | Desktop-Integration            | Niedrig     | Lokal        | Datei-Templates + Makefile-Erweiterung                   |

## Hardware Notes
- Kein GPU-Rendering erforderlich (GTK4 nutzt Cairo/GL via GDK).
- Thumbnail-Worker-Pool (4 Goroutinen) bei 500GB-Erstscans kann CPU-intensiv sein —
  auf Systemen mit <4 Cores Worker auf 2 reduzieren.
- SQLite-WAL-Datei kann bei großen Scans temporär auf 100–200MB anwachsen.
- Kontext-Window-Bedarf: Tasks 12, 21, 25, 31 sind die komplexesten Einzeltasks
  und benötigen das vollständige ARCHITECTURE.md als Kontext.
