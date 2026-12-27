---
title: Aktionen und Hilfe
keywords: [Aktionen, Befehle, Tasten, Hilfe, Fußzeile, Maus, Zwischenablage, Theme, Sprache, Antwort]
---
# Jede Aktion hat einen Namen

Die meisten Aktionen haben eine Taste, und alle lassen sich anklicken oder nach Namen finden.

- {command} öffnet eine Zeile, die alle Aktionen nach Namen durchsucht. Tippe einen Teil des Namens, {enter} führt die markierte aus.
- {keys} listet die Aktionen des Bildschirms, auf dem du bist, mit ihren Tasten und je einem Satz. Du kannst darin suchen, und {enter} führt die markierte aus. Während du Text tippst, tut {keys.f4} dasselbe.
- In einem Dialog oder Formular enthält die Liste die Antworten und Felder dieses Fensters. {back} schließt sie, und alles, was du getippt hast, bleibt.

# Die Aktionsleiste

Die Aktionen der Seite stehen in einer Leiste unter der Kopfzeile, die wichtigsten zuerst und ohne ihre Taste. Ein Klick führt eine aus. Was nicht hineinpasst, steht in der Liste, die {keys} öffnet. Die Fußzeile unten zeigt nur Zustände, etwa die Position in einer Liste.

# Maus und Tasten

- Ein Klick markiert eine Zeile, ein Doppelklick öffnet sie wie {enter}. Wo eine Zeile nichts anderes kann als sich öffnen, genügt ein Klick.
- {save} speichert, `f2` benennt um und {delete} löscht.
- Im Editor und in Eingabefeldern wählt `ctrl+a` alles aus, `ctrl+c` kopiert, `ctrl+x` schneidet aus, `ctrl+v` fügt ein, `ctrl+z` nimmt zurück und `ctrl+y` stellt wieder her. `ctrl+c` beendet nur außerhalb davon.
- In Dialogen und Formularen stehen die Antworten unten rechts, die wichtigste zuletzt.
- Was gerade passiert ist, steht in einer kleinen Karte, die von selbst verschwindet, siehe die Seite über Meldungen.

# Diese Hilfe

- {help} öffnet die Seite zum Bildschirm, auf dem du bist, auch aus einem Dialog oder Formular, wo {help.f9} auch beim Tippen geht. Beim Schließen bist du zurück, und jede Eingabe ist erhalten.
- Suche nach einem Wort, um es in allen Seiten zu finden. {back} schließt die Hilfe.

# Die Kopfzeile

Neben dem Namen steht die laufende Version. Gibt es ein neueres Release, steht dort stattdessen `Update` mit der alten und der neuen Version, und ein Klick darauf startet die Aktualisierung. Weiter rechts zeigt die Kopfzeile, was dich braucht: offene Rechte von sudo oder eines Administrators, eine Anmeldung als root, laufende oder fehlgeschlagene Aufträge, eine verlorene Verbindung, die Zahl der Meldungen oder eine Frage, die auftauchte, während du getippt hast. Ein Klick führt zur Seite oder Aktion dafür, und {answer} zeigt die wartende Frage.

# Bildschirm

- Suche unter {command} nach `theme` oder `language`, um beide zu ändern. Sie gelten für dieses Gerät.
- Ziehe über Text, um ihn zu kopieren. In tmux braucht das Kopieren `set-clipboard on` oder `allow-passthrough on`.
