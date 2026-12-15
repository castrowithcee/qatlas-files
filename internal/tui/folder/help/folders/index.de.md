---
title: Ordner
keywords: [Dateien, Spalten, Sortieren, Auswahl, Vorschau, Host, Pfad]
---
# Bewegen

- {enter} oder ein zweiter Klick öffnet den markierten Ordner. {folder.parent} geht in den Ordner darüber, ebenso ein Klick auf den Pfad.
- {folder.back} und {folder.forward} gehen durch die besuchten Ordner.
- {folder.go} fragt nach einem Pfad. `host:/pfad` öffnet einen Ordner auf einem anderen Host.
- {back} bricht das Laden eines Ordners ab und {reload} liest ihn noch einmal.

# Was die Liste zeigt

- {search} filtert die Liste nach Namen.
- {folder.sort}, {folder.reverse} und {folder.dirsfirst} ändern die Reihenfolge. Ein Klick auf einen Spaltentitel sortiert danach.
- {folder.hidden} zeigt versteckte Einträge und {folder.columns} wählt die Spalten. qfiles behält das alles für den nächsten Start.
- Ein `r` vor einem Namen steht für einen Eintrag, den du nach seinen Rechten nicht ändern darfst.
- Ein `⧵` in einem Namen steht für einen Backslash.

# Auswählen

- {toggle} oder ein Klick auf das Kästchen wählt einen Eintrag aus. Die Auswahl bleibt, wenn du den Ordner wechselst.
- {folder.range} beginnt einen Bereich beim markierten Eintrag und beendet ihn beim zweiten Mal.
- Die Zeile unter der Liste zählt die Auswahl mit ihrer Größe. Der Inhalt von Ordnern ist nicht enthalten.

# Anlegen und umbenennen

- {new} legt eine Datei an, {folder.new.folder} einen Ordner und {folder.new.link} einen symbolischen Link. Ein Name wie `a/b` legt auch den Ordner `a` an.
- {rename} benennt den markierten Eintrag um. Der erste getippte Text ersetzt den Namen bis zur Endung.
- Vorhandenes wird nie ersetzt.

# Kopieren und verschieben

- {folder.copy.over} kopiert die ausgewählten Einträge in den anderen Ordner, {folder.move.over} verschiebt sie dorthin. Ohne Auswahl gilt der markierte Eintrag.
- {copy} merkt Einträge zum Kopieren und {folder.cut} zum Verschieben. {folder.paste} bringt sie dann in den Ordner, in dem du bist, auch in einem anderen Tab oder auf einem anderen Host.
- Ist ein Name belegt, fragt qfiles, ob es den Eintrag auslässt, umbenennt, den vorhandenen ersetzt oder zwei Ordner zusammenführt.
- Links bleiben Links. Rechte und Zeiten bleiben erhalten, der Besitzer nur, wo du ihn setzen darfst.
- Alles läuft im Hintergrund. Der Tab mit den Jobs zeigt, wie weit es ist.

# Zwei Ordner

- {folder.split} zeigt einen zweiten Ordner neben dem ersten. {next} oder ein Klick wechselt zum anderen.
- Jeder kann auf einem eigenen Host liegen. Der andere Ordner ist das Ziel für Kopieren und Verschieben.
- {folder.preview} blendet die Vorschau ein oder aus. Sie braucht ein breites Terminal.
