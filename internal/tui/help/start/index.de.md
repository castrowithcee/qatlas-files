---
title: Tabs und Aktionen
keywords: [Bereiche, Navigation, Menü, Tabs, Befehle, Maus, Zwischenablage]
---
# Bereiche

Die Zeile oben nennt die Bereiche: Dateien, Hosts, Aufträge, Papierkorb, ungesicherte Änderungen, Tresor und Einstellungen.

- Ein Klick öffnet einen Bereich, ebenso {menu} mit einem Buchstaben je Bereich.
- {back} führt dorthin zurück, woher du kamst.
- Deine Tabs bleiben dabei offen, mit allem darin.

# Tabs

Der Bereich Dateien hat Tabs für Ordner, Dateien, Projekte, Suchen und Ausgaben. Jeder Tab zeigt einen Ort auf einem Host. Seine erste Zeile nennt Host und Pfad, rechts steht der Branch eines Git-Repositorys. Ein Klick darauf öffnet das Projekt. Eine Marke am Tab steht für ungespeicherte Änderungen.

- {tab.new} öffnet den markierten Eintrag oder den aktuellen Ort noch einmal in einem neuen Tab.
- {tab.prev} und {tab.next} wechseln den Tab, {tab.move.left} und {tab.move.right} verschieben ihn. {tab.list} zeigt alle.
- {tab.close} schließt den Tab. Ungespeicherte Änderungen gehen nie ohne Rückfrage verloren.

# Aktionen

Jede Aktion hat eine Taste, eine Stelle zum Klicken und einen Namen.

- {command} sucht alle Aktionen nach Namen und führt eine aus.
- {keys} zeigt die Aktionen dieser Ansicht mit ihren Tasten. Während du Text eingibst, geht das mit {keys.f4}.
- Die Fußzeile nennt die wichtigsten Aktionen für das Markierte und dann die Tasten, die überall gelten. Ein Klick darauf führt sie aus. Alles Weitere steht unter {keys}.

# Zustände

Oben steht neben dem Namen nur, worauf du reagieren solltest: offene sudo-Rechte, eine Anmeldung als root, laufende oder fehlgeschlagene Aufträge, eine getrennte Verbindung, eine wartende Frage oder ein neueres Release. Ein Klick führt zur passenden Seite oder Aktion.

# Ansicht

- Suche unter {command} nach `theme` oder `language`, um Theme oder Sprache zu wechseln. Beides bleibt für dieses Gerät gespeichert.
- Ziehe mit der Maus über Text, um ihn zu kopieren. In tmux braucht das `set-clipboard on` oder `allow-passthrough on`.
- {update} sucht nach einer neueren Version von qfiles und installiert sie nach einer Rückfrage. Du arbeitest dabei weiter, die neue Version gilt ab dem nächsten Start.
- {quit} beendet qfiles.
