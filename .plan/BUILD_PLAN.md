# Build Plan · STL Dashboard

## Project Header

**Stack:** Go 1.22, gotk4 (GTK4), Libadwaita 1.x, modernc.org/sqlite (pure Go)
**Entry point:** `cmd/app/main.go` → `go build -o bin/stl-dashboard ./cmd/app`
**Ziel-OS:** Linux, Ubuntu 26.04, Wayland, GNOME 50

**Code conventions:**
- Alle Packages unter `internal/` (kein öffentliches API nötig).
- Fehler immer zurückgeben, niemals log.Fatal() außer in main().
- GTK-Aufrufe ausschließlich vom UI-Thread. Goroutinen kommunizieren via glib.IdleAdd().
- Keine globalen Variablen. Abhängigkeiten via AppState-Struct durchreichen.
- filepath.Clean() bei jedem Dateipfad der aus Nutzereingaben oder der DB kommt.
- SQLite im WAL-Modus: `PRAGMA journal_mode=WAL` nach Open().

**State shape (locked):**
```
AppState {
    DB      *db.Database
    Scanner *scanner.Scanner
    Thumbs  *thumbs.Service
    Config  *config.Config
}

Database {
    DB       *sql.DB
    Artists  ArtistRepository
    Projects ProjectRepository
    Parts    PartRepository
    Files    FileEntryRepository
    Config   ConfigRepository
}
```

**Common pitfalls:**
- gotk4 erfordert GObject-Registrierung für eigene Typen in ListModel → glib.RegisterGValueMarshalers aufrufen.
- glib.IdleAdd() muss für ALLE GTK-Updates aus Goroutinen verwendet werden, sonst Segfault.
- modernc/sqlite: Connection-String muss `?_pragma=journal_mode(WAL)` enthalten.
- GTK4 GtkFileDialog (nicht GtkFileChooserDialog) verwenden — Wayland-kompatibel ab GTK 4.10.
- thumbnail-Generierung in recover()-Block wrappen (korrupte Bilddateien).

---

## Tasks

### Task 01 · Go-Modul & Systemabhängigkeiten

Erstelle `go.mod` mit Modulname `github.com/user/stl-dashboard` und Go-Version 1.22.
Füge folgende Abhängigkeiten hinzu: `github.com/diamondburned/gotk4/pkg/gtk/v4`,
`github.com/diamondburned/gotk4/pkg/adw/v1`, `github.com/diamondburned/gotk4/pkg/gdk/v4`,
`github.com/diamondburned/gotk4/pkg/gio/v2`, `github.com/diamondburned/gotk4/pkg/glib/v2`,
`modernc.org/sqlite`, `github.com/fsnotify/fsnotify`, `github.com/disintegration/imaging`.
Erstelle ein `Makefile` mit den Targets: `build` (go build -o bin/stl-dashboard ./cmd/app),
`run`, `clean`, `deps` (sudo apt install libgtk-4-dev libadwaita-1-dev pkg-config).

Done when: `make deps && make build` kompiliert ohne Fehler auf Ubuntu 26.04.

---

### Task 02 · Leeres AdwApplicationWindow

Erstelle `cmd/app/main.go` und `internal/ui/app.go`.
`app.go` registriert eine `adw.Application` mit App-ID `com.example.stldashboard`.
Das `activate`-Signal öffnet ein `adw.ApplicationWindow` mit Titel "STL Dashboard",
Mindestgröße 1024×768. `main.go` ruft `ui.NewApplication()` auf und gibt `app.Run(os.Args)` zurück.

Done when: `make run` öffnet ein leeres Fenster mit dem Titel "STL Dashboard" und schließt
beim Klick auf X ohne Panic.

---

### Task 03 · Datenbank-Typen (models.go)

