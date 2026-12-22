---
title: Shell und Befehle
keywords: [Shell, Terminal, Befehl, Ausgabe, cd, Snippets]
---
# Shell

{shell} öffnet deine Shell im angezeigten Ordner, auf dem Host des Tabs. Verlasse sie mit `exit`, dann ist qfiles wieder da wie zuvor und liest den Ordner neu.

# Ein Befehl auf die Auswahl

{command.run} fragt nach einer Befehlszeile. Die Frage nennt den Ordner und die ausgewählten Einträge, wenn es welche gibt. {enter} führt sie aus und zeigt ihre Ausgabe in einem eigenen Tab. {back} schließt die Frage. Eine leere Zeile tut nichts.

- `{}` steht für die ausgewählten Einträge oder, ohne Auswahl, für den markierten. Schreibe es ohne Anführungszeichen: Jeder Eintrag kommt als ein Argument an, egal was sein Name enthält. `\{}` bleibt, wie es ist.
- Die Zeile läuft über `sh`, also gehen auch Pipes und `&&`. Sie kann dich nichts fragen, dafür gibt es {shell}.
- Solange der Befehl läuft, bricht {back} ihn ab. Ist er beendet, zeigt die letzte Zeile den Exitcode, und {command.again} führt ihn noch einmal aus.
- Befehle laufen mit den Rechten des angemeldeten Nutzers, nie mit denen von sudo.

# Snippets

Ein Snippet ist ein Befehl, gespeichert unter einem Namen, mit Tags und auf Wunsch mit einem Muster für Dateinamen. {command.snippets} zeigt die Snippets, filtert sie beim Tippen und führt das gewählte im angezeigten Ordner aus, auf dem Host des Tabs, wie {command.run}. Auch die Befehlssuche findet jedes Snippet unter seinem Namen.

- `{}` steht wie oben für die ausgewählten Einträge. Ein Name in doppelten geschweiften Klammern im Befehl fragt vor dem Ausführen nach einem Wert. Ein Snippet, das erst fragt, zeigt den Befehl mit seinen Werten.
- Ein Snippet mit Muster erscheint nur, wo alle ausgewählten Einträge dazu passen.
- Zum Speichern drücke {save} in der Frage von {command.run}. Ein Name in doppelten geschweiften Klammern ohne Anführungszeichen wird zu einem Wert, nach dem gefragt wird, in Anführungszeichen lehnt das Formular es ab. Ein vorhandener Name wird erst nach Rückfrage ersetzt.
- Ein Snippet kann eine eigene Taste haben, die du im Formular einträgst: ein Zeichen oder eine Funktionstaste, die keine Aktion von qfiles hat. In einem Ordner führt sie das Snippet aus wie die Auswahl in der Liste, und {keys} und {command.snippets} zeigen sie. Eine belegte, reservierte oder unbrauchbare Taste und eine, die ein anderes Snippet hat, nennt qfiles beim Start oder beim Speichern, und dieses Snippet bleibt ohne Taste in der Liste. Tasten für andere Werkzeuge bleiben erhalten.
- Die Snippets stehen in `~/.qatlas/snippets.yaml`, die sich die Werkzeuge der Serie teilen, oder im Ordner aus QFILES_DIR. Eine Datei, die sich nicht lesen lässt oder die eine neuere Version geschrieben hat, wird nie geschrieben.

# In den letzten Ordner wechseln

Richte deine Shell einmal ein, wie es `qfiles help shell` beschreibt. Danach wechselt sie beim Beenden in den letzten lokalen Ordner. {quit.stay} beendet ohne diesen Wechsel.
