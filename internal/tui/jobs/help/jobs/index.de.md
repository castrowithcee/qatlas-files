---
title: Aufträge
keywords: [Kopieren, Verschieben, Fortschritt, Hintergrund, Abbrechen, Fortsetzen, Fehler]
---
# Arbeit im Hintergrund

- Kopieren und Verschieben laufen als Aufträge, und alle Tabs bleiben bedienbar. Die Kopfzeile zählt sie, und ein Klick dort führt zum Bereich Aufträge.
- Zwei Aufträge arbeiten gleichzeitig auf demselben Host. Weitere warten, bis sie an der Reihe sind.
- {jobs.stop} bricht den markierten Auftrag ab. Fertige Dateien bleiben, halbe verschwinden.
- Bei Fetch, Pull und Push steht unter der Liste, was Git meldet, und {enter} zeigt alles in einem Hinweis namens Ausgabe.
- Beim Beenden fragt qfiles, bevor es einen Auftrag abbricht.

# Wenn etwas fehlschlägt

- Ein Auftrag lässt aus, was er nicht kopieren kann, und macht mit dem Rest weiter. Die Liste nennt jeden Eintrag mit dem Grund, {enter} zeigt alle in einem Hinweis namens Ausgelassen. {back} schließt beide Hinweise.
- {jobs.retry} erledigt den Rest. Das geht auch nach einer unterbrochenen Verbindung oder einem vollen Datenträger.
- Verschieben zwischen Hosts oder Datenträgern löscht die Quelle erst, wenn alles am Ziel ist und dort zurückgelesen wurde. Bis dahin bleibt die Quelle vollständig.
- {jobs.clear} nimmt beendete Aufträge aus der Liste.
