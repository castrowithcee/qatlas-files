---
title: Projekte und Änderungen
keywords: [Git, Projekt, Änderungen, Diff, Vergleich, vormerken, Vormerkung zurücknehmen, verwerfen, Konflikt]
---
# Was die Liste zeigt

- {project} öffnet in einem Ordner sein Projekt: das angeheftete oder das, das qfiles dort findet.
- Jedes Git-Repository des Projekts steht mit seinem Branch da. `↑` zählt Commits, die dem Remote fehlen, und `↓` die, die dir fehlen.
- Darunter stehen die Dateien im Konflikt, vorgemerkte, geänderte und neue. Eine Datei kann vorgemerkt und danach wieder geändert sein.
- {reload} fragt Git erneut. Das Ansehen führt keinen Code aus einem Repository aus.

# Vergleichen

- Auf einem breiten Bildschirm steht die markierte Datei neben der Liste. {next} wechselt hin und zurück.
- {enter} oder ein zweiter Klick vergleicht die Datei in einem eigenen Tab. Reicht der Platz, stehen beide Seiten nebeneinander.
- {edit} öffnet die Datei selbst.
- `blame` zeigt neben jeder Zeile der markierten Datei den Commit, der sie zuletzt geändert hat. Siehe die Seite zu Blame.

# Vormerken

- {project.stage} merkt die markierte Datei vor oder nimmt sie zurück, wenn sie vorgemerkt ist. Mit angekreuzten Dateien gilt das für alle diese, auf einer Überschrift für alles darunter. Solange eine davon nicht vorgemerkt ist, merkt es alle vor.
- {toggle} oder ein Klick auf das Kästchen kreuzt eine Datei an.
- Eine Datei im Konflikt vorzumerken heißt, dass der Konflikt gelöst ist.
- In einem Vergleich wählt {toggle} oder ein Klick eine Zeile aus und auf der Zeile mit `@@` den ganzen Abschnitt. {project.stage} merkt dann nur diese Zeilen vor oder nimmt vorgemerkte zurück. Ohne Auswahl gilt das für den markierten Abschnitt. Die Datei selbst bleibt, wie sie ist.

# Verwerfen

- {delete} fragt zuerst, mit den genannten Dateien: {confirm} stellt zurück, was nicht vorgemerkt ist, {back} lässt alles. Was die Dateien jetzt enthalten, geht in den Papierkorb ihres Hosts, eine neue Datei als Ganzes. Vorgemerkte Dateien und Konflikte bleiben, wie sie sind.
- Klappt das nur bei einem Teil der Dateien, listet ein Hinweis jede fehlgeschlagene Datei mit ihrem Grund. {back} schließt ihn.
- Nimmt der Papierkorb des Hosts eine Datei nicht, ändert sich für sie nichts.
