---
title: Einstellungen und Dateien
keywords: [Einstellungen, sudo, Editor, Theme, Sprache, YAML]
---
# Einstellungen

{save} speichert die Einstellungen. Verlässt du den Bereich, fragt qfiles nach, bevor eine Änderung verloren geht.

- **sudo offen halten:** bei jeder Operation fragen, für einige Minuten oder bis qfiles endet.
- **Standardeditor:** ob sich eine Datei im Editor von qfiles oder in einem externen öffnet.
- **Externer Editor:** ein Befehl wie nano. Leer ist `VISUAL`, `EDITOR` oder das erste vorhandene Programm aus micro, nano und vi.
- **Ordner für Klone:** wohin neue Klone von Git-Repos kommen.
- **Tresor (Minuten):** wie lange ohne Nutzung, bis der Tresor sperrt.
- **Gefundene Projekte:** ob qfiles einmal anbietet, ein gefundenes Projekt anzuheften.
- **Sprache und Theme:** gelten nur für dieses Gerät.

# Dateien

Einstellungen, Favoriten und angeheftete Projekte sind YAML-Dateien, die du selbst bearbeiten, kommentieren und abgleichen kannst. qfiles erhält deine Kommentare. Es überschreibt nie eine Änderung von außen und schreibt keine Datei, die es nicht lesen kann.

`qfiles help files` nennt alle Dateien.
