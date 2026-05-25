# Test Plan · STL Dashboard

## Smoke Test (nach jedem Task ausführen)

```bash
make build
# Muss ohne Fehler oder Warnings kompilieren.
# Ab Task 02: make run → Fenster öffnet sich, schließt sauber mit Ctrl+C
```

---

## Unit Tests

### Classifier (Task 10)
| Input                        | Erwartet                         |
|------------------------------|----------------------------------|
| "Knight.STL"                 | FileTypeSTL, —                   |
| "wizard.lys"                 | FileTypeLYS, —                   |
| "render.jpg"                 | FileTypeImage, —                 |
| "timelapse.mp4"              | FileTypeVideo, —                 |
| "readme.txt"                 | FileTypeUnknown, —               |
| Ordner: "STL Presupported"   | VariantPresupported, isKnown=true |
| Ordner: "Lys"                | VariantPlain, isKnown=true       |
| Ordner: "uncut model"        | VariantUncut, isKnown=true       |
| Ordner: "WhateverFolder"     | VariantPlain, isKnown=false      |

### Part-Grouper / NormalizeName (Task 11)
| Input                        | Erwartet        |
|------------------------------|-----------------|
| "Knight.stl"                 | "knight"        |
| "Knight_Supported.stl"       | "knight"        |
| "Knight presupported.lys"    | "knight"        |
| "Wizard_Uncut.stl"           | "wizard"        |
| "Dragon_v2_supported.stl"    | "dragon_v2"     |
| "Base_Model.stl"             | "base_model"    |

### Repository Tests (Tasks 05–08)
Alle gegen In-Memory-SQLite (`:memory:`):
- Artist CRUD: Create → GetByID → Delete → GetAll liefert leere Liste.
- Project GetAllWithProgress: 1 Project, 4 Parts (3 gedruckt) → PrintedParts=3, TotalParts=4.
- Part UpsertByName: 2× selber Name → 1 Datensatz.
- FileEntry DeleteMissing: 3 alte Einträge + 1 neuer → DeleteMissing löscht 3.

### Thumbnail-Cache (Task 14)
- Generate() auf 1920×1080 JPEG → Output ist 320×180 (AspectFit innerhalb 320×240).
- Generate() auf 100×100 PNG → Output ist 240×240 (quadratisch, passt in 320×240).
- Generate() auf korrupte Datei → gibt error zurück, kein Panic.
- IsCached() auf nicht-existierende Datei → false, kein error.

---

## Integrationstests

### Scan-Workflow
- **Setup:** Testverzeichnis mit Struktur:
  ```
  testdata/
  └── Artist-1/
      └── Knight Set/
          ├── preview.jpg
          ├── STL/
          │   ├── Knight.stl
          │   └── Wizard.stl
          ├── STL Presupported/
          │   ├── Knight_Supported.stl
          │   └── Wizard_Supported.stl
          └── Lys/
              └── Knight.lys
  ```
- **Erwartung nach Scan:**
  - 1 Artist "Artist-1"
  - 1 Project "Knight Set"
  - 2 Parts: "knight", "wizard"
  - Part "knight": 3 FileEntries (stl/plain, stl/presupported, lys/plain)
  - Part "wizard": 2 FileEntries (stl/plain, stl/presupported)
  - Project thumbnail_path zeigt auf preview.jpg

- **Idempotenz:** Zweiter Scan → exakt dieselben Einträge, keine Duplikate.

### Druckstatus-Toggle
- Part "knight" als gedruckt markieren.
- `GetAllWithProgress()` gibt PrintedParts=1 von TotalParts=2 zurück.
- App-Neustart: `GetAllWithProgress()` gibt immer noch PrintedParts=1 zurück.
- Part "knight" als ungedruckt markieren → PrintedParts=0.

### Projekt-Editor
- Thumbnail ändern auf `testdata/other.jpg`.
- App-Neustart: thumbnail_path zeigt auf `testdata/other.jpg`.
- Neues Ordnermuster "custom_stl" hinzufügen für STL-plain-Kategorie.
- Scan nach Änderung: Ordner "custom_stl" innerhalb des Projekts wird als STL/plain erkannt.

