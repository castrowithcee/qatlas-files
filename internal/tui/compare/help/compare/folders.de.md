---
title: Ordner vergleichen
keywords: [Vergleich, Ordner, Unterschied, fehlt, Backup, Sicherung, Deployment, Prüfsumme, Abgleich, Filter]
---
# Zwei Ordner mit allem darunter

- {folder.compare} im Ordner vergleicht zwei ausgewählte Ordner, oder ohne Auswahl die zwei nebeneinander gezeigten. Sie können auf verschiedenen Hosts liegen. Geändert wird nichts.
- Die zwei Zeilen oben nennen den linken und den rechten Ordner.
- „nur links“ und „nur rechts“ sind Einträge, die auf der anderen Seite fehlen. Ein Ordner darin steht für alles, was er enthält.
- Einträge, die „verschieden“ sind, haben eine andere Größe, eine andere Art oder einen anderen Inhalt, oder es sind Links auf ein anderes Ziel. qfiles folgt Links nicht.
- „nicht verglichen“ ist, was sich nicht lesen ließ, etwa ein Ordner ohne Zugriffsrecht. Es zählt nie als gleich.
- Rechte und Besitzer sind kein Unterschied. {info} zeigt sie für den markierten Eintrag auf beiden Seiten.
- Namen, die sich nur in Groß- und Kleinschreibung unterscheiden, sind eigene Einträge.

# Erst schnell, dann der Inhalt

- Zuerst vergleicht qfiles nur Art, Größe und Datum. Dateien gleicher Größe mit anderem Datum sind dann „möglicherweise verschieden“, die mit gleichem Datum gelten als gleich. Die Zeile über der Liste sagt das.
- {compare.contents} vergleicht die Prüfsummen aller Dateien gleicher Größe. Danach beruht jedes „gleich“ und „verschieden“ auf dem Inhalt. Auf einem anderen Host rechnet dessen Programm, wenn es eines gibt.
- {back} bricht beides ab. Was bis dahin gefunden ist, bleibt, und {compare.contents} macht mit dem Rest weiter. {reload} beginnt von vorn.

# Die Liste

- {filter} oder ein Klick zeigt eine andere Gruppe: alle Unterschiede, eine Art davon oder was gleich ist. Jede Gruppe nennt ihre Anzahl.
- {enter} auf einer Datei, die sich unterscheidet, zeigt ihre Zeilen in einem eigenen Tab. Auf jedem anderen Eintrag öffnet es den Ordner, in dem er liegt.
- {search} filtert die Liste nach Namen.

# Einträge übernehmen

- {toggle} wählt Einträge aus. {copy} merkt sie, und {folder.paste} in einem Ordner fügt sie dort ein, wie immer.
- Haben beide Seiten, was du ausgewählt hast, fragt eine Liste, von welcher Seite kopiert wird. Wähle eine und drücke {enter}. {back} kopiert nichts.
- Einträge, die es nur links gibt, und andere, die es nur rechts gibt, gehen nicht zusammen.
