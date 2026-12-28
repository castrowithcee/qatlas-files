---
title: Blame, der Commit jeder Zeile
keywords: [Git, Blame, Annotate, Autor, Commit, Zeile, Verlauf, Umbenennung]
---
# Öffnen

- Der Befehl `blame` öffnet einen Tab für die markierte Datei in einem Ordner oder einem Projekt und für die Datei in der Ansicht. Er hat keine eigene Taste.
- Jede Zeile zeigt die kurze ID des Commits, der sie zuletzt geändert hat, seinen Autor und sein Datum, dann die Zeilennummer und die Zeile in den Farben ihrer Sprache. Aufeinanderfolgende Zeilen desselben Commits zeigen ihn nur einmal. Eine Zeile, die noch nicht committet ist, sagt das.
- Ein schmales Terminal lässt zuerst den Autor weg und dann das Datum.
- Das Ansehen ändert nichts, und nichts aus der Konfiguration des Repositorys läuft. Steuerzeichen in Namen und Text erscheinen als Text, etwa `\x1b`.

# Lesen

- Die Pfeiltasten, {page.up}, {page.down}, {first} und {last} bewegen die Markierung. `←` und `→` schieben den Text zur Seite.
- {enter} zeigt den Commit der markierten Zeile mit Nachricht und Änderungen im Verlauf des Repositorys. {back} geht dort zurück zur Liste der Commits.
- {project.blame.back} zeigt die Datei, wie sie vor dem Commit der markierten Zeile war, unter dem Namen von damals, so wird eine Umbenennung verfolgt. {project.blame.forward} geht zurück zur neueren Version, und das tut auch {back}, wenn nichts anderes mehr abzubrechen ist.
- Die markierte Zeile kann nicht zurück, wenn sie noch nicht committet ist, wenn sie aus der ersten Version der Datei stammt oder wenn ein flacher Klon keinen älteren Commit hat. Ein Hinweis nennt den Grund.
- {search} fragt nach einem Text und geht zur ersten Zeile mit einem Treffer. {project.blame.next} und {project.blame.prev} gehen zum nächsten und zum vorigen. Groß und klein gelten gleich. {back} beendet die Suche.
- {reload} liest die Datei und die Commits neu.

# Große Dateien und fehlende Commits

- Die Zeilen erscheinen sofort, und die Commits folgen, sobald Git sie gefunden hat. {back} bricht das ab. Die Zeilen bleiben, und {reload} lädt die Commits noch einmal.
- Es werden nur die ersten 20000 Zeilen einer Datei gezeigt, ein Hinweis oben sagt das.
- Eine Meldung statt der Zeilen sagt, dass die Datei in keinem Git-Repository liegt, dass Git sie in dieser Version nicht kennt, dass sie binär oder leer ist oder dass das Repository noch keinen Commit hat.
