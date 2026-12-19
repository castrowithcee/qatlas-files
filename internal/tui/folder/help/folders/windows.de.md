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
- Einen Namen, den Windows nicht erlaubt, etwa `CON` oder einen mit `:`, lehnt qfiles mit dem Grund ab, auch beim Kopieren von einem anderen Host.
- Eine Datei, die ein anderes Programm für sich behält, lässt sich erst öffnen und ändern, wenn dieses Programm sie schließt.
- Manches kann qfiles auf einem Gerät mit Windows noch nicht, nur auf anderen Hosts: den Papierkorb, Rechte und Besitzer, Administratorrechte, die Shell, Befehle und Git. Das sagt es dann.
