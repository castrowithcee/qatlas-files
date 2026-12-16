---
title: Ordner
keywords: [Git, Projekt, Branch, Anheften, Dateien, Spalten, Sortieren, Auswahl, Vorschau, Host, Pfad, Rechte, Besitzer, chmod, chown]
---
# Bewegen

- {enter} oder ein zweiter Klick öffnet den markierten Ordner, oder die markierte Datei im Editor, bei einer Datei auch {edit}. {folder.view} zeigt die Datei nur an, etwa ein Log, das wächst.
- {folder.parent} geht in den Ordner darüber, ebenso ein Klick auf den Pfad.
- {folder.back} und {folder.forward} gehen durch die besuchten Ordner.
- {folder.go} fragt nach einem Pfad. `host:/pfad` öffnet einen Ordner auf einem anderen Host.
- {back} bricht das Laden eines Ordners ab. Sind Einträge ausgewählt, hebt es zuerst die Auswahl auf und geht erst beim nächsten Mal zurück.
- {reload} liest den Ordner noch einmal.

# Was die Liste zeigt

- {search} filtert die Liste nach Namen.
- Ein Klick auf einen Spaltentitel sortiert danach. Die Zeile unter der Liste zeigt die Reihenfolge und ändert sie per Klick.
- {folder.options} öffnet alle Optionen der Ansicht: Sortierung, Reihenfolge, Ordner zuerst, versteckte Einträge und Spalten. Jede Wahl gilt sofort für diesen Ordner, {back} schließt die Liste.
- {folder.hidden} zeigt versteckte Einträge sofort. qfiles behält das alles für den nächsten Start.
- Ein `r` vor einem Namen steht für einen Eintrag, den du nach seinen Rechten nicht ändern darfst.
- Ein `⧵` in einem Namen steht für einen Backslash.

# Projekte und Git

- In einem Git-Repository steht der Branch neben dem Pfad. Ein Klick darauf öffnet das Projekt, und ein Zeichen vor dem Namen zeigt den Status: `M` geändert, `+` neu, `!` im Konflikt, `i` ignoriert. Ein Ordner zeigt den stärksten Status seines Inhalts.
- {reload} fragt Git erneut. qfiles nutzt das `git` des Hosts, schreibt nichts und führt keinen Code aus dem Repository aus. Dateien, die ein Textfilter wie Git LFS umwandelt, können deshalb als geändert erscheinen.
- {folder.pin} heftet das Projekt des Ordners unter einem Namen an und zeigt die Repositorys darin. In einem angehefteten Projekt löst es die Anheftung und lässt die Dateien unberührt. `rename project` unter {command} ändert den Namen.
- qfiles bietet einmal an, ein gefundenes Projekt anzuheften. Die Einstellungen schalten das ab.

# Ein Repository klonen

- {folder.clone} klont ein Git-Repository auf den Host dieses Ordners. Füge die URL ein: `https://`, `ssh://` oder `user@host:pfad`.
- Der Ordner kommt aus den Einstellungen, der Name aus der URL. Beides lässt sich ändern, und Vorhandenes wird nie ersetzt.
- Geklont wird als Auftrag im Hintergrund. Danach ist das Projekt angeheftet und öffnet sich in einem neuen Tab. Nach einem Abbruch bleibt nichts zurück.
- Ein Passwort in der URL gilt nur für dieses Klonen. qfiles zeigt und speichert es nicht. Muss Git danach fragen, klone in einer Shell.
- Submodule werden nicht geholt.

# Auswählen

- {toggle} oder ein Klick auf das Kästchen wählt einen Eintrag aus. Die Auswahl bleibt, wenn du den Ordner wechselst.
- {back} oder ein Klick auf „Auswahl aufheben“ unter der Liste hebt die Auswahl auf.
- {folder.range} beginnt einen Bereich beim markierten Eintrag und beendet ihn beim zweiten Mal.
- Die Zeile unter der Liste zählt die Auswahl mit ihrer Größe. Der Inhalt von Ordnern ist nicht enthalten.

# Anlegen und umbenennen

- {new} legt eine Datei an, {folder.new.folder} einen Ordner und {folder.new.link} einen symbolischen Link. Ein Name wie `a/b` legt auch den Ordner `a` an.
- {rename} benennt den markierten Eintrag um. Der erste getippte Text ersetzt den Namen bis zur Endung.
- Vorhandenes wird nie ersetzt.

# Kopieren und verschieben

- {folder.copy.over} kopiert die ausgewählten Einträge in den anderen Ordner, {folder.move.over} verschiebt sie dorthin. Ohne Auswahl gilt der markierte Eintrag.
- {copy} merkt Einträge zum Kopieren und {folder.cut} zum Verschieben. {folder.paste} bringt sie dann in den Ordner, in dem du bist, auch in einem anderen Tab oder auf einem anderen Host.
- {clone} dupliziert die ausgewählten Einträge oder den markierten im selben Ordner. Die Kopie bekommt eine Nummer, etwa `notizen (2).txt`, und die Markierung.
- Ist ein Name belegt, fragt qfiles, ob es den Eintrag auslässt, umbenennt, den vorhandenen ersetzt oder zwei Ordner zusammenführt.
- Links bleiben Links. Rechte und Zeiten bleiben erhalten, der Besitzer nur, wo du ihn setzen darfst.
- Alles läuft im Hintergrund. Der Bereich Aufträge zeigt, wie weit es ist.

# Rechte und Besitzer

- {folder.attributes} ändert Rechte, Besitzer und Gruppe der ausgewählten Einträge. Die Kästchen und der Oktalwert folgen einander.
- Wo sich die Einträge unterscheiden, zeigt der Oktalwert ein `?`. Was du nicht anfasst, bleibt, wie es ist.
- Mit dem Inhalt von Ordnern haben Ordner und Dateien eigene Werte, und qfiles nennt vorher, wie viele Einträge es ändert. Links bleiben außen vor.
- qfiles warnt, bevor sich in einem Systemordner wie `/etc` etwas ändert, auch wenn ein Link dorthin führt. Die Warnung lässt sich für diesen Ordner bis zum Beenden abschalten.

# Zwei Ordner

- {folder.split} zeigt einen zweiten Ordner neben dem ersten. {next} oder ein Klick wechselt zum anderen.
- Jeder kann auf einem eigenen Host liegen. Der andere Ordner ist das Ziel für Kopieren und Verschieben.
- {info} blendet die Einzelheiten des markierten Eintrags mit dem Anfang seines Inhalts ein oder aus. Das braucht ein breites Terminal.