Erstelle `internal/db/models.go` mit folgenden Typen exakt wie in ARCHITECTURE.md definiert:
`Artist`, `FolderPatterns` (mit JSON-Tags), `Project` (inkl. berechnete Felder TotalParts/PrintedParts),
`Part`, `FileEntry`, `FileType` (string-Typ mit Konstanten stl/lys/image/video/unknown),
`FileVariant` (string-Typ mit Konstanten plain/presupported/uncut).
Implementiere auf `Project` die Methoden `PrintProgress() float64` (gibt 0.0 wenn TotalParts==0)
und `IsComplete() bool`.

Done when: Datei kompiliert fehlerfrei. `Project{TotalParts:4, PrintedParts:3}.PrintProgress()` gibt 0.75 zurück.

---

### Task 04 · SQLite-Schema & db.Open()

Erstelle `internal/db/schema.go` mit allen CREATE TABLE IF NOT EXISTS Statements aus ARCHITECTURE.md
(artists, projects, parts, file_entries, thumbnail_cache, app_config) und den zugehörigen
CREATE INDEX IF NOT EXISTS Statements. Erstelle `internal/db/db.go` mit dem `Database`-Struct
und `Open(dataDir string) (*Database, error)`. `Open()` erstellt `dataDir` falls nicht vorhanden,
öffnet die SQLite-Datei `{dataDir}/data.db` mit `?_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)`,
führt alle Schema-Statements aus und gibt das befüllte Database-Struct zurück.
Repository-Felder werden in späteren Tasks befüllt — für jetzt `nil` lassen.

Done when: `Open("/tmp/testdb")` erstellt `data.db`, ein zweiter `Open()`-Aufruf auf dieselbe
Datei wirft keinen Fehler. Tabellen sind per `sqlite3 /tmp/testdb/data.db .tables` sichtbar.

---

### Task 05 · ArtistRepository

Erstelle `internal/db/repository/artist.go`. Implementiere das Interface aus ARCHITECTURE.md:
`Create(ctx, name, basePath)`, `GetByID(ctx, id)`, `GetAll(ctx)`, `Delete(ctx, id)`.
Verdrahte das Repository in `db.Database.Artists` innerhalb von `db.Open()`.
Alle Methoden erhalten `*sql.DB` via Konstruktor `NewArtistRepository(db *sql.DB)`.

Done when: Ein Test erstellt 2 Artists, `GetAll()` gibt beide zurück,
`Delete()` entfernt einen, danach gibt `GetAll()` nur noch einen zurück.

---

### Task 06 · ProjectRepository

Erstelle `internal/db/repository/project.go`. Implementiere:
`Create`, `GetByID`, `GetAllWithProgress`, `GetByArtist`, `UpdateThumbnail`,
`UpdateFolderPatterns`, `GetByBasePath`, `Delete`.
`GetAllWithProgress()` verwendet einen JOIN mit COUNT(parts.id) und
SUM(parts.is_printed) um TotalParts und PrintedParts zu befüllen.
`FolderPatterns` wird als JSON serialisiert/deserialisiert (encoding/json).
Verdrahte in `db.Open()`.

Done when: Nach Anlage von 1 Artist, 2 Projects und 3 Parts (2 gedruckt) gibt
`GetAllWithProgress()` für das betreffende Project TotalParts=3 und PrintedParts=2 zurück.

---

### Task 07 · PartRepository

Erstelle `internal/db/repository/part.go`. Implementiere:
`Create`, `GetByProject`, `GetByProjectWithFiles` (JOIN mit file_entries),
`SetPrinted`, `Delete`, `UpsertByName` (INSERT OR IGNORE + SELECT).
Verdrahte in `db.Open()`.

Done when: `UpsertByName()` zweimal mit denselben Argumenten aufgerufen gibt beide Male
denselben Part zurück ohne Fehler. `SetPrinted(ctx, id, true)` setzt is_printed=1.

---

### Task 08 · FileEntryRepository

Erstelle `internal/db/repository/file_entry.go`. Implementiere:
`Create`, `GetByPart`, `UpsertByPath` (INSERT OR REPLACE), `DeleteByPath`,
`DeleteMissing(ctx, lastSeen time.Time) (int64, error)` — löscht alle Einträge
deren last_seen älter als der übergebene Zeitstempel ist.
Verdrahte in `db.Open()`.

