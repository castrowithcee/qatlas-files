---
title: Tabs und Aktionen
keywords: [Tabs, Befehle, Maus, Zwischenablage]
---
# Tabs

Jeder Tab zeigt einen Ort auf einem Host. Die Kopfzeile nennt Art und Host des aktiven Tabs, eine Marke am Tab steht für ungespeicherte Änderungen.

- {tab.new} öffnet den markierten Eintrag oder den aktuellen Ort noch einmal in einem neuen Tab.
- {tab.prev} und {tab.next} wechseln den Tab, {tab.move.left} und {tab.move.right} verschieben ihn. {tab.list} zeigt alle.
- {tab.close} schließt den Tab. Ungespeicherte Änderungen gehen nie ohne Rückfrage verloren.

# Aktionen

Jede Aktion hat eine Taste, eine Stelle zum Klicken und einen Namen.

- {command} sucht alle Aktionen nach Namen und führt eine aus.
- {keys} zeigt die Aktionen dieser Ansicht mit ihren Tasten. Während du Text eingibst, geht das mit {keys.f4}.
- Die Fußzeile nennt die Tasten, die gerade wirken. Ein Klick darauf führt sie aus.

# Ansicht

- Suche unter {command} nach `theme` oder `language`, um Theme oder Sprache zu wechseln. Beides bleibt für dieses Gerät gespeichert.
- Ziehe mit der Maus über Text, um ihn zu kopieren. In tmux braucht das `set-clipboard on` oder `allow-passthrough on`.
- {update} sucht nach einer neueren Version von qfiles und installiert sie nach einer Rückfrage. Du arbeitest dabei weiter, die neue Version gilt ab dem nächsten Start.
- {quit} beendet qfiles.
