---
title: Papierkorb und Rückgängig
keywords: [Löschen, Papierkorb, Wiederherstellen, Rückgängig, Leeren]
---
# Löschen

- {delete} in einem Ordner legt die ausgewählten oder den markierten Eintrag in den Papierkorb des Hosts, auf dem sie liegen. Wofür deine Rechte nicht reichen, das kommt in den Papierkorb von root. Unter Windows nimmt es kein Papierkorb, deshalb fragt qfiles, bevor es endgültig löscht.
- Ein Eintrag verlässt dafür nie sein Dateisystem. Einen Papierkorb, der ein Link ist oder jemand anderem gehört, nutzt qfiles nicht.
- {delete} fragt nie, solange ein Papierkorb die Einträge nimmt. Nimmt keiner sie, nennt eine Frage sie und den Grund: Der Papierkorb dort gehört jemand anderem, das Dateisystem hat keinen, der Eintrag gehört selbst zum Papierkorb, der Datenträger ist voll, du darfst dort keinen anlegen, oder der Papierkorb von Windows ist ausgeschaltet oder zu klein dafür. `Endgültig löschen` löscht sie und lässt sich nicht rückgängig machen. `Behalten` oder {back} lässt sie, wo sie sind.

# Zurückholen

- {folder.undo} nimmt die letzte Operation zurück: Löschen, Umbenennen, Verschieben, Kopieren oder Anlegen. qfiles prüft vorher, ob sich seitdem etwas geändert hat, und lässt dann alles, wie es ist.
- Es fragt zuerst und sagt, was es zurücknimmt: {confirm} führt es als Auftrag aus, {back} verwirft es. Ein Löschen geht dorthin zurück, woher es kam, ein Verschieben dorthin, wo es war, ein Umbenennen auf den alten Namen, und was ein Kopieren oder Anlegen erzeugt hat, kommt in den Papierkorb. Was endgültig gelöscht oder ersetzt wurde, kommt nicht zurück, und die Frage zählt es. Hat die letzte Operation endgültig gelöscht, kommt nichts zurück, und qfiles sagt das.
- Der Bereich Papierkorb zeigt den Papierkorb des Hosts, auf dem dein letzter Tab war, mit der Herkunft jedes Eintrags. {trash.restore} legt die angehakten Einträge zurück. Ist ein Name belegt, fragt qfiles.
- Der Papierkorb von root steht nur in der Liste, solange sudo offen ist.

# Leeren

- {trash.empty} löscht nach einer Rückfrage alles in der Liste endgültig. {delete} tut das mit den angehakten oder dem markierten Eintrag. Die Frage nennt die Einträge und den Host: {confirm} löscht sie als Auftrag, {back} behält sie, und nichts bringt sie zurück.
- Unter Linux teilen sich andere Programme diesen Papierkorb. Unter macOS ist es der des Finders, der die Herkunft der Einträge von qfiles nicht kennt. Unter Windows ist es der Papierkorb jedes Laufwerks, den auch der Explorer zeigt, nur mit deinen eigenen Einträgen. Netzwerkfreigaben und USB-Sticks haben keinen.