Done when: `UpsertByPath()` mit identischem Pfad zweimal aufgerufen erzeugt nur
einen Datensatz. `DeleteMissing()` gibt die Anzahl gelöschter Zeilen korrekt zurück.

---

### Task 09 · ConfigRepository & config.Config

Erstelle `internal/db/repository/config.go` mit `Get(ctx, key)` und `Set(ctx, key, value)`.
Erstelle `internal/config/config.go` mit dem `Config`-Struct (Felder: BaseDirectory,
DefaultPatterns FolderPatterns, ScanOnStartup bool, ThumbnailCacheDir, DatabasePath),
`Load(database *db.Database) (*Config, error)` (liest aus app_config, setzt XDG-Defaults
für fehlende Keys), `Save(database *db.Database) error`,
`DataDir() string` (→ `~/.local/share/stl-dashboard/`) und
`CacheDir() string` (→ `~/.cache/stl-dashboard/`).
DefaultPatterns werden aus dem in ARCHITECTURE.md definierten JSON-Default befüllt.

Done when: `Load()` auf leerer DB gibt Config mit befüllten DefaultPatterns zurück.
`Save()` + erneutes `Load()` gibt dieselben Werte zurück.

---

### Task 10 · Datei-Klassifikator

Erstelle `internal/scanner/classifier.go` mit:
`ClassifyFile(filename string) Classification` — erkennt Typ per Dateiendung
(case-insensitive: .stl→stl, .lys/.lychee→lys, .jpg/.jpeg/.png/.webp→image,
.mp4/.mov/.webm→video, alles andere→unknown).
`ClassifyFolder(folderName string, patterns db.FolderPatterns) (FileVariant, bool)` —
vergleicht case-insensitiv gegen alle Pattern-Slices aus FolderPatterns,
gibt Variant + isKnown zurück. Bei keinem Match: (VariantPlain, false).

Done when: Unit-Tests bestätigen: "Knight.STL"→stl, "render.jpg"→image,
"STL Presupported"→presupported/true, "RandomFolder"→plain/false.

---

### Task 11 · Part-Grouper

Erstelle `internal/scanner/grouper.go` mit:
`NormalizeName(filename string) string` — entfernt Dateiendung, wandelt in Lowercase,
entfernt folgende Suffixe (in dieser Reihenfolge, mit und ohne führenden Unterstrich/Leerzeichen):
"presupported", "supported", "_supp", "_s", "uncut", ersetzt Leerzeichen durch "_",
trimmt führende/nachfolgende Unterstriche.
`type RawFile struct { AbsolutePath, FolderName, FileName string }`.
`GroupFiles(files []RawFile, patterns db.FolderPatterns) map[string][]db.FileEntry` —
normalisiert jeden Dateinamen, klassifiziert Folder und FileType, gruppiert nach normalisiertem Namen.

Done when: "Knight.stl", "Knight_Supported.stl", "Knight.lys" aus verschiedenen Ordnern
werden alle dem Part-Namen "knight" zugeordnet.

---

### Task 12 · Dateisystem-Scanner (Scan)

Erstelle `internal/scanner/scanner.go` mit dem `Scanner`-Struct und
`NewScanner(database *db.Database, baseDir string) *Scanner`.
Implementiere `Scan(ctx context.Context, progressFn func(Progress)) []error`:
1. Walk Tiefe 1 → Upsert Artists.
2. Walk Tiefe 2 pro Artist → Upsert Projects (base_path als Unique-Key).
3. Pro Project: Finde Thumbnail (erstes Bild direkt im Projektordner oder in images-Ordner).
4. Walk Tiefe 3 → Sammle RawFiles mit Ordner-Kontext.
5. GroupFiles() → UpsertByName pro Part → UpsertByPath pro FileEntry.
6. DeleteMissing() mit Scan-Start-Timestamp.
7. progressFn nach jedem Project aufrufen.
Fehler einzelner Projekte werden gesammelt und zurückgegeben, brechen den Scan nicht ab.

