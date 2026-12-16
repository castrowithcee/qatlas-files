---
title: Aktualisierung
keywords: [Aktualisierung, Update, Release, Version, installieren, migrate]
---
# Nach einer neuen Version suchen

{update} sucht nach einem neueren Release von qfiles. Du arbeitest währenddessen weiter. Die oberste Zeile sagt, wenn ein neueres Release da ist, und ein Klick darauf tut dasselbe.

- Gibt es keines, sagt eine kurze Meldung, dass qfiles aktuell ist.
- Ein Entwicklungsbuild kann sich nicht selbst aktualisieren und sagt das.

# Die Frage

Gibt es ein neueres Release, nennt eine Frage die alte und die neue Version.

- {confirm} installiert es. Das Programm wird ersetzt, und dieses qfiles läuft bis zum Beenden mit der alten Version weiter. Weitere Prozesse von qfiles tun dasselbe.
- {back} installiert nichts.
- Beendest du qfiles während der Installation, fragt es vorher, denn das würde sie abbrechen.

# Nach der Installation

- Ein Hinweis sagt, dass die neue Version installiert ist und ab dem nächsten Start gilt. {back} schließt ihn.
- Konnte sie nicht alle Daten der alten Version übernehmen, sagt der Hinweis es. `qfiles update migrate` in einer Shell versucht es erneut.
- Ist die Aktualisierung fehlgeschlagen, nennt der Hinweis den Grund. Die Installation ist unverändert, wenn er nichts anderes sagt. Behebe die Ursache und drücke erneut {update}.
