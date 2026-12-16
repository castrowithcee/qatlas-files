---
title: Papierkorb und Rückgängig
keywords: [Löschen, Papierkorb, Wiederherstellen, Rückgängig, Leeren]
---
# Löschen

- {delete} in einem Ordner legt die ausgewählten oder den markierten Eintrag in den Papierkorb des Hosts, auf dem sie liegen. Wofür deine Rechte nicht reichen, das kommt in den Papierkorb von root.
- Ein Eintrag verlässt dafür nie sein Dateisystem. Gibt es dort keinen Papierkorb, nennt qfiles den Grund und fragt, bevor es endgültig löscht.
- Einen Papierkorb, der ein Link ist oder jemand anderem gehört, nutzt qfiles nicht.

# Zurückholen

- {folder.undo} nimmt die letzte Operation zurück: Löschen, Umbenennen, Verschieben, Kopieren oder Anlegen. qfiles prüft vorher, ob sich seitdem etwas geändert hat, und lässt dann alles, wie es ist.
- Der Bereich Papierkorb zeigt den Papierkorb des Hosts, auf dem dein letzter Tab war, mit der Herkunft jedes Eintrags. {trash.restore} legt die angehakten Einträge zurück. Ist ein Name belegt, fragt qfiles.
- Der Papierkorb von root steht nur in der Liste, solange sudo offen ist.

# Leeren

- {trash.empty} löscht nach einer Rückfrage alles in der Liste endgültig. {delete} tut das mit den angehakten oder dem markierten Eintrag.
- Unter Linux teilen sich andere Programme diesen Papierkorb. Unter macOS ist es der des Finders, der die Herkunft der Einträge von qfiles nicht kennt.