Done when: Scan auf einem Testverzeichnis mit 3 Artists, 10 Projects, gemischten Ordnernamen
befüllt die DB korrekt. Zweiter Scan erzeugt keine Duplikate.

---

### Task 13 · ScanProject (Einzel-Rescan)

Ergänze `internal/scanner/scanner.go` um
`ScanProject(ctx context.Context, projectID int64) error`.
Lädt das Project aus der DB, scannt nur dessen base_path (Tiefe 3),
führt GroupFiles, UpsertByName, UpsertByPath, DeleteMissing für dieses Project durch.

Done when: Nach manuellem Hinzufügen einer Datei in einen Projektordner und Aufruf von
`ScanProject()` ist die neue Datei in der DB sichtbar.

---

### Task 14 · Thumbnail-Cache

Erstelle `internal/thumbs/cache.go` mit:
`CachePath(cacheDir, sourcePath string) string` — berechnet
`{cacheDir}/{sha256(sourcePath)[:2]}/{sha256(sourcePath)}.jpg`.
`IsCached(cachePath, sourcePath string) (bool, error)` — prüft Existenz der Cache-Datei
und ob ihr ModTime neuer als die Quelldatei ist.
`Generate(sourcePath, cachePath string) error` — liest Quellbild mit imaging.Open(),
skaliert auf 320×240 mit imaging.Fit() (AspectFit), speichert als JPEG Q85.
Alle Bildoperationen in defer/recover() wrappen.

Done when: `Generate()` erzeugt für ein 1920×1080 JPEG eine 320×180 Cache-Datei
(Letterbox: 320×240 mit transparenten/weißen Streifen oder korrekte Ratio).

---

### Task 15 · Thumbnail-Service

Erstelle `internal/thumbs/service.go` mit dem `Service`-Struct.
`NewService(cacheDir string, database *db.Database) *Service` erstellt Verzeichnis falls nötig.
`Start(ctx context.Context)` startet einen Worker-Pool mit 4 Goroutinen die aus `queue chan Request` lesen.
`Request(req Request)` — prüft zuerst IsCached(); wenn ja, ruft OnComplete sofort auf (kein Queue);
wenn nein, schreibt in Queue (non-blocking mit default-case: OnError bei vollem Buffer).
Queue-Buffer: 100 Requests. Workers rufen OnComplete/OnError via glib.IdleAdd() auf.

Done when: 50 simultane `Request()`-Aufrufe für 50 verschiedene Bilder laufen ohne
Race-Condition durch (go test -race). OnComplete wird für jedes Bild genau einmal aufgerufen.

---

### Task 16 · AppState & GTK-Grundgerüst verdrahten

Erstelle `internal/ui/state.go` mit dem `AppState`-Struct (DB, Scanner, Thumbs, Config).
Erweitere `cmd/app/main.go`: Initialisierungssequenz — config.Load() → db.Open() →
thumbs.NewService() + Start() → scanner.NewScanner() → AppState befüllen.
Fehler in der Initialisierung werden als `adw.MessageDialog` angezeigt (nicht log.Fatal).

Done when: App startet und initialisiert alle Services ohne Panic.
Ein absichtlich falscher Datenbankpfad zeigt einen Fehler-Dialog statt zu crashen.

---

### Task 17 · Sidebar (Artist-Liste)

Erstelle `internal/ui/sidebar.go` mit dem `Sidebar`-Struct.
Die Sidebar enthält eine `adw.HeaderBar` mit App-Titel und eine `gtk.ListBox`.
Erste Zeile: "Alle Projekte" (artistID=0). Danach Separator, dann eine Zeile pro Artist.
`Populate(artists []db.Artist)` befüllt die Liste.
`SetActiveArtist(id int64)` markiert den aktiven Eintrag.
`onSelect func(artistID int64)` wird bei Klick aufgerufen.

