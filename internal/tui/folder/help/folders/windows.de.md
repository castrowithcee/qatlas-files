---
title: Laufwerke unter Windows
keywords: [Windows, Laufwerk, Freigabe, Netzwerk, versteckt, schreibgeschützt]
---
# Pfade

- Pfade sehen aus wie überall unter Windows, etwa `C:\Users\ich`. {folder.go} nimmt auch `C:/Users/ich`.
- {folder.parent} ganz oben auf einem Laufwerk zeigt alle Laufwerke, und {enter} öffnet das markierte.
- Ein freigegebener Ordner im Netzwerk öffnet sich mit {folder.go} und seinem Pfad, etwa `\\server\freigabe`. Er steht nicht bei den Laufwerken.

# Was anders ist

- Was Windows ausblendet, gilt als versteckt, ebenso ein Name mit einem Punkt am Anfang. Ein `r` vor einem Namen steht für eine schreibgeschützte Datei.
- Die Spalte Rechte zeigt die Attribute als `R` (schreibgeschützt), `H` (versteckt) und `S` (System), mit einem `-` für jedes, das nicht gesetzt ist, dann was du darfst: Lesen, Ändern, Vollzugriff oder keine. Die Spalte Besitzer zeigt den Besitzer mit Namen. Beide werden für die Zeilen auf dem Bildschirm gelesen und füllen sich deshalb einen Moment später. Ein `?` steht für Rechte, die qfiles nicht lesen konnte. Die Vorschau ergänzt die Zugriffsliste: wer was darf oder nicht darf und welche Einträge vom Ordner kommen. {folder.attributes} ändert all das, wie die Seite über Rechte unter Windows beschreibt.
- Einen Namen, den Windows nicht erlaubt, etwa `CON` oder einen mit `:`, lehnt qfiles mit dem Grund ab, auch beim Kopieren von einem anderen Host.
- Eine Datei, die ein anderes Programm für sich behält, lässt sich erst öffnen und ändern, wenn dieses Programm sie schließt.
- Reichen deine Rechte nicht, bietet qfiles an, mit Administratorrechten weiterzumachen. Worauf du im Fenster von Windows achten solltest, sagt die Seite darüber.
- Befehle laufen in PowerShell, wie es die Seite über Shell und Befehle beschreibt. Den Stand von Git liefert ein installiertes Git für Windows.
- Dateien öffnen sich in anderen Programmen, wie es die Seite über den eigenen Editor und Öffnen mit beschreibt.
