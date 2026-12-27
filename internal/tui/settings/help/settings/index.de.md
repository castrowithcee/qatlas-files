---
title: Einstellungen und Dateien
keywords: [Einstellungen, sudo, Administratorrechte, Editor, Theme, Sprache, Symbole, Bilder, Maus, Rechtsklick, Fußzeile, Update-Kanal, Vorabversion, YAML]
---
# Einstellungen

{save} speichert die Einstellungen. Solange etwas geändert ist, stehen unter den Feldern Schaltflächen zum Speichern und Zurückgehen. Verlässt du den Bereich mit einer Änderung, die nicht gespeichert ist, fragt qfiles zuerst: {confirm} verwirft sie, {back} bleibt.

- **sudo offen halten,** unter Windows **Administratorrechte, sudo:** bei jeder Operation fragen, für einige Minuten oder bis qfiles endet.
- **Standardeditor:** ob sich eine Datei im Editor von qfiles oder in einem externen öffnet.
- **Externer Editor:** ein Befehl wie nano. Leer ist `VISUAL`, `EDITOR` oder das erste vorhandene Programm aus micro, nano und vi.
- **Ordner für Klone:** wohin neue Klone von Git-Repos kommen.
- **Tresor (Minuten):** wie lange ohne Nutzung, bis der Tresor sperrt.
- **Gefundene Projekte:** ob qfiles einmal anbietet, ein gefundenes Projekt anzuheften.

Diese gelten nur für dieses Gerät und wirken, sobald sie gespeichert sind:

- **Theme und Sprache:** die Farben und Englisch, Deutsch oder die Sprache des Systems.
- **Symbole:** Zeichen, die jede Schrift hat, die Zeichen einer Nerd Font oder keine.
- **Bilder:** ob Symbole als Bilder erscheinen, wo das Terminal sie zeichnen kann. Die Tabs zeigen immer Zeichen.
- **Maus:** aus überlässt Klicks und das Markieren von Text dem Terminal. Jede Aktion hat auch eine Taste.
- **Rechtsklick:** ob er das Kontextmenü eines Eintrags öffnet. Schalte ihn ab, wo das Terminal die rechte Maustaste selbst nutzt: Ein Klick mit `alt` und langes Drücken öffnen das Menü weiterhin.
- **Fußzeile:** ob die Zeile mit den Zuständen unten eine oder zwei Zeilen belegen darf.
- **Update-Kanal:** stabil, das ist voreingestellt, oder auch Vorabversionen, die Fehler enthalten können. Er gilt ab der nächsten Suche nach einer neuen Version. Ein Rückwechsel auf stabil installiert nie eine ältere Version: Die installierte bleibt, bis ein neueres stabiles Release erscheint. `qfiles update --version` und `change version` hängen nicht von ihm ab.

# Wenn sich die Datei inzwischen geändert hat

Wurde die Einstellungsdatei außerhalb von qfiles geändert, nachdem du diesen Bereich geöffnet hast, überschreibt {save} sie nicht. Eine Frage bietet an, sie neu zu lesen: {confirm} verwirft, was du hier eingegeben hast, und zeigt die Datei, wie sie ist. {back} behält deine Eingaben ungespeichert.

# Dateien

Einstellungen, Favoriten und angeheftete Projekte sind YAML-Dateien, die du selbst bearbeiten, kommentieren und abgleichen kannst. qfiles erhält deine Kommentare. Es überschreibt nie eine Änderung von außen und schreibt keine Datei, die es nicht lesen kann.

`qfiles help files` nennt alle Dateien.