Done when: Sidebar zeigt "Alle Projekte" + 3 Test-Artists. Klick auf Artist ruft onSelect
mit korrekter ID auf. Klick auf "Alle Projekte" ruft onSelect(0) auf.

---

### Task 18 · Hauptfenster mit NavigationSplitView

Erstelle `internal/ui/window.go` mit dem `Window`-Struct.
Layout: `adw.ApplicationWindow` → `adw.ToastOverlay` → `adw.NavigationSplitView`
mit Sidebar (Task 17) links und leerem `gtk.Stack` rechts.
Rechte Seite: `adw.ToolbarView` mit `adw.HeaderBar` (inkl. `gtk.SearchButton` und
`gtk.MenuButton`), darunter `gtk.SearchBar` (ein-/ausklappbar via SearchButton-Toggle),
darunter Stack.
Implementiere `ShowToast(message string)` und `ShowToastWithAction(message, label string, action func())`.
Stubs für `ShowDashboard(artistID int64)` und `ShowProject(projectID int64)` (vorerst leer).

Done when: App zeigt Sidebar + leeren Content-Bereich. Suchleiste klappt bei
Lupe-Klick ein und aus. Toast erscheint und verschwindet nach 3 Sekunden.

---

### Task 19 · Dashboard GObject-Modell

Erstelle `internal/ui/dashboard/model.go`.
Definiere `ProjectItem` als GObject-Wrapper für `db.Project`.
Registriere den Typ via `glib.RegisterGValueMarshalers`.
Implementiere `NewProjectItem(p db.Project) *ProjectItem`.
Erstelle einen `gio.ListStore` der `ProjectItem`-Objekte aufnehmen kann.

Done when: `NewProjectItem()` kann in einen `gio.ListStore` eingefügt werden ohne Panic.
Ein `gtk.FilterListModel` über dem Store filtert korrekt nach einem Prädikat.

---

### Task 20 · Projekt-Karte (Card-Widget)

Erstelle `internal/ui/dashboard/card.go` mit dem `Card`-Struct.
Layout (gtk.Box vertikal): oben `gtk.Overlay` mit `gtk.Picture` (320×240) und
`gtk.Image` für Checkmark-Overlay. Unten: `gtk.Label` (Projektname) und
`gtk.Box` horizontal mit `gtk.ProgressBar` + `gtk.Label` (Prozent).
`Bind(item *ProjectItem, thumbs *thumbs.Service)` befüllt alle Felder:
Thumbnail via `thumbs.Request()` mit Placeholder-Icon während des Ladens.
Checkmark sichtbar wenn `item.Project.IsComplete()`. Fortschrittsbalken
sichtbar wenn `PrintProgress() > 0 && !IsComplete()`.
`Unbind()` setzt alle Werte zurück.

Done when: Card zeigt korrekte Zustände für: kein Thumbnail vorhanden,
Thumbnail lädt (Spinner), Thumbnail geladen, 0% gedruckt, 50% gedruckt, 100% gedruckt.

---

### Task 21 · Dashboard GridView

Erstelle `internal/ui/dashboard/view.go` mit dem `View`-Struct.
Aufbau: `gtk.ScrolledWindow` → `gtk.GridView` mit `gtk.SignalListItemFactory`.
Model-Stack: `gio.ListStore` → `gtk.FilterListModel` → `gtk.SortListModel` → `gtk.GridView`.
`Load()` liest alle Projekte via `state.DB.Projects.GetAllWithProgress()` und
befüllt den ListStore. `SetArtistFilter(id int64)` setzt ein `gtk.CustomFilter`.
`SetSearchFilter(query string)` kombiniert mit Artist-Filter (beide müssen zutreffen).
`UpdateProject(projectID int64)` ersetzt den betreffenden ListStore-Eintrag.
Bei leerem Store: `adw.StatusPage` mit Text "Keine Projekte gefunden. Starte einen Scan."
`onProjectSelected func(int64)` wird bei Aktivierung einer Karte aufgerufen.

