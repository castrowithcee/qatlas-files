---
title: Ordner
keywords: [Dateien, Spalten, Sortieren, Auswahl, Vorschau, Host, Pfad, versteckt, zwei Ordner, Optionen, Prüfsumme, SHA-256]
---
# Bewegen

- {enter} oder ein zweiter Klick öffnet den markierten Ordner, oder die markierte Datei im Editor, bei einer Datei auch {edit}. {folder.view} zeigt die Datei nur an, etwa ein Log, das wächst.
- {folder.parent} geht in den Ordner darüber, ebenso ein Klick auf den Pfad.
- {folder.back} und {folder.forward} gehen durch die besuchten Ordner.
- {folder.go} fragt nach einem Pfad, siehe unten.
- {back} bricht das Laden eines Ordners ab. Sind Einträge ausgewählt, hebt es zuerst die Auswahl auf und geht erst beim nächsten Mal zurück.
- {reload} liest den Ordner noch einmal.

# Pfad öffnen

- {folder.go} öffnet ein Formular mit dem Pfad dieses Ordners. Tippe einen anderen, etwa `/etc`, einen Namen unterhalb dieses Ordners oder `host:/pfad` für einen Ordner auf einem anderen Host. Ordner werden beim Tippen vorgeschlagen.
- {save} oder der Knopf öffnet ihn, und das Formular schließt sich. {back} schließt es, ohne etwas zu ändern.

# Was die Liste zeigt

- {search} filtert die Liste nach Namen.
- Ein Klick auf einen Spaltentitel sortiert danach. Die Zeile unter der Liste zeigt die Reihenfolge und ändert sie per Klick.
- {folder.options} öffnet eine Liste aller Optionen der Ansicht: Sortierung, Reihenfolge, Ordner zuerst, versteckte Einträge und Spalten. {enter} schaltet die markierte Option ein oder ändert sie, und sie gilt sofort für diesen Ordner. {back} schließt die Liste.
- {folder.hidden} zeigt versteckte Einträge sofort. qfiles behält das alles für den nächsten Start.
- Ein `r` vor einem Namen steht für einen Eintrag, den du nach seinen Rechten nicht ändern darfst.
- Ein `⧵` in einem Namen steht für einen Backslash.

# Auswählen

- {toggle} oder ein Klick auf das Kästchen wählt einen Eintrag aus. Die Auswahl bleibt, wenn du den Ordner wechselst.
- {back} oder ein Klick auf „Auswahl aufheben“ unter der Liste hebt die Auswahl auf.
- {folder.range} beginnt einen Bereich beim markierten Eintrag und beendet ihn beim zweiten Mal.
- Die Zeile unter der Liste zählt die Auswahl mit ihrer Größe. Der Inhalt von Ordnern ist nicht enthalten.

# Zwei Ordner

- {folder.split} zeigt einen zweiten Ordner neben dem ersten. {next} oder ein Klick wechselt zum anderen.
- Jeder kann auf einem eigenen Host liegen. Der andere Ordner ist das Ziel für Kopieren und Verschieben.
- {folder.compare} zeigt, worin sich die markierten Dateien beider Ordner unterscheiden, oder zwei Dateien, die du in einem Ordner auswählst.
- {info} blendet die Einzelheiten des markierten Eintrags mit dem Anfang seines Inhalts ein oder aus. Das braucht ein breites Terminal.

# Prüfsummen

- `checksum` in der Befehlssuche ({command}) berechnet die SHA-256-Prüfsummen der ausgewählten Dateien oder der markierten. Das läuft im Hintergrund, und der Bereich Aufträge zeigt, wie weit es ist.
- Danach zeigt ein Dialog jeden Namen mit seiner Prüfsumme. „Kopieren“ legt sie in die Zwischenablage: bei einer Datei die Prüfsumme allein, bei mehreren die Zeilen, die `sha256sum -c` prüft.
- Auf einem anderen Host rechnet dessen `sha256sum` oder `shasum`, damit die Dateien dort bleiben. Fehlt es oder reichen deine Rechte nicht, liest qfiles die Datei selbst.
- Eine Datei, die sich währenddessen ändert, bekommt keine Prüfsumme.
