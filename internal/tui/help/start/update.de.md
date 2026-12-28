---
title: Aktualisierung
keywords: [Aktualisierung, Update, Release, Version, installieren, migrate]
---
# Nach einer neuen Version suchen

{update} sucht im Update-Kanal dieses Geräts nach einem neueren Release von qfiles. Du arbeitest währenddessen weiter. Ist ein neueres Release da, steht in der Kopfzeile neben dem Namen `Update` mit der alten und der neuen Version, und ein Klick darauf tut dasselbe.

- Gibt es keines, sagt eine kurze Rückmeldung, dass qfiles aktuell ist, und die Kopfzeile zeigt wieder nur die laufende Version.
- Ein Entwicklungsbuild kann sich nicht selbst aktualisieren und sagt das.
- Ein Release, das du für eine ältere Version verlassen hast, wird nicht erneut angeboten. Die Meldung sagt, dass es übersprungen ist. Ein neueres Release wird angeboten.

# Der Update-Kanal

Die Einstellung `Update-Kanal` unter „Nur dieses Gerät“ legt fest, welche Releases {update}, `qfiles update` und der Start suchen. Eine zwischen Geräten abgeglichene Datei überträgt sie nicht.

- **stabil:** nur stabile Releases. Das ist voreingestellt, auch wenn eine Vorabversion installiert ist.
- **Vorabversionen:** auch Vorabversionen, die neueste zuerst. Sie können Fehler enthalten und sind immer als Vorabversion benannt.
- Ein Rückwechsel auf stabil installiert nie eine ältere Version. Die installierte bleibt, bis ein neueres stabiles Release erscheint.
- `qfiles update --version` und `change version` wirken in beiden Kanälen gleich.

# Die Frage

Gibt es ein neueres Release, nennt eine Frage die alte und die neue Version.

- {confirm} installiert es. Das Programm wird ersetzt, und dieses qfiles läuft bis zum Beenden mit der alten Version weiter. Weitere Prozesse von qfiles tun dasselbe.
- {back} installiert nichts.
- Beendest du qfiles während der Installation, fragt es vorher, denn das würde sie abbrechen.

# Nach der Installation

- Ein Hinweis sagt, dass die neue Version installiert ist und ab dem nächsten Start gilt. {back} schließt ihn.
- Konnte sie nicht alle Daten der alten Version übernehmen, sagt der Hinweis es. `qfiles update migrate` in einer Shell versucht es erneut.
- Ist die Aktualisierung fehlgeschlagen, nennt der Hinweis den Grund. Die Installation ist unverändert, wenn er nichts anderes sagt. Behebe die Ursache und drücke erneut {update}.

# Die Version wechseln

Der Befehl `change version`, den {command} findet, hat keine eigene Taste. Auch `update version`, `versions`, `rollback` und `downgrade` finden ihn. Er listet die Versionen von qfiles von neu nach alt: die zehn neuesten stabilen Releases, die Vorabversionen, die neuer sind als das neueste stabile, und die Version, die du nutzt, unabhängig vom Update-Kanal. Die genutzte ist markiert, Vorabversionen und ältere Versionen sind benannt. Sie öffnet sich sofort, und {back} bricht die Suche ab.

- {confirm} auf einer Version fragt, bevor etwas installiert wird. Die Frage nennt die alte und die neue Version und sagt, ob die neue älter oder eine Vorabversion ist. Sie sagt, was die neue Version von deinen Daten nicht lesen kann. Das bleibt auf der Platte liegen, und die neue Version läuft ohne.
- Würde die neue Version Daten verlieren, installiert qfiles nichts und nennt den Grund. Das gilt auch für `qfiles update --version`.
- Wählst du die Version, die du nutzt, ändert sich nichts.
- Nach einem Ja sind Installation und Hinweis die einer Aktualisierung.
- Ein Release, das du für eine ältere Version verlässt, bieten {update}, `qfiles update` und der Start nicht an. Sie bieten ein neueres Release des Kanals an. `change version` listet es weiterhin.
- Ein Entwicklungsbuild kann seine Version nicht wechseln und sagt das. Ohne Netz nennt die Meldung den Grund.