Done when: Grid zeigt 100 Test-Projekte ohne Ruckeln. Suche nach "Knight" zeigt
nur Projekte die "Knight" im Namen enthalten. Artist-Filter und Suche wirken kombiniert.

---

### Task 22 · Dashboard in Hauptfenster einbinden

Implementiere `ShowDashboard(artistID int64)` in `window.go`.
Erstelle `dashboard.View` beim ersten Aufruf (lazy init), wechsle den Stack.
Verdrahte Sidebar-onSelect → `ShowDashboard(artistID)`.
Verdrahte SearchBar-Eingabe → `dashboard.SetSearchFilter(query)`.
Verdrahte dashboard.onProjectSelected → `ShowProject(projectID)`.
Rufe `dashboard.Load()` beim App-Start auf (nach AppState-Initialisierung).

Done when: App startet, zeigt Projekt-Grid, Sidebar-Klick filtert, Suche funktioniert,
Klick auf Projekt ruft `ShowProject()` auf (darf noch leer sein).

---

### Task 23 · FileChip-Widget

Erstelle `internal/ui/project/file_chip.go` mit dem `FileChip`-Struct (gtk.Label).
Setze CSS-Klassen je FileType: `.chip-stl` (blau), `.chip-lys` (lila),
`.chip-uncut` (orange), `.chip-image` (grün).
Text-Schema: FileType in Großbuchstaben + "✓" wenn Variant==presupported.
Setze Tooltip mit absolutem Dateipfad.
Definiere minimales CSS inline via `gtk.CssProvider`:
abgerundete Ecken (4px), Hintergrundfarbe, weißer Text, Padding 2px 6px.

Done when: Chips für STL/plain, STL/presupported, LYS/plain, UNCUT zeigen
korrekte Farben und Labels. Tooltip zeigt absoluten Pfad.

---

### Task 24 · PartRow-Widget

Erstelle `internal/ui/project/part_row.go` mit dem `PartRow`-Struct als `adw.ActionRow`.
Enthält: `gtk.CheckButton` als Leading-Widget, Part-Name als Title,
`gtk.Box` mit FileChips als Subtitle-Widget.
`onToggle func(partID int64, printed bool)` wird bei Checkbox-Änderung aufgerufen.
Wenn `part.IsPrinted`: Hintergrundfarbe der Row leicht grün (CSS-Klasse `.part-printed`).
CSS via CssProvider: `.part-printed { background-color: alpha(@success_color, 0.15); }`.

Done when: PartRow zeigt Part-Name, Chips für alle FileEntries, Checkbox-Status korrekt.
Toggle-Klick ruft onToggle mit richtigen Argumenten auf.

---

### Task 25 · Projekt-Detailansicht

Erstelle `internal/ui/project/detail.go` mit dem `DetailView`-Struct als `adw.NavigationPage`.
Layout: `adw.ToolbarView` → `adw.HeaderBar` (Zurück-Button, Titel=Projektname, Bearbeiten-Button)
+ `gtk.Box` vertikal: oben Projekt-Header (gtk.Picture 160×120, Artist-Label, ProgressBar),
unten `gtk.ScrolledWindow` → `gtk.ListBox` mit PartRows.
`Load(projectID int64)` lädt Project + Parts+Files aus DB, befüllt alle Widgets.
`handleToggle(partID int64, printed bool)`: SetPrinted() → PartRow-Style aktualisieren →
Header-ProgressBar aktualisieren → `onDashboardUpdate(projectID)` aufrufen.
`onBack func()` und `onEdit func(projectID int64)` als Callbacks.

Done when: Klick auf Projekt im Dashboard öffnet Detailansicht mit allen Parts und Chips.
Toggle einer Checkbox persistiert in DB (nach App-Neustart noch vorhanden).
Zurück-Button kehrt zum Dashboard zurück.

---

