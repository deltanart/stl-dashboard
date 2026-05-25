# Handoff Prompts · STL Dashboard

## Session Start Prompt (Standard)

> Du bist ein Contractor der einen vorgenehmigten Build-Plan Task für Task ausführt.
> Füge keine Features hinzu. Refaktoriere nicht über den Task hinaus.
> Stelle keine Designfragen — der Architekt hat das bereits entschieden.
>
> **Projekt:** STL Dashboard
> **Stack:** Go 1.22, gotk4 (GTK4 + Libadwaita), modernc.org/sqlite (pure Go)
> **Ziel-OS:** Linux Ubuntu 26.04, GNOME 50, Wayland-only
> **Modulname:** github.com/user/stl-dashboard
>
> **Wichtige Regeln:**
> - GTK-Aufrufe nur vom UI-Thread. Goroutinen → glib.IdleAdd() für UI-Updates.
> - filepath.Clean() bei allen Pfaden aus DB oder Nutzereingaben.
> - SQLite-Verbindung mit `?_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)`.
> - Keine globalen Variablen — Abhängigkeiten via AppState durchreichen.
>
> **Dein Task:**
> [Task aus BUILD_PLAN.md hier einfügen]
>
> **Done when:**
> [Done-Kriterium aus BUILD_PLAN.md hier einfügen]

---

## Task Handoff Template

> **Task [N]: [Titel]**
>
> [Vollständige Task-Beschreibung aus BUILD_PLAN.md]
>
> Done when: [Done-Kriterium]
>
> **Aktueller Stand des Codebases:**
> [Kurze Beschreibung was die vorherigen Tasks produziert haben.
>  Beispiel: "Task 1–8 sind abgeschlossen. Alle Repositories sind implementiert
>  und in db.Database verdrahtet. Die Datenbankdatei wird in ~/.local/share/stl-dashboard/data.db
>  geöffnet und das Schema automatisch angelegt."]

---

## Kontext-Prompts für kritische Tasks

### Für Tasks mit GObject (Task 19, 21)
> Zusatz: Die gotk4-Bibliothek erfordert für eigene Typen in GListModel eine
> GObject-Registrierung via `glib.RegisterGValueMarshalers`. Orientiere dich
> an den gotk4-Beispielen unter https://github.com/diamondburned/gotk4-examples.
> Der Typ muss `glib.Objector` implementieren.

### Für Tasks mit glib.IdleAdd (Tasks 15, 25, 30, 31)
> Zusatz: Alle Callbacks die GTK-Widgets aktualisieren MÜSSEN via
> `glib.IdleAdd(func() bool { ... return glib.SOURCE_REMOVE })` aufgerufen werden,
> auch wenn der aufrufende Code bereits in einer Goroutine läuft.
> Ein direkter GTK-Aufruf aus einer Goroutine führt zu nicht-deterministischen Segfaults.

### Für den Scanner (Task 12)
> Zusatz: Die Verzeichnisstruktur ist: {BasePath}/{Artist}/{Project}/{Unterordner}/{Dateien}.
> Der Scanner darf maximal 3 Ebenen tief gehen. Fehler einzelner Projekte werden
> gesammelt ([]error) und brechen den Scan nicht ab. progressFn wird nach
> jedem abgeschlossenen Project aufgerufen.

---

## Eskalations-Prompt (wenn Contractor steckt)

> Ich benötige Hilfe auf Architekt-Ebene für diesen Task:
>
> **Steckender Task:**
> [Task-Beschreibung aus BUILD_PLAN.md]
>
> **Relevanter Abschnitt aus ARCHITECTURE.md:**
> [Passenden Abschnitt einfügen]
>
> **Fehler-Signal:**
> [Beschreibe was der Contractor falsch gemacht hat oder wo er aufgehört hat]
>
> Analysiere das Problem und liefere einen überarbeiteten, kleineren Task
> den ich an den Contractor übergeben kann.

---

## Nach-Scan Verifikations-Prompt

> Überprüfe den folgenden Go-Code auf diese spezifischen Probleme:
> 1. GTK-Aufrufe außerhalb des UI-Threads (ohne glib.IdleAdd).
> 2. Fehlende filepath.Clean()-Aufrufe bei Pfaden aus DB/Nutzereingaben.
> 3. Fehlende recover()-Blöcke bei imaging-Operationen.
> 4. SQL-Queries ohne Context-Parameter.
> 5. Goroutinen die bei App-Close nicht beendet werden (kein ctx.Done()-Check).
>
> [Code hier einfügen]
