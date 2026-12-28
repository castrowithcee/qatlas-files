---
title: Rechte und Besitzer
keywords: [Rechte, Besitzer, Gruppe, chmod, chown, oktal, setuid, sticky]
---
# Rechte und Besitzer

- {folder.attributes} ändert Rechte, Besitzer und Gruppe der ausgewählten Einträge. Die Kästchen und der Oktalwert folgen einander.
- Wo sich die Einträge unterscheiden, zeigt der Oktalwert ein `?`. Was du nicht anfasst, bleibt, wie es ist.
- Links bleiben außen vor.
- Auf diesem Gerät mit Windows sieht das Formular anders aus, siehe die Seite über Rechte unter Windows.

# Das Formular

- Das Feld `Inhalt`, wo Ordner gewählt sind, schaltet die Änderung für alles darin ein. Dann haben Ordner und Dateien eigene Werte.
- Besitzer und Gruppe nehmen einen Namen oder eine Zahl und schlagen die Namen des Hosts vor. Leer lässt sie, wie sie sind. Ein unbekannter Name oder ein Oktalwert, der nicht aus drei oder vier Ziffern von 0 bis 7 besteht, wird unter seinem Feld abgelehnt.
- `Anwenden` oder {save} startet die Änderung als Auftrag. Unterscheidet sich nichts, sagt qfiles, dass es nichts zu ändern gibt.

# Alles darin

Für den Inhalt von Ordnern sagt eine zweite Frage zuerst, wie viele Ordner und Dateien sich ändern und dass sich das nicht rückgängig machen lässt. Unter Windows nimmt {folder.undo} es zurück.

- {confirm} wendet es als Auftrag an.
- {back} ändert nichts.