### Task 26 · Detailansicht in Hauptfenster einbinden

Implementiere `ShowProject(projectID int64)` in `window.go`.
Erstelle `project.DetailView` lazy. Verdrahte onBack → `ShowDashboard(0)`.
Verdrahte onDashboardUpdate → `dashboard.UpdateProject(projectID)`.
Verdrahte onEdit → Editor (Task 27, Stub vorerst).
Bei Mobile-Breakpoint (<600px): NavigationSplitView collapsed.

Done when: Vollständige Navigation: Dashboard → Projekt-Detail → zurück zum Dashboard.
Nach Toggle in Detail zeigt Dashboard-Card korrekte neue Prozentzahl.

---

### Task 27 · Projekt-Editor Dialog

Erstelle `internal/ui/project/editor.go` mit dem `Editor`-Struct als `adw.Dialog`.
Layout: `adw.PreferencesPage` mit zwei `adw.PreferencesGroup`:
Gruppe "Allgemein": `adw.EntryRow` (Projektname), `adw.ActionRow` mit gtk.Picture Preview
(80×60) + "Ändern"-Button (öffnet `gtk.FileDialog` mit Bildfilter jpg/png/webp).
Gruppe "Ordnermuster": Pro Kategorie (STL plain, STL presupported, LYS plain,
LYS presupported, Uncut) eine `adw.ActionRow` mit horizontaler `gtk.Box`:
bestehende Pattern als gtk.Label mit "×"-Button + gtk.Button "＋" öffnet gtk.Popover
mit gtk.Entry für neues Pattern.
Footer-Buttons: "Abbrechen" (schließt ohne Speichern) und "Speichern"
(UpdateFolderPatterns + UpdateThumbnail → onSaved(projectID) → schließen).
Pfad-Validierung: filepath.Clean() + Prüfung ob Pfad existiert.

Done when: Dialog öffnet mit korrekten Ist-Werten. Thumbnail-Änderung zeigt neue Preview
sofort. Pattern hinzufügen/entfernen ist sichtbar. Abbrechen persistiert nichts.
Speichern aktualisiert Dashboard-Card-Thumbnail.

---

### Task 28 · Einstellungs-Dialog

Erstelle `internal/ui/settings.go` mit `SettingsWindow` als `adw.PreferencesWindow`.
Gruppe "Bibliothek": `adw.ActionRow` mit Basispfad-Label + "Ändern"-Button
(gtk.FileDialog für Ordner), `adw.SwitchRow` "Scan beim Start".
Gruppe "Standard-Ordnermuster": Pro Kategorie eine `adw.ActionRow` mit
EditableChipList (identisch zu Task 27).
Gruppe "Cache": `adw.ActionRow` zeigt Cache-Größe in MB (berechnet via filepath.Walk),
Button "Cache leeren" ruft `thumbs.ClearCache()` auf und aktualisiert Label.
Gruppe "Info": `adw.ActionRow` mit App-Version "1.0.0".
Alle Änderungen sofort via `config.Save()` persistieren (kein separater Speichern-Button).

Done when: Basispfad-Änderung wird nach App-Neustart korrekt geladen.
Cache-Größe wird korrekt berechnet. Cache leeren löscht alle Dateien in CacheDir.

---

### Task 29 · Scan-Fortschritts-Dialog

Erstelle `internal/ui/scan_dialog.go` mit `ScanDialog` als `adw.Dialog`.
Layout: `gtk.Box` vertikal: `gtk.Spinner` (aktiv während Scan), `gtk.Label` (Status-Text),
`gtk.ProgressBar`, `gtk.Button` "Abbrechen".
Der Dialog ist nicht schließbar während der Scan läuft (response-Signal blockieren).
`Update(p scanner.Progress)` muss vom UI-Thread aufgerufen werden (via glib.IdleAdd im Aufrufer).
`Finish(errors []error)`: bei 0 Fehlern Dialog schließen; bei >0 Fehlern
`adw.MessageDialog` mit Fehlerliste anzeigen.

