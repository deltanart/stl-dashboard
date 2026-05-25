# User Stories · STL Dashboard

## Primary User
Ein 3D-Druck-Enthusiast, der eine lokale Kollektion von 50–500 Künstler-Projekten
verwaltet und den eigenen Druckfortschritt nachverfolgen möchte.

---

## Stories

### Bibliothek scannen
Als Nutzer möchte ich beim ersten Start mein Basisverzeichnis auswählen und scannen,
damit alle Projekte automatisch erkannt und in der App angezeigt werden.

Acceptance criteria:
- [x] Nutzer kann über einen Dialog einen Ordner als Basispfad auswählen.
- [x] Nach dem Scan erscheinen alle erkannten Projekte im Grid.
- [x] Scan läuft im Hintergrund; die UI bleibt während des Scans bedienbar.
- [ ] Ein Fortschritts-Dialog zeigt den aktuellen Scan-Status an. *(Spinner im Header vorhanden; Progress-Dialog fehlt noch)*
- [x] Bei erneutem Scan werden keine Duplikate erzeugt.

---

### Projektübersicht
Als Nutzer möchte ich alle Projekte als Thumbnail-Grid sehen, nach Künstler
filtern und nach Namen suchen können.

Acceptance criteria:
- [x] Jedes Projekt zeigt: Vorschaubild, Name, Fortschrittsbalken (wenn >0% gedruckt).
- [x] Vollständig gedruckte Projekte zeigen ein Checkmark-Icon statt eines Balkens.
- [x] Klick auf einen Künstler in der Sidebar filtert das Grid.
- [x] Die Suchleiste filtert das Grid live nach Projektname.
- [x] Das Grid scrollt flüssig bei 500 Einträgen. *(GtkGridView ist virtualisiert)*

---

### Druckfortschritt verwalten
Als Nutzer möchte ich innerhalb eines Projekts jeden Teil als gedruckt oder
ungedruckt markieren können.

Acceptance criteria:
- [x] Klick auf ein Projekt öffnet die Detailansicht mit allen Parts.
- [x] Jeder Part zeigt eine Checkbox und alle zugehörigen Datei-Typen (STL, LYS, Varianten).
- [x] Checkbox-Toggle persistiert sofort in der Datenbank.
- [x] Der Fortschrittsbalken in der Detailansicht und im Dashboard-Grid aktualisiert
      sich nach jedem Toggle ohne Neustart.
- [x] Gedruckte Parts sind visuell hervorgehoben.

---

### Projekt bearbeiten
Als Nutzer möchte ich das Vorschaubild eines Projekts ändern und die
Ordnermuster für die Dateierkennung anpassen können.

Acceptance criteria:
- [x] Ein Bearbeiten-Button in der Detailansicht öffnet einen Editor-Dialog.
- [x] Im Dialog kann ein neues Vorschaubild per Datei-Picker ausgewählt werden.
- [x] Für jede Dateikategorie (STL plain, STL presupported, LYS plain, LYS
      presupported, Uncut) können Ordnernamen-Muster hinzugefügt und entfernt werden.
- [x] Änderungen werden erst nach "Speichern" persistiert; "Abbrechen" verwirft alles.

---

### Automatische Erkennung neuer Dateien
Als Nutzer möchte ich, dass neu hinzugefügte Dateien automatisch in der App
erscheinen, ohne einen manuellen Scan starten zu müssen.

Acceptance criteria:
- [x] Eine neue Datei im Projektordner erscheint nach maximal 3 Sekunden in der App.
- [x] Eine gelöschte Datei verschwindet nach dem nächsten Watcher-Zyklus.
- [x] Der Watcher läuft im Hintergrund ohne die UI zu blockieren.

---

### Einstellungen verwalten
Als Nutzer möchte ich den Basispfad ändern, Standard-Ordnermuster konfigurieren
und den Thumbnail-Cache verwalten können.

Acceptance criteria:
- [x] Ein Einstellungs-Dialog ist über das Hauptmenü erreichbar.
- [x] Basispfad-Änderung wird persistent gespeichert und beim nächsten Start verwendet.
- [ ] Cache-Größe wird angezeigt; ein Button leert den Cache vollständig.
- [x] "Scan beim Start" kann aktiviert/deaktiviert werden.