---

## UI-Tests (manuell)

### Dashboard
- [ ] Grid zeigt alle Projekte mit Thumbnail.
- [ ] Projekt ohne gedruckte Teile: kein Fortschrittsbalken.
- [ ] Projekt mit 1/4 gedruckten Teilen: Balken bei 25%.
- [ ] Projekt mit 4/4 gedruckten Teilen: Checkmark, kein Balken.
- [ ] Artist-Sidebar-Klick: Grid zeigt nur Projekte dieses Artists.
- [ ] Suche "kni": zeigt nur Projekte mit "kni" im Namen (case-insensitive).
- [ ] Suche + Artist-Filter kombiniert funktioniert korrekt.
- [ ] Kein Ruckeln beim Scrollen durch 100+ Projekte.

### Detailansicht
- [ ] Alle Parts des Projekts werden angezeigt.
- [ ] FileChips zeigen korrekten Typ und Variante (STL✓ = presupported).
- [ ] Tooltip auf FileChip zeigt absoluten Dateipfad.
- [ ] Checkbox Toggle: gedruckter Part erhält grünen Hintergrund.
- [ ] Header-Progressbar aktualisiert sich nach Toggle.
- [ ] Zurück-Button → Dashboard mit aktualisierter Card.

### Datei-Watcher
- [ ] Neue .stl-Datei in Projektordner kopieren → erscheint nach max. 3s in Detailansicht.
- [ ] Datei löschen → verschwindet nach nächstem Watcher-Zyklus.
- [ ] 10 Dateien gleichzeitig kopieren → nur ein ScanProject()-Aufruf (Debounce).

---

## Final Acceptance Test (vollständiger Nutzer-Workflow)

| Schritt | Aktion | Erwartet | Pass/Fail |
|---------|--------|----------|-----------|
| 1 | App zum ersten Mal starten (kein Basispfad) | Einstellungs-Dialog erscheint | |
| 2 | Basispfad auf Testverzeichnis setzen | Einstellung wird gespeichert | |
| 3 | "Erneut scannen" aus Hauptmenü | Scan-Dialog erscheint mit Fortschritt | |
| 4 | Scan abwarten | Dialog schließt, Grid zeigt Projekte | |
| 5 | Artist in Sidebar klicken | Grid zeigt nur dessen Projekte | |
| 6 | Auf ein Projekt klicken | Detailansicht mit Parts öffnet sich | |
| 7 | 2 von 4 Parts als gedruckt markieren | Balken in Header: 50% | |
| 8 | Zurück zum Dashboard | Card zeigt Balken bei 50% | |
| 9 | Restliche 2 Parts in Detailansicht markieren | Balken: 100% → Checkmark | |
| 10 | App schließen und neu starten | Alle Markierungen noch vorhanden | |
| 11 | Bearbeiten-Button in Detailansicht | Editor-Dialog öffnet sich | |
| 12 | Neues Thumbnail auswählen + Speichern | Card im Dashboard zeigt neues Bild | |
| 13 | Neue .stl-Datei in Projektordner legen | Part erscheint nach ≤3s in Detailansicht | |

---

## Bekannte Edge Cases

- Projektordner ohne Unterordner (alle Dateien direkt im Projektordner): werden als STL/plain erkannt.
- Bildformat WEBP als Thumbnail: muss von imaging.Open() korrekt gelesen werden.
- Projektname mit Sonderzeichen (z.B. "Wizard & Dragon Set"): kein Crash in GTK-Labels.
- Leeres Basisverzeichnis (keine Artist-Unterordner): Grid zeigt AdwStatusPage statt leerem Grid.
- Sehr langer Projektname (>100 Zeichen): Label truncated mit Ellipsis, kein Layout-Overflow.
- Part-Name-Kollision nach Normalisierung (zwei verschiedene Dateien → selber Name):
  UpsertByName gibt denselben Part zurück, beide FileEntries werden diesem Part zugeordnet.
- Thumbnail-Datei wird nach dem Scan gelöscht: Placeholder-Icon statt Crash.
- SQLite-Datei wird von außen gesperrt: `Open()` gibt sprechenden Fehler zurück.