Done when: Dialog zeigt Fortschritt bei simuliertem Scan mit 10 Steps. Abbrechen-Button
löst Context-Cancel aus und schließt Dialog. Fehler-Dialog erscheint bei simulierten Fehlern.

---

### Task 30 · Datei-Watcher

Erstelle `internal/scanner/watcher.go` mit dem `Watcher`-Struct.
`NewWatcher(s *Scanner, database *db.Database, baseDir string) *Watcher`.
`Start(ctx context.Context, onProjectUpdated func(projectID int64))`:
fsnotify.Watcher auf baseDir rekursiv (alle Unterordner bis Tiefe 3).
Debounce: Änderungen innerhalb von 2 Sekunden für denselben Projektordner
werden zu einem einzigen ScanProject()-Aufruf zusammengefasst (time.AfterFunc).
onProjectUpdated via glib.IdleAdd aufrufen.
`Stop()` schließt den fsnotify.Watcher.

Done when: Neue Datei in Projektordner legen → onProjectUpdated wird nach 2–3 Sekunden
aufgerufen. Mehrere schnelle Änderungen im selben Ordner lösen nur einen ScanProject()-Aufruf aus.

---

### Task 31 · Vollständige Verdrahtung & Start-Sequenz

Erweitere `cmd/app/main.go` / `internal/ui/app.go` mit der vollständigen Start-Sequenz:
1. `config.Load()` → bei fehlendem BaseDirectory: Einstellungs-Dialog vor dem Hauptfenster öffnen.
2. `db.Open()`, `thumbs.NewService() + Start()`, `scanner.NewScanner()`.
3. Hauptfenster öffnen, `dashboard.Load()` aufrufen.
4. Wenn `config.ScanOnStartup`: `ScanDialog` anzeigen, `scanner.Scan()` in Goroutine starten.
5. `watcher.Start()` mit Callback → `dashboard.UpdateProject()`.
6. Hauptmenü (MenuButton) verdrahten: "Erneut scannen", "Einstellungen", "Beenden".
7. Context-Cancel bei Fenster-Close → alle Goroutinen sauber beenden.

Done when: App startet ohne Basispfad → zeigt Einstellungs-Hinweis.
App startet mit Basispfad + ScanOnStartup=true → scannt automatisch.
"Erneut scannen" öffnet ScanDialog. App schließt ohne hängende Goroutinen
(testbar mit `go test -timeout 5s`).

---

### Task 32 · Desktop-Integration & Makefile finalisieren

Erstelle `assets/com.example.stldashboard.desktop`:
```
[Desktop Entry]
Name=STL Dashboard
Comment=3D Print File Manager
Exec=stl-dashboard
Icon=com.example.stldashboard
Type=Application
Categories=Graphics;Utility;
Keywords=STL;3D;printing;Lychee;
```
Erstelle ein minimales SVG-Icon `assets/icons/com.example.stldashboard.svg`
(einfaches Drucker- oder Würfel-Symbol, 48×48 viewBox).
Erweitere `Makefile` um:
`install`: kopiert Binary nach `~/.local/bin/`, Icon nach
`~/.local/share/icons/hicolor/scalable/apps/`, Desktop-Datei nach
`~/.local/share/applications/`, ruft `update-desktop-database` auf.
`uninstall`: entfernt alle installierten Dateien.

Done when: `make install` → App erscheint in GNOME App-Übersicht mit Icon und Name.
App startet aus dem App-Grid heraus korrekt.

---

## Final Done Criteria

Ein frischer Nutzer installiert die App, öffnet sie zum ersten Mal, wählt sein
Basisverzeichnis mit 500GB 3D-Print-Dateien aus, startet einen Scan und sieht danach
alle seine Projekte als Thumbnail-Grid mit Fortschrittsbalken. Er kann Teile als
gedruckt markieren, der Balken aktualisiert sich sofort, und nach einem Neustart
der App sind alle Markierungen noch vorhanden.
