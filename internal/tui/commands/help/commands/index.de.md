---
title: Shell und Befehle
keywords: [Shell, Terminal, Befehl, Ausgabe, cd]
---
# Shell

{shell} öffnet deine Shell im angezeigten Ordner, auf dem Host des Tabs. Verlasse sie mit `exit`, dann ist qfiles wieder da wie zuvor und liest den Ordner neu.

# Ein Befehl auf die Auswahl

{command.run} fragt nach einer Befehlszeile. Die Frage nennt den Ordner und die ausgewählten Einträge, wenn es welche gibt. {enter} führt sie aus und zeigt ihre Ausgabe in einem eigenen Tab. {back} schließt die Frage. Eine leere Zeile tut nichts.

- `{}` steht für die ausgewählten Einträge oder, ohne Auswahl, für den markierten. Schreibe es ohne Anführungszeichen: Jeder Eintrag kommt als ein Argument an, egal was sein Name enthält. `\{}` bleibt, wie es ist.
- Die Zeile läuft über `sh`, also gehen auch Pipes und `&&`. Sie kann dich nichts fragen, dafür gibt es {shell}.
- Solange der Befehl läuft, bricht {back} ihn ab. Ist er beendet, zeigt die letzte Zeile den Exitcode, und {command.again} führt ihn noch einmal aus.
- Befehle laufen mit den Rechten des angemeldeten Nutzers, nie mit denen von sudo oder eines Administrators.

# In den letzten Ordner wechseln

Richte deine Shell einmal ein, wie es `qfiles help shell` beschreibt. Danach wechselt sie beim Beenden in den letzten lokalen Ordner. {quit.stay} beendet ohne diesen Wechsel.
